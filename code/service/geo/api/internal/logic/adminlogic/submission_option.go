package adminlogic

import (
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
	"sourcebuild.cn/code/microservices/geo/api/internal/types/adminreq"
	"sourcebuild.cn/code/microservices/geo/consts/bizstatus"
	"sourcebuild.cn/code/microservices/geo/models"
)

type SubmissionOptionLogic struct {
	PG  *gorm.DB
	Svc *svc.ServiceContext
}

// CreateSubmissionOption 新增投稿筛选项
func (l *SubmissionOptionLogic) CreateSubmissionOption(req adminreq.CreateSubmissionOptionRequest) (any, error) {
	option := models.SubmissionOption{
		Type:   bizstatus.SubmissionType(req.Type),
		Name:   req.Name,
		Sort:   req.Sort,
		Status: 1,
	}

	if err := l.PG.Create(&option).Error; err != nil {
		flog.Error("create submission_option failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "新增失败")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "新增成功",
		Result: option,
	}, nil
}

// EditSubmissionOption 编辑投稿筛选项
func (l *SubmissionOptionLogic) EditSubmissionOption(id uint, req adminreq.EditSubmissionOptionRequest) (any, error) {
	result := l.PG.Model(&models.SubmissionOption{}).Where("id = ?", id).Updates(map[string]interface{}{
		"type":   bizstatus.SubmissionType(req.Type),
		"name":   req.Name,
		"sort":   req.Sort,
		"status": req.Status,
	})
	if result.Error != nil {
		flog.Error("update submission_option failed", zap.Error(result.Error))
		return fres.InternalErrResp(fres.StatusInternalErr, "编辑失败")
	}
	if result.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "选项不存在")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "编辑成功",
	}, nil
}

// DeleteSubmissionOption 删除投稿筛选项(字典数据,硬删除)
func (l *SubmissionOptionLogic) DeleteSubmissionOption(id uint) (any, error) {
	result := l.PG.Unscoped().Where("id = ?", id).Delete(&models.SubmissionOption{})
	if result.Error != nil {
		flog.Error("delete submission_option failed", zap.Error(result.Error))
		return fres.InternalErrResp(fres.StatusInternalErr, "删除失败")
	}
	if result.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "选项不存在")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "删除成功",
	}, nil
}

// GetSubmissionOption 获取投稿筛选项详情
func (l *SubmissionOptionLogic) GetSubmissionOption(id uint) (any, error) {
	var option models.SubmissionOption
	tx, err := fit.HandleGormQueryErrorFromTx(l.PG.Where("id = ?", id).First(&option))
	if err != nil {
		flog.Error("query submission_option failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "选项不存在")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: option,
	}, nil
}

// SubmissionOptionList 查询投稿筛选项列表(分页)
func (l *SubmissionOptionLogic) SubmissionOptionList(req adminreq.QuerySubmissionOptionListRequest) (any, error) {
	buildQuery := func() *gorm.DB {
		q := l.PG.Model(&models.SubmissionOption{})
		if req.Type > 0 {
			q = q.Where("type = ?", req.Type)
		}
		if req.Name != "" {
			q = q.Where("name ILIKE ?", "%"+req.Name+"%")
		}
		if req.Status != nil {
			q = q.Where("status = ?", *req.Status)
		}
		return q
	}

	var total int64
	if err := fit.HandleGormQueryError(buildQuery().Count(&total).Error); err != nil {
		flog.Error("count submission_option failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	var rows []models.SubmissionOption
	if err := fit.HandleGormQueryError(buildQuery().Order("type ASC, sort ASC, id ASC").Offset(req.Offset()).Limit(req.PageSize).Find(&rows).Error); err != nil {
		flog.Error("query submission_option list failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "查询成功",
		Result: fit.H{
			"total": total,
			"rows":  rows,
		},
	}, nil
}

// SubmissionOptionAll 全部启用选项
func (l *SubmissionOptionLogic) SubmissionOptionAll() (any, error) {
	var options []map[string]interface{}
	if err := fit.HandleGormQueryError(l.PG.Model(&models.SubmissionOption{}).Where("status = 1").Select("id, type, name, sort").Order("type ASC, sort ASC, id ASC").Find(&options).Error); err != nil {
		flog.Error("query submission_option all failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: options,
	}, nil
}
