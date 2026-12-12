package adminhandler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/geo/api/internal/logic/adminlogic"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
	"sourcebuild.cn/code/microservices/geo/api/internal/types/adminreq"
)

func CreateSubmissionMediaHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req adminreq.CreateSubmissionMediaRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&adminlogic.SubmissionMediaLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx}).CreateSubmissionMedia(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func EditSubmissionMediaHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：id必须为正整数"})
			return
		}

		var req adminreq.EditSubmissionMediaRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&adminlogic.SubmissionMediaLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx}).EditSubmissionMedia(uint(id), req)
		fres.ResponseOtel(c, resp, err)
	}
}

func ToggleSubmissionMediaStatusHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：id必须为正整数"})
			return
		}

		resp, err := (&adminlogic.SubmissionMediaLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx}).ToggleSubmissionMediaStatus(uint(id))
		fres.ResponseOtel(c, resp, err)
	}
}

func BatchUpdateSubmissionMediaStatusHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req adminreq.BatchUpdateSubmissionMediaStatusRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&adminlogic.SubmissionMediaLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx}).BatchUpdateSubmissionMediaStatus(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func DeleteSubmissionMediaHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：id必须为正整数"})
			return
		}

		resp, err := (&adminlogic.SubmissionMediaLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx}).DeleteSubmissionMedia(uint(id))
		fres.ResponseOtel(c, resp, err)
	}
}

func GetSubmissionMediaHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：id必须为正整数"})
			return
		}

		resp, err := (&adminlogic.SubmissionMediaLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx}).GetSubmissionMedia(uint(id))
		fres.ResponseOtel(c, resp, err)
	}
}

func SubmissionMediaListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req adminreq.QuerySubmissionMediaListRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&adminlogic.SubmissionMediaLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx}).SubmissionMediaList(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func CheckSubmissionMediaNameHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		name := c.Query("name")
		if name == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：name不能为空"})
			return
		}

		resp, err := (&adminlogic.SubmissionMediaLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx}).CheckSubmissionMediaName(name)
		fres.ResponseOtel(c, resp, err)
	}
}
