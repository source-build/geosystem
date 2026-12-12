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
	"sourcebuild.cn/code/microservices/internal/utils/sqlutil"
)

type KeywordLogic struct {
	PG  *gorm.DB
	Svc *svc.ServiceContext
	Ctx context.Context
}

// CreateKeyword 新增关键词
func (l *KeywordLogic) CreateKeyword(tenantId string, userId uint, platformId string, request modulereq.CreateKeywordRequest) (any, error) {
	count, err := sqlutil.Count(l.PG.Model(&models.Keyword{}).Scopes(scopes.WithTenant(tenantId)).Where("main_keyword = ? AND user_id = ?", request.MainKeyword, userId), 1)
	if err != nil {
		flog.Error("[mysql] query keyword count failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if count > 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "主关键词已存在")
	}

	if len(request.Topics) > topicMaxPerKeyword {
		return fres.ClientErrResp(fres.StatusClientErr, fmt.Sprintf("单个关键词下最多%d条问题", topicMaxPerKeyword))
	}

	ok, err := tryIncrTopicDailyCount(l.Svc.Redis, l.Ctx, userId, len(request.Topics))
	if err != nil {
		flog.Error("[redis] incr topic daily count failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if !ok {
		return fres.ClientErrResp(fres.StatusClientErr, fmt.Sprintf("今日生成问题数量已达上限%d条", topicMaxPerUserDay))
	}

	keyword := models.Keyword{
		TenantID:       tenantId,
		UserID:         userId,
		UserPlatformID: platformId,
		MainKeyword:    request.MainKeyword,
		BrandName:      request.BrandName,
		QuestionCount:  len(request.Topics),
		Status:         0,
	}

	if err = l.PG.Create(&keyword).Error; err != nil {
		flog.Error("create keyword failed", zap.Error(err))
		rollbackTopicDailyCount(l.Svc.Redis, l.Ctx, userId, len(request.Topics))
		return fres.InternalErrResp(fres.StatusInternalErr, "新增失败")
	}

	topics := make([]models.Topics, 0, len(request.Topics))
	for _, content := range request.Topics {
		topics = append(topics, models.Topics{
			TenantID:  tenantId,
			UserID:    userId,
			KeywordId: keyword.ID,
			Content:   content,
			Source:    1,
		})
	}

	if err = l.PG.Create(&topics).Error; err != nil {
		flog.Error("create topics failed", zap.Error(err))
		rollbackTopicDailyCount(l.Svc.Redis, l.Ctx, userId, len(request.Topics))
		return fres.InternalErrResp(fres.StatusInternalErr, "新增失败")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "新增成功",
		Result: keyword,
	}, nil
}

// EditKeyword 编辑关键词
func (l *KeywordLogic) EditKeyword(tenantId string, userId uint, id uint, request modulereq.EditKeywordRequest) (any, error) {
	count, err := sqlutil.Count(l.PG.Model(&models.Keyword{}).Scopes(scopes.WithTenant(tenantId)).Where("main_keyword = ? AND user_id = ? AND id <> ?", request.MainKeyword, userId, id), 1)
	if err != nil {
		flog.Error("query keyword count failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if count > 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "主关键词已存在")
	}

	result := l.PG.Model(&models.Keyword{}).Scopes(scopes.WithTenant(tenantId)).Where("id = ? AND user_id = ?", id, userId).Updates(map[string]interface{}{
		"main_keyword": request.MainKeyword,
		"brand_name":   request.BrandName,
	})
	if result.Error != nil {
		flog.Error("update "+dbtable.Postgres(models.Keyword{}.TableName())+" failed", zap.Error(result.Error))
		return fres.InternalErrResp(fres.StatusInternalErr, "编辑失败")
	}
	if result.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "关键词不存在")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "编辑成功",
	}, nil
}

// UpdateKeywordStatus 修改关键词状态
func (l *KeywordLogic) UpdateKeywordStatus(tenantId string, userId uint, id uint, request modulereq.UpdateKeywordStatusRequest) (any, error) {
	result := l.PG.Model(&models.Keyword{}).Scopes(scopes.WithTenant(tenantId)).Where("id = ? AND user_id = ?", id, userId).Update("status", request.Status)
	if result.Error != nil {
		flog.Error("update "+dbtable.Postgres(models.Keyword{}.TableName())+" status failed", zap.Error(result.Error))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if result.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "关键词不存在")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}

// GetKeyword 获取关键词详情
func (l *KeywordLogic) GetKeyword(tenantId string, userId uint, id uint) (any, error) {
	var row map[string]interface{}
	tx, err := fit.HandleGormQueryErrorFromTx(l.PG.Model(&models.Keyword{}).Scopes(scopes.WithTenant(tenantId)).First(&row, "id = ? AND user_id = ?", id, userId))
	if err != nil {
		flog.Error("query keyword detail failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "关键词不存在")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: row,
	}, nil
}

// DeleteKeyword 删除关键词（数据库级联删除关联选题）
func (l *KeywordLogic) DeleteKeyword(tenantId string, userId uint, id uint) (any, error) {
	count, err := sqlutil.Count(l.PG.Model(&models.Keyword{}).Scopes(scopes.WithTenant(tenantId)).Where("id = ? AND user_id = ?", id, userId), 1)
	if err != nil {
		flog.Error("query keyword count failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if count == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "关键词不存在")
	}

	if err = l.PG.Unscoped().Scopes(scopes.WithTenant(tenantId)).Delete(&models.Keyword{}, "id = ? AND user_id = ?", id, userId).Error; err != nil {
		flog.Error("delete keyword failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "删除失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "删除成功",
	}, nil
}

// KeywordOptions 关键词选项（前端选择器用，返回 id、label 和选题数量，不分页）
func (l *KeywordLogic) KeywordOptions(tenantId string, userId uint) (any, error) {
	selectSQL := fmt.Sprintf("id,brand_name,question_count, main_keyword AS label, (SELECT COUNT(*) FROM %s t WHERE t.keyword_id = "+dbtable.Postgres(models.Keyword{}.TableName())+".id AND t.deleted_at IS NULL) AS topic_count", dbtable.Postgres(models.Topics{}.TableName()))
	var options []map[string]interface{}
	if err := fit.HandleGormQueryError(l.PG.Model(&models.Keyword{}).Scopes(scopes.WithTenant(tenantId)).Where("user_id = ?", userId).Select(selectSQL).Order("id DESC").Find(&options).Error); err != nil {
		flog.Error("query keyword options failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: options,
	}, nil
}

// KeywordList 查询关键词列表
func (l *KeywordLogic) KeywordList(tenantId string, userId uint, request modulereq.QueryKeywordListRequest) (any, error) {
	buildQuery := func() *gorm.DB {
		q := l.PG.Model(&models.Keyword{}).Scopes(scopes.WithTenant(tenantId)).Where("user_id = ?", userId)
		if request.MainKeyword != "" {
			q = q.Where("main_keyword ILIKE ?", "%"+request.MainKeyword+"%")
		}
		if request.Status != nil {
			q = q.Where("status = ?", *request.Status)
		}
		return q
	}

	result := fit.H{
		"rows": []map[string]interface{}{},
	}

	var total int64
	if err := fit.HandleGormQueryError(buildQuery().Count(&total).Error); err != nil {
		flog.Error("count keyword failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	result["total"] = total

	var rows []map[string]interface{}
	err := fit.HandleGormQueryError(buildQuery().Order("id DESC").Offset(request.Offset()).Limit(request.PageSize).Find(&rows).Error)
	if err != nil {
		flog.Error("query keyword list failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if rows == nil {
		rows = []map[string]interface{}{}
	}
	result["rows"] = rows

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: result,
	}, nil
}
