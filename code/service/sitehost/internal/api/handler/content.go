package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/source-build/go-fit"
	"sourcebuild.cn/code/microservices/sitehost/internal/api/logic"
	"sourcebuild.cn/code/microservices/sitehost/internal/api/types"
)

func requireRevision(w http.ResponseWriter, r *http.Request, published types.PublishedBuild, raw string) bool {
	id, err := strconv.ParseUint(raw, 10, strconv.IntSize)
	if err != nil || id == 0 {
		writePublicJSON(w, r, http.StatusBadRequest, 10400, "缺少有效站点版本", nil)
		return false
	}
	if uint(id) != published.RevisionID {
		writePublicJSON(w, r, http.StatusConflict, 10400, "站点版本已更新，请刷新页面", fit.H{"reason": "revision_expired"})
		return false
	}
	return true
}

func moduleData(w http.ResponseWriter, r *http.Request, l *logic.SiteLogic, published types.PublishedBuild) {
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/_site/api/modules/"), "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] != "data" {
		http.NotFound(w, r)
		return
	}
	if !requireRevision(w, r, published, r.URL.Query().Get("revision_id")) {
		return
	}
	result, err := l.ModuleData(published, parts[0], parsePagination(r.URL.Query().Get("page")))
	if err != nil {
		writeError(w, r, err, true)
		return
	}
	writePublicJSON(w, r, http.StatusOK, 0, "查询成功", result)
}

func runtime(w http.ResponseWriter, r *http.Request, l *logic.SiteLogic, published types.PublishedBuild) {
	raw := strings.TrimPrefix(r.URL.Path, "/_site/runtime/")
	if !strings.HasSuffix(raw, ".js") || strings.Contains(raw, "/") {
		http.NotFound(w, r)
		return
	}
	if !requireRevision(w, r, published, strings.TrimSuffix(raw, ".js")) {
		return
	}
	document, err := l.Runtime(published)
	writeDocument(w, r, document, err)
}

func pageScript(w http.ResponseWriter, r *http.Request, l *logic.SiteLogic, published types.PublishedBuild) {
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/_site/scripts/"), "/")
	if len(parts) != 2 || !strings.HasSuffix(parts[1], ".js") {
		http.NotFound(w, r)
		return
	}
	if !requireRevision(w, r, published, parts[0]) {
		return
	}
	document, err := l.PageScript(published, parts[1])
	writeDocument(w, r, document, err)
}

func publishedPage(w http.ResponseWriter, r *http.Request, l *logic.SiteLogic, published types.PublishedBuild) {
	storagePath, redirect, valid := pagePath(r)
	if !valid {
		http.NotFound(w, r)
		return
	}
	location := ""
	if redirect {
		location = r.URL.Path + "/"
		if r.URL.RawQuery != "" {
			location += "?" + r.URL.RawQuery
		}
	}
	document, err := l.PublishedPage(published, storagePath, r.Host, location)
	writePageDocument(w, r, l, published, document, err)
}

func article(w http.ResponseWriter, r *http.Request, l *logic.SiteLogic, published types.PublishedBuild) {
	raw := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/articles/"), "/")
	id, err := strconv.ParseUint(raw, 10, strconv.IntSize)
	if err != nil || id == 0 || strings.Contains(raw, "/") {
		http.NotFound(w, r)
		return
	}
	document, err := l.Article(published, uint(id), r.Host, !strings.HasSuffix(r.URL.Path, "/"))
	writePageDocument(w, r, l, published, document, err)
}
