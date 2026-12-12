package apireport

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/frpc"
	"go.uber.org/zap"
	"sourcebuild.cn/code/microservices/internal/pb/systempb"
)

func Report(engine *gin.Engine, serviceName string) {
	conn, err := frpc.NewClient("system")
	if err != nil {
		flog.Error("API路由上报失败：连接系统服务失败", zap.Error(err))
		return
	}
	defer conn.Close()

	ginRoutes := engine.Routes()
	routes := make([]*systempb.ApiRouteItem, 0, len(ginRoutes))
	for _, r := range ginRoutes {
		routes = append(routes, &systempb.ApiRouteItem{
			Path:   r.Path,
			Method: r.Method,
		})
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	_, err = systempb.NewApiResourceClient(conn).ReportApiRoutes(ctx, &systempb.ReportApiRoutesRequest{
		Service: serviceName,
		Routes:  routes,
	})
	if err != nil {
		flog.Error("API路由上报失败", zap.String("service", serviceName), zap.Error(err))
		return
	}

	flog.Info("API路由上报成功", zap.String("service", serviceName), zap.Int("count", len(routes)))
}
