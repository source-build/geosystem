package access

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit/fres"
	"github.com/source-build/go-fit/frpc"
	"sourcebuild.cn/code/microservices/internal/pb/authenticationpb"
	"sourcebuild.cn/code/microservices/internal/reqheader"
)

func CanManageTenant(c *gin.Context, userId uint) (bool, error) {
	platformId, err := reqheader.ExtractPlatformId(c)
	if err != nil {
		return false, err
	}
	return CanManageTenantForPlatform(c.Request.Context(), platformId, userId)
}

func CanManageTenantForPlatform(ctx context.Context, platformID string, userID uint) (bool, error) {
	if platformID == "" {
		return false, errors.New("平台标识缺失")
	}
	if !strings.HasPrefix(platformID, "1") {
		return false, nil
	}

	conn, err := frpc.NewClient("authentication")
	if err != nil {
		return false, err
	}
	defer conn.Close()

	rolesResp, err := authenticationpb.NewPolicyGroupClient(conn).GetRoleForUserById(ctx, &authenticationpb.GetRoleForUserByIdRequest{Id: uint64(userID)})
	if err != nil {
		return false, err
	}
	if rolesResp.GetCode() != fres.StatusOK {
		return false, errors.New("查询用户角色失败")
	}
	var roles []string
	if err := json.Unmarshal(rolesResp.GetResult(), &roles); err != nil {
		return false, err
	}
	for _, role := range roles {
		if role == "tenant" || role == "superTenant" {
			return true, nil
		}
	}
	return false, nil
}
