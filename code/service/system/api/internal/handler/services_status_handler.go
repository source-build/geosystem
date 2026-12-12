package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/system/api/internal/logic"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
)

func QueryServiceStatusHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		resp, err := (&logic.ServiceStatusLogic{Svc: svcCtx}).QueryServiceStatus()
		fres.ResponseOtel(c, resp, err)
	}
}

func QueryServiceStatusOverviewHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		resp, err := (&logic.ServiceStatusLogic{Svc: svcCtx}).QueryServiceStatusOverview()
		fres.ResponseOtel(c, resp, err)
	}
}
