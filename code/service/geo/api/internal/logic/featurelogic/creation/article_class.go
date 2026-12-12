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

type ArticleClassLogic struct {
	PG       *gorm.DB
	Svc      *svc.ServiceContext
	TenantId string
	UserId   uint
}

// CreateArticleClass 新增文章分类
func (l *ArticleClassLogic) CreateArticleClass(request modulereq.CreateArticleClassRequest) (any, error) {
	articleClass := models.ArticleClass{
		TenantID:       l.TenantId,
		UserID:         l.UserId,
		Name:           request.Name,
		RemainingCount: -1,
	}

	if err := l.PG.Create(&articleClass).Error; err != nil {
		flog.Error("create article_class failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "新增失败")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "新增成功",
		Result: articleClass,
	}, nil
}

// EditArticleClass 编辑文章分类
func (l *ArticleClassLogic) EditArticleClass(id uint, request modulereq.EditArticleClassRequest) (any, error) {
	result := l.PG.Model(&models.ArticleClass{}).Scopes(scopes.WithTenant(l.TenantId)).Where("id = ? AND user_id = ?", id, l.UserId).Update("name", request.Name)
	if result.Error != nil {
		flog.Error("update "+dbtable.Postgres(models.ArticleClass{}.TableName())+" failed", zap.Error(result.Error))
		return fres.InternalErrResp(fres.StatusInternalErr, "编辑失败")
	}
	if result.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "分类不存在")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "编辑成功",
	}, nil
}

// DeleteArticleClass 删除文章分类
func (l *ArticleClassLogic) DeleteArticleClass(id uint) (any, error) {
	result := l.PG.Unscoped().Scopes(scopes.WithTenant(l.TenantId)).Where("id = ? AND user_id = ?", id, l.UserId).Delete(&models.ArticleClass{})
	if result.Error != nil {
		flog.Error("delete article_class failed", zap.Error(result.Error))
		return fres.InternalErrResp(fres.StatusInternalErr, "删除失败")
	}
	if result.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "分类不存在")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "删除成功",
	}, nil
}

// GetArticleClass 获取文章分类详情
func (l *ArticleClassLogic) GetArticleClass(id uint) (any, error) {
	var articleClass models.ArticleClass
	tx, err := fit.HandleGormQueryErrorFromTx(l.PG.Scopes(scopes.WithTenant(l.TenantId)).Where("id = ? AND user_id = ?", id, l.UserId).First(&articleClass))
	if err != nil {
		flog.Error("query article_class failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "分类不存在")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: articleClass,
	}, nil
}

// ArticleClassOptions 文章分类选项（前端选择器用，仅返回 id 和 label，不分页）
func (l *ArticleClassLogic) ArticleClassOptions() (any, error) {
	var options []map[string]interface{}
	if err := fit.HandleGormQueryError(l.PG.Model(&models.ArticleClass{}).Scopes(scopes.WithTenant(l.TenantId)).Where("user_id = ?", l.UserId).Select("id, name AS label").Order("id DESC").Find(&options).Error); err != nil {
		flog.Error("query article_class options failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: options,
	}, nil
}

// ArticleClassList 查询文章分类列表
func (l *ArticleClassLogic) ArticleClassList(request modulereq.QueryArticleClassListRequest) (any, error) {
	buildQuery := func() *gorm.DB {
		q := l.PG.Model(&models.ArticleClass{}).Scopes(scopes.WithTenant(l.TenantId)).Where("user_id = ?", l.UserId)
		if request.Name != "" {
			q = q.Where("name ILIKE ?", "%"+request.Name+"%")
		}
		return q
	}

	var total int64
	if err := fit.HandleGormQueryError(buildQuery().Count(&total).Error); err != nil {
		flog.Error("count article_class failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	var rows []models.ArticleClass
	if err := fit.HandleGormQueryError(buildQuery().Order("id DESC").Offset(request.Offset()).Limit(request.PageSize).Find(&rows).Error); err != nil {
		flog.Error("query article_class list failed", zap.Error(err))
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
