package specialdiagnosis

import (
	"errors"

	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/geo/api/internal/access"
	requests "sourcebuild.cn/code/microservices/geo/api/internal/types/featurereq/specialdiagnosis"
	special "sourcebuild.cn/code/microservices/geo/internal/specialdiagnosis"
	"sourcebuild.cn/code/microservices/geo/models"
)

func (l *Logic) Pricing() (any, error) {
	if l.PlatformID == "" {
		return diagnosticError("当前登录身份缺少平台信息", nil)
	}
	price, err := special.Quote(l.Ctx, l.payer())
	if err != nil {
		return diagnosticError("读取专项诊断定价或余额失败", err)
	}
	return success(price)
}

func (l *Logic) Create(input requests.CreateTaskRequest) (any, error) {
	db, tenant, user := l.PG, l.TenantID, l.UserID
	if input.ReportAction != "" || input.ReportTaskID != 0 {
		if input.ReportTaskID == 0 || (input.ReportAction != "retry" && input.ReportAction != "refund") {
			return diagnosticError("专项诊断报告操作无效", nil)
		}
		if input.ReportAction == "retry" {
			if err := special.CheckOrderModelConfig(l.Ctx); err != nil {
				return diagnosticError(err.Error(), nil)
			}
		}
		count, err := special.ResolveFailedReports(db, tenant, user, input.ReportTaskID, input.ReportAction == "refund")
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			return diagnosticError("专项诊断任务不存在", nil)
		case errors.Is(err, special.ErrReportRecoveryUnavailable):
			return diagnosticError(err.Error(), nil)
		case err != nil:
			return diagnosticError("处理失败报告失败", err)
		default:
			special.NotifyWork(input.ReportTaskID)
			return success(map[string]any{"affected": count})
		}
	}
	if len(input.SourceWordIDs) > 100 || (len(input.SourceWordIDs) > 0 && (input.SourceTaskID == 0 || input.RetryTaskID != 0)) {
		return diagnosticError("回填的诊断关键词无效", nil)
	}

	var sourceWords []models.SpecialDiagnosisWord
	if len(input.SourceWordIDs) > 0 {
		var sourceTask models.SpecialDiagnosisTask
		query := db.Where("id = ? AND tenant_id = ?", input.SourceTaskID, tenant)
		if !l.canViewTenantReports() {
			query = query.Where("user_id = ?", user)
		}
		if err := query.Take(&sourceTask).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return diagnosticError("原专项诊断任务不存在", nil)
			}
			return diagnosticError("读取原专项诊断任务失败", err)
		}
		if err := db.Select("keyword", "brand").Where("task_id = ? AND id IN ?", sourceTask.ID, input.SourceWordIDs).
			Order("id").Find(&sourceWords).Error; err != nil {
			return diagnosticError("读取回填关键词失败", err)
		}
		if len(sourceWords) != len(input.SourceWordIDs) {
			return diagnosticError("回填的诊断关键词无效", nil)
		}
	}

	keywordCount := len(input.KeywordIDs) + len(input.TopicIDs) + len(sourceWords)
	platforms := input.Platforms
	var retryWords []models.SpecialDiagnosisWord
	if input.RetryTaskID != 0 {
		var err error
		retryWords, platforms, err = special.RetrySnapshot(db, tenant, user, input.RetryTaskID)
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			return diagnosticError("原专项诊断任务不存在", nil)
		case errors.Is(err, special.ErrRetryInProgress):
			return diagnosticError(err.Error(), nil)
		case err != nil:
			return diagnosticError("读取原专项诊断数据失败", err)
		}
		keywordCount = len(retryWords)
	}
	if !special.ValidSelectionSize(keywordCount, len(platforms)) {
		return diagnosticError(special.ErrInvalidSelection.Error(), nil)
	}

	if l.PlatformID == "" {
		return diagnosticError("当前登录身份缺少平台信息", nil)
	}
	payer := l.payer()
	price, err := special.Quote(l.Ctx, payer)
	if err != nil {
		return diagnosticError("读取专项诊断定价或余额失败", err)
	}
	if input.ExpectedUnitPrice == nil || *input.ExpectedUnitPrice != price.UnitPrice {
		return diagnosticError("专项诊断定价已更新，请确认新价格后再发起", nil)
	}
	total, valid := price.TotalPower(keywordCount, len(platforms))
	if !valid {
		return diagnosticError("本次预扣金额超出账户上限，请减少关键词或平台数量", nil)
	}
	if total > 0 && (price.AvailablePower == nil || *price.AvailablePower < total) {
		return diagnosticError("可用算力不足", nil)
	}

	if _, err := special.LoadReportPrompts(l.Ctx); err != nil {
		switch {
		case errors.Is(err, special.ErrReportPromptsMissing):
			return diagnosticError("请先在提示词配置中填写专项诊断的逐平台分析和跨平台研判提示词", nil)
		case errors.Is(err, special.ErrReportPromptsInvalid):
			return diagnosticError("专项诊断提示词格式无效，请检查变量名称和 JSON 大括号转义", nil)
		default:
			return diagnosticError("读取专项诊断提示词失败", err)
		}
	}

	allowMemberTopics := false
	if input.RetryTaskID == 0 && input.IncludeMemberTopics && len(input.TopicIDs) > 0 {
		allowed, err := access.CanManageTenantForPlatform(l.Ctx, l.PlatformID, l.UserID)
		if err != nil {
			return diagnosticError("读取租户成员权限失败", err)
		}
		if !allowed {
			return diagnosticError("无权使用租户成员的关键词", nil)
		}
		allowMemberTopics = true
	}

	if err := special.CheckOrderModelConfig(l.Ctx); err != nil {
		return diagnosticError(err.Error(), nil)
	}

	online, err := special.HasOnlineSystemDevice(l.Ctx)
	if err != nil {
		return diagnosticError("查询专项诊断设备失败", err)
	}
	if !online {
		return diagnosticError("暂无在线系统设备提供专项诊断服务，本次未扣除算力", nil)
	}

	var task models.SpecialDiagnosisTask
	if input.RetryTaskID != 0 {
		task, err = special.CreateFromSnapshot(db, tenant, user, payer.PlatformId, price.UnitPrice, retryWords, platforms)
	} else {
		task, err = special.Create(l.Ctx, db, tenant, user, payer.PlatformId, price.UnitPrice, input.KeywordIDs, input.TopicIDs, platforms, allowMemberTopics, sourceWords)
	}
	if errors.Is(err, special.ErrInvalidSelection) {
		return diagnosticError(err.Error(), nil)
	}
	if err != nil {
		return diagnosticError("创建专项诊断失败", err)
	}
	special.NotifyWork(task.ID)
	return success(task)
}
