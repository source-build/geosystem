package handler

import (
	"encoding/hex"
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"sourcebuild.cn/code/microservices/internal/siteanalytics"
	"sourcebuild.cn/code/microservices/sitehost/internal/api/logic"
	"sourcebuild.cn/code/microservices/sitehost/internal/api/types"
	"sourcebuild.cn/code/microservices/sitehost/internal/svc"
)

type visitRequest struct {
	EventID   string `json:"event_id"`
	VisitorID string `json:"visitor_id"`
	Path      string `json:"path"`
	Referrer  string `json:"referrer"`
	Source    string `json:"source"`
	Medium    string `json:"medium"`
	Campaign  string `json:"campaign"`
}

func readVisit(w http.ResponseWriter, r *http.Request, svcCtx *svc.ServiceContext) (siteanalytics.Visit, bool) {
	var visit siteanalytics.Visit
	if svcCtx.Analytics == nil {
		http.NotFound(w, r)
		return visit, false
	}
	origin, err := url.Parse(r.Header.Get("Origin"))
	fetchSite := r.Header.Get("Sec-Fetch-Site")
	if err != nil || origin.Scheme != "https" || origin.Host == "" || !strings.EqualFold(origin.Host, r.Host) || origin.User != nil || origin.Path != "" || origin.RawQuery != "" || origin.Fragment != "" || (fetchSite != "" && fetchSite != "same-origin") {
		http.Error(w, "forbidden", http.StatusForbidden)
		return visit, false
	}
	clientIP := svcCtx.Analytics.ClientIP(r.RemoteAddr, r.Header.Get("X-Real-IP"))
	if !svcCtx.Analytics.Allow(strings.ToLower(r.Host), clientIP) {
		w.Header().Set("Retry-After", "60")
		http.Error(w, "too many requests", http.StatusTooManyRequests)
		return visit, false
	}
	if r.Header.Get("DNT") == "1" || r.Header.Get("Sec-GPC") == "1" || siteanalytics.IsBot(r.UserAgent()) {
		w.WriteHeader(http.StatusNoContent)
		return visit, false
	}
	contentType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || contentType != "application/json" || r.ContentLength > 8192 {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return visit, false
	}
	controller := http.NewResponseController(w)
	_ = controller.SetReadDeadline(time.Now().Add(3 * time.Second))
	defer controller.SetReadDeadline(time.Time{})
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	defer r.Body.Close()
	var request visitRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return visit, false
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return visit, false
	}
	if !validVisitID(request.EventID) || (request.VisitorID != "" && !validVisitID(request.VisitorID)) || len(request.Path) > 512 || len(request.Referrer) > 2048 || len(request.Source) > 512 || len(request.Medium) > 512 || len(request.Campaign) > 512 {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return visit, false
	}
	pathURL := &url.URL{Path: request.Path}
	pathRequest := &http.Request{URL: pathURL}
	if !validRequestPath(pathRequest) {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return visit, false
	}
	if !strings.HasPrefix(request.Path, "/articles/") {
		if _, _, valid := pagePath(pathRequest); !valid {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return visit, false
		}
	}
	visit = siteanalytics.Visit{EventID: request.EventID, VisitorID: request.VisitorID, ClientIP: clientIP, Path: request.Path, Host: strings.ToLower(r.Host), Referrer: request.Referrer, Source: request.Source, Medium: request.Medium, Campaign: request.Campaign, Device: siteanalytics.Device(r.UserAgent())}
	return visit, true
}

func validVisitID(value string) bool {
	if len(value) != 32 || value != strings.ToLower(value) {
		return false
	}
	_, err := hex.DecodeString(value)
	return err == nil
}

func writePageDocument(w http.ResponseWriter, r *http.Request, l *logic.SiteLogic, published types.PublishedBuild, document types.Document, err error) {
	if err == nil && document.Redirect == "" && l.Svc.Analytics != nil && strings.HasPrefix(document.ContentType, "text/html") {
		document.Body, document.CSP = siteanalytics.InjectForHost(document.Body, document.CSP, published.ProjectID, strings.ToLower(r.Host))
	}
	writeDocument(w, r, document, err)
}

type requestWriter struct {
	http.ResponseWriter
	status int
}

func (w *requestWriter) WriteHeader(status int) {
	if w.status != 0 {
		return
	}
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func (w *requestWriter) Write(body []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(body)
}

func (w *requestWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func observePage(w http.ResponseWriter, r *http.Request, svcCtx *svc.ServiceContext, published types.PublishedBuild, started time.Time) (http.ResponseWriter, func()) {
	if svcCtx.Analytics == nil || r.Method != http.MethodGet || r.URL.Path == "/_site" || strings.HasPrefix(r.URL.Path, "/_site/") || r.URL.Path == "/sitemap.xml" || r.URL.Path == "/healthz" {
		return w, func() {}
	}
	if !strings.HasPrefix(r.URL.Path, "/articles/") && strings.Contains(r.URL.Path, ".") && !strings.HasSuffix(r.URL.Path, "/index.html") {
		return w, func() {}
	}
	writer := &requestWriter{ResponseWriter: w}
	return writer, func() {
		status := writer.status
		if status == 0 {
			status = http.StatusOK
		}
		if status >= 300 && status < 400 {
			return
		}
		path := r.URL.Path
		switch {
		case status == http.StatusNotFound:
			path = "/__not_found__/"
		case status >= 400:
			path = "/__error__/"
		case strings.HasPrefix(path, "/articles/"):
			id, err := strconv.ParseUint(strings.TrimSuffix(strings.TrimPrefix(path, "/articles/"), "/"), 10, strconv.IntSize)
			if err != nil {
				return
			}
			path = "/articles/" + strconv.FormatUint(id, 10) + "/"
		default:
			path = strings.TrimSuffix(path, "index.html")
			path = "/" + strings.Trim(path, "/")
			if path != "/" {
				path += "/"
			}
		}
		if len(path) > 512 {
			path = "/__other__/"
		}
		svcCtx.Analytics.Record(siteanalytics.Request{Owner: siteanalytics.Owner{ProjectID: published.ProjectID, TenantID: published.TenantID, CreatorUserID: published.CreatorUserID}, Path: path, Host: strings.ToLower(r.Host), Status: status, DurationMS: time.Since(started).Milliseconds(), OccurredAt: started})
	}
}
