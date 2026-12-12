package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/system/api/internal/logic"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
)

func MainStationPromptsHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		keyID := c.Query("key_id")
		if keyID == "" || len(keyID) > 64 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "签名密钥 ID 无效"})
			return
		}
		resp, err := (&logic.MainStationPromptsLogic{
			Ctx: c.Request.Context(), PG: svcCtx.PG.WithContext(c.Request.Context()), Etcd: svcCtx.Etcd,
		}).GetPrompts(keyID)
		fres.ResponseOtel(c, resp, err)
	}
}
