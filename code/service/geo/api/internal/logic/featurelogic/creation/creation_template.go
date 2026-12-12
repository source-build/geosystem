package creation

import (
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
	modulereq "sourcebuild.cn/code/microservices/geo/api/internal/types/featurereq/creation"
	"sourcebuild.cn/code/microservices/geo/models"
	"sourcebuild.cn/code/microservices/internal/dbtable"
	"sourcebuild.cn/code/microservices/internal/scopes"
)

type CreationTemplateLogic struct {
	PG       *gorm.DB
	Svc      *svc.ServiceContext
	TenantId string
	UserId   uint
}

// CreateCreationTemplate 新增创作模板
func (l *CreationTemplateLogic) CreateCreationTemplate(request modulereq.CreateCreationTemplateRequest) (any, error) {
	template := models.CreationTemplate{
		TenantID: l.TenantId,
		UserID:   l.UserId,
		Name:     request.Name,
		Type:     request.Type,
		Content:  request.Content,
	}

	if err := l.PG.Create(&template).Error; err != nil {
		flog.Error("create creation_template failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "新增失败")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "新增成功",
		Result: template,
	}, nil
}

// EditCreationTemplate 编辑创作模板
func (l *CreationTemplateLogic) EditCreationTemplate(id uint, request modulereq.EditCreationTemplateRequest) (any, error) {
	result := l.PG.Model(&models.CreationTemplate{}).Scopes(scopes.WithTenant(l.TenantId)).Where("id = ? AND user_id = ?", id, l.UserId).Updates(map[string]interface{}{
		"name":    request.Name,
		"type":    request.Type,
		"content": request.Content,
	})
	if result.Error != nil {
		flog.Error("update "+dbtable.Postgres(models.CreationTemplate{}.TableName())+" failed", zap.Error(result.Error))
		return fres.InternalErrResp(fres.StatusInternalErr, "编辑失败")
	}
	if result.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "模板不存在")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "编辑成功",
	}, nil
}

// DeleteCreationTemplate 删除创作模板
func (l *CreationTemplateLogic) DeleteCreationTemplate(id uint) (any, error) {
	result := l.PG.Unscoped().Scopes(scopes.WithTenant(l.TenantId)).Where("id = ? AND user_id = ?", id, l.UserId).Delete(&models.CreationTemplate{})
	if result.Error != nil {
		flog.Error("delete creation_template failed", zap.Error(result.Error))
		return fres.InternalErrResp(fres.StatusInternalErr, "删除失败")
	}
	if result.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "模板不存在")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "删除成功",
	}, nil
}

// DeleteCreationTemplateBatch 批量删除创作模板
func (l *CreationTemplateLogic) DeleteCreationTemplateBatch(request modulereq.DeleteCreationTemplateBatchRequest) (any, error) {
	result := l.PG.Unscoped().Scopes(scopes.WithTenant(l.TenantId)).Where("id IN (?) AND user_id = ?", request.IDs, l.UserId).Delete(&models.CreationTemplate{})
	if result.Error != nil {
		flog.Error("batch delete creation_template failed", zap.Error(result.Error))
		return fres.InternalErrResp(fres.StatusInternalErr, "删除失败")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "删除成功",
		Result: fit.H{"deleted": result.RowsAffected},
	}, nil
}

// GetCreationTemplate 获取创作模板详情
func (l *CreationTemplateLogic) GetCreationTemplate(id uint) (any, error) {
	var template models.CreationTemplate
	tx, err := fit.HandleGormQueryErrorFromTx(l.PG.Scopes(scopes.WithTenant(l.TenantId)).Where("id = ? AND user_id = ?", id, l.UserId).First(&template))
	if err != nil {
		flog.Error("query creation_template failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "模板不存在")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: template,
	}, nil
}

// CreationTemplateOptions 创作模板选项（前端选择器用，仅返回 id 和 label，不分页）
func (l *CreationTemplateLogic) CreationTemplateOptions() (any, error) {
	var options []map[string]interface{}
	if err := fit.HandleGormQueryError(l.PG.Model(&models.CreationTemplate{}).Scopes(scopes.WithTenant(l.TenantId)).Where("user_id = ?", l.UserId).Select("id, name AS label,type").Order("id DESC").Find(&options).Error); err != nil {
		flog.Error("query creation_template options failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: options,
	}, nil
}

// CreationTemplateList 查询创作模板列表
func (l *CreationTemplateLogic) CreationTemplateList(request modulereq.QueryCreationTemplateListRequest) (any, error) {
	buildQuery := func() *gorm.DB {
		q := l.PG.Model(&models.CreationTemplate{}).Scopes(scopes.WithTenant(l.TenantId)).Where("user_id = ?", l.UserId)
		if request.Type != nil {
			q = q.Where("type = ?", *request.Type)
		}
		if request.Name != "" {
			q = q.Where("name ILIKE ?", "%"+request.Name+"%")
		}
		return q
	}

	var total int64
	if err := fit.HandleGormQueryError(buildQuery().Count(&total).Error); err != nil {
		flog.Error("count creation_template failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	var rows []models.CreationTemplate
	if err := fit.HandleGormQueryError(buildQuery().Order("id DESC").Offset(request.Offset()).Limit(request.PageSize).Find(&rows).Error); err != nil {
		flog.Error("query creation_template list failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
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
