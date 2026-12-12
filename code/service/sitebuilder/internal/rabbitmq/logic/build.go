package logic

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"runtime/debug"
	"strings"
	"time"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	sharedmodel "sourcebuild.cn/code/microservices/internal/ai/model"
	"sourcebuild.cn/code/microservices/internal/sitecontent"
	"sourcebuild.cn/code/microservices/sitebuilder/consts/bizstatus"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/aibuild/buildstate"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/aibuild/render"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/aibuild/sitegen"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/rabbitmq/types"
	"sourcebuild.cn/code/microservices/sitebuilder/models"
)

type BuildLogic struct {
	DB         *gorm.DB
	Msg        types.BuildRequestedMessage
	Ctx        context.Context
	ctx        context.Context
	token      string
	prefix     string
	build      models.SiteBuild
	repository *buildstate.Repository
	options    sitegen.Options
	project    *models.SiteProject
	input      *sitegen.BuildInput
	knowledge  *sitegen.KnowledgeSnapshot
	sitePlan   *sitegen.SitePlan
	aiMetadata sitegen.AIMetadata
	draft      *render.SiteDraft
	pages      []render.RenderedPage
	assets     []models.SiteArtifact
}

func (l *BuildLogic) Handle() {
	if l.Ctx == nil {
		l.Ctx = context.Background()
	}
	if err := l.claim(); err != nil {
		if !errors.Is(err, buildstate.ErrLeaseLost) {
			flog.Error("[build] claim failed", zap.Uint("buildId", l.Msg.BuildID), zap.Error(err))
		}
		return
	}
	ctx, cancel := context.WithDeadline(l.Ctx, *l.build.DeadlineAt)
	l.ctx = ctx
	l.repository = &buildstate.Repository{DB: l.DB, BuildID: l.build.ID, Token: l.token}
	l.prefix = fmt.Sprintf("cloud/%d/site/%d/builds/%d/runs/%s/", l.build.CreatorUserID, l.build.ProjectID, l.build.ID, l.token)
	done := make(chan struct{})
	go l.heartbeat(ctx, cancel, done)
	defer func() { cancel(); <-done }()
	defer func() {
		if recovered := recover(); recovered != nil {
			flog.Error("[build] execution panic", zap.Uint("buildId", l.build.ID), zap.Any("recover", recovered), zap.ByteString("stack", debug.Stack()))
			l.retryLater("构建执行异常，已保存的页面仍保留")
		}
	}()
	var revision models.SiteRevision
	if err := fit.HandleGormQueryError(l.DB.WithContext(ctx).Select("id").Where("build_id = ?", l.build.ID).Take(&revision).Error); err != nil {
		l.retryLater(err.Error())
		return
	}
	if revision.ID > 0 {
		l.finish()
		return
	}
	for _, stage := range []struct {
		status  bizstatus.SiteBuildStatus
		message string
		run     func() error
	}{
		{bizstatus.SiteBuildResolvingContext, "整理冻结站点上下文", l.resolveContext},
		{bizstatus.SiteBuildPlanning, "恢复或生成全站规划", l.prepareGeneration},
		{bizstatus.SiteBuildGeneratingSpec, "逐页生成并保存检查点", l.renderSite},
		{bizstatus.SiteBuildValidatingSpec, "校验全部页面", l.validatePages},
		{bizstatus.SiteBuildStoringArtifact, "保存完整构建产物", l.storeArtifact},
	} {
		if err := l.updateStatus(stage.status, stage.message); err != nil {
			return
		}
		if err := stage.run(); err != nil {
			flog.Error("[build] stage failed", zap.Uint("buildId", l.build.ID), zap.String("stage", string(stage.status)), zap.Error(err))
			if errors.Is(err, buildstate.ErrLeaseLost) || l.Ctx.Err() != nil {
				return
			}
			if stage.status == bizstatus.SiteBuildStoringArtifact || isStorageError(err) {
				l.retryLater(err.Error())
			} else {
				l.failBuild(stage.status, err.Error())
			}
			return
		}
	}
	l.finish()
}

func (l *BuildLogic) claim() error {
	data := make([]byte, 16)
	if _, err := rand.Read(data); err != nil {
		return err
	}
	l.token = hex.EncodeToString(data)
	claimed := false
	err := l.DB.WithContext(l.Ctx).Transaction(func(tx *gorm.DB) error {
		var build models.SiteBuild
		if err := fit.HandleGormQueryError(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND execution_version = 1 AND status IN ? AND billing_status IN ? AND (next_run_at IS NULL OR next_run_at <= CURRENT_TIMESTAMP) AND (lease_expires_at IS NULL OR lease_expires_at <= CURRENT_TIMESTAMP)", l.Msg.BuildID, []string{"queued", "resolving_context", "planning", "generating_spec", "validating_spec", "rendering", "storing_artifact"}, []string{"free", "pre_deducted"}).Take(&build).Error); err != nil {
			return err
		}
		if build.ID == 0 {
			return buildstate.ErrLeaseLost
		}
		budget := sitegen.BuildTimeout(build.TotalPages)
		if build.DeadlineAt == nil {
			deadline := time.Now().Add(budget)
			build.DeadlineAt = &deadline
		} else {
			build.RecoveryCount++
			minimumDeadline := build.CreatedAt.Add(budget)
			if build.DeadlineAt.Before(minimumDeadline) {
				build.DeadlineAt = &minimumDeadline
			}
		}
		l.build = build
		l.Msg = types.BuildRequestedMessage{BuildID: build.ID, ProjectID: build.ProjectID, TenantID: build.TenantID, UserID: build.CreatorUserID}
		if build.RecoveryCount > 2 || time.Now().After(*build.DeadlineAt) {
			billingStatus := build.BillingStatus
			if billingStatus == "pre_deducted" {
				billingStatus = "refunding"
			}
			return fit.HandleGormQueryError(tx.Model(&models.SiteBuild{}).Where("id = ?", build.ID).Updates(map[string]any{"status": "failed", "billing_status": billingStatus, "error_code": "RECOVERY_EXHAUSTED", "error_message": "自动恢复次数或执行时间已达上限，已保存页面仍保留", "lease_token": "", "lease_expires_at": nil, "next_run_at": nil, "billing_attempts": 0, "resume_expires_at": time.Now().Add(7 * 24 * time.Hour)}).Error)
		}
		claimed = true
		return fit.HandleGormQueryError(tx.Model(&models.SiteBuild{}).Where("id = ?", build.ID).Updates(map[string]any{"lease_token": l.token, "lease_expires_at": gorm.Expr("CURRENT_TIMESTAMP + INTERVAL '90 seconds'"), "next_run_at": nil, "deadline_at": build.DeadlineAt, "recovery_count": build.RecoveryCount}).Error)
	})
	if err == nil && !claimed {
		return buildstate.ErrLeaseLost
	}
	return err
}

func (l *BuildLogic) heartbeat(ctx context.Context, cancel context.CancelFunc, done chan struct{}) {
	defer close(done)
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			heartbeatCtx, heartbeatCancel := context.WithTimeout(ctx, 5*time.Second)
			err := l.DB.WithContext(heartbeatCtx).Transaction(func(tx *gorm.DB) error {
				if err := l.repository.LockBuild(heartbeatCtx, tx); err != nil {
					return err
				}
				result := tx.Model(&models.SiteBuild{}).Where("id = ? AND lease_token = ? AND lease_expires_at > clock_timestamp() AND status <> ?", l.build.ID, l.token, "settling").Update("lease_expires_at", gorm.Expr("clock_timestamp() + INTERVAL '90 seconds'"))
				if err := fit.HandleGormQueryError(result.Error); err != nil {
					return err
				}
				if result.RowsAffected != 1 {
					return buildstate.ErrLeaseLost
				}
				return nil
			})
			heartbeatCancel()
			if err != nil {
				cancel()
				return
			}
		}
	}
}

func (l *BuildLogic) updateStatus(status bizstatus.SiteBuildStatus, message string) error {
	return l.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		if err := l.repository.LockBuild(l.ctx, tx); err != nil {
			return err
		}
		if err := fit.HandleGormQueryError(tx.Model(&models.SiteBuild{}).Where("id = ?", l.build.ID).Updates(map[string]any{"status": status, "current_operation": string(status)}).Error); err != nil {
			return err
		}
		return fit.HandleGormQueryError(tx.Create(&models.SiteBuildEvent{BuildID: l.build.ID, Status: status, Message: message}).Error)
	})
}

func (l *BuildLogic) resolveContext() error {
	input := &sitegen.BuildInput{}
	if err := json.Unmarshal([]byte(l.build.InputSnapshot), input); err != nil {
		return fmt.Errorf("构建输入异常: %w", err)
	}
	if input.ProjectID != l.build.ProjectID || input.TenantID != l.build.TenantID || input.CreatorUserID != l.build.CreatorUserID {
		return fmt.Errorf("构建快照身份不匹配")
	}
	if input.Dynamic.SchemaVersion == 0 && len(input.Dynamic.Pages) == 0 {
		input.Dynamic = sitecontent.DynamicData{SchemaVersion: 1, Pages: []sitecontent.DynamicPage{}}
	}
	if err := sitegen.ValidateBuildInput(*input); err != nil {
		return err
	}
	knowledge := &sitegen.KnowledgeSnapshot{}
	if l.build.KnowledgeSnapshot != "" {
		if err := json.Unmarshal([]byte(l.build.KnowledgeSnapshot), knowledge); err != nil {
			return err
		}
	}
	var project models.SiteProject
	if err := fit.HandleGormQueryError(l.DB.WithContext(l.ctx).Where("id = ? AND tenant_id = ? AND creator_user_id = ?", l.build.ProjectID, l.build.TenantID, l.build.CreatorUserID).Take(&project).Error); err != nil {
		return err
	}
	if project.ID == 0 {
		return fmt.Errorf("站点项目不存在")
	}
	l.project = &project
	l.input = input
	l.knowledge = knowledge
	l.draft = &input.Draft
	if l.build.SitePlan != "" && l.build.SitePlan != "{}" {
		l.sitePlan = &sitegen.SitePlan{}
		if err := json.Unmarshal([]byte(l.build.SitePlan), l.sitePlan); err != nil {
			return err
		}
		if err := sitegen.ValidateSitePlan(*l.sitePlan, input.Draft); err != nil {
			return err
		}
	}
	binding := &sitegen.ModelBinding{}
	if l.build.ModelBinding == "" || l.build.ModelBinding == "{}" {
		selected, err := sharedmodel.PickModelSelectionWithoutThinking(l.ctx)
		if err != nil {
			return err
		}
		binding.Provider = selected.Provider
		binding.Model = selected.ModelName
		binding.MaxTokens = selected.MaxTokens
		data, err := json.Marshal(binding)
		if err != nil {
			return err
		}
		if err := l.saveBuild(map[string]any{"model_binding": string(data)}); err != nil {
			return err
		}
	} else if err := json.Unmarshal([]byte(l.build.ModelBinding), binding); err != nil {
		return err
	}
	l.options = sitegen.Options{Repository: l.repository, Model: binding}
	_, err := l.copyBuildAssets(render.CollectMediaKeys(l.draft, &l.input.Meta))
	return err
}

func (l *BuildLogic) saveBuild(values map[string]any) error {
	return l.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		if err := l.repository.LockBuild(l.ctx, tx); err != nil {
			return err
		}
		return fit.HandleGormQueryError(tx.Model(&models.SiteBuild{}).Where("id = ?", l.build.ID).Updates(values).Error)
	})
}

func (l *BuildLogic) prepareGeneration() error {
	if l.sitePlan != nil {
		return nil
	}
	result, err := sitegen.GenerateSitePlan(l.ctx, *l.input, *l.knowledge, l.options)
	if err != nil {
		return err
	}
	plan, err := json.Marshal(result.Plan)
	if err != nil {
		return err
	}
	metadata, err := json.Marshal(result.Metadata)
	if err != nil {
		return err
	}
	if err := l.saveBuild(map[string]any{"site_plan": string(plan), "ai_metadata": string(metadata)}); err != nil {
		return err
	}
	l.sitePlan = &result.Plan
	l.aiMetadata = result.Metadata
	return nil
}

func (l *BuildLogic) renderSite() error {
	meta := l.input.Meta
	urls, err := l.copyBuildAssets(render.CollectMediaKeys(l.draft, &meta))
	if err != nil {
		return err
	}
	manifest := sitegen.MediaManifest{Assets: make([]sitegen.MediaAsset, 0, len(urls)), Brand: sitegen.SiteBrand{HomePageID: homePageID(l.draft), LogoText: meta.LogoText}}
	for key, address := range urls {
		alias := assetAlias(key)
		manifest.Assets = append(manifest.Assets, sitegen.MediaAsset{Alias: alias, SourceKey: key, URL: address})
		if key == meta.LogoImageKey {
			manifest.Brand.LogoAlias = alias
		}
		if key == meta.FaviconKey {
			manifest.Brand.FaviconAlias = alias
		}
	}
	result, err := sitegen.GeneratePages(l.ctx, *l.input, *l.knowledge, manifest, *l.sitePlan, l.options)
	if err != nil {
		return err
	}
	l.aiMetadata = result.Metadata
	if cp, err := l.repository.Load(l.ctx, sitegen.PlanCheckpointID); err != nil {
		return err
	} else if cp != nil {
		l.aiMetadata.PlanTokens = cp.Tokens
		l.aiMetadata.ModelCalls += cp.Calls
		l.aiMetadata.UsageUnknown += cp.UsageUnknown
	}
	metadata, err := json.Marshal(l.aiMetadata)
	if err != nil {
		return err
	}
	if err := l.saveBuild(map[string]any{"ai_metadata": string(metadata)}); err != nil {
		return err
	}
	l.pages = result.Pages
	return nil
}

func (l *BuildLogic) validatePages() error {
	if len(l.pages) != len(l.draft.Pages) {
		return fmt.Errorf("页面数量不完整")
	}
	return nil
}

func assetAlias(key string) string {
	sum := sha256.Sum256([]byte(key))
	return "asset-" + hex.EncodeToString(sum[:8])
}

func homePageID(draft *render.SiteDraft) string {
	for _, page := range draft.Pages {
		if strings.Trim(page.Path, "/") == "" {
			return page.ID
		}
	}
	if len(draft.Pages) > 0 {
		return draft.Pages[0].ID
	}
	return ""
}

func (l *BuildLogic) retryLater(message string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	err := l.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := l.repository.LockBuild(ctx, tx); err != nil {
			return err
		}
		return fit.HandleGormQueryError(tx.Model(&models.SiteBuild{}).Where("id = ? AND status <> ?", l.build.ID, "settling").Updates(map[string]any{"lease_token": "", "lease_expires_at": nil, "next_run_at": gorm.Expr("clock_timestamp() + INTERVAL '30 seconds'"), "current_operation": "waiting_recovery", "error_message": boundedError(message)}).Error)
	})
	if err != nil && !errors.Is(err, buildstate.ErrLeaseLost) {
		flog.Error("[build] persist recovery failed", zap.Error(err))
	}
}

func boundedError(message string) string {
	value := []rune(strings.ToValidUTF8(message, "�"))
	const suffix = "\n[错误信息已截断，完整内容见服务日志]"
	if len(value) > 5000 {
		return string(value[:5000-len([]rune(suffix))]) + suffix
	}
	return string(value)
}

func (l *BuildLogic) failBuild(stage bizstatus.SiteBuildStatus, message string) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	err := l.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := l.repository.LockBuild(ctx, tx); err != nil {
			return err
		}
		values := map[string]any{"status": "failed", "error_code": "BUILD_FAILED", "error_message": boundedError(fmt.Sprintf("阶段[%s]失败: %s", stage, message)), "lease_token": "", "lease_expires_at": nil, "next_run_at": nil, "billing_attempts": 0, "resume_expires_at": time.Now().Add(7 * 24 * time.Hour)}
		if l.build.BillingStatus == "pre_deducted" {
			values["billing_status"] = "refunding"
		}
		if err := fit.HandleGormQueryError(tx.Model(&models.SiteBuild{}).Where("id = ?", l.build.ID).Updates(values).Error); err != nil {
			return err
		}
		summary := []rune(message)
		if len(summary) > 250 {
			summary = summary[:250]
		}
		return fit.HandleGormQueryError(tx.Create(&models.SiteBuildEvent{BuildID: l.build.ID, Status: bizstatus.SiteBuildFailed, Message: string(summary)}).Error)
	})
	if err != nil {
		flog.Error("[build] persist failure failed", zap.Error(err))
		return
	}
	if err := buildstate.ReconcileBilling(ctx, l.DB, l.build.ID); err != nil {
		flog.Warn("[build] refund pending", zap.Uint("buildId", l.build.ID), zap.Error(err))
	}
}

func (l *BuildLogic) finish() {
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	err := l.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := l.repository.LockBuild(ctx, tx); err != nil {
			return err
		}
		return fit.HandleGormQueryError(tx.Model(&models.SiteBuild{}).Where("id = ?", l.build.ID).Updates(map[string]any{"status": "settling", "current_operation": "settling", "lease_token": "", "lease_expires_at": nil, "next_run_at": nil, "billing_attempts": 0}).Error)
	})
	if err != nil && !errors.Is(err, buildstate.ErrLeaseLost) {
		flog.Warn("[build] settlement intent pending", zap.Error(err))
		return
	}
	if err := buildstate.ReconcileBilling(ctx, l.DB, l.build.ID); err != nil {
		flog.Warn("[build] settlement pending", zap.Uint("buildId", l.build.ID), zap.Error(err))
	}
}
