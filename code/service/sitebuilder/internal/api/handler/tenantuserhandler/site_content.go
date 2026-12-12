package tenantuserhandler

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/internal/httputil"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/api/logic/tenantuserlogic"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/svc"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/types/tenantuserreq"
)

func siteContentActionHandler(svcCtx *svc.ServiceContext, action func(*tenantuserlogic.SiteLogic, uint) (any, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, userID, ok := extractTenantUser(c)
		if !ok {
			return
		}
		id, ok := parseID(c)
		if !ok {
			return
		}
		resp, err := action(newSiteLogic(c, svcCtx, tenantID, userID), id)
		fres.ResponseOtel(c, resp, err)
	}
}

func siteContentRequestHandler[T any](svcCtx *svc.ServiceContext, action func(*tenantuserlogic.SiteLogic, uint, T) (any, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, userID, ok := extractTenantUser(c)
		if !ok {
			return
		}
		id, ok := parseID(c)
		if !ok {
			return
		}
		req, ok := httputil.BindAndValidate[T](c)
		if !ok {
			return
		}
		resp, err := action(newSiteLogic(c, svcCtx, tenantID, userID), id, *req)
		fres.ResponseOtel(c, resp, err)
	}
}

func SiteCarouselGroupListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return siteContentRequestHandler(svcCtx, func(l *tenantuserlogic.SiteLogic, id uint, req tenantuserreq.QuerySiteContentRequest) (any, error) {
		return l.SiteContentGroupList(id, false, req)
	})
}

func SiteCarouselGroupOptionsHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return siteContentActionHandler(svcCtx, func(l *tenantuserlogic.SiteLogic, id uint) (any, error) { return l.SiteContentGroupOptions(id, false) })
}

func SaveSiteCarouselGroupHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return siteContentRequestHandler(svcCtx, func(l *tenantuserlogic.SiteLogic, id uint, req tenantuserreq.SaveSiteContentGroupRequest) (any, error) {
		return l.SaveSiteContentGroup(id, false, req)
	})
}

func ArchiveSiteCarouselGroupHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return siteContentActionHandler(svcCtx, func(l *tenantuserlogic.SiteLogic, id uint) (any, error) { return l.ArchiveSiteContentGroup(id, false) })
}

func SiteCarouselItemListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return siteContentRequestHandler(svcCtx, (*tenantuserlogic.SiteLogic).SiteCarouselItemList)
}

func SaveSiteCarouselItemHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return siteContentRequestHandler(svcCtx, (*tenantuserlogic.SiteLogic).SaveSiteCarouselItem)
}

func SortSiteCarouselItemsHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return siteContentRequestHandler(svcCtx, (*tenantuserlogic.SiteLogic).SortSiteCarouselItems)
}

func DeleteSiteCarouselItemHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return siteContentActionHandler(svcCtx, (*tenantuserlogic.SiteLogic).DeleteSiteCarouselItem)
}

func ReconcileSiteCarouselMediaHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return siteContentActionHandler(svcCtx, (*tenantuserlogic.SiteLogic).ReconcileSiteCarouselMedia)
}

func SiteArticleCategoryListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return siteContentRequestHandler(svcCtx, func(l *tenantuserlogic.SiteLogic, id uint, req tenantuserreq.QuerySiteContentRequest) (any, error) {
		return l.SiteContentGroupList(id, true, req)
	})
}

func SiteArticleCategoryOptionsHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return siteContentActionHandler(svcCtx, func(l *tenantuserlogic.SiteLogic, id uint) (any, error) { return l.SiteContentGroupOptions(id, true) })
}

func SaveSiteArticleCategoryHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return siteContentRequestHandler(svcCtx, func(l *tenantuserlogic.SiteLogic, id uint, req tenantuserreq.SaveSiteContentGroupRequest) (any, error) {
		return l.SaveSiteContentGroup(id, true, req)
	})
}

func ArchiveSiteArticleCategoryHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return siteContentActionHandler(svcCtx, func(l *tenantuserlogic.SiteLogic, id uint) (any, error) { return l.ArchiveSiteContentGroup(id, true) })
}

func SiteArticleListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return siteContentRequestHandler(svcCtx, (*tenantuserlogic.SiteLogic).SiteArticleList)
}

func GetSiteArticleHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return siteContentActionHandler(svcCtx, (*tenantuserlogic.SiteLogic).GetSiteArticle)
}

func SaveSiteArticleHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return siteContentRequestHandler(svcCtx, (*tenantuserlogic.SiteLogic).SaveSiteArticle)
}

func PublishSiteArticleHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return siteContentActionHandler(svcCtx, (*tenantuserlogic.SiteLogic).PublishSiteArticle)
}

func UnpublishSiteArticleHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return siteContentActionHandler(svcCtx, (*tenantuserlogic.SiteLogic).UnpublishSiteArticle)
}

func ReconcileSiteArticleMediaHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return siteContentActionHandler(svcCtx, (*tenantuserlogic.SiteLogic).ReconcileSiteArticleMedia)
}
