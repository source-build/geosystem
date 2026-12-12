package sqlutil

import (
	"errors"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func Has(where *gorm.DB, errMsg ...string) error {
	var count int64
	if err := fit.HandleGormQueryError(where.Limit(1).Count(&count).Error); err != nil {
		flog.Error("", zap.Error(err))
		return err
	}

	if count == 0 {
		if len(errMsg) > 0 {
			return errors.New(errMsg[0])
		}
		return errors.New("数据不存在")
	}

	return nil
}

func Count(where *gorm.DB, max ...int) (int64, error) {
	var count int64
	if len(max) > 0 && max[0] > 0 {
		where.Limit(max[0])
	}

	if err := fit.HandleGormQueryError(where.Count(&count).Error); err != nil {
		return 0, err
	}

	return count, nil
}
