package seodiagnose

import (
	"context"
	"errors"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/source-build/go-fit/fres"
	"github.com/source-build/go-fit/frpc"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/geo/internal/diagnosistask"
	"sourcebuild.cn/code/microservices/geo/models"
	"sourcebuild.cn/code/microservices/internal/pb/userpb"
)

const taskPriceKey = "seo_diagnose_task_price"
const taskBillingType = "seo_diagnose_task"

func TaskPrice(ctx context.Context, tenantID string) (float64, error) {
	conn, err := frpc.NewClient("user")
	if err != nil {
		return 0, err
	}
	defer conn.Close()
	price, err := userpb.NewTenantPricingClient(conn).GetTenantPricing(ctx, &userpb.GetTenantPricingRequest{TenantId: tenantID, Key: taskPriceKey})
	if err != nil {
		return 0, err
	}
	if price.Code != fres.StatusOK || !price.Exists || price.Value < 0 || math.IsNaN(price.Value) || math.IsInf(price.Value, 0) {
		return 0, errors.New("SEO检测定价无效")
	}
	return price.Value, nil
}

func taskPayer(task models.SEODiagnoseTask) diagnosistask.Payer {
	return diagnosistask.Payer{TenantId: task.TenantID, UserId: task.UserID, PlatformId: task.PlatformID}
}

func CheckTaskBalance(ctx context.Context, task models.SEODiagnoseTask) (bool, error) {
	if task.Power == 0 {
		return true, nil
	}
	conn, err := frpc.NewClient("user")
	if err != nil {
		return false, err
	}
	defer conn.Close()
	return taskPayer(task).CheckBalance(ctx, conn, task.Power)
}

func TaskAvailableBalance(ctx context.Context, task models.SEODiagnoseTask) (float64, error) {
	conn, err := frpc.NewClient("user")
	if err != nil {
		return 0, err
	}
	defer conn.Close()
	return taskPayer(task).AvailableBalance(ctx, conn, task.Power)
}

var ErrTaskInsufficientPower = errors.New("算力不足，无法创建SEO检测")

func FreezeCreatedTask(ctx context.Context, db *gorm.DB, task models.SEODiagnoseTask) error {
	if task.Power == 0 {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	conn, err := frpc.NewClient("user")
	if err != nil {
		return err
	}
	defer conn.Close()

	id := strconv.FormatUint(uint64(task.ID), 10)
	for attempt := 0; attempt < 3; attempt++ {
		err = taskPayer(task).PreDeduct(ctx, conn, task.Power, "SEO检测预扣："+task.Engine, taskBillingType, id)
		if err == nil {
			break
		}
		switch {
		case strings.Contains(err.Error(), "可用算力不足"):
			return ErrTaskInsufficientPower
		case strings.Contains(err.Error(), "操作冲突，请重试") && ctx.Err() == nil:
			continue
		default:
			return err
		}
	}
	if err != nil {
		return err
	}

	result := db.WithContext(ctx).Model(&models.SEODiagnoseTask{}).
		Where("id = ? AND status = 0 AND NOT power_frozen", task.ID).Update("power_frozen", true)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("SEO检测预扣后任务状态已变更")
	}
	return nil
}

func (w *Worker) settleFinishedTasks(ctx context.Context) error {
	var tasks []models.SEODiagnoseTask
	if err := w.DB.WithContext(ctx).Select("id, tenant_id, user_id, platform_id, engine, power, status").
		Where("power > 0 AND NOT power_settled AND status IN ?", []int{2, 3, 4}).
		Order("id ASC").Limit(20).Find(&tasks).Error; err != nil {
		return err
	}
	if len(tasks) == 0 {
		return nil
	}

	conn, err := frpc.NewClient("user")
	if err != nil {
		return err
	}
	defer conn.Close()
	var firstErr error
	for _, task := range tasks {
		callCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
		payer := taskPayer(task)
		id := strconv.FormatUint(uint64(task.ID), 10)
		if task.Status == 2 {
			err = payer.DeductFrozen(callCtx, conn, task.Power, "SEO检测扣除："+task.Engine, taskBillingType, id)
		} else {
			err = payer.ReturnPreDeduct(callCtx, conn, task.Power, "SEO检测未完整完成退回："+task.Engine, taskBillingType, id)
		}
		cancel()
		if err == nil {
			err = w.DB.WithContext(ctx).Model(&models.SEODiagnoseTask{}).Where("id = ?", task.ID).Update("power_settled", true).Error
		}
		if err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}
