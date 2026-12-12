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

func CreateSubmissionOptionHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req adminreq.CreateSubmissionOptionRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&adminlogic.SubmissionOptionLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx}).CreateSubmissionOption(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func EditSubmissionOptionHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：id必须为正整数"})
			return
		}

		var req adminreq.EditSubmissionOptionRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&adminlogic.SubmissionOptionLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx}).EditSubmissionOption(uint(id), req)
		fres.ResponseOtel(c, resp, err)
	}
}

func DeleteSubmissionOptionHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：id必须为正整数"})
			return
		}

		resp, err := (&adminlogic.SubmissionOptionLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx}).DeleteSubmissionOption(uint(id))
		fres.ResponseOtel(c, resp, err)
	}
}

func GetSubmissionOptionHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：id必须为正整数"})
			return
		}

		resp, err := (&adminlogic.SubmissionOptionLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx}).GetSubmissionOption(uint(id))
		fres.ResponseOtel(c, resp, err)
	}
}

func SubmissionOptionListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req adminreq.QuerySubmissionOptionListRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&adminlogic.SubmissionOptionLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx}).SubmissionOptionList(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func SubmissionOptionAllHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		resp, err := (&adminlogic.SubmissionOptionLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx}).SubmissionOptionAll()
		fres.ResponseOtel(c, resp, err)
	}
}
