package creation

import (
	"context"
	"fmt"
	"sourcebuild.cn/code/microservices/internal/dbtable"
	"strings"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"github.com/source-build/go-fit/frpc"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
	modulereq "sourcebuild.cn/code/microservices/geo/api/internal/types/featurereq/creation"
	"sourcebuild.cn/code/microservices/geo/models"
	"sourcebuild.cn/code/microservices/internal/pb/userpb"
	"sourcebuild.cn/code/microservices/internal/scopes"
)

type ArticleLogic struct {
	PG       *gorm.DB
	Svc      *svc.ServiceContext
	TenantId string
	UserId   uint
}

func (l *ArticleLogic) validateArticleImageKeys(storageKeys []string) (any, error) {
	keys := make([]string, 0, len(storageKeys))
	seen := make(map[string]struct{}, len(storageKeys))
	for _, storageKey := range storageKeys {
		storageKey = strings.TrimSpace(storageKey)
		if storageKey == "" {
			return fres.ClientErrResp(fres.StatusClientErr, "图片不能为空")
		}
		if _, ok := seen[storageKey]; ok {
			return fres.ClientErrResp(fres.StatusClientErr, "图片不能重复")
		}
		seen[storageKey] = struct{}{}
		keys = append(keys, storageKey)
	}
	if len(keys) == 0 {
		return nil, nil
	}

	conn, err := frpc.NewClient("user")
	if err != nil {
		flog.Error("[rpc] 连接用户服务失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "用户服务离线")
	}
	defer conn.Close()

	ctx := context.Background()
	if l.PG != nil && l.PG.Statement != nil && l.PG.Statement.Context != nil {
		ctx = l.PG.Statement.Context
	}
	filesResp, err := userpb.NewCloudFolderClient(conn).GetCloudFilesByKeys(ctx, &userpb.GetCloudFilesByKeysRequest{
		UserId:      uint64(l.UserId),
		TenantId:    l.TenantId,
		StorageKeys: keys,
		RewriteACL:  true,
	})
	if err != nil {
		flog.Error("[rpc] 校验文章图片失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "校验图片失败")
	}
	if filesResp == nil || filesResp.Code != fres.StatusOK || len(filesResp.Files) != len(keys) {
		return fres.ClientErrResp(fres.StatusClientErr, "部分图片不存在或无权访问")
	}
	return nil, nil
}

// CreateArticle 新增文章（手动创作）
func (l *ArticleLogic) CreateArticle(req modulereq.CreateArticleRequest) (any, error) {
	var keyword models.Keyword
	keywordTx, err := fit.HandleGormQueryErrorFromTx(l.PG.Scopes(scopes.WithTenant(l.TenantId)).Select("id,main_keyword").Where("id = ? AND user_id = ?", req.KeywordID, l.UserId).First(&keyword))
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}
	if keywordTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "关键词不存在")
	}
	if resp, err := l.validateArticleImageKeys(req.ImageKeys); resp != nil || err != nil {
		return resp, err
	}

	var topicID uint
	var topic models.Topics
	topicTx, _ := fit.HandleGormQueryErrorFromTx(l.PG.Scopes(scopes.WithTenant(l.TenantId)).Select("id").Where("user_id = ? AND keyword_id = ? AND content = ?", l.UserId, req.KeywordID, req.Title).First(&topic))
	if topicTx != nil && topicTx.RowsAffected > 0 {
		topicID = topic.ID
	}

	article := models.Article{
		TenantID:       l.TenantId,
		UserID:         l.UserId,
		Title:          req.Title,
		OriginalTitle:  req.Title,
		Content:        req.Content,
		ArticleClassID: req.ArticleClassID,
		KeywordText:    keyword.MainKeyword,
		KeywordRefID:   keyword.ID,
		BrandKeywords:  req.BrandKeywords,
		TopicID:        topicID,
		Source:         1,
		ImageoverURLs:  "[]",
	}

	if err := l.PG.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&article).Error; err != nil {
			return err
		}
		if article.TopicID == 0 {
			return nil
		}
		return tx.Model(&models.Topics{}).
			Scopes(scopes.WithTenant(l.TenantId)).
			Where("id = ? AND user_id = ?", article.TopicID, l.UserId).
			Update("status", 1).Error
	}); err != nil {
		flog.Error("create article failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "新增失败")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "新增成功",
		Result: article,
	}, nil
}

// EditArticle 编辑文章
func (l *ArticleLogic) EditArticle(id uint, req modulereq.EditArticleRequest) (any, error) {
	var keyword models.Keyword
	keywordTx, err := fit.HandleGormQueryErrorFromTx(l.PG.Scopes(scopes.WithTenant(l.TenantId)).Select("id,main_keyword").Where("id = ? AND user_id = ?", req.KeywordID, l.UserId).First(&keyword))
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}
	if keywordTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "关键词不存在")
	}
	if resp, err := l.validateArticleImageKeys(req.ImageKeys); resp != nil || err != nil {
		return resp, err
	}

	var topicID uint
	var topic models.Topics
	topicTx, _ := fit.HandleGormQueryErrorFromTx(l.PG.Scopes(scopes.WithTenant(l.TenantId)).Select("id").Where("user_id = ? AND keyword_id = ? AND content = ?", l.UserId, req.KeywordID, req.Title).First(&topic))
	if topicTx != nil && topicTx.RowsAffected > 0 {
		topicID = topic.ID
	}

	articleExists := false
	if err = l.PG.Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&models.Article{}).
			Scopes(scopes.WithTenant(l.TenantId)).
			Where("id = ? AND user_id = ?", id, l.UserId).
			Updates(map[string]interface{}{
				"title":            req.Title,
				"content":          req.Content,
				"article_class_id": req.ArticleClassID,
				"keyword_text":     keyword.MainKeyword,
				"keyword_ref_id":   keyword.ID,
				"brand_keywords":   req.BrandKeywords,
				"topic_id":         topicID,
			})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return nil
		}
		articleExists = true
		if topicID == 0 {
			return nil
		}
		return tx.Model(&models.Topics{}).
			Scopes(scopes.WithTenant(l.TenantId)).
			Where("id = ? AND user_id = ?", topicID, l.UserId).
			Update("status", 1).Error
	}); err != nil {
		flog.Error("update "+dbtable.Postgres(models.Article{}.TableName())+" failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "编辑失败")
	}
	if !articleExists {
		return fres.ClientErrResp(fres.StatusClientErr, "文章不存在")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "编辑成功",
	}, nil
}

// DeleteArticle 删除文章（硬删除）
func (l *ArticleLogic) DeleteArticle(id uint) (any, error) {
	result := l.PG.Unscoped().Scopes(scopes.WithTenant(l.TenantId)).Where("id = ? AND user_id = ?", id, l.UserId).Delete(&models.Article{})
	if result.Error != nil {
		flog.Error("delete article failed", zap.Error(result.Error))
		return fres.InternalErrResp(fres.StatusInternalErr, "删除失败")
	}
	if result.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "文章不存在")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "删除成功",
	}, nil
}

// GetArticle 获取文章详情
func (l *ArticleLogic) GetArticle(id uint) (any, error) {
	var article models.Article
	tx, err := fit.HandleGormQueryErrorFromTx(l.PG.Scopes(scopes.WithTenant(l.TenantId)).Where("id = ? AND user_id = ?", id, l.UserId).First(&article))
	if err != nil {
		flog.Error("query article failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "文章不存在")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: article,
	}, nil
}

// ArticleList 查询文章列表（联查分类名称）
func (l *ArticleLogic) ArticleList(req modulereq.QueryArticleListRequest) (any, error) {
	buildQuery := func() *gorm.DB {
		q := l.PG.Model(&models.Article{}).Scopes(scopes.WithTenant(l.TenantId)).Where("user_id = ?", l.UserId)
		if req.Title != "" {
			q = q.Where("title ILIKE ?", "%"+req.Title+"%")
		}
		if req.ArticleClassID != nil {
			q = q.Where("article_class_id = ?", *req.ArticleClassID)
		}
		if req.Source != nil {
			q = q.Where("source = ?", *req.Source)
		}
		if req.TaskID != nil {
			q = q.Where("task_id = ?", *req.TaskID)
		}
		return q
	}

	var total int64
	if err := fit.HandleGormQueryError(buildQuery().Count(&total).Error); err != nil {
		flog.Error("count article failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	var rows []models.Article
	if err := fit.HandleGormQueryError(buildQuery().
		Select(fmt.Sprintf("id, created_at, updated_at, tenant_id, user_id, task_id, title, original_title, topic_id, tokens, article_class_id, keyword_text, keyword_ref_id, brand_keywords, kb_id, title_rewritten, source,imageover_urls,total_submission_count, (SELECT name FROM %s WHERE id = "+dbtable.Postgres(models.Article{}.TableName())+".article_class_id) AS article_class_name, (SELECT name FROM %s WHERE id = "+dbtable.Postgres(models.Article{}.TableName())+".task_id) AS task_name", dbtable.Postgres(models.ArticleClass{}.TableName()), dbtable.Postgres(models.CreationTask{}.TableName()))).
		Order("id DESC").Offset(req.Offset()).Limit(req.PageSize).Find(&rows).Error); err != nil {
		flog.Error("query article list failed", zap.Error(err))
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
