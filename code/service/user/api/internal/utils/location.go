package utils

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"go.uber.org/zap"
	"sourcebuild.cn/code/microservices/internal/reqheader"
	"sourcebuild.cn/code/microservices/user/common"
)

func GetRemoteIpPlaceInfo(c *gin.Context) (string, error) {
	region, err := common.NewIp2region(reqheader.RemoteIp(c))
	if err != nil {
		flog.Error("", zap.Error(err))
		return "", err
	}

	return fit.StringSplice(region.Provinces, region.City), nil
}
