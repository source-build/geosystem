package creation

import (
	"sourcebuild.cn/code/microservices/geo/api/internal/handler/handlerutil"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	modulelogic "sourcebuild.cn/code/microservices/geo/api/internal/logic/featurelogic/creation"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
	modulereq "sourcebuild.cn/code/microservices/geo/api/internal/types/featurereq/creation"
)

func CreateArticleClassHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req modulereq.CreateArticleClassRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		tenantId, userId, ok := handlerutil.ExtractTenantUser(c)
		if !ok {
			return
		}

		resp, err := (&modulelogic.ArticleClassLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, TenantId: tenantId, UserId: userId}).CreateArticleClass(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func EditArticleClassHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：id必须为正整数"})
			return
		}

		var req modulereq.EditArticleClassRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		tenantId, userId, ok := handlerutil.ExtractTenantUser(c)
		if !ok {
			return
		}

		resp, err := (&modulelogic.ArticleClassLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, TenantId: tenantId, UserId: userId}).EditArticleClass(uint(id), req)
		fres.ResponseOtel(c, resp, err)
	}
}

func DeleteArticleClassHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：id必须为正整数"})
			return
		}

		tenantId, userId, ok := handlerutil.ExtractTenantUser(c)
		if !ok {
			return
		}

		resp, err := (&modulelogic.ArticleClassLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, TenantId: tenantId, UserId: userId}).DeleteArticleClass(uint(id))
		fres.ResponseOtel(c, resp, err)
	}
}

func GetArticleClassHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：id必须为正整数"})
			return
		}

		tenantId, userId, ok := handlerutil.ExtractTenantUser(c)
		if !ok {
			return
		}

		resp, err := (&modulelogic.ArticleClassLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, TenantId: tenantId, UserId: userId}).GetArticleClass(uint(id))
		fres.ResponseOtel(c, resp, err)
	}
}

func ArticleClassOptionsHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantId, userId, ok := handlerutil.ExtractTenantUser(c)
		if !ok {
			return
		}

		resp, err := (&modulelogic.ArticleClassLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, TenantId: tenantId, UserId: userId}).ArticleClassOptions()
		fres.ResponseOtel(c, resp, err)
	}
}

func ArticleClassListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req modulereq.QueryArticleClassListRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		tenantId, userId, ok := handlerutil.ExtractTenantUser(c)
		if !ok {
			return
		}

		resp, err := (&modulelogic.ArticleClassLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, TenantId: tenantId, UserId: userId}).ArticleClassList(req)
		fres.ResponseOtel(c, resp, err)
	}
}
