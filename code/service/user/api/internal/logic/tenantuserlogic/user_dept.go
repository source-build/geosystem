package tenantuserlogic

import (
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/user/models"
)

type UserDeptLogic struct {
	DB       *gorm.DB
	TenantId string
	UserId   uint
}

// UserDeptInfo 查询用户所属租户与部门
func (l *UserDeptLogic) UserDeptInfo() (any, error) {
	result := fit.H{
		"tenant_id":   l.TenantId,
		"tenant_name": "",
		"dept_id":     0,
		"dept_name":   "",
	}

	if l.TenantId == "" {
		return fres.ResponseOK{
			Code:   fres.StatusOK,
			Msg:    "查询成功",
			Result: result,
		}, nil
	}

	var tenant models.Tenant
	if _, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("tenant_name").Take(&tenant, "tenant_id = ?", l.TenantId)); err != nil {
		flog.Error("查询租户名称失败", zap.Error(err))
	}
	result["tenant_name"] = tenant.TenantName

	var member models.DeptMember
	if _, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("dept_id").Take(&member, "tenant_id = ? AND user_id = ?", l.TenantId, l.UserId)); err != nil {
		flog.Error("查询部门成员失败", zap.Error(err))
	}
	if member.DeptId > 0 {
		result["dept_id"] = member.DeptId
		var dept models.Dept
		if _, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("dept_name").Take(&dept, "id = ?", member.DeptId)); err != nil {
			flog.Error("查询部门名称失败", zap.Error(err))
		}
		result["dept_name"] = dept.DeptName
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: result,
	}, nil
}
