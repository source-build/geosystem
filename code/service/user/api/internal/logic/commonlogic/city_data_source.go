package commonlogic

import (
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/user/consts/bizcode"
	"sourcebuild.cn/code/microservices/user/models"
)

type CityDataSourceLogic struct {
	DB *gorm.DB
}

// QueryCityByCityCode 根据行政编码获取城市数据源
func (l *CityDataSourceLogic) QueryCityByCityCode(code string) (any, error) {
	var rows map[string]interface{}
	tx, err := fit.HandleGormQueryErrorFromTx(l.DB.Model(&models.CityDataSource{}).Where("citycode = ?", code).Take(&rows))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if tx.RowsAffected == 0 {
		return fres.InternalErrResp(bizcode.RecordNotFound, "未查询到城市数据源")
	}

	return fres.OkResp(fres.StatusOK, "操作成功", rows)
}
