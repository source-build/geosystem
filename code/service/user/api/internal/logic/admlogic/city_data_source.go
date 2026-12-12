package admlogic

import (
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/user/models"
)

type CityDataSourceLogic struct {
	DB *gorm.DB
}

// QueryCityListByName 根据名称查询城市数据源列表
func (l *CityDataSourceLogic) QueryCityListByName(name string) (any, error) {
	var rows []map[string]interface{}
	err := fit.HandleGormQueryError(l.DB.Model(&models.CityDataSource{}).Where("name LIKE ?", "%"+name+"%").Find(&rows).Error)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.OkResp(fres.StatusOK, "操作成功", rows)
}

// QueryCityChildByCode 根据行政编码查询城市数据源
func (l *CityDataSourceLogic) QueryCityChildByCode(code string) (any, error) {
	var row map[string]interface{}
	err := fit.HandleGormQueryError(l.DB.Model(&models.CityDataSource{}).Where("citycode = ?", code).Take(&row).Error)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.OkResp(fres.StatusOK, "操作成功", row)
}

// QueryCityChildren 根据行政编码获取下级城市数据源列表
func (l *CityDataSourceLogic) QueryCityChildren(code int) (any, error) {
	var rows []map[string]interface{}
	err := fit.HandleGormQueryError(l.DB.Model(&models.CityDataSource{}).Where("parentid = ?", code).Find(&rows).Error)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.OkResp(fres.StatusOK, "操作成功", rows)
}
