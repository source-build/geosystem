package tenantuserlogic

import (
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/user/models"
)

type PricingLogic struct {
	DB       *gorm.DB
	TenantId string
}

// PricingInfo 查询所属租户的定价信息
func (l *PricingLogic) PricingInfo() (any, error) {
	var pricing models.TenantPricing
	tx, err := fit.HandleGormQueryErrorFromTx(l.DB.Take(&pricing, "tenant_id = ?", l.TenantId))
	if err != nil {
		flog.Error("查询租户定价失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "定价信息不存在")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: pricing,
	}, nil
}
