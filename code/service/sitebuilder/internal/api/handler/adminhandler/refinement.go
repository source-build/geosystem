package adminhandler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/internal/httputil"
	"sourcebuild.cn/code/microservices/internal/reqheader"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/api/logic/adminlogic"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/svc"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/types/adminreq"
)

func ListRefinementReviewHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := httputil.BindAndValidate[adminreq.ListRefinementReviewRequest](c)
		if !ok {
			return
		}
		resp, err := (&adminlogic.RefinementLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Ctx: c.Request.Context()}).ListPendingCalls(*req)
		fres.ResponseOtel(c, resp, err)
	}
}

func ReviewRefinementCallHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：id必须为正整数"})
			return
		}
		operatorID, err := reqheader.ExtractUserId(c)
		if err != nil || operatorID <= 0 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "无法识别操作管理员"})
			return
		}
		req, ok := httputil.BindAndValidate[adminreq.ReviewRefinementCallRequest](c)
		if !ok {
			return
		}
		resp, err := (&adminlogic.RefinementLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Ctx: c.Request.Context()}).ReviewCall(uint(id), operatorID, *req)
		fres.ResponseOtel(c, resp, err)
	}
}
