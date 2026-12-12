package specialdiagnosis

import (
	"context"

	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/geo/api/internal/access"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
	"sourcebuild.cn/code/microservices/geo/internal/diagnosistask"
)

type Logic struct {
	PG         *gorm.DB
	Ctx        context.Context
	Svc        *svc.ServiceContext
	TenantID   string
	UserID     uint
	PlatformID string
}

func success(result any) (any, error) {
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "操作成功", Result: result}, nil
}

func diagnosticError(message string, err error) (any, error) {
	if err == nil {
		return fres.ClientErrResp(fres.StatusClientErr, message)
	}
	return fres.InternalErrResp(fres.StatusInternalErr, message, err)
}

func (l *Logic) canViewTenantReports() bool {
	allowed, err := access.CanManageTenantForPlatform(l.Ctx, l.PlatformID, l.UserID)
	if err != nil {
		flog.Warn("读取专项诊断租户权限失败", zap.Error(err))
	}
	return err == nil && allowed
}

func (l *Logic) payer() diagnosistask.Payer {
	return diagnosistask.Payer{TenantId: l.TenantID, UserId: l.UserID, PlatformId: l.PlatformID}
}
