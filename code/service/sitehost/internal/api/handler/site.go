package handler

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"sourcebuild.cn/code/microservices/internal/siteanalytics"
	"sourcebuild.cn/code/microservices/sitehost/internal/api/logic"
	"sourcebuild.cn/code/microservices/sitehost/internal/api/types"
	"sourcebuild.cn/code/microservices/sitehost/internal/svc"
)

func SiteHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		if r.URL.Path == "/healthz" && isLocalHealthRequest(r) {
			if !allowMethod(w, r) {
				return
			}
			w.WriteHeader(http.StatusOK)
			if r.Method == http.MethodGet {
				_, _ = io.WriteString(w, "ok")
			}
			return
		}
		started := time.Now()
		isVisit := r.Method == http.MethodPost && r.URL.Path == siteanalytics.VisitPath
		if !isVisit && !allowMethod(w, r) {
			return
		}
		projectID, ok := projectFromHost(r.Host, svcCtx.BaseDomain)
		citySlug, rootID, isCity := cityFromHost(r.Host, svcCtx.BaseDomain)
		if (!ok && !isCity) || !validRequestPath(r) || len(r.Host) > 128 {
			http.NotFound(w, r)
			return
		}
		var visit siteanalytics.Visit
		if isVisit {
			var valid bool
			visit, valid = readVisit(w, r, svcCtx)
			if !valid {
				return
			}
		}
		timeout := 20 * time.Second
		if isVisit {
			timeout = 3 * time.Second
		}
		ctx, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel()
		l := &logic.SiteLogic{PG: svcCtx.PG.WithContext(ctx), Ctx: ctx, Svc: svcCtx}
		publication, err := l.Publication(types.PublicationRequest{ProjectID: projectID, RootID: rootID, CitySlug: citySlug, IsCity: isCity})
		if err != nil {
			writeError(w, r, err, false)
			return
		}
		if publication.RootID > 0 {
			location := fmt.Sprintf("https://%s-%d.%s%s", publication.CitySlug, publication.RootID, svcCtx.BaseDomain, r.URL.RequestURI())
			http.Redirect(w, r, location, http.StatusPermanentRedirect)
			return
		}
		published := publication.Build
		if isVisit {
			if err := l.RecordVisit(published, visit); err != nil {
				writeError(w, r, err, false)
				return
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
		var complete func()
		w, complete = observePage(w, r, svcCtx, published, started)
		defer complete()
		value := r.URL.Path
		switch {
		case strings.HasPrefix(value, "/_site/api/modules/"):
			moduleData(w, r, l, published)
		case strings.HasPrefix(value, "/_site/scripts/"):
			pageScript(w, r, l, published)
		case strings.HasPrefix(value, "/_site/runtime/"):
			runtime(w, r, l, published)
		case strings.HasPrefix(value, "/_site/") || value == "/_site":
			http.NotFound(w, r)
		case strings.HasPrefix(value, "/articles/") || value == "/articles":
			article(w, r, l, published)
		case value == "/sitemap.xml":
			document, err := l.Sitemap(published, r.Host, parsePagination(r.URL.Query().Get("page")))
			writeDocument(w, r, document, err)
		default:
			publishedPage(w, r, l, published)
		}
	}
}

func allowMethod(w http.ResponseWriter, r *http.Request) bool {
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		return true
	}
	w.Header().Set("Allow", "GET, HEAD")
	http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	return false
}
