package logic

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go"
	"github.com/source-build/go-fit"
	"sourcebuild.cn/code/microservices/internal/sitecontent"
	"sourcebuild.cn/code/microservices/sitehost/internal/api/types"
	"sourcebuild.cn/code/microservices/sitehost/models"
)

const maxPublishedHTMLBytes = 2 << 20
const maxPublishedScriptBytes = 256 << 10

var errArtifactNotFound = errors.New("artifact not found")

type pageProjection struct {
	ID     string `json:"id"`
	Path   string `json:"path"`
	Blocks []struct {
		ID      string `json:"id"`
		Visible bool   `json:"visible"`
	} `json:"blocks"`
}

type siteProjection struct {
	Pages []pageProjection `json:"pages"`
}
type artifactProjection struct {
	ID       uint   `gorm:"column:id"`
	Checksum string `gorm:"column:checksum"`
}

func (l *SiteLogic) findArtifact(published types.PublishedBuild, storagePath, kind string) (artifactProjection, error) {
	var artifact artifactProjection
	key, err := buildObjectKey(published, storagePath)
	if err != nil {
		return artifact, err
	}
	err = fit.HandleGormQueryError(l.PG.Table(models.SiteArtifact{}.TableName()).
		Select("id, checksum").
		Where("build_id = ? AND project_id = ? AND tenant_id = ? AND artifact_type = ? AND storage_key = ? AND deleted_at IS NULL", published.BuildID, published.ProjectID, published.TenantID, kind, key).
		Limit(1).Find(&artifact).Error)
	if err != nil {
		return artifact, err
	}
	if artifact.ID == 0 {
		return artifact, errArtifactNotFound
	}
	return artifact, nil
}

func (l *SiteLogic) readArtifact(published types.PublishedBuild, storagePath, kind string, maxBytes int64) ([]byte, error) {
	artifact, err := l.findArtifact(published, storagePath, kind)
	if err != nil {
		return nil, err
	}
	key, err := buildObjectKey(published, storagePath)
	if err != nil {
		return nil, err
	}
	object, err := l.Svc.S3.GetObject(l.Ctx, &s3.GetObjectInput{Bucket: aws.String(l.Svc.Bucket), Key: aws.String(key)})
	if err != nil {
		var apiErr smithy.APIError
		if errors.As(err, &apiErr) && (apiErr.ErrorCode() == "NoSuchKey" || apiErr.ErrorCode() == "NotFound" || apiErr.ErrorCode() == "404") {
			return nil, fmt.Errorf("registered artifact object missing")
		}
		return nil, err
	}
	defer object.Body.Close()
	body, err := io.ReadAll(io.LimitReader(object.Body, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if len(body) == 0 || int64(len(body)) > maxBytes {
		return nil, fmt.Errorf("artifact size invalid")
	}
	sum := sha256.Sum256(body)
	if artifact.Checksum == "" || !strings.EqualFold(hex.EncodeToString(sum[:]), artifact.Checksum) {
		return nil, fmt.Errorf("artifact checksum mismatch")
	}
	return body, nil
}

func pageStoragePath(pagePath string) string {
	pagePath = strings.Trim(strings.TrimSpace(pagePath), "/")
	if pagePath == "" {
		return "index.html"
	}
	return pagePath + "/index.html"
}

func revisionPages(published types.PublishedBuild) ([]pageProjection, error) {
	var spec siteProjection
	if err := json.Unmarshal([]byte(published.SiteSpec), &spec); err != nil {
		return nil, err
	}
	return spec.Pages, nil
}

// PublishedPage 获取已发布页面
func (l *SiteLogic) PublishedPage(published types.PublishedBuild, storagePath, host, redirect string) (types.Document, error) {
	var result types.Document
	body, err := l.readArtifact(published, storagePath, "html", maxPublishedHTMLBytes)
	if err != nil {
		if errors.Is(err, errArtifactNotFound) {
			return result, types.NotFound()
		}
		return result, types.BadGateway(err)
	}
	if redirect != "" {
		result.Redirect = redirect
		return result, nil
	}
	pages, err := revisionPages(published)
	if err != nil {
		return result, types.Unavailable(err)
	}
	pageID := ""
	staticIDs := []string{}
	for _, page := range pages {
		if pageStoragePath(page.Path) != storagePath {
			continue
		}
		pageID = page.ID
		for _, block := range page.Blocks {
			if block.Visible {
				staticIDs = append(staticIDs, block.ID)
			}
		}
		break
	}
	if pageID == "" {
		return result, types.NotFound()
	}
	data, err := sitecontent.ParseDynamic(published.DynamicData)
	if err != nil {
		return result, types.Unavailable(err)
	}
	modules := data.ModulesForPage(pageID)
	if len(sitecontent.VisibleModuleIDs(modules)) == 0 {
		staticIDs = nil
	}
	if err := sitecontent.ValidateModuleHTML(string(body), modules, staticIDs...); err != nil {
		return result, types.BadGateway(err)
	}
	ids := publishedModuleIDs(data, pageID)
	javascript := ""
	js, err := l.readArtifact(published, sitecontent.ScriptStoragePath(pageID), "script", maxPublishedScriptBytes)
	if err == nil {
		javascript = string(js)
	} else if !errors.Is(err, errArtifactNotFound) {
		return result, types.BadGateway(err)
	}
	if err := sitecontent.ValidateScript(javascript, ids); err != nil {
		return result, types.BadGateway(err)
	}
	runtime := ""
	document := string(body)
	if javascript != "" {
		runtime = sitecontent.ProductionRuntime(published.RevisionID, ids)
		document, err = sitecontent.AssembleScripts(document, runtime, javascript)
		if err != nil {
			return result, types.BadGateway(err)
		}
	}
	return types.Document{
		Body: []byte(document), ContentType: "text/html; charset=utf-8",
		CSP:            sitecontent.ScriptCSP(runtime, javascript, "https://"+strings.ToLower(host)+"/_site/api/", l.contentMediaSource()),
		ReferrerPolicy: "no-referrer",
	}, nil
}

// PageScript 获取登记页面脚本
func (l *SiteLogic) PageScript(published types.PublishedBuild, filename string) (types.Document, error) {
	var result types.Document
	pages, err := revisionPages(published)
	if err != nil {
		return result, types.Unavailable(err)
	}
	pageID := ""
	for _, page := range pages {
		if sitecontent.ScriptStoragePath(page.ID) == "scripts/"+filename {
			pageID = page.ID
			break
		}
	}
	if pageID == "" {
		return result, types.NotFound()
	}
	body, err := l.readArtifact(published, sitecontent.ScriptStoragePath(pageID), "script", maxPublishedScriptBytes)
	if err != nil {
		if errors.Is(err, errArtifactNotFound) {
			return result, types.NotFound()
		}
		return result, types.BadGateway(err)
	}
	data, err := sitecontent.ParseDynamic(published.DynamicData)
	if err != nil {
		return result, types.Unavailable(err)
	}
	if err := sitecontent.ValidateScript(string(body), publishedModuleIDs(data, pageID)); err != nil {
		return result, types.BadGateway(err)
	}
	return types.Document{Body: body, ContentType: "application/javascript; charset=utf-8"}, nil
}
