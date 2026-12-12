package material

import (
	"context"
	"fmt"
	"sourcebuild.cn/code/microservices/internal/dbtable"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
	modulereq "sourcebuild.cn/code/microservices/geo/api/internal/types/featurereq/material"
	"sourcebuild.cn/code/microservices/geo/models"
	"sourcebuild.cn/code/microservices/internal/scopes"
)

const topicJoinSelect = "t.*, k.main_keyword AS keyword_main_keyword, k.brand_name AS keyword_brand_name, k.status AS keyword_status"

func (l *TopicsLogic) topicJoinQuery() *gorm.DB {
	return l.PG.Table(fmt.Sprintf("%s AS t", dbtable.Postgres(models.Topics{}.TableName()))).Joins(fmt.Sprintf("LEFT JOIN %s k ON t.keyword_id = k.id", dbtable.Postgres(models.Keyword{}.TableName())))
}

type TopicsLogic struct {
	PG  *gorm.DB
	Svc *svc.ServiceContext
	Ctx context.Context
}

// CreateTopic 新增选题
func (l *TopicsLogic) CreateTopic(tenantId string, userId uint, request modulereq.CreateTopicRequest) (any, error) {
	var kw models.Keyword
	tx := l.PG.Scopes(scopes.WithTenant(tenantId)).Where("user_id = ?", userId).Take(&kw, request.KeywordId)
	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "关键词不存在或不属于当前用户")
	}

	if kw.QuestionCount >= topicMaxPerKeyword {
		return fres.ClientErrResp(fres.StatusClientErr, fmt.Sprintf("该关键词下问题数量已达上限%d条", topicMaxPerKeyword))
	}

	ok, err := tryIncrTopicDailyCount(l.Svc.Redis, l.Ctx, userId, 1)
	if err != nil {
		flog.Error("[redis] incr topic daily count failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if !ok {
		return fres.ClientErrResp(fres.StatusClientErr, fmt.Sprintf("今日生成问题数量已达上限%d条", topicMaxPerUserDay))
	}

	topic := models.Topics{
		TenantID:  tenantId,
		UserID:    userId,
		KeywordId: request.KeywordId,
		Content:   request.Content,
		Status:    0,
		Source:    1,
	}
	if err = l.PG.Create(&topic).Error; err != nil {
		flog.Error("create topic failed", zap.Error(err))
		rollbackTopicDailyCount(l.Svc.Redis, l.Ctx, userId, 1)
		return fres.InternalErrResp(fres.StatusInternalErr, "新增失败")
	}

	if err = l.PG.Model(&models.Keyword{}).Where("id = ?", request.KeywordId).UpdateColumn("question_count", gorm.Expr("question_count + ?", 1)).Error; err != nil {
		flog.Error("update "+dbtable.Postgres(models.Keyword{}.TableName())+" question_count failed", zap.Error(err))
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "新增成功",
		Result: topic,
	}, nil
}

// TopicOptions 分页返回选题选择器所需的 ID、正文和创建时间。
func (l *TopicsLogic) TopicOptions(tenantId string, userId uint, request modulereq.QueryTopicOptionsRequest) (any, error) {
	// count 和 list 各自独立构建查询，避免 GORM 链式状态污染
	buildQuery := func() *gorm.DB {
		q := l.PG.Model(&models.Topics{}).Scopes(scopes.WithTenant(tenantId)).Where("user_id = ?", userId)
		q = q.Where("keyword_id = ?", request.KeywordId)
		if request.Keyword != "" {
			q = q.Where("content ILIKE ?", "%"+request.Keyword+"%")
		}
		return q
	}

	var total int64
	if err := fit.HandleGormQueryError(buildQuery().Count(&total).Error); err != nil {
		flog.Error("count topic options failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	var options []map[string]interface{}
	if err := fit.HandleGormQueryError(buildQuery().Select("id, content AS label, created_at").Order("id DESC").Offset(request.Offset()).Limit(request.PageSize).Find(&options).Error); err != nil {
		flog.Error("query topic options failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: fit.H{"total": total, "rows": options},
	}, nil
}

// TopicList 查询选题列表
func (l *TopicsLogic) TopicList(tenantId string, userId uint, request modulereq.QueryTopicListRequest) (any, error) {
	buildQuery := func() *gorm.DB {
		q := l.topicJoinQuery().Where("t.tenant_id = ? AND t.user_id = ?", tenantId, userId)
		if request.KeywordId != nil {
			q = q.Where("t.keyword_id = ?", *request.KeywordId)
		}
		if request.Content != "" {
			q = q.Where("t.content ILIKE ?", "%"+request.Content+"%")
		}
		if request.Status != nil {
			q = q.Where("t.status = ?", *request.Status)
		}
		if request.RecordStatus != nil {
			q = q.Where("t.record_status = ?", *request.RecordStatus)
		}
		return q
	}

	var total int64
	if err := fit.HandleGormQueryError(buildQuery().Count(&total).Error); err != nil {
		flog.Error("count topic failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	var rows []map[string]interface{}
	if err := fit.HandleGormQueryError(buildQuery().Select(topicJoinSelect).Order("t.id DESC").Offset(request.Offset()).Limit(request.PageSize).Find(&rows).Error); err != nil {
		flog.Error("query topic list failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if rows == nil {
		rows = []map[string]interface{}{}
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

// GetTopic 获取选题详情
func (l *TopicsLogic) GetTopic(tenantId string, userId uint, id uint) (any, error) {
	var row map[string]interface{}
	tx, err := fit.HandleGormQueryErrorFromTx(l.topicJoinQuery().Select(topicJoinSelect).Where("t.tenant_id = ? AND t.user_id = ? AND t.id = ?", tenantId, userId, id).Take(&row))
	if err != nil {
		flog.Error("query topic detail failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}
	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "选题不存在")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: row,
	}, nil
}

// EditTopic 编辑选题
func (l *TopicsLogic) EditTopic(tenantId string, userId uint, id uint, request modulereq.EditTopicRequest) (any, error) {
	updates := map[string]interface{}{}
	if request.Content != "" {
		updates["content"] = request.Content
	}
	if request.Status != nil {
		updates["status"] = *request.Status
	}
	if request.RecordStatus != nil {
		updates["record_status"] = *request.RecordStatus
	}
	if len(updates) == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "无更新字段")
	}

	result := l.PG.Model(&models.Topics{}).Scopes(scopes.WithTenant(tenantId)).Where("id = ? AND user_id = ?", id, userId).Updates(updates)
	if result.Error != nil {
		flog.Error("update topic failed", zap.Error(result.Error))
		return fres.InternalErrResp(fres.StatusInternalErr, "编辑失败")
	}
	if result.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "选题不存在")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "编辑成功",
	}, nil
}

// DeleteTopic 删除选题
func (l *TopicsLogic) DeleteTopic(tenantId string, userId uint, id uint) (any, error) {
	var topic models.Topics
	l.PG.Scopes(scopes.WithTenant(tenantId)).Select("id, keyword_id").Where("user_id = ?", userId).Take(&topic, id)

	result := l.PG.Unscoped().Scopes(scopes.WithTenant(tenantId)).Where("id = ? AND user_id = ?", id, userId).Delete(&models.Topics{})
	if result.Error != nil {
		flog.Error("delete topic failed", zap.Error(result.Error))
		return fres.InternalErrResp(fres.StatusInternalErr, "删除失败")
	}
	if result.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "选题不存在")
	}

	if topic.KeywordId > 0 {
		if err := l.PG.Model(&models.Keyword{}).Where("id = ? AND question_count > 0", topic.KeywordId).UpdateColumn("question_count", gorm.Expr("question_count - ?", 1)).Error; err != nil {
			flog.Error("update "+dbtable.Postgres(models.Keyword{}.TableName())+" question_count failed", zap.Error(err))
		}
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "删除成功",
	}, nil
}

// TopicByIds 按id列表查询选题
func (l *TopicsLogic) TopicByIds(tenantId string, userId uint, ids []uint) (any, error) {
	var rows []map[string]interface{}
	if err := fit.HandleGormQueryError(
		l.topicJoinQuery().
			Where("t.tenant_id = ? AND t.user_id = ?", tenantId, userId).
			Where("t.id IN ?", ids).
			Select(topicJoinSelect).
			Order("t.id DESC").
			Find(&rows).Error,
	); err != nil {
		flog.Error("query topic by ids failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if rows == nil {
		rows = []map[string]interface{}{}
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: rows,
	}, nil
}
