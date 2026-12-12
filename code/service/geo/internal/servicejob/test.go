package servicejob

import (
	"context"
	"fmt"

	"github.com/dromara/carbon/v2"
)

const GeoTestTaskCode = "geo_test_task"

func RunGeoTestTask(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	fmt.Println(carbon.Now().ToDateTimeString(), "测试任务执行成功")

	return nil
}
