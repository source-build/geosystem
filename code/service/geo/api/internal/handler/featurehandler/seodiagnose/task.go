package seodiagnose

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"net/http"
	logic "sourcebuild.cn/code/microservices/geo/api/internal/logic/featurelogic/seodiagnose"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
	req "sourcebuild.cn/code/microservices/geo/api/internal/types/featurereq/seodiagnose"
	"sourcebuild.cn/code/microservices/internal/httputil"
	"sourcebuild.cn/code/microservices/internal/reqheader"
	"strconv"
)

func requestLogic(c *gin.Context, svcCtx *svc.ServiceContext) (*logic.TaskLogic, bool) {
	userID, err := reqheader.ExtractUserId(c)
	if err != nil || userID == 0 {
		fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "用户身份缺失"})
		return nil, false
	}
	platformID, _ := reqheader.ExtractPlatformId(c)
	return &logic.TaskLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Ctx: c.Request.Context(), TenantId: reqheader.ExtractTenantIdAllowEmpty(c), UserId: userID, PlatformId: platformID}, true
}

func OptionsHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		l, ok := requestLogic(c, svcCtx)
		if !ok {
			return
		}
		resp, err := l.Options()
		fres.ResponseOtel(c, resp, err)
	}
}

func CreateHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64*1024)
		input, ok := httputil.BindAndValidate[req.CreateTaskRequest](c)
		if !ok {
			return
		}
		l, ok := requestLogic(c, svcCtx)
		if !ok {
			return
		}
		resp, err := l.Create(input)
		fres.ResponseOtel(c, resp, err)
	}
}

func ListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input req.ListTaskRequest
		input.Page = 1
		input.PageSize = 10
		if err := c.ShouldBind(&input); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "分页参数错误"})
			return
		}
		if err := fit.Validate(input); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}
		l, ok := requestLogic(c, svcCtx)
		if !ok {
			return
		}
		resp, err := l.List(&input)
		fres.ResponseOtel(c, resp, err)
	}
}

func DetailHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseUint(c.Param("id"), 10, 64)
		if err != nil || id == 0 || uint64(uint(id)) != id {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "任务ID错误"})
			return
		}
		l, ok := requestLogic(c, svcCtx)
		if !ok {
			return
		}
		resp, err := l.Detail(uint(id))
		fres.ResponseOtel(c, resp, err)
	}
}
