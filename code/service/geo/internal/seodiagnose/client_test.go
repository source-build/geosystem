package seodiagnose

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestSearchDistinguishesBaiduVerificationFromRateLimit(t *testing.T) {
	tests := []struct {
		name   string
		body   string
		reason string
	}{
		{"verification", `{"error":"captcha_detected"}`, "百度要求安全验证"},
		{"rate limit", `{"error":"rate_limited"}`, "搜索服务请求受限"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("X-Request-ID", "test-request")
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = io.WriteString(w, tt.body)
			}))
			defer upstream.Close()
			query := Search(context.Background(), Config{OpenSERPURL: upstream.URL, QueryTimeout: time.Second}, "baidu", "蓝鲸GEO", "brand", "https://example.com", "", nil, 50)
			if query.Status != "failed" || !strings.Contains(query.Error, tt.reason) || query.upstreamStatus != 429 || query.upstreamRequestID != "test-request" || len(query.Results) != 0 {
				t.Fatalf("unexpected query result: %+v", query)
			}
		})
	}
}
