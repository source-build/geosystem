package handler

import (
	"net"
	"net/http"
	"strconv"
	"strings"

	"sourcebuild.cn/code/microservices/sitehost/internal/api/types"
)

func projectFromHost(host, baseDomain string) (uint, bool) {
	baseDomain = strings.ToLower(strings.TrimSpace(baseDomain))
	host = strings.ToLower(host)
	if baseDomain == "" || strings.ContainsAny(host, ":/\\ ") || !strings.HasSuffix(host, "."+baseDomain) {
		return 0, false
	}
	label := strings.TrimSuffix(host, "."+baseDomain)
	if label == "" || strings.Contains(label, ".") || label[0] == '0' {
		return 0, false
	}
	for _, ch := range label {
		if ch < '0' || ch > '9' {
			return 0, false
		}
	}
	id, err := strconv.ParseUint(label, 10, strconv.IntSize)
	return uint(id), err == nil && id > 0
}

func cityFromHost(host, baseDomain string) (string, uint, bool) {
	baseDomain = strings.ToLower(strings.TrimSpace(baseDomain))
	host = strings.ToLower(host)
	if baseDomain == "" || strings.ContainsAny(host, ":/\\ ") || !strings.HasSuffix(host, "."+baseDomain) {
		return "", 0, false
	}
	label := strings.TrimSuffix(host, "."+baseDomain)
	if len(label) > 63 || strings.Contains(label, ".") {
		return "", 0, false
	}
	separator := strings.LastIndexByte(label, '-')
	if separator < 1 {
		return "", 0, false
	}
	city, suffix := label[:separator], label[separator+1:]
	if len(city) > 40 || city[0] < 'a' || city[0] > 'z' || suffix == "" || suffix[0] == '0' {
		return "", 0, false
	}
	for _, ch := range city {
		if !((ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9') || ch == '-') {
			return "", 0, false
		}
	}
	for _, ch := range suffix {
		if ch < '0' || ch > '9' {
			return "", 0, false
		}
	}
	id, err := strconv.ParseUint(suffix, 10, strconv.IntSize)
	return city, uint(id), err == nil && id > 0
}

func validRequestPath(r *http.Request) bool {
	value := r.URL.Path
	if r.URL.RawPath != "" || strings.ContainsAny(r.URL.EscapedPath(), "%\\") || strings.Contains(value, "//") || !strings.HasPrefix(value, "/") {
		return false
	}
	for _, part := range strings.Split(value, "/") {
		if part == "." || part == ".." {
			return false
		}
	}
	return true
}

func pagePath(r *http.Request) (string, bool, bool) {
	value := r.URL.Path
	if r.URL.RawPath != "" || strings.ContainsAny(r.URL.EscapedPath(), "%\\") || strings.Contains(value, "//") || !strings.HasPrefix(value, "/") {
		return "", false, false
	}
	if value == "/" || value == "/index.html" {
		return "index.html", false, true
	}
	if strings.HasSuffix(value, "/index.html") {
		value = strings.TrimSuffix(value, "/index.html")
		if value == "" {
			return "index.html", false, true
		}
		return checkedSegments(value)
	}
	redirect := !strings.HasSuffix(value, "/")
	value = strings.TrimSuffix(value, "/")
	storage, _, ok := checkedSegments(value)
	return storage, redirect, ok
}

func checkedSegments(value string) (string, bool, bool) {
	parts := strings.Split(strings.TrimPrefix(value, "/"), "/")
	for _, part := range parts {
		if part == "" {
			return "", false, false
		}
		for _, ch := range part {
			if !((ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '-' || ch == '_') {
				return "", false, false
			}
		}
	}
	return strings.Join(parts, "/") + "/index.html", false, true
}

func isLocalHealthRequest(r *http.Request) bool {
	addr, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil || !net.ParseIP(addr).IsLoopback() {
		return false
	}
	host, _, err := net.SplitHostPort(r.Host)
	if err == nil {
		return host == "127.0.0.1" || host == "localhost" || host == "::1"
	}
	return r.Host == "127.0.0.1" || r.Host == "localhost" || r.Host == "[::1]"
}

func parsePagination(raw string) types.Pagination {
	if raw == "" {
		return types.Pagination{Page: 1, Valid: true}
	}
	page, err := strconv.ParseInt(raw, 10, 64)
	return types.Pagination{Page: page, Provided: true, Valid: err == nil}
}
