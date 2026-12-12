package specialdiagnosis

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sourcebuild.cn/code/microservices/internal/dbtable"
	"strings"
	"time"

	"github.com/source-build/go-fit/fres"
	"github.com/source-build/go-fit/frpc"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/geo/internal/diagnosistask"
	"sourcebuild.cn/code/microservices/geo/models"
	"sourcebuild.cn/code/microservices/internal/pb/userpb"
)

const priceKey = "special_diagnose_task_price"
const billingType = "special_diagnose_capture"
const maxAccountPower = 99999999.99

type Pricing struct {
	UnitPrice      float64  `json:"unit_price"`
	AvailablePower *float64 `json:"available_power,omitempty"`
}

func Quote(ctx context.Context, payer diagnosistask.Payer) (Pricing, error) {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	conn, err := frpc.NewClient("user")
	if err != nil {
		return Pricing{}, err
	}
	defer conn.Close()

	response, err := userpb.NewTenantPricingClient(conn).GetTenantPricing(ctx, &userpb.GetTenantPricingRequest{
		TenantId: payer.TenantId,
		Key:      priceKey,
	})
	if err != nil {
		return Pricing{}, err
	}
	if response.Code != fres.StatusOK || !response.Exists || response.Value < 0 ||
		response.Value > 999900 || math.IsNaN(response.Value) || math.IsInf(response.Value, 0) {
		return Pricing{}, errors.New("专项诊断定价无效")
	}

	pricing := Pricing{UnitPrice: response.Value}
	if pricing.UnitPrice > 0 {
		balance, err := payer.AvailableBalance(ctx, conn, pricing.UnitPrice)
		if err != nil {
			return Pricing{}, err
		}
		pricing.AvailablePower = &balance
	}
	return pricing, nil
}

func (p Pricing) TotalPower(keywords, platforms int) (float64, bool) {
	total := math.Round(p.UnitPrice*100) * float64(keywords*platforms) / 100
	return total, total <= maxAccountPower
}

func taskPayer(task models.SpecialDiagnosisTask) diagnosistask.Payer {
	return diagnosistask.Payer{TenantId: task.TenantID, UserId: task.UserID, PlatformId: task.PlatformID}
}

func lockBillingAccount(tx *gorm.DB, payer diagnosistask.Payer) error {
	key := fmt.Sprintf("geo:special-diagnosis:billing:user:%d", payer.UserId)
	if payer.IsTenantPayer() {
		key = "geo:special-diagnosis:billing:tenant:" + payer.TenantId
	}
	return tx.Exec("SELECT pg_advisory_xact_lock(hashtextextended(?, 0))", key).Error
}

func (w *Worker) fundNext(ctx context.Context, taskID uint, wakeRetry func(uint)) (uint, error) {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	var processed uint
	var retryErr error
	var retryTaskID uint
	err := w.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var task models.SpecialDiagnosisTask
		result := tx.Raw(`SELECT id, tenant_id, user_id, platform_id, unit_price, created_at FROM ` + dbtable.Postgres(models.SpecialDiagnosisTask{}.TableName()) + `
			WHERE deleted_at IS NULL AND funding_status = 'funding'` + taskCondition("id", taskID) + `
			AND (funding_next_at IS NULL OR funding_next_at <= now())
			ORDER BY funding_next_at NULLS FIRST, id LIMIT 1 FOR UPDATE SKIP LOCKED`).Scan(&task)
		if result.Error != nil || task.ID == 0 {
			return result.Error
		}
		processed = task.ID

		var capture models.SpecialDiagnosisCapture
		result = tx.Raw(`SELECT c.id, c.word_id, c.platform, c.document_id, c.status FROM `+dbtable.Postgres(models.SpecialDiagnosisCapture{}.TableName())+` c
			JOIN `+dbtable.Postgres(models.SpecialDiagnosisWord{}.TableName())+` w ON w.id = c.word_id AND w.deleted_at IS NULL
			WHERE w.task_id = ? AND c.deleted_at IS NULL AND c.power_status = 0
			ORDER BY c.id LIMIT 1`, task.ID).Scan(&capture)
		if result.Error != nil {
			return result.Error
		}
		if capture.ID == 0 {
			return tx.Model(&task).Updates(map[string]any{"funding_status": "active", "funding_next_at": nil}).Error
		}
		if time.Since(task.CreatedAt) >= 5*time.Minute {
			return rejectFunding(tx, task, capture)
		}

		payer := taskPayer(task)
		if err := lockBillingAccount(tx, payer); err != nil {
			return err
		}

		conn, err := frpc.NewClient("user")
		if err == nil {
			defer conn.Close()
			callCtx, stop := context.WithTimeout(ctx, 4*time.Second)
			err = retryBillingConflict(callCtx, func() error {
				return payer.PreDeduct(callCtx, conn, task.UnitPrice, "专项诊断预扣："+capture.Platform, billingType, capture.DocumentID)
			})
			stop()
		}

		switch {
		case err == nil:
			return tx.Model(&capture).Update("power_status", 1).Error
		case strings.Contains(err.Error(), "可用算力不足"):
			return rejectFunding(tx, task, capture)
		default:
			retryErr = fmt.Errorf("专项诊断预扣 task=%d capture=%d: %w", task.ID, capture.ID, err)
			retryTaskID = task.ID
			return tx.Model(&task).Update("funding_next_at", gorm.Expr("now() + interval '5 seconds'")).Error
		}
	})
	if err == nil && retryTaskID != 0 {
		wakeRetry(retryTaskID)
	}
	return processed, errors.Join(err, retryErr)
}

func rejectFunding(tx *gorm.DB, task models.SpecialDiagnosisTask, pending models.SpecialDiagnosisCapture) error {
	if err := tx.Model(&pending).Update("power_status", 1).Error; err != nil {
		return err
	}
	if err := tx.Exec(`UPDATE `+dbtable.Postgres(models.SpecialDiagnosisCapture{}.TableName())+` c SET status = 'failed', updated_at = now()
		WHERE c.deleted_at IS NULL AND c.status IN ('waiting', 'queued') AND EXISTS (
			SELECT 1 FROM `+dbtable.Postgres(models.SpecialDiagnosisWord{}.TableName())+` w WHERE w.id = c.word_id AND w.task_id = ?)`, task.ID).Error; err != nil {
		return err
	}
	return tx.Model(&task).Updates(map[string]any{"funding_status": "rejected", "funding_next_at": nil}).Error
}

func (w *Worker) settleNext(parent context.Context, taskID uint, wakeRetry func(uint)) (uint, error) {
	ctx, cancel := context.WithTimeout(parent, 8*time.Second)
	defer cancel()
	var processed uint
	var retryErr error
	var retryTaskID uint
	err := w.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var capture models.SpecialDiagnosisCapture
		result := tx.Raw(`SELECT c.id, c.word_id, c.platform, c.document_id, c.status FROM ` + dbtable.Postgres(models.SpecialDiagnosisCapture{}.TableName()) + ` c
			JOIN ` + dbtable.Postgres(models.SpecialDiagnosisWord{}.TableName()) + ` w ON w.id = c.word_id AND w.deleted_at IS NULL
			JOIN ` + dbtable.Postgres(models.SpecialDiagnosisTask{}.TableName()) + ` t ON t.id = w.task_id AND t.deleted_at IS NULL
			WHERE c.deleted_at IS NULL AND c.power_status = 1` + taskCondition("t.id", taskID) + `
			AND (c.power_next_at IS NULL OR c.power_next_at <= now())
			AND (t.funding_status = 'rejected' OR (t.funding_status = 'active' AND
				(c.status IN ('failed', 'timeout', 'unavailable') OR w.status IN ('done', 'closed'))))
			ORDER BY c.id LIMIT 1 FOR UPDATE OF c SKIP LOCKED`).Scan(&capture)
		if result.Error != nil || capture.ID == 0 {
			return result.Error
		}
		var word models.SpecialDiagnosisWord
		if err := tx.Select("id", "task_id", "status").Take(&word, capture.WordID).Error; err != nil {
			return err
		}
		var task models.SpecialDiagnosisTask
		if err := tx.Select("id", "tenant_id", "user_id", "platform_id", "unit_price", "funding_status").Take(&task, word.TaskID).Error; err != nil {
			return err
		}

		processed = task.ID
		state := 3
		payer := taskPayer(task)
		if err := lockBillingAccount(tx, payer); err != nil {
			return err
		}

		conn, err := frpc.NewClient("user")
		if err == nil {
			defer conn.Close()
			callCtx, stop := context.WithTimeout(ctx, 4*time.Second)
			defer stop()
			bizID := capture.DocumentID
			if task.FundingStatus == "active" && capture.Status == "done" && word.Status == "done" {
				state = 2
			}
			err = retryBillingConflict(callCtx, func() error {
				if state == 2 {
					return payer.DeductFrozen(callCtx, conn, task.UnitPrice, "专项诊断扣除："+capture.Platform, billingType, bizID)
				}
				return payer.ReturnPreDeduct(callCtx, conn, task.UnitPrice, "专项诊断退回："+capture.Platform, billingType, bizID)
			})
		}
		if err != nil {
			retryErr = fmt.Errorf("专项诊断结算 task=%d capture=%d: %w", task.ID, capture.ID, err)
			retryTaskID = task.ID
			return tx.Model(&capture).Update("power_next_at", gorm.Expr("now() + interval '20 seconds'")).Error
		}
		return tx.Model(&capture).Updates(map[string]any{"power_status": state, "power_next_at": nil}).Error
	})
	if err == nil && retryTaskID != 0 {
		wakeRetry(retryTaskID)
	}
	return processed, errors.Join(err, retryErr)
}

func retryBillingConflict(ctx context.Context, call func() error) error {
	err := call()
	if err == nil || !strings.Contains(err.Error(), "操作冲突，请重试") {
		return err
	}
	timer := time.NewTimer(200 * time.Millisecond)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return err
	case <-timer.C:
		return call()
	}
}
