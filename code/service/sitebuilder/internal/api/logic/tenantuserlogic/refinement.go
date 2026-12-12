package tenantuserlogic

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"github.com/spf13/viper"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"sourcebuild.cn/code/microservices/internal/oss"
	"sourcebuild.cn/code/microservices/internal/sitecontent"
	"sourcebuild.cn/code/microservices/sitebuilder/consts/bizstatus"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/aibuild/billing"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/aibuild/refinement"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/aibuild/render"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/aibuild/sitegen"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/rabbitmq/producer"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/rabbitmq/types"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/types/tenantuserreq"
	"sourcebuild.cn/code/microservices/sitebuilder/models"
)

func (l *SiteLogic) ownedRefinement(id uint) (models.SiteRefinementSession, error) {
	var session models.SiteRefinementSession
	result, err := fit.HandleGormQueryErrorFromTx(l.PG.Where("id = ? AND tenant_id = ? AND creator_user_id = ?", id, l.TenantId, l.UserId).Take(&session))
	if err != nil {
		return session, err
	}
	if result.RowsAffected == 0 {
		return session, gorm.ErrRecordNotFound
	}
	return session, nil
}

// ListRefinementSessions 查询项目优化会话记录
func (l *SiteLogic) ListRefinementSessions(projectID uint, req tenantuserreq.ListRefinementSessionsRequest) (any, error) {
	var project models.SiteProject
	result, err := fit.HandleGormQueryErrorFromTx(l.PG.Select("id").Where("id = ? AND tenant_id = ? AND creator_user_id = ?", projectID, l.TenantId, l.UserId).Take(&project))
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询站点项目失败")
	}
	if result.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "站点项目不存在")
	}
	query := l.PG.Model(&models.SiteRefinementSession{}).Where("project_id = ? AND tenant_id = ? AND creator_user_id = ?", projectID, l.TenantId, l.UserId)
	var total int64
	if err := fit.HandleGormQueryError(query.Count(&total).Error); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询优化会话数量失败")
	}
	var sessions []models.SiteRefinementSession
	if err := fit.HandleGormQueryError(query.Order("id DESC").Offset(req.Offset()).Limit(req.PageSize).Find(&sessions).Error); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询优化会话记录失败")
	}
	rows := make([]map[string]interface{}, 0, len(sessions))
	for _, session := range sessions {
		rows = append(rows, map[string]interface{}{
			"id": session.ID, "status": session.Status, "base_revision_id": session.BaseRevisionID,
			"total_tokens": session.TotalTokens, "deduct_amount": session.DeductAmount,
			"created_at": session.CreatedAt, "updated_at": session.UpdatedAt,
		})
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: fit.H{"total": total, "rows": rows}}, nil
}

// CreateRefinementSession 创建基于最新版本的优化会话
func (l *SiteLogic) CreateRefinementSession(projectID uint) (any, error) {
	price, err := billing.RefinementPrice(l.Ctx, l.TenantId)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "读取站点优化定价失败")
	}
	var session models.SiteRefinementSession
	err = l.PG.Transaction(func(tx *gorm.DB) error {
		var project models.SiteProject
		result, queryErr := fit.HandleGormQueryErrorFromTx(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id, tenant_id, creator_user_id, current_revision_id, knowledge_base_id").Where("id = ? AND tenant_id = ? AND creator_user_id = ?", projectID, l.TenantId, l.UserId).Take(&project))
		if queryErr != nil {
			return queryErr
		}
		if result.RowsAffected == 0 || project.CurrentRevisionID == nil {
			return gorm.ErrRecordNotFound
		}
		var revision models.SiteRevision
		result, queryErr = fit.HandleGormQueryErrorFromTx(tx.Where("id = ? AND project_id = ? AND tenant_id = ? AND creator_user_id = ?", *project.CurrentRevisionID, projectID, l.TenantId, l.UserId).Take(&revision))
		if queryErr != nil {
			return queryErr
		}
		if result.RowsAffected == 0 {
			return fmt.Errorf("当前站点版本不存在")
		}
		var build models.SiteBuild
		result, queryErr = fit.HandleGormQueryErrorFromTx(tx.Select("id, status, billing_status, artifact_prefix").Where("id = ? AND project_id = ? AND tenant_id = ? AND creator_user_id = ?", revision.BuildID, projectID, l.TenantId, l.UserId).Take(&build))
		if queryErr != nil {
			return queryErr
		}
		if result.RowsAffected == 0 || build.Status != bizstatus.SiteBuildCompleted || (build.BillingStatus != "consumed" && build.BillingStatus != "free") {
			return fmt.Errorf("当前构建未完成结算")
		}
		prefix, prefixErr := sitecontent.BuildObjectPrefix(l.UserId, projectID, revision.BuildID, build.ArtifactPrefix)
		if prefixErr != nil {
			return prefixErr
		}
		draft, parseErr := render.ParseDraft(revision.SiteSpec)
		if parseErr != nil || len(draft.Pages) == 0 {
			return fmt.Errorf("站点版本页面不可用")
		}
		var artifacts []models.SiteArtifact
		if queryErr = fit.HandleGormQueryError(tx.Where("build_id = ? AND project_id = ? AND tenant_id = ? AND artifact_type IN ?", revision.BuildID, projectID, l.TenantId, []string{"html", "script"}).Find(&artifacts).Error); queryErr != nil {
			return queryErr
		}
		byKey := make(map[string]models.SiteArtifact, len(artifacts))
		for _, artifact := range artifacts {
			byKey[artifact.StorageKey] = artifact
		}
		knowledgeJSON := "{}"
		if project.KnowledgeBaseID != nil {
			knowledge, knowledgeErr := sitegen.LoadKnowledgeSnapshot(l.Ctx, *project.KnowledgeBaseID, l.TenantId, l.UserId)
			if knowledgeErr != nil {
				return knowledgeErr
			}
			data, marshalErr := json.Marshal(knowledge)
			if marshalErr != nil {
				return marshalErr
			}
			if len(data) > 2<<20 {
				return fmt.Errorf("知识库快照超过2MiB文档保护")
			}
			knowledgeJSON = string(data)
		}
		session = models.SiteRefinementSession{ProjectID: projectID, TenantID: l.TenantId, CreatorUserID: l.UserId, BaseRevisionID: revision.ID, BaseBuildID: revision.BuildID, Status: "active", PricePerMillion: price, KnowledgeSnapshot: knowledgeJSON}
		if queryErr = tx.Create(&session).Error; queryErr != nil {
			return queryErr
		}
		pages := make([]models.SiteRefinementPage, 0, len(draft.Pages))
		seen := map[string]bool{}
		paths := map[string]bool{}
		for _, page := range draft.Pages {
			storagePath, pathErr := render.PageStoragePath(page.Path)
			if pathErr != nil || page.ID == "" || len(page.ID) > 100 || seen[page.ID] || paths[storagePath] {
				return fmt.Errorf("站点版本页面标识无效")
			}
			seen[page.ID] = true
			paths[storagePath] = true
			key := prefix + storagePath
			artifact, found := byKey[key]
			if !found || artifact.Checksum == "" {
				return fmt.Errorf("站点版本页面产物缺失")
			}
			candidate := models.SiteRefinementPage{SessionID: session.ID, PageID: page.ID, StoragePath: storagePath, SourceKey: key, SourceChecksum: artifact.Checksum}
			scriptKey := prefix + sitecontent.ScriptStoragePath(page.ID)
			if script, found := byKey[scriptKey]; found {
				if script.ArtifactType != "script" || script.Checksum == "" {
					return fmt.Errorf("站点版本脚本产物无效")
				}
				candidate.SourceJSKey, candidate.SourceJSChecksum = script.StorageKey, script.Checksum
			}
			pages = append(pages, candidate)
		}
		return tx.Create(&pages).Error
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return fres.ClientErrResp(fres.StatusClientErr, "站点项目或最新版本不存在")
		}
		return fres.InternalErrResp(fres.StatusInternalErr, "创建优化会话失败")
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "创建成功", Result: fit.H{"session_id": session.ID, "base_revision_id": session.BaseRevisionID, "status": session.Status}}, nil
}

// GetRefinementSession 查询优化会话与轮次
func (l *SiteLogic) GetRefinementSession(id uint) (any, error) {
	session, err := l.ownedRefinement(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return fres.ClientErrResp(fres.StatusClientErr, "优化会话不存在")
		}
		return fres.InternalErrResp(fres.StatusInternalErr, "查询优化会话失败")
	}
	var pages []models.SiteRefinementPage
	if err := fit.HandleGormQueryError(l.PG.Where("session_id = ?", id).Order("id ASC").Find(&pages).Error); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询优化页面失败")
	}
	var turns []models.SiteRefinementTurn
	if err := fit.HandleGormQueryError(l.PG.Where("session_id = ?", id).Order("id ASC").Find(&turns).Error); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询优化轮次失败")
	}
	var current models.SiteProject
	result, err := fit.HandleGormQueryErrorFromTx(l.PG.Select("current_revision_id").Where("id = ? AND tenant_id = ? AND creator_user_id = ?", session.ProjectID, l.TenantId, l.UserId).Take(&current))
	if err != nil || result.RowsAffected == 0 {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询站点版本失败")
	}
	pageList := make([]fit.H, 0, len(pages))
	for _, page := range pages {
		checksum := page.SourceChecksum
		if page.CandidateHTML != "" {
			sum := sha256.Sum256([]byte(page.CandidateHTML))
			checksum = hex.EncodeToString(sum[:])
		}
		scriptChecksum := page.SourceJSChecksum
		if page.CandidateJSSet {
			sum := sha256.Sum256([]byte(page.CandidateJS))
			scriptChecksum = hex.EncodeToString(sum[:])
		}
		combined := sha256.Sum256([]byte(checksum + ":" + scriptChecksum))
		pageList = append(pageList, fit.H{"page_id": page.PageID, "storage_path": page.StoragePath, "modified": page.CandidateHTML != "" || page.CandidateJSSet, "content_checksum": hex.EncodeToString(combined[:])})
	}
	turnList := make([]fit.H, 0, len(turns))
	for _, turn := range turns {
		turnList = append(turnList, fit.H{"id": turn.ID, "prompt": turn.Prompt, "response": turn.Response, "status": turn.Status, "error_message": turn.ErrorMessage, "created_at": turn.CreatedAt})
	}
	baseIsCurrent := current.CurrentRevisionID != nil && *current.CurrentRevisionID == session.BaseRevisionID
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: fit.H{"session": fit.H{"id": session.ID, "project_id": session.ProjectID, "base_revision_id": session.BaseRevisionID, "base_build_id": session.BaseBuildID, "current_revision_id": current.CurrentRevisionID, "base_is_current": baseIsCurrent, "status": session.Status, "price_per_million": session.PricePerMillion, "prompt_tokens": session.PromptTokens, "completion_tokens": session.CompletionTokens, "total_tokens": session.TotalTokens, "deduct_amount": session.DeductAmount, "confirmed_build_id": session.ConfirmedBuildID, "confirmed_revision_id": session.ConfirmedRevisionID, "error_message": session.ErrorMessage}, "pages": pageList, "turns": turnList}}, nil
}

// CreateRefinementTurn 排队处理优化指令
func (l *SiteLogic) CreateRefinementTurn(id uint, req tenantuserreq.CreateRefinementTurnRequest) (any, error) {
	req.Prompt = strings.TrimSpace(req.Prompt)
	req.IdempotencyKey = strings.TrimSpace(req.IdempotencyKey)
	if req.Prompt == "" || req.IdempotencyKey == "" {
		return fres.ClientErrResp(fres.StatusClientErr, "优化指令或幂等键不能为空")
	}
	var turn models.SiteRefinementTurn
	created := false
	err := l.PG.Transaction(func(tx *gorm.DB) error {
		var session models.SiteRefinementSession
		result, queryErr := fit.HandleGormQueryErrorFromTx(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND tenant_id = ? AND creator_user_id = ?", id, l.TenantId, l.UserId).Take(&session))
		if queryErr != nil {
			return queryErr
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		result, queryErr = fit.HandleGormQueryErrorFromTx(tx.Where("idempotency_key = ?", req.IdempotencyKey).Take(&turn))
		if queryErr != nil {
			return queryErr
		}
		if result.RowsAffected > 0 {
			if turn.SessionID != id || turn.Prompt != req.Prompt {
				return fmt.Errorf("幂等键已被其他指令使用")
			}
			return nil
		}
		if session.Status != "active" {
			return fmt.Errorf("优化会话当前不可提交指令")
		}
		var executing int64
		if queryErr = fit.HandleGormQueryError(tx.Model(&models.SiteRefinementTurn{}).Where("session_id = ? AND status IN ?", id, []string{"queued", "running"}).Count(&executing).Error); queryErr != nil {
			return queryErr
		}
		if executing > 0 {
			return fmt.Errorf("已有优化指令正在执行")
		}
		var project models.SiteProject
		result, queryErr = fit.HandleGormQueryErrorFromTx(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("current_revision_id").Where("id = ? AND tenant_id = ? AND creator_user_id = ?", session.ProjectID, l.TenantId, l.UserId).Take(&project))
		if queryErr != nil {
			return queryErr
		}
		if result.RowsAffected == 0 || project.CurrentRevisionID == nil || *project.CurrentRevisionID != session.BaseRevisionID {
			return fmt.Errorf("站点版本已更新，请重新创建优化会话")
		}
		var pending int64
		if queryErr = fit.HandleGormQueryError(tx.Model(&models.SiteRefinementCall{}).Where("session_id = ? AND billing_status <> ?", id, "settled").Count(&pending).Error); queryErr != nil {
			return queryErr
		}
		if pending > 0 {
			return fmt.Errorf("存在待处理的算力账务，请稍后重试")
		}
		turn = models.SiteRefinementTurn{SessionID: id, IdempotencyKey: req.IdempotencyKey, Prompt: req.Prompt, Status: "queued"}
		if queryErr = tx.Create(&turn).Error; queryErr != nil {
			return queryErr
		}
		created = true
		return fit.HandleGormQueryError(tx.Model(&models.SiteRefinementSession{}).Where("id = ?", id).Updates(map[string]any{"status": "running", "error_message": ""}).Error)
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return fres.ClientErrResp(fres.StatusClientErr, "优化会话不存在")
		}
		return fres.ClientErrResp(fres.StatusClientErr, err.Error())
	}
	if created {
		q, queueErr := producer.NewRefinementTurnQueue()
		if queueErr == nil {
			queueErr = q.Publish(types.RefinementTurnMessage{SessionID: id, TurnID: turn.ID, TenantID: l.TenantId, UserID: l.UserId})
			q.Close()
		}
		if queueErr != nil {
			_ = l.PG.Transaction(func(tx *gorm.DB) error {
				updated := tx.Model(&models.SiteRefinementTurn{}).Where("id = ? AND status = ?", turn.ID, "queued").Updates(map[string]any{"status": "failed", "error_message": "任务投递失败"})
				if updated.Error != nil || updated.RowsAffected == 0 {
					return updated.Error
				}
				return tx.Model(&models.SiteRefinementSession{}).Where("id = ? AND status = ?", id, "running").Update("status", "active").Error
			})
			return fres.InternalErrResp(fres.StatusInternalErr, "优化任务投递失败")
		}
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "已提交", Result: fit.H{"turn_id": turn.ID, "status": turn.Status}}, nil
}

// PreviewRefinementPage 读取会话候选页面
func (l *SiteLogic) PreviewRefinementPage(id uint, pageID string) (any, error) {
	session, err := l.ownedRefinement(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return fres.ClientErrResp(fres.StatusClientErr, "优化会话不存在")
		}
		return fres.InternalErrResp(fres.StatusInternalErr, "查询优化会话失败")
	}
	if session.Status == "discarded" {
		return fres.ClientErrResp(fres.StatusClientErr, "优化会话已放弃")
	}
	var page models.SiteRefinementPage
	result, err := fit.HandleGormQueryErrorFromTx(l.PG.Where("session_id = ? AND page_id = ?", id, pageID).Take(&page))
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询页面失败")
	}
	if result.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "页面不存在")
	}
	html := page.CandidateHTML
	if html == "" {
		body, readErr := readRefinementHTML(l.Ctx, page.SourceKey, page.SourceChecksum)
		if readErr != nil {
			return fres.InternalErrResp(fres.StatusInternalErr, "读取原始页面失败")
		}
		html = body
	}
	return l.refinementPreviewDocument(session, page, html)
}

// SettleRefinementSession 恢复优化账务
func (l *SiteLogic) SettleRefinementSession(id uint) (any, error) {
	session, err := l.ownedRefinement(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return fres.ClientErrResp(fres.StatusClientErr, "优化会话不存在")
		}
		return fres.InternalErrResp(fres.StatusInternalErr, "查询优化会话失败")
	}
	if session.Status != "billing_pending" {
		return fres.ClientErrResp(fres.StatusClientErr, "会话没有待恢复账务")
	}
	if err := refinement.Recover(l.Ctx, l.PG, &session); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "账务恢复失败，请联系管理员核对流水")
	}
	var pending int64
	if err := fit.HandleGormQueryError(l.PG.Model(&models.SiteRefinementCall{}).Where("session_id = ? AND billing_status <> ?", id, "settled").Count(&pending).Error); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "账务状态查询失败")
	}
	if pending > 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "仍有待人工核对的模型调用账务")
	}
	if err := fit.HandleGormQueryError(l.PG.Model(&models.SiteRefinementSession{}).Where("id = ? AND tenant_id = ? AND creator_user_id = ? AND status = ?", id, l.TenantId, l.UserId, "billing_pending").Update("status", "active").Error); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "更新优化会话状态失败")
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "账务已结清", Result: fit.H{"status": "active"}}, nil
}

// DiscardRefinementSession 放弃候选修改
func (l *SiteLogic) DiscardRefinementSession(id uint) (any, error) {
	err := l.PG.Transaction(func(tx *gorm.DB) error {
		var session models.SiteRefinementSession
		result, queryErr := fit.HandleGormQueryErrorFromTx(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND tenant_id = ? AND creator_user_id = ?", id, l.TenantId, l.UserId).Take(&session))
		if queryErr != nil {
			return queryErr
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		if session.Status == "discarded" {
			return nil
		}
		if session.Status != "active" {
			return fmt.Errorf("优化任务尚未完成或会话已确认")
		}
		var pending int64
		if queryErr = fit.HandleGormQueryError(tx.Model(&models.SiteRefinementCall{}).Where("session_id = ? AND billing_status <> ?", id, "settled").Count(&pending).Error); queryErr != nil {
			return queryErr
		}
		if pending > 0 {
			return fmt.Errorf("存在待结算账务，不可放弃")
		}
		return tx.Model(&models.SiteRefinementSession{}).Where("id = ?", id).Update("status", "discarded").Error
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return fres.ClientErrResp(fres.StatusClientErr, "优化会话不存在")
		}
		return fres.ClientErrResp(fres.StatusClientErr, err.Error())
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "已放弃"}, nil
}

func readRefinementHTML(ctx context.Context, key, checksum string) (string, error) {
	obj, err := oss.Client.GetObject(ctx, &s3.GetObjectInput{Bucket: aws.String(viper.GetString("storage.s3.bucket")), Key: aws.String(key)})
	if err != nil {
		return "", err
	}
	defer obj.Body.Close()
	data, err := io.ReadAll(io.LimitReader(obj.Body, 2*1024*1024+1))
	if err != nil {
		return "", err
	}
	if len(data) > 2*1024*1024 {
		return "", fmt.Errorf("页面过大")
	}
	sum := sha256.Sum256(data)
	if hex.EncodeToString(sum[:]) != checksum {
		return "", fmt.Errorf("原始页面校验失败")
	}
	return string(data), nil
}
