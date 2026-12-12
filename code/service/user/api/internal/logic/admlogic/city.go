package admlogic

import (
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/utils/sqlutil"
	"sourcebuild.cn/code/microservices/user/api/internal/types/admreq"
	"sourcebuild.cn/code/microservices/user/consts/bizcode"
	"sourcebuild.cn/code/microservices/user/models"
)

type CityLogic struct {
	DB *gorm.DB
}

// CityList 城市列表
func (l *CityLogic) CityList(request admreq.CityListRequest) (any, error) {
	var rows []map[string]interface{}
	db := l.DB.Table(models.City{}.TableName())

	if request.Name != "" {
		db = db.Where("name LIKE ?", "%"+request.Name+"%")
	}
	if request.Pinyin != "" {
		db = db.Where("pinyin LIKE ?", "%"+request.Pinyin+"%")
	}
	if request.Status > 0 {
		db = db.Where("status = ?", request.Status)
	}
	if request.Code > 0 {
		db = db.Where("code = ?", request.Code)
	}

	var total int64
	err := fit.HandleGormQueryError(db.
		Order("code ASC").
		Offset(request.Offset()).
		Limit(request.PageSize).
		Find(&rows).
		Offset(-1).Limit(-1).
		Count(&total).Error)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "获取城市列表失败")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: map[string]interface{}{"rows": rows, "total": total},
	}, nil
}

// CityDetail 城市详情
func (l *CityLogic) CityDetail(id string) (any, error) {
	var row map[string]interface{}
	err := fit.HandleGormQueryError(l.DB.Table(models.City{}.TableName()).
		Where("id = ?", id).Take(&row).Error)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "获取城市详情失败")
	}

	if len(row) == 0 {
		return fres.InternalErrResp(bizcode.RecordNotFound, "城市不存在")
	}

	return fres.OkResp(fres.StatusOK, "查询成功", row)
}

// CityAdd 新增城市
func (l *CityLogic) CityAdd(request admreq.CityAddRequest) (any, error) {
	count, err := sqlutil.Count(l.DB.Table(models.City{}.TableName()).Where("code = ?", request.Code), 1)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if count > 0 {
		return fres.InternalErrResp(fres.StatusClientErr, "该行政代码已存在")
	}

	city := models.City{
		Name:         request.Name,
		Abbreviation: request.Abbreviation,
		FullName:     request.FullName,
		Pinyin:       request.Pinyin,
		Code:         request.Code,
		VoteCount:    request.VoteCount,
		Status:       request.Status,
		Default:      request.Default,
	}

	if err := l.DB.Create(&city).Error; err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "新增城市失败")
	}

	return fres.OkResp(fres.StatusOK, "新增成功", city)
}

// CityEdit 编辑城市
func (l *CityLogic) CityEdit(request admreq.CityEditRequest) (any, error) {
	count, err := sqlutil.Count(l.DB.Table(models.City{}.TableName()).Where("id = ?", request.Id), 1)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if count == 0 {
		return fres.InternalErrResp(bizcode.RecordNotFound, "城市不存在")
	}

	dupCount, err := sqlutil.Count(l.DB.Table(models.City{}.TableName()).
		Where("code = ? AND id != ?", request.Code, request.Id), 1)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if dupCount > 0 {
		return fres.InternalErrResp(fres.StatusClientErr, "该行政代码已存在")
	}

	updates := map[string]interface{}{
		"name":         request.Name,
		"abbreviation": request.Abbreviation,
		"full_name":    request.FullName,
		"pinyin":       request.Pinyin,
		"code":         request.Code,
		"vote_count":   request.VoteCount,
		"status":       request.Status,
		"`default`":    request.Default,
	}

	if err := l.DB.Model(&models.City{}).Where("id = ?", request.Id).Updates(updates).Error; err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "编辑城市失败")
	}

	return fres.OkResp(fres.StatusOK, "编辑成功", nil)
}

// CityDelete 删除城市
func (l *CityLogic) CityDelete(id string) (any, error) {
	count, err := sqlutil.Count(l.DB.Table(models.City{}.TableName()).Where("id = ?", id), 1)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if count == 0 {
		return fres.InternalErrResp(bizcode.RecordNotFound, "城市不存在")
	}

	if err := l.DB.Where("id = ?", id).Delete(&models.City{}).Error; err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "删除城市失败")
	}

	return fres.OkResp(fres.StatusOK, "删除成功", nil)
}

// CityUpdateStatus 更新城市状态
func (l *CityLogic) CityUpdateStatus(request admreq.CityUpdateStatusRequest) (any, error) {
	count, err := sqlutil.Count(l.DB.Table(models.City{}.TableName()).Where("id = ?", request.Id), 1)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if count == 0 {
		return fres.InternalErrResp(bizcode.RecordNotFound, "城市不存在")
	}

	if err := l.DB.Model(&models.City{}).
		Where("id = ?", request.Id).
		Update("status", request.Status).Error; err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "更新状态失败")
	}

	return fres.OkResp(fres.StatusOK, "操作成功", nil)
}

// CitySetDefault 设置默认城市
func (l *CityLogic) CitySetDefault(request admreq.CitySetDefaultRequest) (any, error) {
	count, err := sqlutil.Count(l.DB.Table(models.City{}.TableName()).Where("id = ?", request.Id), 1)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if count == 0 {
		return fres.InternalErrResp(bizcode.RecordNotFound, "城市不存在")
	}

	err = l.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.City{}).
			Where("`default` = ?", 1).
			Update("`default`", 0).Error; err != nil {
			return err
		}

		if err := tx.Model(&models.City{}).
			Where("id = ?", request.Id).
			Update("`default`", 1).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "设置默认城市失败")
	}

	return fres.OkResp(fres.StatusOK, "设置成功", nil)
}
