package consumer

import (
	"context"
	"time"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"go.uber.org/zap"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/aibuild/buildstate"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/rabbitmq/logic"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/rabbitmq/types"
	"sourcebuild.cn/code/microservices/sitebuilder/models"
)

func (c *SiteBuildConsumer) reconcileBuilds() {
	ticker := time.NewTicker(3 * time.Hour)
	defer ticker.Stop()
	for {
		if c.ctx.Err() != nil {
			return
		}
		c.reconcileBuildBatch()
		select {
		case <-c.ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (c *SiteBuildConsumer) reconcileBuildBatch() {
	ctx, cancel := context.WithTimeout(c.ctx, 25*time.Second)
	defer cancel()
	c.reconcileExecutions(ctx)
	var builds []models.SiteBuild
	if err := fit.HandleGormQueryError(fit.PG.WithContext(ctx).Select("id").Where("execution_version = 1 AND billing_attempts < 10 AND (next_run_at IS NULL OR next_run_at <= CURRENT_TIMESTAMP) AND (lease_expires_at IS NULL OR lease_expires_at <= CURRENT_TIMESTAMP) AND (status IN ? OR (status IN ? AND billing_status IN ?))", []string{"preparing", "cancelling", "settling"}, []string{"failed", "cancelled"}, []string{"pre_deducting", "pre_deducted", "refunding"}).Order("updated_at ASC, id ASC").Limit(50).Find(&builds).Error); err != nil {
		flog.Error("[build] scan billing failed", zap.Error(err))
		return
	}
	for _, build := range builds {
		if ctx.Err() != nil {
			return
		}
		if err := buildstate.ReconcileBilling(ctx, fit.PG, build.ID); err != nil {
			flog.Warn("[build] billing remains pending", zap.Uint("buildId", build.ID), zap.Error(err))
		}
	}
	if err := buildstate.ReconcileObjects(ctx, fit.PG); err != nil {
		flog.Warn("[build] object cleanup pending", zap.Error(err))
	}
}

func (c *SiteBuildConsumer) reconcileExecutions(ctx context.Context) {
	var builds []models.SiteBuild
	if err := fit.HandleGormQueryError(fit.PG.WithContext(ctx).Select("id").Where("execution_version = 1 AND status IN ? AND billing_status IN ? AND (next_run_at IS NULL OR next_run_at <= CURRENT_TIMESTAMP) AND (lease_expires_at IS NULL OR lease_expires_at <= CURRENT_TIMESTAMP)", []string{"queued", "resolving_context", "planning", "generating_spec", "validating_spec", "rendering", "storing_artifact"}, []string{"free", "pre_deducted"}).Order("updated_at ASC, id ASC").Limit(50).Find(&builds).Error); err != nil {
		flog.Error("[build] scan executions failed", zap.Error(err))
		return
	}
	for _, build := range builds {
		select {
		case <-c.ctx.Done():
			return
		case <-c.sem:
			id := build.ID
			c.wg.Add(1)
			go func() {
				defer c.wg.Done()
				defer func() { c.sem <- struct{}{} }()
				(&logic.BuildLogic{DB: fit.PG, Ctx: c.ctx, Msg: types.BuildRequestedMessage{BuildID: id}}).Handle()
			}()
		default:
			return
		}
	}
}
