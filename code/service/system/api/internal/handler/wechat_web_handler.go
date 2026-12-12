package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/system/api/internal/logic"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
	"sourcebuild.cn/code/microservices/system/api/internal/types"
)

func QueryWechatWebMenuHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		resp, err := (&logic.WechatWebLogic{Svc: svcCtx}).QueryWechatWebMenu()
		fres.ResponseOtel(c, resp, err)
	}
}

func SaveWechatWebMenuHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req types.SaveWechatWebMenuRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&logic.WechatWebLogic{Svc: svcCtx}).SaveWechatWebMenu(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func ReleaseWechatWebMenuHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		resp, err := (&logic.WechatWebLogic{Svc: svcCtx}).ReleaseWechatWebMenu()
		fres.ResponseOtel(c, resp, err)
	}
}
