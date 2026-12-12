package middleware

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit/fapi"
	"github.com/source-build/go-fit/fres"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"sourcebuild.cn/code/microservices/gateway/common/api"
	"sourcebuild.cn/code/microservices/internal/env"
)

func ReverseProxy() gin.HandlerFunc {
	return func(c *gin.Context) {
		service, err := api.Client.SelectService(strings.Split(c.Request.URL.Path, "/")[1])
		if err != nil {
			if errors.Is(err, fapi.ErrServiceNotFound) {
				c.AbortWithStatusJSON(http.StatusBadRequest, fres.ResponseErr{
					Type:   1,
					Code:   fres.StatusInternalErr,
					ErrMsg: "没有可用的服务",
				})
				return
			}

			c.AbortWithStatusJSON(http.StatusBadRequest, fres.ResponseErr{
				Type:   1,
				Code:   fres.StatusInternalErr,
				ErrMsg: "服务繁忙",
			})
			return
		}

		if service.GetIP() == "" || service.GetPort() == "" {
			c.AbortWithStatusJSON(http.StatusBadRequest, fres.ResponseErr{
				Type:   0,
				Code:   fres.StatusClientErr,
				ErrMsg: "系统好像出了一些问题,请稍后再试",
			})
			return
		}

		remoteAddress, err := url.Parse("http://" + service.GetAddress())
		if err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, fres.ResponseErr{
				Type:   0,
				Code:   fres.StatusClientErr,
				ErrMsg: "系统好像出了一些问题,请稍后再试",
			})
			return
		}

		if c.Request.URL.Path == "/online/sse/connect" {
			proxy, err := newSSEReverseProxy(remoteAddress.String() + c.Request.URL.Path)
			if err != nil {
				c.AbortWithStatusJSON(http.StatusBadRequest, fres.ResponseErr{
					Type:   0,
					Code:   fres.StatusClientErr,
					ErrMsg: "系统好像出了一些问题,请稍后再试",
				})
				return
			}

			sw := newSafeSSEWriter(c.Writer)

			defer func() {
				if r := recover(); r != nil {
					env.Then(env.Development, func() {
						log.Printf("SSE proxy panic recovered: %v", r)
					})
				}
			}()

			proxy.ServeHTTP(sw, c.Request)
			return
		}

		proxy := httputil.NewSingleHostReverseProxy(remoteAddress)
		proxy.Transport = otelhttp.NewTransport(http.DefaultTransport)
		proxy.ServeHTTP(c.Writer, c.Request)
	}
}

type safeSSEWriter struct {
	http.ResponseWriter
	flusher http.Flusher
	closed  bool
}

func newSafeSSEWriter(w http.ResponseWriter) *safeSSEWriter {
	sw := &safeSSEWriter{ResponseWriter: w}
	if f, ok := w.(http.Flusher); ok {
		sw.flusher = f
	}
	return sw
}

func (sw *safeSSEWriter) Write(b []byte) (int, error) {
	if sw.closed {
		return 0, io.EOF
	}
	n, err := sw.ResponseWriter.Write(b)
	if err != nil && isClosedConnError(err) {
		sw.closed = true
		return n, nil
	}
	return n, err
}

func (sw *safeSSEWriter) Flush() {
	if sw.closed || sw.flusher == nil {
		return
	}
	defer func() {
		if r := recover(); r != nil {
			sw.closed = true
			log.Printf("SSE Flush panic recovered: %v", r)
		}
	}()
	sw.flusher.Flush()
}

func isClosedConnError(err error) bool {
	if err == nil {
		return false
	}
	return errors.Is(err, io.EOF) ||
		errors.Is(err, net.ErrClosed) ||
		strings.Contains(err.Error(), "connection reset by peer") ||
		strings.Contains(err.Error(), "broken pipe") ||
		strings.Contains(err.Error(), "client disconnected") ||
		strings.Contains(err.Error(), "write: broken pipe")
}

func newSSEReverseProxy(targetURL string) (*httputil.ReverseProxy, error) {
	target, err := url.Parse(targetURL)
	if err != nil {
		return nil, fmt.Errorf("parse target url failed: %w", err)
	}

	rewrite := func(preq *httputil.ProxyRequest) {
		preq.Out.URL.Scheme = target.Scheme
		preq.Out.URL.Host = target.Host
		preq.Out.URL.Path = target.Path
		preq.Out.URL.RawQuery = target.RawQuery
		preq.Out.Host = target.Host

		preq.Out.Header.Set("Accept", "text/event-stream")
		preq.Out.Header.Set("Cache-Control", "no-cache")
		preq.Out.Header.Set("Connection", "keep-alive")

		preq.Out.Header.Del("Accept-Encoding")

		preq.SetXForwarded()
	}

	errorHandler := func(w http.ResponseWriter, r *http.Request, err error) {
		if isClosedConnError(err) {
			log.Printf("SSE client disconnected: %s %s", r.Method, r.URL)
			return
		}
		http.Error(w, fmt.Sprintf("proxy error: %v", err), http.StatusInternalServerError)
	}

	proxy := &httputil.ReverseProxy{
		Rewrite:      rewrite,
		ErrorHandler: errorHandler,
		Transport: otelhttp.NewTransport(&http.Transport{
			DisableCompression: true,
		}),
	}

	return proxy, nil
}
