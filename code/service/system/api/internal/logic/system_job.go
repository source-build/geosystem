package logic

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"time"

	"github.com/robfig/cron/v3"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.etcd.io/etcd/client/v3"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/job"
	"sourcebuild.cn/code/microservices/internal/utils/uuidutil"
	"sourcebuild.cn/code/microservices/system/api/internal/types"
	"sourcebuild.cn/code/microservices/system/models"
)

var systemJobCodePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)

var systemJobCronParser = cron.NewParser(
	cron.Minute |
		cron.Hour |
		cron.Dom |
		cron.Month |
		cron.Dow,
)

type SystemJobLogic struct {
	PG   *gorm.DB
	Etcd *clientv3.Client
	Ctx  context.Context
}

// QuerySystemJobList 查询系统定时任务列表
func (l *SystemJobLogic) QuerySystemJobList(request types.SystemJobListRequest) (any, error) {
	query := l.systemJobQuery(request)
	var rows []map[string]interface{}
	if err := fit.HandleGormQueryError(query.Select(
		"id, service_code, job_code, job_name, cron_spec, enabled, version, updated_by, description, created_at, updated_at",
	).Order("id DESC").Limit(request.PageSize).Offset(request.Offset()).Find(&rows).Error); err != nil {
		flog.Error("查询系统定时任务失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败")
	}

	var total int64
	if !request.NoTotal {
		if err := fit.HandleGormQueryError(l.systemJobQuery(request).Count(&total).Error); err != nil {
			flog.Error("统计系统定时任务失败", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "查询失败")
		}
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "查询成功",
		Result: fit.H{
			"total": total,
			"rows":  rows,
		},
	}, nil
}

// GetSystemJob 获取系统定时任务
func (l *SystemJobLogic) GetSystemJob(id string) (any, error) {
	var job models.SystemJob
	tx, err := fit.HandleGormQueryErrorFromTx(l.PG.Where("id = ?", id).First(&job))
	if err != nil {
		flog.Error("查询系统定时任务失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败")
	}
	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "任务不存在")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: job,
	}, nil
}

// CreateSystemJob 创建系统定时任务
func (l *SystemJobLogic) CreateSystemJob(request types.CreateSystemJobRequest, operatorID uint) (any, error) {
	if err := validateSystemJob(request.ServiceCode, request.JobCode, request.CronSpec); err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, err.Error())
	}

	var existing models.SystemJob
	tx, err := fit.HandleGormQueryErrorFromTx(l.PG.Select("id").Where(
		"service_code = ? AND job_code = ?",
		request.ServiceCode,
		request.JobCode,
	).First(&existing))
	if err != nil {
		flog.Error("检查系统定时任务失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "创建失败")
	}
	if tx.RowsAffected > 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "任务已存在")
	}

	enabled := false
	if request.Enabled != nil {
		enabled = *request.Enabled
	}
	job := models.SystemJob{
		ServiceCode: request.ServiceCode,
		JobCode:     request.JobCode,
		JobName:     request.JobName,
		CronSpec:    request.CronSpec,
		Enabled:     enabled,
		Version:     1,
		UpdatedBy:   operatorID,
		Description: request.Description,
	}
	if err = l.PG.Create(&job).Error; err != nil {
		flog.Error("创建系统定时任务失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "创建失败")
	}

	if err = l.publishServiceNotification(job.ServiceCode); err != nil {
		flog.Error("发布系统定时任务配置失败", zap.String("service_code", job.ServiceCode), zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "配置已保存，但任务通知发布失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "创建成功",
		Result: fit.H{
			"id":      job.ID,
			"version": job.Version,
		},
	}, nil
}

// UpdateSystemJob 更新系统定时任务
func (l *SystemJobLogic) UpdateSystemJob(id string, request types.UpdateSystemJobRequest, operatorID uint) (any, error) {
	if err := validateCronSpec(request.CronSpec); err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, err.Error())
	}

	var job models.SystemJob
	tx, err := fit.HandleGormQueryErrorFromTx(l.PG.Where("id = ?", id).First(&job))
	if err != nil {
		flog.Error("查询系统定时任务失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "更新失败")
	}
	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "任务不存在")
	}
	if job.Version != request.Version {
		return fres.ClientErrResp(fres.StatusClientErr, "任务配置已被其他操作修改，请刷新后重试")
	}

	enabled := job.Enabled
	if request.Enabled != nil {
		enabled = *request.Enabled
	}
	version := job.Version + 1
	updates := map[string]interface{}{
		"job_name":    request.JobName,
		"cron_spec":   request.CronSpec,
		"enabled":     enabled,
		"version":     version,
		"updated_by":  operatorID,
		"description": request.Description,
	}
	updateTx := l.PG.Model(&models.SystemJob{}).
		Where("id = ? AND version = ?", id, request.Version).
		Updates(updates)
	if updateTx.Error != nil {
		flog.Error("更新系统定时任务失败", zap.Error(updateTx.Error))
		return fres.InternalErrResp(fres.StatusInternalErr, "更新失败")
	}
	if updateTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "任务配置已被其他操作修改，请刷新后重试")
	}

	if err = l.publishServiceNotification(job.ServiceCode); err != nil {
		flog.Error("发布系统定时任务配置失败", zap.String("service_code", job.ServiceCode), zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "配置已保存，但任务通知发布失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "更新成功",
		Result: fit.H{
			"id":      job.ID,
			"version": version,
		},
	}, nil
}

// StartSystemJob 启用系统定时任务
func (l *SystemJobLogic) StartSystemJob(id string, operatorID uint) (any, error) {
	return l.updateSystemJobEnabled(id, true, operatorID)
}

// StopSystemJob 停用系统定时任务
func (l *SystemJobLogic) StopSystemJob(id string, operatorID uint) (any, error) {
	return l.updateSystemJobEnabled(id, false, operatorID)
}

// RunSystemJob 立即执行系统定时任务
func (l *SystemJobLogic) RunSystemJob(id string, operatorID uint) (any, error) {
	if l.Etcd == nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "etcd客户端未初始化")
	}

	var systemJob models.SystemJob
	tx, err := fit.HandleGormQueryErrorFromTx(l.PG.Where("id = ?", id).First(&systemJob))
	if err != nil {
		flog.Error("查询系统定时任务失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "立即执行失败")
	}
	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "任务不存在")
	}
	if !systemJob.Enabled {
		return fres.ClientErrResp(fres.StatusClientErr, "任务未启用")
	}

	eventID := uuidutil.GenerateUUID()
	event := job.Event{
		SchemaVersion: 1,
		Type:          job.EventTypeRunNow,
		ExecutionID:   eventID,
		ServiceCode:   systemJob.ServiceCode,
		JobID:         systemJob.ID,
		JobCode:       systemJob.JobCode,
		RequestedBy:   operatorID,
		RequestedAt:   time.Now().UTC().Format(time.RFC3339Nano),
	}
	data, err := json.Marshal(event)
	if err != nil {
		flog.Error("序列化系统定时任务立即执行事件失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "立即执行失败")
	}

	lease, err := l.Etcd.Grant(l.Ctx, 5*60)
	if err != nil {
		flog.Error("创建系统定时任务立即执行租约失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "立即执行失败")
	}
	key := job.ServiceRunNowKey(job.CurrentNamespace(), systemJob.ServiceCode, eventID)
	if _, err = l.Etcd.Put(l.Ctx, key, string(data), clientv3.WithLease(lease.ID)); err != nil {
		flog.Error("发布系统定时任务立即执行事件失败", zap.String("service_code", systemJob.ServiceCode), zap.String("job_code", systemJob.JobCode), zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "立即执行失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "已受理，异步执行中",
	}, nil
}

// DeleteSystemJob 删除系统定时任务
func (l *SystemJobLogic) DeleteSystemJob(id string) (any, error) {
	var job models.SystemJob
	tx, err := fit.HandleGormQueryErrorFromTx(l.PG.Where("id = ?", id).First(&job))
	if err != nil {
		flog.Error("查询系统定时任务失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "删除失败")
	}
	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "任务不存在")
	}

	if err = l.PG.Unscoped().Delete(&job).Error; err != nil {
		flog.Error("删除系统定时任务失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "删除失败")
	}

	if err = l.publishServiceNotification(job.ServiceCode); err != nil {
		flog.Error("发布系统定时任务配置失败", zap.String("service_code", job.ServiceCode), zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "配置已删除，但任务通知发布失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "删除成功",
	}, nil
}

func (l *SystemJobLogic) updateSystemJobEnabled(id string, enabled bool, operatorID uint) (any, error) {
	var job models.SystemJob
	tx, err := fit.HandleGormQueryErrorFromTx(l.PG.Where("id = ?", id).First(&job))
	if err != nil {
		flog.Error("查询系统定时任务失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "任务不存在")
	}

	version := job.Version + 1
	if err = l.PG.Model(&job).Updates(map[string]interface{}{
		"enabled":    enabled,
		"version":    version,
		"updated_by": operatorID,
	}).Error; err != nil {
		flog.Error("更新系统定时任务状态失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if err = l.publishServiceNotification(job.ServiceCode); err != nil {
		flog.Error("发布系统定时任务配置失败", zap.String("service_code", job.ServiceCode), zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "状态已更新，但任务通知发布失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
		Result: fit.H{
			"id":      job.ID,
			"version": version,
			"enabled": enabled,
		},
	}, nil
}

func (l *SystemJobLogic) systemJobQuery(request types.SystemJobListRequest) *gorm.DB {
	query := l.PG.Model(&models.SystemJob{})
	if request.ServiceCode != "" {
		query = query.Where("service_code = ?", request.ServiceCode)
	}
	if request.Keyword != "" {
		keyword := "%" + request.Keyword + "%"
		query = query.Where("job_code LIKE ? OR job_name LIKE ? OR description LIKE ?", keyword, keyword, keyword)
	}
	if request.Enabled != nil {
		query = query.Where("enabled = ?", *request.Enabled)
	}
	return query
}

func (l *SystemJobLogic) publishServiceNotification(serviceCode string) error {
	if l.Etcd == nil {
		return fmt.Errorf("etcd client is nil")
	}

	notification := job.Event{
		SchemaVersion: 1,
		Type:          job.EventTypeConfigChanged,
		Revision:      time.Now().UnixNano(),
		ServiceCode:   serviceCode,
	}
	data, err := json.Marshal(notification)
	if err != nil {
		return fmt.Errorf("marshal job notification failed: %w", err)
	}

	key := job.ServiceSnapshotKey(job.CurrentNamespace(), serviceCode)
	if _, err = l.Etcd.Put(l.Ctx, key, string(data)); err != nil {
		return fmt.Errorf("put job notification failed: %w", err)
	}
	return nil
}

func validateSystemJob(serviceCode, jobCode, cronSpec string) error {
	if !systemJobCodePattern.MatchString(serviceCode) {
		return fmt.Errorf("service_code格式错误，只允许小写字母、数字、下划线和短横线")
	}
	if !systemJobCodePattern.MatchString(jobCode) {
		return fmt.Errorf("job_code格式错误，只允许小写字母、数字、下划线和短横线")
	}
	return validateCronSpec(cronSpec)
}

func validateCronSpec(spec string) error {
	if _, err := systemJobCronParser.Parse(spec); err != nil {
		return fmt.Errorf("cron_spec格式错误：%s", err.Error())
	}
	return nil
}
