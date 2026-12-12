package logic

import (
	"fmt"
	"sourcebuild.cn/code/microservices/internal/dbtable"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/utils/sqlutil"
	"sourcebuild.cn/code/microservices/system/api/internal/types"
	"sourcebuild.cn/code/microservices/system/models"
)

type DictLogic struct {
	DB *gorm.DB
}

// QueryDictList 查询字典列表
func (l *DictLogic) QueryDictList(request types.QueryDictListRequest) (any, error) {
	var dictRows []map[string]interface{}
	tx := l.DB
	if request.Keyword != "" {
		tx = tx.Where("label LIKE ?", "%"+request.Keyword+"%")
	}

	var total int64
	err := fit.HandleGormQueryError(tx.Model(&models.Dict{}).Where("parent_id = ?", 0).Limit(request.PageSize).Offset(request.Offset()).Find(&dictRows).Offset(-1).Limit(-1).Count(&total).Error)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
		Result: fit.H{
			"total": total,
			"rows":  dictRows,
		},
	}, nil
}

// QueryDictValueList 查询字典值列表
func (l *DictLogic) QueryDictValueList(request types.QueryDictValueListRequest) (any, error) {
	var dictRows []map[string]interface{}
	tx := l.DB
	if request.Keyword != "" {
		tx = tx.Where("label LIKE ?", "%"+request.Keyword+"%")
	}

	err := fit.HandleGormQueryError(tx.Model(&models.Dict{}).Where("parent_id = ?", request.ParentId).Find(&dictRows).Error)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
		Result: fit.H{
			"rows": dictRows,
		},
	}, nil
}

// QueryCommonDictValueList 查询字典值列表（公开接口）
func (l *DictLogic) QueryCommonDictValueList(label string) (any, error) {
	tableName := dbtable.MySQL(new(models.Dict).TableName())
	var dictRows []map[string]interface{}
	tx := l.DB.Select("t2.id,t2.label,t2.value,t2.remarks").
		Table(fmt.Sprintf("%s AS t1", tableName)).
		Joins(fmt.Sprintf("LEFT JOIN %s AS t2 ON t2.parent_id = t1.id ", tableName)).
		Where("t1.`value` = ?", label).Order("t2.id ASC").Find(&dictRows)
	err := fit.HandleGormQueryError(tx.Error)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "操作成功",
		Result: dictRows,
	}, nil
}

// CreateDict 创建字典
func (l *DictLogic) CreateDict(request types.CommonDictRequest) (any, error) {
	count, err := sqlutil.Count(l.DB.Model(&models.Dict{}).Where("value = ? AND parent_id = ?", request.Value, request.ParentId))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if count > 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "字典已存在")
	}

	err = l.DB.Create(&models.Dict{
		Label:    request.Label,
		Value:    request.Value,
		Remarks:  request.Remarks,
		ParentId: request.ParentId,
	}).Error
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}

// UpdateDict 更新字典
func (l *DictLogic) UpdateDict(id string, request types.CommonDictRequest) (any, error) {
	db := l.DB
	var dict models.Dict
	dictTx, err := fit.HandleGormQueryErrorFromTx(db.Select("id").Where("id = ?", id).Take(&dict))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if dictTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "字典已存在")
	}

	count, err := sqlutil.Count(l.DB.Model(&models.Dict{}).Where("label = ? AND id != ? AND parent_id = 0", request.Label, dict.ID), 1)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if count > 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "字典已存在")
	}

	upMaps := map[string]interface{}{"label": request.Label, "value": request.Value, "remarks": request.Remarks}
	if res := db.Model(&dict).Updates(upMaps); res.Error != nil {
		flog.Error("", zap.Error(err))
		return fres.ClientErrResp(fres.StatusClientErr, "操作失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}

// DeleteDict 删除字典
func (l *DictLogic) DeleteDict(id string) (any, error) {
	if err := l.DB.Unscoped().Where("id = ? OR parent_id = ?", id, id).Delete(&models.Dict{}).Error; err != nil {
		flog.Error("", zap.Error(err))
		return fres.ClientErrResp(fres.StatusClientErr, "操作失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}
