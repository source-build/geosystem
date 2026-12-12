package reqheader

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"
)

func ExtractUserId(c *gin.Context) (id uint, err error) {
	uid := c.Request.Header.Get("USER_ID")
	if uid == "" {
		return 0, errors.New("用户信息不存在，请重新登录")
	}

	parseUint, err := strconv.ParseUint(uid, 0, 0)
	if err != nil {
		return 0, err
	}

	return uint(parseUint), nil
}

func ExtractPlatformId(c *gin.Context) (platformId string, err error) {
	platformId = c.Request.Header.Get("PLATFORM_ID")
	if platformId == "" {
		return "", errors.New("用户平台ID不存在，请重新登录")
	}

	return platformId, nil
}

func ExtractTenantId(c *gin.Context) (tenantId string, err error) {
	tenantId = c.Request.Header.Get("TENANT_ID")
	if tenantId == "" {
		return "", errors.New("租户标识缺失")
	}
	return tenantId, nil
}

func ExtractTenantIdAllowEmpty(c *gin.Context) string {
	return c.Request.Header.Get("TENANT_ID")
}

func RemoteIp(c *gin.Context) string {
	return c.Request.Header.Get("REMOTE_IP")
}
