package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/system/api/internal/types"
)

func TestDesktopReleaseJSONBinding(t *testing.T) {
	body := strings.NewReader(`{
		"platform":"windows","arch":"x64","customer_ids":["first","second"],
		"effective_at":"2026-11-30T03:00:00+08:00","upload_id":"qfciNi9mS2SKR-qnsMd9PA"
	}`)
	request := httptest.NewRequest(http.MethodPost, "/", body)
	request.Header.Set("Content-Type", "application/json")
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = request
	var req types.DesktopReleaseRequest
	if !bindDesktopRequest(c, &req) {
		t.Fatal("could not bind scheduled release")
	}
	if len(req.CustomerIDs) != 2 || req.UploadID == "" ||
		!req.EffectiveAt.Equal(time.Date(2026, 11, 29, 19, 0, 0, 0, time.UTC)) {
		t.Fatalf("unexpected release parameters: %+v", req)
	}
}
