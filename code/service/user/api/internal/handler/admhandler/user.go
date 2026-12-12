package admhandler

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/user/api/internal/logic/admlogic"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
	"sourcebuild.cn/code/microservices/user/api/internal/types/admreq"
)

func QueryUserListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req admreq.QueryUserListRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&admlogic.UserLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).QueryUserList(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func GetUserStatusCountHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req admreq.GetUserStatusCountRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&admlogic.UserLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).GetUserStatusCount(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func GetUserPlatformTypeCountHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		resp, err := (&admlogic.UserLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).GetUserPlatformTypeCount()
		fres.ResponseOtel(c, resp, err)
	}
}

func QueryLoginRecordListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req admreq.QueryLoginRecordListRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&admlogic.UserLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).QueryLoginRecordList(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func BatchUserInfoHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req admreq.BatchUserInfoRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&admlogic.UserLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).BatchUserInfo(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func SearchUserHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req admreq.SearchUserRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}

		resp, err := (&admlogic.UserLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).SearchUser(req)
		fres.ResponseOtel(c, resp, err)
	}
}
