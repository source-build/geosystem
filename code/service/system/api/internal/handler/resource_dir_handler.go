package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/system/api/internal/logic"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
)

func QueryStaticResourceHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		isDir := c.Query("isDir")
		keyParam := c.Query("key")
		if keyParam == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "key不能为空"})
			return
		}

		resp, err := (&logic.ResourceDirLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).QueryStaticResource(keyParam, isDir)
		fres.ResponseOtel(c, resp, err)
	}
}

func QueryStaticResourceUploadHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		isDir := c.Query("isDir")
		keyParam := c.Query("key")
		if keyParam == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "key不能为空"})
			return
		}

		resp, err := (&logic.ResourceDirLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).QueryStaticResourceUpload(keyParam, isDir)
		fres.ResponseOtel(c, resp, err)
	}
}
