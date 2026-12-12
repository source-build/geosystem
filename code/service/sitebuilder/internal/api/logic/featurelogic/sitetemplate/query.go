package sitetemplate

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"github.com/source-build/go-fit/frpc"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/pb/userpb"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/templatemedia"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/types/featurereq"
	"sourcebuild.cn/code/microservices/sitebuilder/models"
)

func publicQuery(tx *gorm.DB) *gorm.DB {
	table, assets := strconv.Quote(models.SiteTemplate{}.TableName()), strconv.Quote(models.SiteTemplateAsset{}.TableName())
	return tx.Where("status = ? AND review_status = ?", "published", "approved").Where(fmt.Sprintf("EXISTS (SELECT 1 FROM %s a WHERE a.id = %s.cover_asset_id AND a.template_id = %s.id AND a.role = 'cover' AND a.deleted_at IS NULL)", assets, table, table))
}

const templateColumns = "id, creator_user_id, code, name, description, source, site_type, primary_color, visual_style, snapshot, cover_asset_id, status, review_status, review_reason, version, sort, published_at, created_at, updated_at"

// List 查询模板列表
func (l *TemplateLogic) List(req featurereq.QuerySiteTemplateRequest, scope string) (any, error) {
	table := strconv.Quote(models.SiteTemplate{}.TableName())
	reactions := strconv.Quote(models.SiteTemplateReaction{}.TableName())
	query := l.PG.Model(&models.SiteTemplate{})
	switch scope {
	case "mine":
		query = query.Where("tenant_id = ? AND creator_user_id = ? AND source = ?", l.TenantId, l.UserId, "user")
	case "favorites":
		query = query.Unscoped().Where(fmt.Sprintf("EXISTS (SELECT 1 FROM %s r WHERE r.template_id = %s.id AND r.user_id = ? AND r.kind = ?)", reactions, table), l.UserId, "favorite")
	case "admin":
		if !l.Admin {
			return responseError(errMissing)
		}
	default:
		query = publicQuery(query)
	}
	if req.Name != "" {
		query = query.Where("name ILIKE ?", "%"+req.Name+"%")
	}
	if req.SiteType != "" {
		query = query.Where("site_type = ?", req.SiteType)
	}
	if req.Source != "" {
		query = query.Where("source = ?", req.Source)
	}
	var total int64
	if err := fit.HandleGormQueryError(query.Count(&total).Error); err != nil {
		return responseError(err)
	}
	var rows []map[string]any
	columns := templateColumns + ", tenant_id, deleted_at"
	if err := fit.HandleGormQueryError(query.Select(columns).Order("sort DESC, published_at DESC NULLS LAST, id DESC").Offset(req.Offset()).Limit(req.PageSize).Find(&rows).Error); err != nil {
		return responseError(err)
	}
	if rows == nil {
		rows = []map[string]any{}
	}
	if err := l.decorate(rows, scope == "favorites"); err != nil {
		return responseError(err)
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: fit.H{"total": total, "rows": rows}}, nil
}

// Detail 获取模板详情
func (l *TemplateLogic) Detail(id uint) (any, error) {
	template, err := l.load(l.PG, id, false)
	if err != nil {
		return responseError(err)
	}
	if !isPublic(template) && !l.Admin && !l.owned(template) {
		return responseError(errMissing)
	}
	rows := []map[string]any{{"id": template.ID, "creator_user_id": template.CreatorUserID, "tenant_id": template.TenantID, "code": template.Code, "name": template.Name, "description": template.Description, "source": template.Source, "site_type": template.SiteType, "primary_color": template.PrimaryColor, "visual_style": template.VisualStyle, "snapshot": template.Snapshot, "status": template.Status, "review_status": template.ReviewStatus, "review_reason": template.ReviewReason, "version": template.Version, "published_at": template.PublishedAt, "cover_asset_id": uint(0), "created_at": template.CreatedAt, "updated_at": template.UpdatedAt}}
	if template.CoverAssetID != nil {
		rows[0]["cover_asset_id"] = *template.CoverAssetID
	}
	if l.Admin || l.owned(template) {
		rows[0]["source_project_id"] = template.SourceProjectID
	}
	if err := l.decorate(rows, false); err != nil {
		return responseError(err)
	}
	if rows[0]["available"] != true && !l.Admin && !l.owned(template) {
		return responseError(errMissing)
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: rows[0]}, nil
}

func numericID(value any) uint {
	switch id := value.(type) {
	case uint:
		return id
	case *uint:
		if id != nil {
			return *id
		}
		return 0
	}
	var id uint
	_, _ = fmt.Sscan(fmt.Sprint(value), &id)
	return id
}

func rawJSON(value any) []byte {
	switch data := value.(type) {
	case string:
		return []byte(data)
	case []byte:
		return data
	default:
		encoded, _ := json.Marshal(value)
		return encoded
	}
}

func (l *TemplateLogic) decorate(rows []map[string]any, includeUnavailable bool) error {
	if len(rows) == 0 {
		return nil
	}
	ids := make([]uint, 0, len(rows))
	authors := map[uint]bool{}
	for _, row := range rows {
		ids = append(ids, numericID(row["id"]))
		authors[numericID(row["creator_user_id"])] = true
	}
	var counts []map[string]any
	if err := fit.HandleGormQueryError(l.PG.Model(&models.SiteTemplateReaction{}).Select("template_id, COUNT(*) FILTER (WHERE kind = 'like') AS like_count, COUNT(*) FILTER (WHERE kind = 'favorite') AS favorite_count, COUNT(*) FILTER (WHERE kind = 'like' AND user_id = ?) > 0 AS liked, COUNT(*) FILTER (WHERE kind = 'favorite' AND user_id = ?) > 0 AS favorited", l.UserId, l.UserId).Where("template_id IN ?", ids).Group("template_id").Find(&counts).Error); err != nil {
		return err
	}
	countMap := map[uint]map[string]any{}
	for _, count := range counts {
		countMap[numericID(count["template_id"])] = count
	}
	var assets []map[string]any
	assetTable, templateTable := strconv.Quote(models.SiteTemplateAsset{}.TableName()), strconv.Quote(models.SiteTemplate{}.TableName())
	if err := fit.HandleGormQueryError(l.PG.Model(&models.SiteTemplateAsset{}).Select(assetTable+".id, "+assetTable+".template_id, "+assetTable+".role, "+assetTable+".storage_key").Joins(fmt.Sprintf("JOIN %s t ON t.id = %s.template_id AND t.deleted_at IS NULL", templateTable, assetTable)).Where(assetTable+".template_id IN ?", ids).Order(assetTable + ".role ASC, " + assetTable + ".sort ASC, " + assetTable + ".id ASC").Find(&assets).Error); err != nil {
		return err
	}
	assetMap := map[uint][]map[string]any{}
	for _, asset := range assets {
		id := numericID(asset["template_id"])
		assetMap[id] = append(assetMap[id], asset)
	}
	userIDs := make([]uint64, 0, len(authors))
	for id := range authors {
		if id > 0 {
			userIDs = append(userIDs, uint64(id))
		}
	}
	profiles := map[uint]map[string]any{}
	if len(userIDs) > 0 {
		conn, err := frpc.NewClient("user")
		if err != nil {
			return err
		}
		response, err := userpb.NewUserInfoClient(conn).BatchGetUserInfo(l.Ctx, &userpb.BatchGetUserInfoRequest{Ids: userIDs, Fields: "id,nick_name,avatar"})
		if err != nil {
			return err
		}
		var users []map[string]any
		if err := json.Unmarshal(response.Result, &users); err != nil {
			return err
		}
		for _, user := range users {
			profiles[numericID(user["id"])] = fit.H{"id": user["id"], "nickname": user["nick_name"], "avatar": user["avatar"]}
		}
	}
	for _, row := range rows {
		id, userID := numericID(row["id"]), numericID(row["creator_user_id"])
		owner := row["tenant_id"] == l.TenantId && userID == l.UserId && row["source"] == "user"
		coverID, hasCover := numericID(row["cover_asset_id"]), false
		for _, asset := range assetMap[id] {
			if asset["role"] == "cover" && numericID(asset["id"]) == coverID {
				hasCover = true
			}
		}
		available := row["status"] == "published" && row["review_status"] == "approved" && hasCover && row["deleted_at"] == nil
		row["is_owner"], row["available"] = owner, available
		row["like_count"], row["favorite_count"], row["liked"], row["favorited"] = int64(0), int64(0), false, false
		if count := countMap[id]; count != nil {
			for _, key := range []string{"like_count", "favorite_count", "liked", "favorited"} {
				row[key] = count[key]
			}
		}
		row["cover_url"], row["screenshots"] = "", []map[string]any{}
		if profile, ok := profiles[userID]; ok {
			row["author"] = profile
		} else {
			row["author"] = fit.H{"id": userID, "nickname": "用户", "avatar": ""}
		}
		if includeUnavailable && !available && !owner && !l.Admin {
			row["name"], row["description"], row["snapshot"] = "已失效模板", "模板已下架或删除", nil
			row["author"] = nil
		} else {
			var snapshot Snapshot
			if err := json.Unmarshal(rawJSON(row["snapshot"]), &snapshot); err != nil {
				return err
			}
			row["snapshot"] = snapshot
			for _, asset := range assetMap[id] {
				url := templatemedia.PublicURL(fmt.Sprint(asset["storage_key"]))
				if asset["role"] == "cover" && numericID(asset["id"]) == coverID {
					row["cover_url"] = url
				} else if asset["role"] == "screenshot" {
					row["screenshots"] = append(row["screenshots"].([]map[string]any), fit.H{"id": asset["id"], "url": url})
				}
			}
		}
		delete(row, "tenant_id")
		delete(row, "deleted_at")
		delete(row, "cover_asset_id")
	}
	return nil
}
