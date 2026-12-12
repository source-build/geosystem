package tenantuserlogic

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"sourcebuild.cn/code/microservices/internal/sitecontent"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/aibuild/render"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/cityprofile"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/types/tenantuserreq"
	"sourcebuild.cn/code/microservices/sitebuilder/models"
)

var cityStationSlug = regexp.MustCompile(`^[a-z][a-z0-9-]*[a-z0-9]$|^[a-z]$`)
var errCityStationRoot = errors.New("总站不存在")
var errCityStationDuplicate = errors.New("城市或标识重复")

// CreateCityStations 创建城市分站
func (l *SiteLogic) CreateCityStations(rootID uint, req tenantuserreq.CreateCityStationsRequest) (any, error) {
	seenCodes := make(map[int64]bool, len(req.Cities))
	seenSlugs := make(map[string]bool, len(req.Cities))
	for i := range req.Cities {
		city := &req.Cities[i]
		city.CityName = strings.TrimSpace(city.CityName)
		city.CitySlug = strings.ToLower(strings.TrimSpace(city.CitySlug))
		if city.CityCode <= 0 || city.CityName == "" || len([]rune(city.CityName)) > 100 || len(city.CitySlug) > 40 || !cityStationSlug.MatchString(city.CitySlug) {
			return fres.ClientErrResp(fres.StatusClientErr, "城市资料不合法")
		}
		facts, err := encodeCityProfile(city.Profile, city.LocalFacts)
		if err != nil {
			return fres.ClientErrResp(fres.StatusClientErr, err.Error())
		}
		city.LocalFacts = facts
		if seenCodes[city.CityCode] || seenSlugs[city.CitySlug] {
			return fres.ClientErrResp(fres.StatusClientErr, "城市或标识重复")
		}
		seenCodes[city.CityCode] = true
		seenSlugs[city.CitySlug] = true
	}

	created := make([]map[string]any, 0, len(req.Cities))
	err := l.PG.Transaction(func(tx *gorm.DB) error {
		var root models.SiteProject
		query, queryErr := fit.HandleGormQueryErrorFromTx(tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND tenant_id = ? AND creator_user_id = ?", rootID, l.TenantId, l.UserId).Take(&root))
		if queryErr != nil {
			return queryErr
		}
		if query.RowsAffected == 0 {
			return errCityStationRoot
		}
		var childCount int64
		if queryErr = fit.HandleGormQueryError(tx.Model(&models.SiteCityStation{}).Where("station_project_id = ?", rootID).Count(&childCount).Error); queryErr != nil {
			return queryErr
		}
		if childCount > 0 {
			return errCityStationRoot
		}
		if draft, parseErr := render.ParseDraft(root.DraftData); parseErr != nil || len(draft.Pages) == 0 {
			return errors.New("总站草稿为空")
		}
		for _, city := range req.Cities {
			name := root.Name + "-" + city.CityName + "站"
			if len([]rune(name)) > 100 {
				return errors.New("城市分站名称超长")
			}
			slug := fmt.Sprintf("%d-%s", root.ID, city.CitySlug)
			if len(slug) > 100 {
				return errors.New("城市分站标识超长")
			}
			var existing int64
			if queryErr = fit.HandleGormQueryError(tx.Model(&models.SiteCityStation{}).
				Where("root_project_id = ? AND (city_code = ? OR city_slug = ?)", rootID, city.CityCode, city.CitySlug).Count(&existing).Error); queryErr != nil {
				return queryErr
			}
			if existing > 0 {
				return errCityStationDuplicate
			}
			if queryErr = fit.HandleGormQueryError(tx.Model(&models.SiteProject{}).
				Where("tenant_id = ? AND slug = ?", l.TenantId, slug).Count(&existing).Error); queryErr != nil {
				return queryErr
			}
			if existing > 0 {
				return errCityStationDuplicate
			}
			seoTitle := city.CityName + "｜" + root.SeoTitle
			if root.SeoTitle == "" {
				seoTitle = name
			}
			if title := []rune(seoTitle); len(title) > 100 {
				seoTitle = string(title[:100])
			}
			project := models.SiteProject{
				TenantID: l.TenantId, CreatorUserID: l.UserId, Name: name, Slug: slug,
				SiteType: root.SiteType, TemplateCode: root.TemplateCode, KnowledgeBaseID: root.KnowledgeBaseID,
				LogoText: root.LogoText, LogoImageKey: root.LogoImageKey, FaviconKey: root.FaviconKey,
				SeoTitle: seoTitle, SeoDescription: root.SeoDescription,
				ContactButtonText: root.ContactButtonText, PrimaryColor: root.PrimaryColor,
				VisualStyle: root.VisualStyle, DraftData: root.DraftData, DynamicData: sitecontent.EmptyDynamicData,
			}
			if queryErr = fit.HandleGormQueryError(tx.Create(&project).Error); queryErr != nil {
				return queryErr
			}
			station := models.SiteCityStation{
				TenantID: l.TenantId, CreatorUserID: l.UserId, RootProjectID: rootID,
				StationProjectID: project.ID, CityCode: city.CityCode, CityName: city.CityName,
				CitySlug: city.CitySlug, LocalFacts: city.LocalFacts,
			}
			if queryErr = fit.HandleGormQueryError(tx.Create(&station).Error); queryErr != nil {
				return queryErr
			}
			created = append(created, map[string]any{"id": station.ID, "project_id": project.ID, "city_code": city.CityCode, "city_name": city.CityName, "city_slug": city.CitySlug})
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, errCityStationRoot) {
			return fres.ClientErrResp(fres.StatusClientErr, "总站不存在")
		}
		if errors.Is(err, errCityStationDuplicate) {
			return fres.ClientErrResp(fres.StatusClientErr, "城市或标识已存在")
		}
		if err.Error() == "总站草稿为空" || err.Error() == "城市分站名称超长" || err.Error() == "城市分站标识超长" {
			return fres.ClientErrResp(fres.StatusClientErr, err.Error())
		}
		flog.Error("创建城市分站失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "创建失败")
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "创建成功", Result: created}, nil
}

// CityStationList 查询城市分站
func (l *SiteLogic) CityStationList(rootID uint) (any, error) {
	var root models.SiteProject
	query, err := fit.HandleGormQueryErrorFromTx(l.PG.Select("id").Where("id = ? AND tenant_id = ? AND creator_user_id = ?", rootID, l.TenantId, l.UserId).Take(&root))
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败")
	}
	if query.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "总站不存在")
	}
	stationTable := strconv.Quote(models.SiteCityStation{}.TableName())
	var rows []map[string]interface{}
	err = fit.HandleGormQueryError(l.PG.Model(&models.SiteCityStation{}).
		Select(fmt.Sprintf("%s.id, %s.city_code, %s.city_name, %s.city_slug, %s.local_facts, %s.station_project_id AS project_id, p.name AS project_name, p.current_revision_id, p.published_revision_id, (SELECT r.version FROM %s AS r WHERE r.id = p.current_revision_id AND r.project_id = p.id AND r.tenant_id = p.tenant_id AND r.creator_user_id = p.creator_user_id AND r.deleted_at IS NULL) AS version, (SELECT b.status FROM %s AS b WHERE b.project_id = p.id AND b.deleted_at IS NULL ORDER BY b.id DESC LIMIT 1) AS build_status", stationTable, stationTable, stationTable, stationTable, stationTable, stationTable, strconv.Quote(models.SiteRevision{}.TableName()), strconv.Quote(models.SiteBuild{}.TableName()))).
		Joins(fmt.Sprintf("JOIN %s AS p ON p.id = %s.station_project_id AND p.deleted_at IS NULL AND p.tenant_id = %s.tenant_id AND p.creator_user_id = %s.creator_user_id", strconv.Quote(models.SiteProject{}.TableName()), stationTable, stationTable, stationTable)).
		Where(fmt.Sprintf("%s.root_project_id = ? AND %s.tenant_id = ? AND %s.creator_user_id = ?", stationTable, stationTable, stationTable), rootID, l.TenantId, l.UserId).
		Order(stationTable + ".id DESC").Find(&rows).Error)
	if err != nil {
		flog.Error("查询城市分站失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败")
	}
	domain := strings.Trim(strings.TrimSpace(os.Getenv("SITE_HOST_BASE_DOMAIN")), ".")
	if domain == "" {
		domain = "sites.example.com"
	}
	for _, row := range rows {
		row["publication_url"] = fmt.Sprintf("https://%s-%d.%s/", row["city_slug"], rootID, domain)
		switch facts := row["local_facts"].(type) {
		case string:
			row["profile"] = cityprofile.Decode(facts)
		case []byte:
			row["profile"] = cityprofile.Decode(string(facts))
		default:
			row["profile"] = cityprofile.Profile{SchemaVersion: 1}
		}
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: rows}, nil
}

// UpdateCityStation 编辑城市分站资料
func (l *SiteLogic) UpdateCityStation(stationID uint, req tenantuserreq.UpdateCityStationRequest) (any, error) {
	facts, err := encodeCityProfile(req.Profile, req.LocalFacts)
	if err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, err.Error())
	}
	result := l.PG.Model(&models.SiteCityStation{}).
		Where("id = ? AND tenant_id = ? AND creator_user_id = ?", stationID, l.TenantId, l.UserId).
		Update("local_facts", facts)
	if err := fit.HandleGormQueryError(result.Error); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "编辑失败")
	}
	if result.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "城市分站不存在")
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "编辑成功"}, nil
}

func encodeCityProfile(profile *cityprofile.Profile, legacy string) (string, error) {
	if profile == nil {
		profile = &cityprofile.Profile{Overview: strings.TrimSpace(legacy)}
	}
	return cityprofile.Encode(*profile)
}
