package mediaresourcehandler

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"os"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/geo/api/internal/logic/mediaresourcelogic"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
	req "sourcebuild.cn/code/microservices/geo/api/internal/types/featurereq/mediarelease"
	"sourcebuild.cn/code/microservices/internal/mediaresources"
)

func newLogic(_ *svc.ServiceContext) mediaresourcelogic.MediaResourceLogic {
	return mediaresourcelogic.MediaResourceLogic{Store: mediaresourcelogic.NewPlatformStore(fit.EtcdV3Client), Client: mediaresources.DefaultClient}
}

func FeatureUserHandler(_ *svc.ServiceContext) gin.HandlerFunc { return authenticatedTenant("1", "3") }

// BalanceHandler 查询平台媒体资源余额。
func BalanceHandler(s *svc.ServiceContext) gin.HandlerFunc { return proxy(newLogic(s), "/balance") }

func MediaListHandler(s *svc.ServiceContext) gin.HandlerFunc { return proxy(newLogic(s), "/media") }
func QuoteHandler(s *svc.ServiceContext) gin.HandlerFunc     { return proxy(newLogic(s), "/quotes") }
func SubmitHandler(s *svc.ServiceContext) gin.HandlerFunc    { return proxy(newLogic(s), "/orders") }

// CatalogHandler 转发媒体目录查询。
func CatalogHandler(s *svc.ServiceContext, path string) gin.HandlerFunc {
	return proxy(newLogic(s), "/catalog/"+path)
}

// CatalogDeleteFavoriteHandler 转发取消收藏。
func CatalogDeleteFavoriteHandler(s *svc.ServiceContext) gin.HandlerFunc {
	l := newLogic(s)
	return func(c *gin.Context) {
		kind := c.Param("kind")
		id, err := strconv.ParseUint(c.Param("id"), 10, 64)
		if err != nil || id == 0 || kind != "normal" && kind != "xiaohongshu" && kind != "short_video" {
			fail(c, 400, "收藏参数无效")
			return
		}
		proxy(l, "/catalog/favorite/media/"+kind+"/"+strconv.FormatUint(id, 10))(c)
	}
}

func OrderListHandler(s *svc.ServiceContext) gin.HandlerFunc {
	l := newLogic(s)
	return func(c *gin.Context) {
		query := req.OrderQuery{Page: 1, PageSize: 20}
		if err := c.ShouldBind(&query); err != nil {
			fail(c, 400, "分页参数无效")
			return
		}
		result, err := l.Orders(c.Request.Context(), c.GetHeader("TENANT_ID"), query)
		if err != nil {
			writeError(c, err)
			return
		}
		fres.ResponseOtel(c, fres.ResponseOK{Code: fres.StatusOK, Result: result}, nil)
	}
}

func OrderDetailHandler(s *svc.ServiceContext) gin.HandlerFunc {
	l := newLogic(s)
	return func(c *gin.Context) {
		id, err := uuid.Parse(c.Param("id"))
		if err != nil {
			fail(c, 400, "订单编号无效")
			return
		}
		result, err := l.OrderDetail(c.Request.Context(), c.GetHeader("TENANT_ID"), id.String())
		if err != nil {
			writeError(c, err)
			return
		}
		fres.ResponseOtel(c, fres.ResponseOK{Code: fres.StatusOK, Result: result}, nil)
	}
}

func OrderHandler(s *svc.ServiceContext) gin.HandlerFunc {
	l := newLogic(s)
	return func(c *gin.Context) {
		id, err := uuid.Parse(c.Param("id"))
		if err != nil {
			fail(c, 400, "订单编号无效")
			return
		}
		proxy(l, "/orders/"+id.String())(c)
	}
}

func proxy(l mediaresourcelogic.MediaResourceLogic, path string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var body []byte
		if c.Request.Method == http.MethodPost {
			var req json.RawMessage
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
			if err := c.ShouldBind(&req); err != nil {
				var sizeError *http.MaxBytesError
				if errors.As(err, &sizeError) {
					fail(c, 413, "请求内容过大")
				} else {
					fail(c, 400, "请求格式无效")
				}
				return
			}
			body = req
			if path == "/orders" {
				user, _ := strconv.ParseUint(c.GetHeader("USER_ID"), 10, 64)
				var err error
				body, err = mediaresourcelogic.ResolveSubmissionAttachments(c.Request.Context(), c.GetHeader("TENANT_ID"), user, body)
				if err != nil {
					writeError(c, err)
					return
				}
			}
		}
		query := c.Request.URL.RawQuery
		if strings.HasPrefix(path, "/catalog/") {
			params := c.Request.URL.Query()
			viewer := sha256.Sum256([]byte(c.GetHeader("TENANT_ID") + "\x00" + c.GetHeader("USER_ID")))
			params.Set("viewer_scope", hex.EncodeToString(viewer[:]))
			query = params.Encode()
		}
		data, err := l.Forward(c.Request.Context(), c.GetHeader("TENANT_ID"), c.Request.Method, path, query, c.GetHeader("Idempotency-Key"), body)
		if err != nil {
			writeError(c, err)
			return
		}
		if strings.HasPrefix(path, "/catalog/") {
			c.Data(http.StatusOK, "application/json; charset=utf-8", data)
			return
		}
		fres.ResponseOtel(c, fres.ResponseOK{Code: fres.StatusOK, Result: data}, nil)
	}
}

func writeError(c *gin.Context, err error) {
	var failure mediaresourcelogic.Failure
	if errors.As(err, &failure) {
		fail(c, failure.Status, failure.Message)
		return
	}
	fail(c, 503, "媒体资源暂不可用")
}

func fail(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"message": message, "msg": message, "err_msg": message, "http_status": status})
}

func authenticatedTenant(platformPrefixes ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !trustedGateway(c.Request.RemoteAddr) || c.GetHeader("TENANT_ID") == "" || c.GetHeader("USER_ID") == "" ||
			!allowedPlatform(c.GetHeader("PLATFORM_ID"), platformPrefixes) {
			fail(c, 403, "当前账号无权执行此操作")
			c.Abort()
			return
		}
		c.Next()
	}
}

func allowedPlatform(id string, prefixes []string) bool {
	for _, prefix := range prefixes {
		if strings.HasPrefix(id, prefix) {
			return true
		}
	}
	return false
}

func trustedGateway(remote string) bool {
	host, _, err := net.SplitHostPort(remote)
	if err != nil {
		return false
	}
	ip, err := netip.ParseAddr(host)
	if err != nil {
		return false
	}
	if ip.Unmap().IsLoopback() {
		return true
	}
	for _, raw := range strings.Split(os.Getenv("MEDIA_RESOURCES_TRUSTED_GATEWAYS"), ",") {
		prefix, err := netip.ParsePrefix(strings.TrimSpace(raw))
		if err == nil && prefix.Contains(ip.Unmap()) {
			return true
		}
	}
	return false
}

// OrderActionHandler 提交订单售后操作。
func OrderActionHandler(s *svc.ServiceContext, action string) gin.HandlerFunc {
	l := newLogic(s)
	return func(c *gin.Context) {
		id, err := uuid.Parse(c.Param("id"))
		if err != nil {
			fail(c, 400, "订单编号无效")
			return
		}
		var input req.MediaResourceOrderAction
		if c.ShouldBind(&input) != nil || (action != "urge" && strings.TrimSpace(input.Reason) == "") {
			fail(c, 400, "请填写有效的操作原因")
			return
		}
		result, err := l.ApplyOrderAction(c.Request.Context(), c.GetHeader("TENANT_ID"), id.String(), action, strings.TrimSpace(input.Reason))
		if err != nil {
			writeError(c, err)
			return
		}
		fres.ResponseOtel(c, fres.ResponseOK{Code: fres.StatusOK, Result: result}, nil)
	}
}
