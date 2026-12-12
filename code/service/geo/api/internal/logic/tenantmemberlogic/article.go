package tenantmemberlogic

import (
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
	"sourcebuild.cn/code/microservices/geo/models"
	"sourcebuild.cn/code/microservices/internal/scopes"
)

type ArticleLogic struct {
	PG       *gorm.DB
	Svc      *svc.ServiceContext
	TenantId string
	UserId   uint
}

// GetArticle 查询文章详情
func (l *ArticleLogic) GetArticle(id uint) (any, error) {
	var article models.Article
	tx, err := fit.HandleGormQueryErrorFromTx(l.PG.Scopes(scopes.WithTenant(l.TenantId)).Where("id = ?", id).First(&article))
	if err != nil {
		flog.Error("query article failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "文章不存在")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: article,
	}, nil
}
