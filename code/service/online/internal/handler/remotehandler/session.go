package remotehandler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/internal/reqheader"
	"sourcebuild.cn/code/microservices/online/internal/logic/remotelogic"
	"sourcebuild.cn/code/microservices/online/internal/remotecontrol"
	"sourcebuild.cn/code/microservices/online/internal/types/remotereq"
)

func requestLogic(c *gin.Context, manager *remotecontrol.Manager) (*remotelogic.SessionLogic, bool) {
	user, err := reqheader.ExtractUserId(c)
	if err != nil || user == 0 {
		fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "用户身份无效"})
		return nil, false
	}
	platform, err := reqheader.ExtractPlatformId(c)
	if err != nil {
		fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "平台身份无效"})
		return nil, false
	}
	return &remotelogic.SessionLogic{Ctx: c.Request.Context(), Manager: manager, Origin: c.GetHeader("Origin"), Identity: remotecontrol.Identity{UserID: user, TenantID: reqheader.ExtractTenantIdAllowEmpty(c), PlatformID: platform}}, true
}

func CreateHandler(manager *remotecontrol.Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
		var request remotereq.CreateSessionRequest
		if err := c.ShouldBind(&request); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "远控参数错误"})
			return
		}
		if err := fit.Validate(request); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}
		logic, ok := requestLogic(c, manager)
		if !ok {
			return
		}
		response, err := logic.Create(request)
		fres.ResponseOtel(c, response, err)
	}
}

func RevokeHandler(manager *remotecontrol.Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		id := c.Param("id")
		if !remotecontrol.ValidID(id) {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "远控会话标识无效"})
			return
		}
		logic, ok := requestLogic(c, manager)
		if !ok {
			return
		}
		response, err := logic.Revoke(id)
		fres.ResponseOtel(c, response, err)
	}
}
