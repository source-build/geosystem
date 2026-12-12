package tenantlogic

import (
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/utils/sqlutil"
	"sourcebuild.cn/code/microservices/user/api/internal/types/tenantreq"
	"sourcebuild.cn/code/microservices/user/models"
)

type DeptLogic struct {
	DB       *gorm.DB
	TenantId string
}

// CreateDept  创建部门
func (l *DeptLogic) CreateDept(req tenantreq.CommonDeptRequest) (any, error) {
	var dept models.Dept
	count, err := sqlutil.Count(l.DB.Model(&dept).Where("tenant_id = ? AND dept_name = ?", l.TenantId, req.DeptName), 1)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	if count > 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "部门名称已存在")
	}

	if req.ParentId > 0 {
		c1, err := sqlutil.Count(l.DB.Table(dept.TableName()).Where("id = ?", req.ParentId), 1)
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
		}

		if c1 == 0 {
			return fres.ClientErrResp(fres.StatusClientErr, "所选的上级部门不存在")
		}
	}

	err = l.DB.Create(&models.Dept{
		TenantId:       l.TenantId,
		Number:         req.Number,
		DeptName:       req.DeptName,
		DeptNumber:     req.DeptNumber,
		Tel:            req.Tel,
		PersonChargeId: req.PersonChargeId,
		ParentId:       req.ParentId,
		Status:         1,
	}).Error
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}

// EditDept 编辑部门
func (l *DeptLogic) EditDept(id string, req tenantreq.CommonDeptRequest) (any, error) {
	var dept models.Dept
	tx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id").Take(&dept, "tenant_id = ? AND id = ?", l.TenantId, id))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "部门不存在")
	}

	if req.ParentId > 0 && req.ParentId == dept.ID {
		return fres.ClientErrResp(fres.StatusClientErr, "所选的上级部门不能是当前部门")
	}

	err = l.DB.Model(&dept).Updates(map[string]any{
		"number":           req.Number,
		"dept_name":        req.DeptName,
		"dept_number":      req.DeptNumber,
		"tel":              req.Tel,
		"person_charge_id": req.PersonChargeId,
		"parent_id":        req.ParentId,
	}).Error
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}

// DelDept 删除部门
func (l *DeptLogic) DelDept(id string) (any, error) {
	count, err := sqlutil.Count(l.DB.Model(&models.Dept{}).Where("tenant_id = ? AND parent_id = ?", l.TenantId, id), 1)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	if count > 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "只能删除空部门，当前部门下有子部门")
	}

	count, err = sqlutil.Count(l.DB.Model(&models.DeptMember{}).Where("tenant_id = ? AND dept_id = ?", l.TenantId, id), 1)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	if count > 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "删除失败，部门下存在人员")
	}

	if res := l.DB.Unscoped().Where("tenant_id = ? AND (id = ? OR parent_id = ?)", l.TenantId, id, id).Delete(&models.Dept{}); res.Error != nil {
		flog.Error("", zap.Error(res.Error))
		return fres.InternalErrResp(fres.StatusInternalErr, res.Error.Error())
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}

// DeptList 部门列表
func (l *DeptLogic) DeptList() (any, error) {
	var rows []map[string]any
	tx := l.DB.Model(&models.Dept{}).Order("number DESC, created_at DESC")
	if l.TenantId != "" {
		tx.Where("tenant_id = ?", l.TenantId)
	}

	err := fit.HandleGormQueryError(tx.Find(&rows).Error)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "操作成功",
		Result: rows,
	}, nil
}

// DeptOptions 部门选项列表（用于前端下拉选择）
func (l *DeptLogic) DeptOptions() (any, error) {
	var rows []map[string]any
	tx := l.DB.Model(&models.Dept{}).Select("id,parent_id,dept_name").Where("status = ?", 1).Order("number DESC, created_at DESC")

	if l.TenantId != "" {
		tx.Where("tenant_id = ?", l.TenantId)
	}

	err := fit.HandleGormQueryError(tx.Find(&rows).Error)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "操作成功",
		Result: rows,
	}, nil
}
