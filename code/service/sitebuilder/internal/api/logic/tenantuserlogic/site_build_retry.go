package tenantuserlogic

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"sourcebuild.cn/code/microservices/sitebuilder/consts/bizstatus"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/aibuild/billing"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/aibuild/buildstate"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/aibuild/render"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/aibuild/sitegen"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/types/tenantuserreq"
	"sourcebuild.cn/code/microservices/sitebuilder/models"
)

func buildRequestHash(projectID uint, req tenantuserreq.CreateSiteBuildRequest) string {
	payload, _ := json.Marshal(fit.H{"project_id": projectID, "request": req})
	hash := sha256.Sum256(payload)
	return hex.EncodeToString(hash[:])
}

func sameBuildRequest(build models.SiteBuild, projectID uint, req tenantuserreq.CreateSiteBuildRequest) bool {
	if build.ProjectID != projectID || build.ResumeFromBuildID != 0 {
		return false
	}
	if build.RequestHash != "" {
		return build.RequestHash == buildRequestHash(projectID, req)
	}
	if build.ExecutionVersion == 1 {
		return false
	}
	if req.RequestedInstructions != build.RequestedInstructions {
		return false
	}
	return req.KnowledgeBaseID == nil || (build.KnowledgeBaseID != nil && *req.KnowledgeBaseID == *build.KnowledgeBaseID)
}

func (l *SiteLogic) prepareBuildDelivery(build *models.SiteBuild) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(l.Ctx), 50*time.Second)
	defer cancel()
	if err := buildstate.ReconcileBilling(ctx, l.PG, build.ID); err != nil {
		flog.Error("[billing] build accounting pending", zap.Uint("buildId", build.ID), zap.Error(err))
	}
	var current models.SiteBuild
	if err := fit.HandleGormQueryError(l.PG.WithContext(ctx).Where("id = ?", build.ID).Take(&current).Error); err != nil || current.ID == 0 {
		return
	}
	*build = current
	if build.Status == bizstatus.SiteBuildQueued {
		if err := publishBuildRequest(*build); err != nil {
			flog.Error("[mq] build saved, waiting for delivery recovery", zap.Uint("buildId", build.ID), zap.Error(err))
		}
	}
}

func (l *SiteLogic) cancelRecoverableBuild(build models.SiteBuild) (any, error) {
	err := l.PG.Transaction(func(tx *gorm.DB) error {
		var current models.SiteBuild
		result, err := fit.HandleGormQueryErrorFromTx(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND tenant_id = ? AND creator_user_id = ?", build.ID, l.TenantId, l.UserId).Take(&current))
		if err != nil {
			return err
		}
		if result.RowsAffected == 0 || current.Status.IsTerminal() || current.Status == bizstatus.SiteBuildSettling || current.BillingStatus == "consuming" || current.BillingStatus == "consumed" {
			return fmt.Errorf("构建已结束或正在结算，无法取消")
		}
		if current.Status == bizstatus.SiteBuildCancelling {
			return nil
		}
		updates := map[string]any{"status": bizstatus.SiteBuildCancelling, "lease_token": "", "lease_expires_at": nil, "next_run_at": nil, "billing_attempts": 0, "error_code": "USER_CANCELLED", "error_message": "用户取消构建", "current_operation": "cancelling"}
		if current.DeductAmount > 0 {
			updates["billing_status"] = "refunding"
		}
		if err := fit.HandleGormQueryError(tx.Model(&models.SiteBuild{}).Where("id = ?", current.ID).Updates(updates).Error); err != nil {
			return err
		}
		return fit.HandleGormQueryError(tx.Create(&models.SiteBuildEvent{BuildID: current.ID, Status: bizstatus.SiteBuildCancelling, Message: "取消已受理，正在退回预扣算力"}).Error)
	})
	if err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, err.Error())
	}
	l.prepareBuildDelivery(&build)
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "取消已受理", Result: fit.H{"id": build.ID, "status": build.Status}}, nil
}

func buildResumeEligibility(db *gorm.DB, build models.SiteBuild) (bool, string) {
	if build.Status != bizstatus.SiteBuildFailed && build.Status != bizstatus.SiteBuildCancelled {
		return false, "仅失败或已取消的任务可继续构建"
	}
	if build.ExecutionVersion != 1 {
		return false, "历史任务没有可恢复检查点，请重新发起构建"
	}
	if build.BillingStatus != "free" && build.BillingStatus != "refunded" {
		return false, "原任务账务尚未结清，请先恢复账务"
	}
	if build.ResumeExpiresAt == nil || !build.ResumeExpiresAt.After(time.Now()) {
		return false, "保存成果已超过保留期，请重新发起构建"
	}
	var input sitegen.BuildInput
	if json.Unmarshal([]byte(build.InputSnapshot), &input) != nil || sitegen.ValidateBuildInput(input) != nil {
		return false, "原任务输入快照不可用，请重新发起构建"
	}
	keys := render.CollectMediaKeys(&input.Draft, &input.Meta)
	if len(keys) == 0 {
		return true, ""
	}
	const unavailable = "媒体快照未完整保存，请重新发起构建"
	ids := []uint{build.ID}
	seen := map[uint]bool{build.ID: true}
	for next := build.ResumeFromBuildID; next != 0; {
		if seen[next] || len(ids) >= 101 {
			return false, unavailable
		}
		var ancestor models.SiteBuild
		if err := fit.HandleGormQueryError(db.Select("id, resume_from_build_id").Where("id = ? AND project_id = ? AND tenant_id = ? AND creator_user_id = ?", next, build.ProjectID, build.TenantID, build.CreatorUserID).Take(&ancestor).Error); err != nil {
			return false, "媒体快照查询失败，请稍后重试"
		}
		if ancestor.ID == 0 {
			return false, unavailable
		}
		seen[ancestor.ID] = true
		ids = append(ids, ancestor.ID)
		next = ancestor.ResumeFromBuildID
	}
	var objects []models.SiteBuildObject
	if err := fit.HandleGormQueryError(db.Select("source_key, source_e_tag, state, checksum").Where("build_id IN ? AND artifact_type = ? AND state IN ? AND source_key IN ?", ids, "asset", []string{"pending", "charged"}, keys).Find(&objects).Error); err != nil {
		return false, "媒体快照查询失败，请稍后重试"
	}
	saved := make(map[string]bool, len(keys))
	for _, object := range objects {
		if strings.TrimSpace(object.SourceETag) == "" || (object.State == "charged" && strings.TrimSpace(object.Checksum) == "") {
			continue
		}
		saved[object.SourceKey] = true
	}
	for _, key := range keys {
		if !saved[key] {
			return false, unavailable
		}
	}
	return true, ""
}

// RetrySiteBuild 继续站点构建
func (l *SiteLogic) RetrySiteBuild(id uint, idempotencyKey string) (any, error) {
	idempotencyKey = strings.TrimSpace(idempotencyKey)
	if idempotencyKey == "" || len(idempotencyKey) > 128 {
		return fres.ClientErrResp(fres.StatusClientErr, "幂等键不能为空且不能超过128字节")
	}
	var source models.SiteBuild
	if err := fit.HandleGormQueryError(l.PG.Where("id = ? AND tenant_id = ? AND creator_user_id = ?", id, l.TenantId, l.UserId).Take(&source).Error); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败", err)
	}
	if source.ID == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "构建任务不存在")
	}
	var duplicate models.SiteBuild
	if err := fit.HandleGormQueryError(l.PG.Where("tenant_id = ? AND creator_user_id = ? AND idempotency_key = ?", l.TenantId, l.UserId, idempotencyKey).Take(&duplicate).Error); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败", err)
	}
	if duplicate.ID > 0 {
		if duplicate.ResumeFromBuildID != source.ID {
			return fres.ClientErrResp(fres.StatusClientErr, "幂等键已用于其他构建请求")
		}
		return fres.ResponseOK{Code: fres.StatusOK, Msg: "已提交", Result: fit.H{"id": duplicate.ID, "status": duplicate.Status}}, nil
	}
	if ok, reason := buildResumeEligibility(l.PG, source); !ok {
		return fres.ClientErrResp(fres.StatusClientErr, reason)
	}
	precheckCtx, precheckCancel := context.WithTimeout(l.Ctx, 30*time.Second)
	defer precheckCancel()
	if err := billing.EnsureBalance(precheckCtx, l.UserId, source.DeductAmount); err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, err.Error())
	}
	if err := billing.EnsureSiteBuildStorage(precheckCtx, l.TenantId, l.UserId); err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, err.Error())
	}
	var build models.SiteBuild
	err := l.PG.Transaction(func(tx *gorm.DB) error {
		if err := fit.HandleGormQueryError(tx.Exec("SELECT pg_advisory_xact_lock(hashtextextended(?, 0))", fmt.Sprintf("site_build:%s:%d:%s", l.TenantId, l.UserId, idempotencyKey)).Error); err != nil {
			return err
		}
		var project models.SiteProject
		if err := fit.HandleGormQueryError(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").Where("id = ? AND tenant_id = ? AND creator_user_id = ?", source.ProjectID, l.TenantId, l.UserId).Take(&project).Error); err != nil {
			return err
		}
		if project.ID == 0 {
			return errSiteDeleteNotFound
		}
		var existing models.SiteBuild
		if err := fit.HandleGormQueryError(tx.Where("tenant_id = ? AND creator_user_id = ? AND idempotency_key = ?", l.TenantId, l.UserId, idempotencyKey).Take(&existing).Error); err != nil {
			return err
		}
		if existing.ID > 0 {
			if existing.ResumeFromBuildID != source.ID {
				return fmt.Errorf("幂等键已用于其他构建请求")
			}
			build = existing
			return nil
		}
		if err := fit.HandleGormQueryError(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", source.ID).Take(&source).Error); err != nil {
			return err
		}
		if ok, reason := buildResumeEligibility(tx, source); !ok {
			return fmt.Errorf("%s", reason)
		}
		var active int64
		if err := fit.HandleGormQueryError(tx.Model(&models.SiteBuild{}).Where("project_id = ? AND status NOT IN ?", source.ProjectID, []bizstatus.SiteBuildStatus{bizstatus.SiteBuildCompleted, bizstatus.SiteBuildFailed, bizstatus.SiteBuildCancelled}).Count(&active).Error); err != nil {
			return err
		}
		if active > 0 {
			return fmt.Errorf("站点已有进行中的构建")
		}
		expiry := time.Now().Add(7 * 24 * time.Hour)
		build = models.SiteBuild{ProjectID: source.ProjectID, TenantID: source.TenantID, CreatorUserID: source.CreatorUserID, KnowledgeBaseID: source.KnowledgeBaseID,
			KnowledgeSnapshot: source.KnowledgeSnapshot, InputSnapshot: source.InputSnapshot, SitePlan: source.SitePlan, AIMetadata: fmt.Sprintf(`{"prompt_version":%q}`, sitegen.PromptVersion),
			Status: bizstatus.SiteBuildPreparing, Attempt: source.Attempt + 1, IdempotencyKey: idempotencyKey, RequestedInstructions: source.RequestedInstructions,
			DeductAmount: source.DeductAmount, BillingStatus: "pre_deducting", ExecutionVersion: 1, ResumeFromBuildID: source.ID, ResumeExpiresAt: &expiry, ModelBinding: source.ModelBinding, TotalPages: source.TotalPages}
		if err := fit.HandleGormQueryError(tx.Create(&build).Error); err != nil {
			return err
		}
		var pages []models.SiteBuildPage
		if err := fit.HandleGormQueryError(tx.Where("build_id = ?", source.ID).Find(&pages).Error); err != nil {
			return err
		}
		saved := 0
		for _, page := range pages {
			var checkpoint sitegen.Checkpoint
			if err := json.Unmarshal([]byte(page.Payload), &checkpoint); err != nil {
				return fmt.Errorf("检查点损坏，无法安全续建")
			}
			checkpoint.Calls = 0
			checkpoint.Tokens = 0
			checkpoint.UsageUnknown = 0
			checkpoint.RepairAttempts = 0
			checkpoint.StartedAt = time.Time{}
			checkpoint.DeadlineAt = time.Time{}
			payload, err := json.Marshal(checkpoint)
			if err != nil {
				return err
			}
			if page.State == "validated" && page.PageID != sitegen.PlanCheckpointID {
				saved++
			}
			if err := fit.HandleGormQueryError(tx.Create(&models.SiteBuildPage{BuildID: build.ID, PageID: page.PageID, State: page.State, Calls: 0, Payload: string(payload)}).Error); err != nil {
				return err
			}
		}
		build.SavedPages = saved
		if err := fit.HandleGormQueryError(tx.Model(&models.SiteBuild{}).Where("id = ?", build.ID).Update("saved_pages", saved).Error); err != nil {
			return err
		}
		return fit.HandleGormQueryError(tx.Create(&models.SiteBuildEvent{BuildID: build.ID, Status: build.Status, Message: "基于原任务冻结快照继续构建，复用已保存的验证结果"}).Error)
	})
	if err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, err.Error())
	}
	l.prepareBuildDelivery(&build)
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "续建任务已提交", Result: fit.H{"id": build.ID, "status": build.Status}}, nil
}

// SettleSiteBuild 恢复站点构建账务
func (l *SiteLogic) SettleSiteBuild(id uint) (any, error) {
	var build models.SiteBuild
	err := l.PG.Transaction(func(tx *gorm.DB) error {
		if err := fit.HandleGormQueryError(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND tenant_id = ? AND creator_user_id = ?", id, l.TenantId, l.UserId).Take(&build).Error); err != nil {
			return err
		}
		if build.ID == 0 {
			return fmt.Errorf("构建任务不存在")
		}
		if build.ExecutionVersion != 1 {
			return fmt.Errorf("历史任务不支持自动账务恢复，请联系管理员核账")
		}
		pending := build.Status == bizstatus.SiteBuildPreparing || build.Status == bizstatus.SiteBuildSettling || build.Status == bizstatus.SiteBuildCancelling || ((build.Status == bizstatus.SiteBuildFailed || build.Status == bizstatus.SiteBuildCancelled) && (build.BillingStatus == "refunding" || build.BillingStatus == "pre_deducted" || build.BillingStatus == "pre_deducting"))
		if !pending {
			return fmt.Errorf("该任务无待恢复账务")
		}
		var leased int64
		if err := fit.HandleGormQueryError(tx.Model(&models.SiteBuild{}).Where("id = ? AND lease_token <> '' AND lease_expires_at > clock_timestamp()", id).Count(&leased).Error); err != nil {
			return err
		}
		if leased > 0 {
			return fmt.Errorf("账务正在恢复，请稍后刷新")
		}
		return fit.HandleGormQueryError(tx.Model(&models.SiteBuild{}).Where("id = ?", id).Updates(map[string]any{"billing_attempts": 0, "next_run_at": nil}).Error)
	})
	if err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, err.Error())
	}
	l.prepareBuildDelivery(&build)
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "账务恢复已受理", Result: fit.H{"id": build.ID, "status": build.Status}}, nil
}
