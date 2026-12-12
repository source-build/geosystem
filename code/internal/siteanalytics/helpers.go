package siteanalytics

import (
	"net/url"
	"strings"
	"time"
	"unicode"
)

var Dimensions = []string{"total", "page", "referrer", "source", "medium", "campaign", "device", "host"}

var statisticsLocation = time.FixedZone("Asia/Shanghai", 8*60*60)

func Day(value time.Time) string { return value.In(statisticsLocation).Format("2006-01-02") }

func Device(userAgent string) string {
	value := strings.ToLower(userAgent)
	if strings.Contains(value, "ipad") || strings.Contains(value, "tablet") || (strings.Contains(value, "android") && !strings.Contains(value, "mobile")) {
		return "tablet"
	}
	for _, marker := range []string{"mobile", "iphone", "ipod", "windows phone"} {
		if strings.Contains(value, marker) {
			return "mobile"
		}
	}
	for _, marker := range []string{"windows", "macintosh", "x11", "linux"} {
		if strings.Contains(value, marker) {
			return "desktop"
		}
	}
	return "unknown"
}

func IsBot(userAgent string) bool {
	value := strings.ToLower(userAgent)
	if strings.TrimSpace(value) == "" {
		return true
	}
	for _, marker := range []string{"bot", "spider", "crawler", "slurp", "headless", "curl/", "wget/", "python-requests", "go-http-client", "facebookexternalhit", "lighthouse", "monitoring"} {
		if strings.Contains(value, marker) {
			return true
		}
	}
	return false
}

func cleanValue(value string, limit int) string {
	value = strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, value))
	runes := []rune(value)
	if len(runes) > limit {
		return string(runes[:limit])
	}
	return value
}

func referrerValue(raw, host string) string {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.User != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Hostname() == "" {
		return "direct"
	}
	value := strings.ToLower(parsed.Hostname())
	if strings.EqualFold(value, host) {
		return "internal"
	}
	return cleanValue(value, 128)
}
