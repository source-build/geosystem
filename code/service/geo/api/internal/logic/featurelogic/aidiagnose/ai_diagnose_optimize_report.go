package aidiagnose

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/avast/retry-go/v4"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"github.com/source-build/go-fit/frpc"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"gorm.io/gorm"
	aidiagnosereq "sourcebuild.cn/code/microservices/geo/api/internal/types/featurereq/aidiagnose"
	"sourcebuild.cn/code/microservices/geo/consts/bizstatus"
	"sourcebuild.cn/code/microservices/geo/internal/diagnosistask"
	"sourcebuild.cn/code/microservices/geo/models"
	"sourcebuild.cn/code/microservices/internal/mq/queues"
	"sourcebuild.cn/code/microservices/internal/pb/userpb"
	"sourcebuild.cn/code/microservices/internal/utils/uuidutil"
)

const aiDiagnoseOptimizeReportBizType = "ai_diagnose_optimize_report"

type AIDiagnoseOptimizeReportLogic struct {
	PG       *gorm.DB        // 诊断任务、普通报告及优化报告数据库。
	Ctx      context.Context // 请求上下文，用于调用用户服务。
	TenantId string          // 当前租户 ID。
	UserId   uint            // 当前用户 ID。
}

// Unlock 解锁AI诊断优化报告
func (l *AIDiagnoseOptimizeReportLogic) Unlock(req aidiagnosereq.UnlockAIDiagnoseOptimizeReportRequest) (any, error) {
	var task models.AIDiagnoseTask
	taskTx, err := fit.HandleGormQueryErrorFromTx(l.PG.Select("id,user_id,tenant_id,user_platform_id,name,status").Take(&task, "id = ? AND user_id = ?", req.DiagnoseTaskID, l.UserId))
	if err != nil {
		flog.Error("查询AI诊断任务失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if taskTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "诊断任务不存在")
	}
	if task.Status != bizstatus.AIDiagnoseTaskCompleted {
		return fres.ClientErrResp(fres.StatusClientErr, "诊断任务未完成，暂不能解锁优化报告")
	}

	sourceRow, found, err := findDiagnosisReport(l.PG, task.ID)
	if err != nil {
		flog.Error("查询AI诊断报告失败", zap.Uint("task_id", task.ID), zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "查询诊断报告失败")
	}
	if !found {
		return fres.ClientErrResp(fres.StatusClientErr, "诊断报告不存在，暂不能解锁优化报告")
	}

	var sourceReport models.DiagnosisReportDocument
	if err = json.Unmarshal(sourceRow.Document, &sourceReport); err != nil {
		flog.Error("解析AI诊断报告失败", zap.Uint("task_id", task.ID), zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "解析诊断报告失败")
	}
	if sourceReport.Status != "completed" {
		return fres.ClientErrResp(fres.StatusClientErr, "诊断报告未完成，暂不能解锁优化报告")
	}

	conn, err := frpc.NewClient("user")
	if err != nil {
		flog.Error("[rpc] connect user service failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "用户服务离线")
	}
	defer conn.Close()

	pricingClient := userpb.NewTenantPricingClient(conn)
	pricingResp, err := pricingClient.GetTenantPricing(l.Ctx, &userpb.GetTenantPricingRequest{
		TenantId: l.TenantId,
		Key:      "ai_diagnose_task_optimize_price",
	})
	if err != nil {
		flog.Error("[rpc] get ai diagnose optimize report pricing failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "获取优化报告定价失败")
	}
	if !pricingResp.Exists {
		return fres.ClientErrResp(fres.StatusClientErr, "所属租户的优化报告定价未配置，请联系管理员配置")
	}

	amount := pricingResp.Value
	payer := diagnosistask.Payer{TenantId: task.TenantID, UserId: task.UserID, PlatformId: task.UserPlatformID}
	if amount > 0 {
		sufficient, err := payer.CheckBalance(l.Ctx, conn, amount)
		if err != nil {
			flog.Error("[rpc] check balance failed", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "检查可用算力失败")
		}
		if !sufficient {
			return fres.ClientErrResp(fres.StatusClientErr, "可用算力不足")
		}
	}

	var report models.AIDiagnoseOptimizeReport
	preDeducted := false
	now := time.Now()
	err = l.PG.Transaction(func(tx *gorm.DB) error {
		report = models.AIDiagnoseOptimizeReport{
			TenantID:       l.TenantId,
			UserID:         l.UserId,
			DiagnoseTaskID: task.ID,
			SourceReportID: sourceRow.ReportID,
			Status:         bizstatus.AIDiagnoseOptimizeReportStatusPending,
			Power:          amount,
			PowerStatus:    bizstatus.AIDiagnoseOptimizeReportPowerStatusFreezing,
			PowerActionID:  uuidutil.GenerateShort22(),
		}
		if err := tx.Create(&report).Error; err != nil {
			return err
		}

		if amount == 0 {
			return tx.Model(&report).Updates(map[string]any{
				"power_status":      bizstatus.AIDiagnoseOptimizeReportPowerStatusDeducted,
				"power_deducted_at": now,
			}).Error
		}

		if err = payer.PreDeduct(l.Ctx, conn, amount, fmt.Sprintf("AI诊断优化报告-%s", task.Name), aiDiagnoseOptimizeReportBizType, strconv.Itoa(int(report.ID))); err != nil {
			return err
		}
		preDeducted = true

		return tx.Model(&report).Updates(map[string]any{
			"power_status":    bizstatus.AIDiagnoseOptimizeReportPowerStatusFrozen,
			"power_frozen_at": now,
		}).Error
	})
	if err != nil {
		flog.Error("创建AI诊断优化报告失败", zap.Uint("diagnose_task_id", task.ID), zap.Error(err))
		if preDeducted {
			if returnErr := payer.ReturnPreDeduct(l.Ctx, conn, amount, fmt.Sprintf("AI诊断优化报告创建失败退回-%s", task.Name), aiDiagnoseOptimizeReportBizType, strconv.Itoa(int(report.ID))); returnErr != nil {
				flog.Error("[rpc] return ai diagnose optimize report pre deduct failed", zap.Uint("report_id", report.ID), zap.Error(returnErr))
			}
		}
		return fres.InternalErrResp(fres.StatusInternalErr, "创建优化报告失败")
	}

	publishErr := retry.Do(func() error {
		queue, err := queues.NewAIDiagnoseOptimizeReportQueue()
		if err != nil {
			return err
		}
		defer queue.Close()
		return queue.Publish(fit.H{"report_id": report.ID})
	}, retry.Attempts(3), retry.Delay(500*time.Millisecond))
	if publishErr != nil {
		flog.Error("投递AI诊断优化报告消息失败", zap.Uint("report_id", report.ID), zap.Error(publishErr))
		l.failAfterPublish(report, task.Name, payer, conn, "优化报告任务投递失败")
		return fres.InternalErrResp(fres.StatusInternalErr, "优化报告任务投递失败，已自动退回")
	}

	if err = l.PG.Model(&models.AIDiagnoseOptimizeReport{}).Where("id = ? AND status = ?", report.ID, bizstatus.AIDiagnoseOptimizeReportStatusPending).Updates(map[string]any{"queued_at": time.Now()}).Error; err != nil {
		flog.Error("更新AI诊断优化报告入队时间失败", zap.Uint("report_id", report.ID), zap.Error(err))
	}

	return fres.ResponseOK{Code: fres.StatusOK, Msg: "解锁成功", Result: fit.H{"id": report.ID, "amount": amount}}, nil
}

// List 查询AI诊断优化报告列表
func (l *AIDiagnoseOptimizeReportLogic) List(req aidiagnosereq.GetAIDiagnoseOptimizeReportListRequest) (any, error) {
	buildQuery := func() *gorm.DB {
		query := l.PG.Model(&models.AIDiagnoseOptimizeReport{}).Where("tenant_id = ? AND user_id = ? AND diagnose_task_id = ?", l.TenantId, l.UserId, req.DiagnoseTaskID)
		if req.Status != nil {
			query = query.Where("status = ?", *req.Status)
		}
		return query
	}

	var total int64
	if err := fit.HandleGormQueryError(buildQuery().Count(&total).Error); err != nil {
		flog.Error("统计AI诊断优化报告失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败")
	}

	var reports []models.AIDiagnoseOptimizeReport
	if err := fit.HandleGormQueryError(buildQuery().Select("id,diagnose_task_id,source_report_id,status,queued_at,started_at,generated_at,failed_at,failure_reason,generation_progress,power,power_status,summary,created_at").Order("id DESC").Offset(req.Offset()).Limit(req.PageSize).Find(&reports).Error); err != nil {
		flog.Error("查询AI诊断优化报告列表失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败")
	}

	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: fit.H{"total": total, "rows": reports}}, nil
}

// Active 查询生成中的AI诊断优化报告
func (l *AIDiagnoseOptimizeReportLogic) Active() (any, error) {
	var rows []map[string]interface{}
	if err := fit.HandleGormQueryError(l.PG.Model(&models.AIDiagnoseOptimizeReport{}).Select("id,diagnose_task_id,status,generation_progress,queued_at,started_at,created_at").Where("tenant_id = ? AND user_id = ? AND status IN ?", l.TenantId, l.UserId, []bizstatus.AIDiagnoseOptimizeReportStatus{bizstatus.AIDiagnoseOptimizeReportStatusPending, bizstatus.AIDiagnoseOptimizeReportStatusGenerating}).Order("id DESC").Find(&rows).Error); err != nil {
		flog.Error("查询生成中的AI诊断优化报告失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败")
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: rows}, nil
}

// Detail 查询AI诊断优化报告详情
func (l *AIDiagnoseOptimizeReportLogic) Detail(reportID uint) (any, error) {
	var report models.AIDiagnoseOptimizeReport
	reportTx, err := fit.HandleGormQueryErrorFromTx(l.PG.Where("id = ? AND tenant_id = ? AND user_id = ?", reportID, l.TenantId, l.UserId).Take(&report))
	if err != nil {
		flog.Error("查询AI诊断优化报告失败", zap.Uint("report_id", reportID), zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败")
	}
	if reportTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "优化报告不存在")
	}

	var extensions map[string]any
	if err = json.Unmarshal([]byte(report.Extensions), &extensions); err == nil {
		delete(extensions, "_generation")
		if data, marshalErr := json.Marshal(extensions); marshalErr == nil {
			report.Extensions = string(data)
		}
	}

	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: report}, nil
}

func (l *AIDiagnoseOptimizeReportLogic) failAfterPublish(report models.AIDiagnoseOptimizeReport, taskName string, payer diagnosistask.Payer, conn grpc.ClientConnInterface, reason string) {
	now := time.Now()
	if report.Power == 0 {
		if err := l.PG.Model(&models.AIDiagnoseOptimizeReport{}).Where("id = ?", report.ID).Updates(map[string]any{
			"status":         bizstatus.AIDiagnoseOptimizeReportStatusFailed,
			"failed_at":      now,
			"failure_reason": reason,
		}).Error; err != nil {
			flog.Error("更新免费AI诊断优化报告失败状态失败", zap.Uint("report_id", report.ID), zap.Error(err))
		}
		return
	}

	if err := l.PG.Model(&models.AIDiagnoseOptimizeReport{}).Where("id = ?", report.ID).Updates(map[string]any{
		"status":         bizstatus.AIDiagnoseOptimizeReportStatusFailed,
		"failed_at":      now,
		"failure_reason": reason,
		"power_status":   bizstatus.AIDiagnoseOptimizeReportPowerStatusReturning,
	}).Error; err != nil {
		flog.Error("更新AI诊断优化报告退回状态失败", zap.Uint("report_id", report.ID), zap.Error(err))
		return
	}

	err := payer.ReturnPreDeduct(l.Ctx, conn, report.Power, fmt.Sprintf("AI诊断优化报告投递失败退回-%s", taskName), aiDiagnoseOptimizeReportBizType, strconv.Itoa(int(report.ID)))
	if err != nil {
		message := "退回冻结算力失败"
		if err != nil {
			message = err.Error()
		}
		if updateErr := l.PG.Model(&models.AIDiagnoseOptimizeReport{}).Where("id = ?", report.ID).Updates(map[string]any{
			"power_status":        bizstatus.AIDiagnoseOptimizeReportPowerStatusException,
			"power_error_message": message,
		}).Error; updateErr != nil {
			flog.Error("更新AI诊断优化报告算力异常状态失败", zap.Uint("report_id", report.ID), zap.Error(updateErr))
		}
		return
	}

	if err := l.PG.Model(&models.AIDiagnoseOptimizeReport{}).Where("id = ?", report.ID).Updates(map[string]any{
		"power_status":      bizstatus.AIDiagnoseOptimizeReportPowerStatusReturned,
		"power_returned_at": now,
	}).Error; err != nil {
		flog.Error("更新AI诊断优化报告退回完成状态失败", zap.Uint("report_id", report.ID), zap.Error(err))
	}
}
