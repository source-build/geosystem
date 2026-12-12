package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/system/api/internal/logic"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
)

func SyncMainStationPromptsHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		resp, err := (&logic.CustomerPromptSyncLogic{Ctx: c.Request.Context(), Svc: svcCtx}).SyncPrompts()
		fres.ResponseOtel(c, resp, err)
	}
}
