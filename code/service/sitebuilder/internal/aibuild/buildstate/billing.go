package buildstate

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/source-build/go-fit"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"sourcebuild.cn/code/microservices/sitebuilder/consts/bizstatus"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/aibuild/billing"
	"sourcebuild.cn/code/microservices/sitebuilder/models"
)

func ReconcileBilling(ctx context.Context, db *gorm.DB, buildID uint) error {
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	db = db.WithContext(ctx)
	var build models.SiteBuild
	var operation, token string
	var revision models.SiteRevision
	err := db.Transaction(func(tx *gorm.DB) error {
		result, err := fit.HandleGormQueryErrorFromTx(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND execution_version = ?", buildID, 1).Take(&build))
		if err != nil || result.RowsAffected == 0 {
			return err
		}
		var eligible int64
		if err := fit.HandleGormQueryError(tx.Model(&models.SiteBuild{}).Where("id = ? AND billing_attempts < ?", buildID, 10).Where("(lease_token = '' OR lease_expires_at IS NULL OR lease_expires_at <= clock_timestamp()) AND (next_run_at IS NULL OR next_run_at <= clock_timestamp())").Count(&eligible).Error); err != nil {
			return err
		}
		if eligible == 0 {
			return nil
		}
		switch build.Status {
		case bizstatus.SiteBuildPreparing:
			if build.BillingStatus != "pre_deducting" && build.BillingStatus != "free" {
				return nil
			}
			operation = "prepare"
		case bizstatus.SiteBuildSettling:
			if build.BillingStatus != "pre_deducted" && build.BillingStatus != "consuming" && build.BillingStatus != "free" && build.BillingStatus != "consumed" {
				return nil
			}
			result, err := fit.HandleGormQueryErrorFromTx(tx.Select("id, project_id").Where("build_id = ? AND project_id = ?", build.ID, build.ProjectID).Take(&revision))
			if err != nil {
				return err
			}
			if result.RowsAffected == 0 {
				return fmt.Errorf("构建待结算版本不存在")
			}
			operation = "consume"
		case bizstatus.SiteBuildCancelling, bizstatus.SiteBuildFailed, bizstatus.SiteBuildCancelled:
			if build.BillingStatus == "consumed" || build.BillingStatus == "consuming" {
				return nil
			}
			if build.BillingStatus == "refunded" || build.BillingStatus == "free" {
				if build.Status != bizstatus.SiteBuildCancelling {
					return nil
				}
			} else if build.BillingStatus != "pre_deducted" && build.BillingStatus != "pre_deducting" && build.BillingStatus != "refunding" {
				return nil
			}
			operation = "refund"
		default:
			return nil
		}
		bytes := make([]byte, 24)
		if _, err := rand.Read(bytes); err != nil {
			return err
		}
		token = hex.EncodeToString(bytes)
		updates := map[string]any{"lease_token": token, "lease_expires_at": gorm.Expr("clock_timestamp() + INTERVAL '1 minute'"), "billing_attempts": build.BillingAttempts + 1}
		if build.DeductAmount > 0 {
			if operation == "refund" && build.BillingStatus != "refunded" {
				updates["billing_status"] = "refunding"
			}
			if operation == "consume" && build.BillingStatus != "consumed" {
				updates["billing_status"] = "consuming"
			}
		}
		return fit.HandleGormQueryError(tx.Model(&models.SiteBuild{}).Where("id = ?", build.ID).Updates(updates).Error)
	})
	if err != nil || token == "" {
		return err
	}

	var input struct {
		Meta struct {
			Name string `json:"name"`
		} `json:"meta"`
	}
	_ = json.Unmarshal([]byte(build.InputSnapshot), &input)
	rpcCtx, rpcCancel := context.WithTimeout(ctx, 30*time.Second)
	if build.DeductAmount > 0 {
		switch operation {
		case "prepare":
			err = billing.PreDeduct(rpcCtx, build.CreatorUserID, build.ID, input.Meta.Name, build.DeductAmount)
		case "consume":
			if build.BillingStatus != "consumed" {
				err = billing.DeductFrozen(rpcCtx, build.CreatorUserID, build.ID, input.Meta.Name, build.DeductAmount)
			}
		case "refund":
			if build.BillingStatus != "refunded" {
				err = billing.ReturnDeduct(rpcCtx, build.CreatorUserID, build.ID, input.Meta.Name, build.DeductAmount)
			}
		}
	}
	rpcCancel()
	persistCtx, persistCancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer persistCancel()
	persistDB := db.WithContext(persistCtx)
	if err != nil {
		message := []rune(err.Error())
		if len(message) > 5000 {
			message = message[:5000]
		}
		next := gorm.Expr("clock_timestamp() + (? * INTERVAL '1 second')", (1<<min(build.BillingAttempts, 6))*15)
		persistErr := persistDB.Transaction(func(tx *gorm.DB) error {
			var locked models.SiteBuild
			result, queryErr := fit.HandleGormQueryErrorFromTx(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").Where("id = ?", build.ID).Take(&locked))
			if queryErr != nil || result.RowsAffected == 0 {
				return queryErr
			}
			return fit.HandleGormQueryError(tx.Model(&models.SiteBuild{}).Where("id = ? AND lease_token = ? AND lease_expires_at > clock_timestamp() AND status = ?", build.ID, token, build.Status).
				Updates(map[string]any{"lease_token": "", "lease_expires_at": nil, "billing_error": string(message), "next_run_at": next}).Error)
		})
		if persistErr != nil {
			return fmt.Errorf("账务失败: %v; 保存恢复状态失败: %w", err, persistErr)
		}
		return err
	}
	return persistDB.Transaction(func(tx *gorm.DB) error {
		if operation == "consume" {
			var project models.SiteProject
			result, err := fit.HandleGormQueryErrorFromTx(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").Where("id = ? AND tenant_id = ? AND creator_user_id = ?", build.ProjectID, build.TenantID, build.CreatorUserID).Take(&project))
			if err != nil {
				return err
			}
			if result.RowsAffected == 0 {
				return fmt.Errorf("构建项目不存在，等待人工核账")
			}
		}
		var current models.SiteBuild
		result, err := fit.HandleGormQueryErrorFromTx(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", build.ID).Take(&current))
		if err != nil || result.RowsAffected == 0 {
			return err
		}
		var eligible int64
		if err := fit.HandleGormQueryError(tx.Model(&models.SiteBuild{}).Where("id = ? AND lease_token = ? AND lease_expires_at > clock_timestamp() AND status = ?", build.ID, token, build.Status).Count(&eligible).Error); err != nil {
			return err
		}
		if eligible == 0 {
			return nil
		}
		updates := map[string]any{"lease_token": "", "lease_expires_at": nil, "billing_error": "", "billing_attempts": 0, "next_run_at": nil}
		message := ""
		switch operation {
		case "prepare":
			updates["status"] = bizstatus.SiteBuildQueued
			updates["billing_status"] = "pre_deducted"
			if build.DeductAmount <= 0 {
				updates["billing_status"] = "free"
			}
			message = "账务准备完成，等待构建"
		case "consume":
			updates["status"] = bizstatus.SiteBuildCompleted
			updates["billing_status"] = "consumed"
			updates["current_operation"] = ""
			if build.DeductAmount <= 0 {
				updates["billing_status"] = "free"
			}
			projectResult := tx.Model(&models.SiteProject{}).Where("id = ? AND tenant_id = ? AND creator_user_id = ?", build.ProjectID, build.TenantID, build.CreatorUserID).Update("current_revision_id", revision.ID)
			if err := fit.HandleGormQueryError(projectResult.Error); err != nil {
				return err
			}
			if projectResult.RowsAffected != 1 {
				return fmt.Errorf("构建项目不存在，等待人工核账")
			}
			message = "构建已完成，算力结算成功"
		case "refund":
			updates["billing_status"] = "refunded"
			if build.DeductAmount <= 0 {
				updates["billing_status"] = "free"
			}
			if current.Status == bizstatus.SiteBuildCancelling {
				updates["status"] = bizstatus.SiteBuildCancelled
				updates["resume_expires_at"] = gorm.Expr("clock_timestamp() + INTERVAL '7 days'")
				updates["current_operation"] = ""
				message = "构建已取消，账务收尾完成"
			}
		}
		updated := tx.Model(&models.SiteBuild{}).Where("id = ? AND lease_token = ? AND lease_expires_at > clock_timestamp() AND status = ?", build.ID, token, build.Status).Updates(updates)
		if err := fit.HandleGormQueryError(updated.Error); err != nil {
			return err
		}
		if updated.RowsAffected != 1 {
			return fmt.Errorf("账务租约已失效，等待恢复")
		}
		if message == "" {
			return nil
		}
		status := current.Status
		if value, ok := updates["status"].(bizstatus.SiteBuildStatus); ok {
			status = value
		}
		return fit.HandleGormQueryError(tx.Create(&models.SiteBuildEvent{BuildID: build.ID, Status: status, Message: message}).Error)
	})
}
