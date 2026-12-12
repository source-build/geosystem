package logic

import (
	"fmt"
	"net/url"
	"strings"

	"sourcebuild.cn/code/microservices/internal/sitecontent"
	"sourcebuild.cn/code/microservices/sitehost/internal/api/types"
)

const maxPublicPage = 10000

// ModuleData 获取公开模块内容
func (l *SiteLogic) ModuleData(published types.PublishedBuild, moduleID string, pagination types.Pagination) (any, error) {
	data, err := sitecontent.ParseDynamic(published.DynamicData)
	if err != nil {
		return nil, types.Unavailable(err)
	}
	module, exists := data.FindModule(moduleID)
	if !exists {
		return nil, &types.PublicError{Kind: types.ErrorNotFound, Message: "模块不存在"}
	}
	if !pagination.Valid || pagination.Page < 1 || pagination.Page > maxPublicPage {
		return nil, &types.PublicError{Kind: types.ErrorInvalidRequest, Message: "分页参数无效"}
	}
	if pagination.Page != 1 && (module.Type == "carousel" || !module.Config.Pagination) {
		return nil, &types.PublicError{Kind: types.ErrorInvalidRequest, Message: "模块不支持分页"}
	}
	result, err := sitecontent.QuerySiteModuleData(l.Ctx, l.PG, published.ProjectID, published.TenantID, published.CreatorUserID, module, int(pagination.Page))
	if err != nil {
		return nil, types.Unavailable(err)
	}
	return result, nil
}

func (l *SiteLogic) contentMediaSource() string {
	base, err := url.Parse(strings.TrimSuffix(l.Svc.MediaURL, "/"))
	if err != nil || base.Host == "" || base.User != nil || (base.Scheme != "https" && base.Scheme != "http") {
		return "'none'"
	}
	return base.Scheme + "://" + base.Host
}

func publishedModuleIDs(data sitecontent.DynamicData, pageID string) []string {
	ids := []string{}
	for _, page := range data.Pages {
		if pageID != "" && page.PageID != pageID {
			continue
		}
		for _, module := range page.Modules {
			if module.Visible {
				ids = append(ids, module.ID)
			}
		}
	}
	return ids
}

// Runtime 获取版本请求适配器
func (l *SiteLogic) Runtime(published types.PublishedBuild) (types.Document, error) {
	data, err := sitecontent.ParseDynamic(published.DynamicData)
	if err != nil {
		return types.Document{}, types.Unavailable(err)
	}
	return types.Document{Body: []byte(sitecontent.ProductionRuntime(published.RevisionID, publishedModuleIDs(data, ""))), ContentType: "application/javascript; charset=utf-8"}, nil
}

func buildObjectKey(published types.PublishedBuild, storagePath string) (string, error) {
	prefix, err := sitecontent.BuildObjectPrefix(published.CreatorUserID, published.ProjectID, published.BuildID, published.ArtifactPrefix)
	if err != nil {
		return "", err
	}
	if storagePath == "" || strings.HasPrefix(storagePath, "/") || strings.ContainsAny(storagePath, "\\?#") {
		return "", fmt.Errorf("产物路径无效")
	}
	for _, segment := range strings.Split(storagePath, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return "", fmt.Errorf("产物路径无效")
		}
	}
	return prefix + storagePath, nil
}
