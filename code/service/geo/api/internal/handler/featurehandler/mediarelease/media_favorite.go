package mediarelease

import (
	"sourcebuild.cn/code/microservices/geo/api/internal/handler/handlerutil"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	modulelogic "sourcebuild.cn/code/microservices/geo/api/internal/logic/featurelogic/mediarelease"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
	modulereq "sourcebuild.cn/code/microservices/geo/api/internal/types/featurereq/mediarelease"
)

func CreateMediaFavoriteGroupHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req modulereq.CreateMediaFavoriteGroupRequest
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

		resp, err := (&modulelogic.MediaFavoriteLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, TenantId: tenantId, UserId: userId}).CreateMediaFavoriteGroup(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func EditMediaFavoriteGroupHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：id必须为正整数"})
			return
		}

		var req modulereq.EditMediaFavoriteGroupRequest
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

		resp, err := (&modulelogic.MediaFavoriteLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, TenantId: tenantId, UserId: userId}).EditMediaFavoriteGroup(uint(id), req)
		fres.ResponseOtel(c, resp, err)
	}
}

func DeleteMediaFavoriteGroupHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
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

		resp, err := (&modulelogic.MediaFavoriteLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, TenantId: tenantId, UserId: userId}).DeleteMediaFavoriteGroup(uint(id))
		fres.ResponseOtel(c, resp, err)
	}
}

func MediaFavoriteGroupListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantId, userId, ok := handlerutil.ExtractTenantUser(c)
		if !ok {
			return
		}

		resp, err := (&modulelogic.MediaFavoriteLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, TenantId: tenantId, UserId: userId}).MediaFavoriteGroupList()
		fres.ResponseOtel(c, resp, err)
	}
}

func CreateMediaFavoriteHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req modulereq.CreateMediaFavoriteRequest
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

		resp, err := (&modulelogic.MediaFavoriteLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, TenantId: tenantId, UserId: userId}).CreateMediaFavorite(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func DeleteMediaFavoriteHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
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

		resp, err := (&modulelogic.MediaFavoriteLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, TenantId: tenantId, UserId: userId}).DeleteMediaFavorite(uint(id))
		fres.ResponseOtel(c, resp, err)
	}
}

func DeleteMediaFavoriteByMediaHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		mediaID, err := strconv.Atoi(c.Param("media_id"))
		if err != nil || mediaID <= 0 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：media_id必须为正整数"})
			return
		}

		tenantId, userId, ok := handlerutil.ExtractTenantUser(c)
		if !ok {
			return
		}

		resp, err := (&modulelogic.MediaFavoriteLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, TenantId: tenantId, UserId: userId}).DeleteMediaFavoriteByMedia(uint(mediaID))
		fres.ResponseOtel(c, resp, err)
	}
}

func MediaFavoriteListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req modulereq.QueryMediaFavoriteListRequest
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

		resp, err := (&modulelogic.MediaFavoriteLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, TenantId: tenantId, UserId: userId}).MediaFavoriteList(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func MediaFavoriteIdsHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantId, userId, ok := handlerutil.ExtractTenantUser(c)
		if !ok {
			return
		}

		resp, err := (&modulelogic.MediaFavoriteLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, TenantId: tenantId, UserId: userId}).MediaFavoriteIds()
		fres.ResponseOtel(c, resp, err)
	}
}
