package utilslogic

import (
	"net"

	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/internal/reqheader"
	"sourcebuild.cn/code/microservices/user/api/internal/utils"
	"sourcebuild.cn/code/microservices/user/common"
)

type UtilsLogic struct{}

// QueryIpLocation 查询IP位置
func (l *UtilsLogic) QueryIpLocation(c *gin.Context) (any, error) {
	ip := reqheader.RemoteIp(c)

	if utils.HasLocalIP(net.ParseIP(ip)) {
		return fres.ResponseOK{
			Code: fres.StatusOK,
			Msg:  "操作成功",
			Result: common.Ip2regionResult{
				Country:   "中国",
				Provinces: "云南省",
				City:      "昆明市",
				Internet:  "",
			},
		}, nil
	}

	region, _ := common.NewIp2region(ip)
	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "操作成功",
		Result: region,
	}, nil
}
