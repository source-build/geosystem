package tenantlogic

import (
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/user/models"
)

type TenantLogic struct {
	DB *gorm.DB
}

// TenantOptions 租户选项列表
func (l *TenantLogic) TenantOptions() (any, error) {
	var rows []map[string]interface{}
	err := fit.HandleGormQueryError(l.DB.Model(&models.Tenant{}).Select("id, tenant_id, tenant_name").Where("status IN (0,2)").Order("id ASC").Find(&rows).Error)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "获取租户列表失败")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: rows,
	}, nil
}
