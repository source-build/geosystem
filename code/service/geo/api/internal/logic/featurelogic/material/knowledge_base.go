package material

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"gorm.io/gorm"
	materialreq "sourcebuild.cn/code/microservices/geo/api/internal/types/featurereq/material"
	"sourcebuild.cn/code/microservices/geo/internal/knowledgemodules"
	"sourcebuild.cn/code/microservices/geo/models"
	"sourcebuild.cn/code/microservices/internal/scopes"
)

// KnowledgeBaseLogic 企业知识库图文模块管理。
type KnowledgeBaseLogic struct {
	PG  *gorm.DB        // 请求上下文中的 PostgreSQL 连接。
	Ctx context.Context // 企业云空间 RPC 请求上下文。
}

// CreateKnowledgeBase 新建模块化企业知识库。
func (l *KnowledgeBaseLogic) CreateKnowledgeBase(tenantId string, userId uint, request materialreq.CreateKnowledgeBaseRequest) (any, error) {
	name := strings.TrimSpace(request.Name)
	if name == "" || request.Modules == nil {
		return fres.ClientErrResp(fres.StatusClientErr, "请填写知识库名称并提交模块列表")
	}
	modules, err := knowledgemodules.Normalize(*request.Modules)
	if err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, err.Error())
	}
	if resp, err := l.publishKnowledgeModuleImages(tenantId, userId, modules); resp != nil || err != nil {
		return resp, err
	}
	raw, err := json.Marshal(modules)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "保存知识库模块失败", err)
	}
	encoded := string(raw)
	kb := models.KnowledgeBase{
		TenantID: tenantId, UserID: userId, Name: name,
		CompanyName: strings.TrimSpace(request.CompanyName), BrandName: strings.TrimSpace(request.BrandName),
		BrandKeywords: strings.Join(request.BrandKeywords, ","), Modules: &encoded,
		CreationDirections: strings.Join(knowledgemodules.NormalizeWritingOptions(request.CreationDirections), ","),
		CopywritingTypes:   strings.Join(knowledgemodules.NormalizeWritingOptions(request.CopywritingTypes), ","),
	}
	if err := l.PG.Create(&kb).Error; err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "新增知识库失败", err)
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "新增成功", Result: fit.H{"id": kb.ID}}, nil
}

func (l *KnowledgeBaseLogic) ownedKnowledgeBases(tenantId string, userId uint) *gorm.DB {
	return l.PG.Model(&models.KnowledgeBase{}).Scopes(scopes.WithTenant(tenantId)).Where("user_id = ?", userId)
}

// KnowledgeBaseOptions 返回当前用户的知识库选项。
func (l *KnowledgeBaseLogic) KnowledgeBaseOptions(tenantId string, userId uint) (any, error) {
	options := make([]map[string]any, 0)
	if err := l.ownedKnowledgeBases(tenantId, userId).Select("id, name AS label").Order("id DESC").Find(&options).Error; err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询知识库选项失败", err)
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: options}, nil
}

// KnowledgeBaseList 按名称和品牌资料分页查询，不返回正文和图片引用。
func (l *KnowledgeBaseLogic) KnowledgeBaseList(tenantId string, userId uint, request materialreq.QueryKnowledgeBaseListRequest) (any, error) {
	query := func() *gorm.DB {
		q := l.ownedKnowledgeBases(tenantId, userId)
		if keyword := strings.TrimSpace(request.Keyword); keyword != "" {
			like := "%" + keyword + "%"
			q = q.Where("(name ILIKE ? OR brand_name ILIKE ? OR company_name ILIKE ? OR brand_keywords ILIKE ?)", like, like, like, like)
		}
		return q
	}
	var total int64
	if err := query().Count(&total).Error; err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "统计知识库失败", err)
	}
	rows := make([]map[string]any, 0)
	if err := query().Select(`id, created_at, updated_at, name, company_name, brand_name, brand_keywords,
		referenced_count, referenced_task_count, COALESCE(jsonb_array_length(modules), 0) AS module_count`).
		Order("id DESC").Offset(request.Offset()).Limit(request.PageSize).Find(&rows).Error; err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询知识库列表失败", err)
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: fit.H{"total": total, "rows": rows}}, nil
}

// GetKnowledgeBase 返回知识库及其图文模块。
func (l *KnowledgeBaseLogic) GetKnowledgeBase(tenantId string, userId uint, id uint) (any, error) {
	var kb models.KnowledgeBase
	err := l.ownedKnowledgeBases(tenantId, userId).Select(`id, created_at, updated_at, name, company_name, brand_name, brand_keywords,
		modules, creation_directions, copywriting_types, referenced_count, referenced_task_count`).Where("id = ?", id).Take(&kb).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return fres.ClientErrResp(fres.StatusClientErr, "知识库不存在")
	}
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询知识库详情失败", err)
	}
	result := fit.H{
		"id": kb.ID, "created_at": kb.CreatedAt, "updated_at": kb.UpdatedAt, "name": kb.Name,
		"company_name": kb.CompanyName, "brand_name": kb.BrandName, "brand_keywords": kb.BrandKeywords,

		"creation_directions": kb.CreationDirections, "copywriting_types": kb.CopywritingTypes,
		"referenced_count": kb.ReferencedCount, "referenced_task_count": kb.ReferencedTaskCount,
	}
	modules, err := knowledgemodules.Decode(kb.Modules)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "读取知识库模块失败", err)
	}
	images, err := l.loadKnowledgeModuleImages(tenantId, userId, modules, false)
	if err != nil {
		// 图片服务不可用时仍返回文字及原始图片引用，便于继续查看资料。
		flog.Warn("查询知识库模块图片失败", zap.Uint("knowledge_base_id", id), zap.Error(err))
	}
	for i := range modules {
		for j := range modules[i].Images {
			image := &modules[i].Images[j]
			image.URL = images[image.Key]
		}
	}
	result["modules"] = modules
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: result}, nil
}

// EditKnowledgeBase 更新图文模块及创作偏好。
func (l *KnowledgeBaseLogic) EditKnowledgeBase(tenantId string, userId uint, id uint, request materialreq.EditKnowledgeBaseRequest) (any, error) {
	var kb models.KnowledgeBase
	err := l.ownedKnowledgeBases(tenantId, userId).Select("id").Where("id = ?", id).Take(&kb).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return fres.ClientErrResp(fres.StatusClientErr, "知识库不存在")
	}
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询知识库失败", err)
	}

	updates := make(map[string]any)
	if request.Name != "" {
		name := strings.TrimSpace(request.Name)
		if name == "" {
			return fres.ClientErrResp(fres.StatusClientErr, "知识库名称不能为空")
		}
		updates["name"] = name
	}
	if request.CompanyName != nil {
		updates["company_name"] = strings.TrimSpace(*request.CompanyName)
	}
	if request.BrandName != nil {
		updates["brand_name"] = strings.TrimSpace(*request.BrandName)
	}
	if request.BrandKeywords != nil {
		updates["brand_keywords"] = strings.Join(request.BrandKeywords, ",")
	}
	if request.CreationDirections != nil {
		updates["creation_directions"] = strings.Join(knowledgemodules.NormalizeWritingOptions(request.CreationDirections), ",")
	}
	if request.CopywritingTypes != nil {
		updates["copywriting_types"] = strings.Join(knowledgemodules.NormalizeWritingOptions(request.CopywritingTypes), ",")
	}
	if request.Modules != nil {
		modules, err := knowledgemodules.Normalize(*request.Modules)
		if err != nil {
			return fres.ClientErrResp(fres.StatusClientErr, err.Error())
		}
		if resp, err := l.publishKnowledgeModuleImages(tenantId, userId, modules); resp != nil || err != nil {
			return resp, err
		}
		raw, err := json.Marshal(modules)
		if err != nil {
			return fres.InternalErrResp(fres.StatusInternalErr, "保存知识库模块失败", err)
		}
		updates["modules"] = string(raw)
	}
	if len(updates) == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "无更新字段")
	}
	result := l.ownedKnowledgeBases(tenantId, userId).Where("id = ?", id).Updates(updates)
	if result.Error != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "编辑知识库失败", result.Error)
	}
	if result.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "知识库不存在或已变更")
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "编辑成功"}, nil
}

// DeleteKnowledgeBase 删除未被创作任务占用的知识库。
func (l *KnowledgeBaseLogic) DeleteKnowledgeBase(tenantId string, userId uint, id uint) (any, error) {
	result := l.ownedKnowledgeBases(tenantId, userId).Unscoped().
		Where("id = ? AND referenced_task_count = 0 AND deleted_at IS NULL", id).Delete(&models.KnowledgeBase{})
	if result.Error != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "删除知识库失败", result.Error)
	}
	if result.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "知识库不存在或正在被创作任务使用")
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "删除成功"}, nil
}
