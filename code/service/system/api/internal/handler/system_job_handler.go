package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/internal/reqheader"
	"sourcebuild.cn/code/microservices/system/api/internal/logic"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
	"sourcebuild.cn/code/microservices/system/api/internal/types"
)

func QuerySystemJobListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req types.SystemJobListRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := newSystemJobLogic(c, svcCtx).QuerySystemJobList(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func GetSystemJobHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if id == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "id不能为空"})
			return
		}

		resp, err := newSystemJobLogic(c, svcCtx).GetSystemJob(id)
		fres.ResponseOtel(c, resp, err)
	}
}

func CreateSystemJobHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req types.CreateSystemJobRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		operatorID, ok := extractOperatorID(c)
		if !ok {
			return
		}
		resp, err := newSystemJobLogic(c, svcCtx).CreateSystemJob(req, operatorID)
		fres.ResponseOtel(c, resp, err)
	}
}

func UpdateSystemJobHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if id == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "id不能为空"})
			return
		}

		var req types.UpdateSystemJobRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		operatorID, ok := extractOperatorID(c)
		if !ok {
			return
		}
		resp, err := newSystemJobLogic(c, svcCtx).UpdateSystemJob(id, req, operatorID)
		fres.ResponseOtel(c, resp, err)
	}
}

func StartSystemJobHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if id == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "id不能为空"})
			return
		}
		operatorID, ok := extractOperatorID(c)
		if !ok {
			return
		}

		resp, err := newSystemJobLogic(c, svcCtx).StartSystemJob(id, operatorID)
		fres.ResponseOtel(c, resp, err)
	}
}

func StopSystemJobHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if id == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "id不能为空"})
			return
		}
		operatorID, ok := extractOperatorID(c)
		if !ok {
			return
		}

		resp, err := newSystemJobLogic(c, svcCtx).StopSystemJob(id, operatorID)
		fres.ResponseOtel(c, resp, err)
	}
}

func RunSystemJobHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if id == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "id不能为空"})
			return
		}
		operatorID, ok := extractOperatorID(c)
		if !ok {
			return
		}

		resp, err := newSystemJobLogic(c, svcCtx).RunSystemJob(id, operatorID)
		fres.ResponseOtel(c, resp, err)
	}
}

func DeleteSystemJobHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if id == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "id不能为空"})
			return
		}

		resp, err := newSystemJobLogic(c, svcCtx).DeleteSystemJob(id)
		fres.ResponseOtel(c, resp, err)
	}
}

func newSystemJobLogic(c *gin.Context, svcCtx *svc.ServiceContext) *logic.SystemJobLogic {
	return &logic.SystemJobLogic{
		PG:   svcCtx.PG.WithContext(c.Request.Context()),
		Etcd: svcCtx.Etcd,
		Ctx:  c.Request.Context(),
	}
}

func extractOperatorID(c *gin.Context) (uint, bool) {
	operatorID, err := reqheader.ExtractUserId(c)
	if err != nil {
		fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
		return 0, false
	}
	return operatorID, true
}
