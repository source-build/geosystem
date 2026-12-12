package tenantuserlogic

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"sourcebuild.cn/code/microservices/internal/utils/sqlutil"
	"sourcebuild.cn/code/microservices/sitebuilder/consts/bizcode"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/types/tenantuserreq"
	"sourcebuild.cn/code/microservices/sitebuilder/models"
)

type siteContentError struct {
	message string
	missing bool
}

func (e *siteContentError) Error() string { return e.message }
func contentInvalid(message string) error { return &siteContentError{message: message} }
func contentMissing(message string) error { return &siteContentError{message: message, missing: true} }

func contentResponse(err error, result any) (any, error) {
	if err == nil {
		return fres.ResponseOK{Code: fres.StatusOK, Msg: "操作成功", Result: result}, nil
	}
	var invalid *siteContentError
	if errors.As(err, &invalid) {
		if invalid.missing {
			return fres.ClientErrResp(bizcode.RecordNotFound, invalid.message)
		}
		return fres.ClientErrResp(fres.StatusClientErr, invalid.message)
	}
	return fres.InternalErrResp(fres.StatusInternalErr, "站点内容操作失败", err)
}

func (l *SiteLogic) contentOwned(tx *gorm.DB, model any, projectID uint) *gorm.DB {
	return tx.Model(model).Where("project_id = ? AND tenant_id = ? AND creator_user_id = ?", projectID, l.TenantId, l.UserId)
}

func (l *SiteLogic) lockContentProject(tx *gorm.DB, projectID uint) (*models.SiteProject, error) {
	var project models.SiteProject
	result, err := fit.HandleGormQueryErrorFromTx(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id, dynamic_data").Where("id = ? AND tenant_id = ? AND creator_user_id = ?", projectID, l.TenantId, l.UserId).Take(&project))
	if err != nil {
		return nil, err
	}
	if result.RowsAffected == 0 {
		return nil, contentMissing("站点项目不存在")
	}
	return &project, nil
}

func (l *SiteLogic) contentProject(tx *gorm.DB, projectID uint) error {
	count, err := sqlutil.Count(tx.Model(&models.SiteProject{}).Where("id = ? AND tenant_id = ? AND creator_user_id = ?", projectID, l.TenantId, l.UserId), 1)
	if err = fit.HandleGormQueryError(err); err != nil {
		return err
	}
	if count == 0 {
		return contentMissing("站点项目不存在")
	}
	return nil
}

func contentGroupModel(category bool) any {
	if category {
		return &models.SiteArticleCategory{}
	}
	return &models.SiteCarouselGroup{}
}

// SiteContentGroupList 查询内容分组
func (l *SiteLogic) SiteContentGroupList(projectID uint, category bool, req tenantuserreq.QuerySiteContentRequest) (any, error) {
	if err := l.contentProject(l.PG, projectID); err != nil {
		return contentResponse(err, nil)
	}
	query := l.contentOwned(l.PG, contentGroupModel(category), projectID)
	if req.Name != "" {
		query = query.Where("name ILIKE ?", "%"+req.Name+"%")
	}
	var total int64
	if err := fit.HandleGormQueryError(query.Count(&total).Error); err != nil {
		return contentResponse(err, nil)
	}
	var rows []map[string]any
	if err := fit.HandleGormQueryError(query.Select("id, project_id, name, sort_order, archived, created_at, updated_at").Order("sort_order, id").Offset(req.Offset()).Limit(req.PageSize).Find(&rows).Error); err != nil {
		return contentResponse(err, nil)
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: fit.H{"total": total, "rows": rows}}, nil
}

// SiteContentGroupOptions 查询内容分组选项
func (l *SiteLogic) SiteContentGroupOptions(projectID uint, category bool) (any, error) {
	if err := l.contentProject(l.PG, projectID); err != nil {
		return contentResponse(err, nil)
	}
	var rows []map[string]any
	err := fit.HandleGormQueryError(l.contentOwned(l.PG, contentGroupModel(category), projectID).Select("id, name").Where("archived = false").Order("sort_order, id").Find(&rows).Error)
	if rows == nil {
		rows = []map[string]any{}
	}
	return contentResponse(err, rows)
}

// SaveSiteContentGroup 保存内容分组
func (l *SiteLogic) SaveSiteContentGroup(projectID uint, category bool, req tenantuserreq.SaveSiteContentGroupRequest) (any, error) {
	id := req.ID
	err := l.PG.Transaction(func(tx *gorm.DB) error {
		if _, err := l.lockContentProject(tx, projectID); err != nil {
			return err
		}
		if id != 0 {
			result := l.contentOwned(tx, contentGroupModel(category), projectID).Where("id = ? AND archived = false", id).Updates(map[string]any{"name": req.Name, "sort_order": req.SortOrder})
			if err := fit.HandleGormQueryError(result.Error); err != nil {
				return err
			}
			if result.RowsAffected != 1 {
				return contentMissing("内容分组不存在或已停用")
			}
			return nil
		}
		if category {
			row := models.SiteArticleCategory{ProjectID: projectID, TenantID: l.TenantId, CreatorUserID: l.UserId, Name: req.Name, SortOrder: req.SortOrder}
			if err := fit.HandleGormQueryError(tx.Create(&row).Error); err != nil {
				return err
			}
			id = row.ID
		} else {
			row := models.SiteCarouselGroup{ProjectID: projectID, TenantID: l.TenantId, CreatorUserID: l.UserId, Name: req.Name, SortOrder: req.SortOrder}
			if err := fit.HandleGormQueryError(tx.Create(&row).Error); err != nil {
				return err
			}
			id = row.ID
		}
		return nil
	})
	return contentResponse(err, fit.H{"id": id})
}

func contentReferences(data string, field string, id uint) (bool, error) {
	if data == "" || data == "{}" {
		return false, nil
	}
	var document struct {
		DynamicData json.RawMessage `json:"dynamic_data"`
		Pages       []struct {
			Modules []struct {
				Config map[string]json.RawMessage `json:"config"`
			} `json:"modules"`
		} `json:"pages"`
	}
	if err := json.Unmarshal([]byte(data), &document); err != nil {
		return false, fmt.Errorf("读取动态配置失败: %w", err)
	}
	if len(document.DynamicData) > 0 {
		var dynamic struct {
			Pages []struct {
				Modules []struct {
					Config map[string]json.RawMessage `json:"config"`
				} `json:"modules"`
			} `json:"pages"`
		}
		if err := json.Unmarshal(document.DynamicData, &dynamic); err != nil {
			return false, err
		}
		for _, page := range dynamic.Pages {
			for _, module := range page.Modules {
				if raw, ok := module.Config[field]; ok {
					var reference uint
					if err := json.Unmarshal(raw, &reference); err != nil {
						return false, err
					}
					if reference == id {
						return true, nil
					}
				}
			}
		}
		return false, nil
	}
	for _, page := range document.Pages {
		for _, module := range page.Modules {
			if raw, ok := module.Config[field]; ok {
				var reference uint
				if err := json.Unmarshal(raw, &reference); err != nil {
					return false, err
				}
				if reference == id {
					return true, nil
				}
			}
		}
	}
	return false, nil
}

// ArchiveSiteContentGroup 停用内容分组
func (l *SiteLogic) ArchiveSiteContentGroup(id uint, category bool) (any, error) {
	var group struct {
		ID        uint
		ProjectID uint
	}
	if err := fit.HandleGormQueryError(l.PG.Model(contentGroupModel(category)).Select("id, project_id").Where("id = ? AND tenant_id = ? AND creator_user_id = ?", id, l.TenantId, l.UserId).Take(&group).Error); err != nil {
		return contentResponse(err, nil)
	}
	if group.ID == 0 {
		return contentResponse(contentMissing("内容分组不存在"), nil)
	}
	err := l.PG.Transaction(func(tx *gorm.DB) error {
		project, err := l.lockContentProject(tx, group.ProjectID)
		if err != nil {
			return err
		}
		field := "carousel_group_id"
		if category {
			field = "category_id"
		}
		referenced, err := contentReferences(project.DynamicData, field, id)
		if err != nil {
			return err
		}
		if referenced {
			return contentInvalid("项目动态草稿仍引用该分组，请先解除绑定")
		}
		var revisions []map[string]any
		if err := fit.HandleGormQueryError(tx.Unscoped().Model(&models.SiteRevision{}).Select("dynamic_data").Where("project_id = ?", group.ProjectID).Find(&revisions).Error); err != nil {
			return err
		}
		for _, row := range revisions {
			data := contentJSONText(row["dynamic_data"])
			if used, err := contentReferences(data, field, id); err != nil {
				return err
			} else if used {
				return contentInvalid("历史版本或优化基线仍引用该分组，不能停用")
			}
		}
		var builds []map[string]any
		if err := fit.HandleGormQueryError(tx.Model(&models.SiteBuild{}).Select("input_snapshot").Where("project_id = ? AND status NOT IN ?", group.ProjectID, []string{"completed", "failed", "cancelled"}).Find(&builds).Error); err != nil {
			return err
		}
		for _, row := range builds {
			if used, err := contentReferences(contentJSONText(row["input_snapshot"]), field, id); err != nil {
				return err
			} else if used {
				return contentInvalid("在途构建仍引用该分组，不能停用")
			}
		}
		if category {
			count, err := sqlutil.Count(l.contentOwned(tx, &models.SiteArticle{}, group.ProjectID).Where("category_id = ? OR (published_snapshot->>'category_id')::bigint = ?", id, id), 1)
			if err = fit.HandleGormQueryError(err); err != nil {
				return err
			}
			if count > 0 {
				return contentInvalid("分类仍有草稿或已发布文章，不能停用")
			}
		} else {
			count, err := sqlutil.Count(l.contentOwned(tx, &models.SiteCarouselItem{}, group.ProjectID).Where("group_id = ? AND media_state <> 'idle'", id), 1)
			if err = fit.HandleGormQueryError(err); err != nil {
				return err
			}
			if count > 0 {
				return contentInvalid("轮播素材仍在处理中，不能停用")
			}
		}
		result := l.contentOwned(tx, contentGroupModel(category), group.ProjectID).Where("id = ?", id).Update("archived", true)
		if err := fit.HandleGormQueryError(result.Error); err != nil {
			return err
		}
		if result.RowsAffected != 1 {
			return contentMissing("内容分组不存在")
		}
		return nil
	})
	return contentResponse(err, nil)
}

func contentJSONText(value any) string {
	switch x := value.(type) {
	case string:
		return x
	case []byte:
		return string(x)
	case nil:
		return "{}"
	default:
		b, _ := json.Marshal(value)
		return string(b)
	}
}

func validContentLink(value string) bool {
	if value == "" {
		return true
	}
	if strings.ContainsAny(value, "\\\r\n\t") {
		return false
	}
	u, err := url.Parse(value)
	if err != nil || u.User != nil {
		return false
	}
	if strings.HasPrefix(value, "/") {
		return !strings.HasPrefix(value, "//") && u.Host == "" && u.Scheme == ""
	}
	return (u.Scheme == "https" || u.Scheme == "http") && u.Hostname() != ""
}
