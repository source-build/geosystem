package commonlogic

import (
	"strings"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/user/api/internal/types/commonreq"
	"sourcebuild.cn/code/microservices/user/models"
)

type CityLogic struct {
	DB *gorm.DB
}

// OpenCityList 已开通城市列表
func (l *CityLogic) OpenCityList(request commonreq.OpenCityListRequest) (any, error) {
	var rows []map[string]interface{}
	db := l.DB.Table(models.City{}.TableName()).Where("status = ?", 1)
	if request.Name != "" {
		keyword := "%" + request.Name + "%"
		db = db.Where("name LIKE ? OR abbreviation LIKE ? OR full_name LIKE ?", keyword, keyword, keyword)
	}
	if request.Code > 0 {
		db = db.Where("code = ?", request.Code)
	}
	if request.Initial != "" {
		db = db.Where("pinyin LIKE ?", strings.ToLower(request.Initial)+"%")
	}

	err := fit.HandleGormQueryError(db.Order("code ASC").Find(&rows).Error)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "获取城市列表失败")
	}

	return fres.OkResp(fres.StatusOK, "查询成功", rows)
}

// DefaultCity 获取默认城市
func (l *CityLogic) DefaultCity() (any, error) {
	var row map[string]interface{}
	err := fit.HandleGormQueryError(l.DB.Table(models.City{}.TableName()).
		Where("`default` = ? AND status = ?", 1, 1).
		Take(&row).Error)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "获取默认城市失败")
	}

	if len(row) == 0 {
		return fres.OkResp(fres.StatusOK, "查询成功", nil)
	}

	return fres.OkResp(fres.StatusOK, "查询成功", row)
}
