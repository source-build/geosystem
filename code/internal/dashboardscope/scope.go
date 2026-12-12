package dashboardscope

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/source-build/go-fit/fres"
	"github.com/source-build/go-fit/frpc"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/pb/authenticationpb"
)

const (
	Platform = "platform"
	Tenant   = "tenant"
	User     = "user"
	Welcome  = "welcome"
)

var ErrIdentity = errors.New("仪表盘身份无效或租户信息缺失")

type Scope struct {
	Kind     string
	TenantId string
	UserId   uint
}

func Resolve(ctx context.Context, tenantId string, userId uint, platformId string) (Scope, error) {
	scope := Scope{Kind: User, TenantId: tenantId, UserId: userId}
	if userId == 0 || platformId == "" {
		return scope, ErrIdentity
	}
	if strings.HasPrefix(platformId, "1") {
		if userId == 1 {
			scope.Kind = Platform
			return scope, nil
		}
		conn, err := frpc.NewClient("authentication")
		if err != nil {
			return scope, err
		}
		defer conn.Close()
		ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		resp, err := authenticationpb.NewPolicyGroupClient(conn).GetRoleForUserById(ctx, &authenticationpb.GetRoleForUserByIdRequest{Id: uint64(userId)})
		if err != nil {
			return scope, err
		}
		if resp.GetCode() != fres.StatusOK {
			return scope, errors.New("查询仪表盘角色失败")
		}
		var roles []string
		if err := json.Unmarshal(resp.GetResult(), &roles); err != nil {
			return scope, err
		}
		admin, tenant := false, false
		for _, role := range roles {
			switch role {
			case "tenant", "superTenant":
				tenant = true
			case "root":
				admin = true
			}
		}
		if tenant {
			scope.Kind = Tenant
		} else if admin {
			scope.Kind = Platform
		} else {
			scope.Kind = Welcome
		}
	} else if !strings.HasPrefix(platformId, "2") && !strings.HasPrefix(platformId, "3") {
		return scope, ErrIdentity
	}
	if (scope.Kind == Tenant || scope.Kind == User) && tenantId == "" {
		return scope, ErrIdentity
	}
	return scope, nil
}

func (s Scope) Apply(db *gorm.DB, userColumn string) *gorm.DB {
	switch s.Kind {
	case Platform:
		return db
	case Tenant:
		if s.TenantId == "" {
			return db.Where("1 = 0")
		}
		return db.Where("tenant_id = ?", s.TenantId)
	case User:
		if s.TenantId == "" || s.UserId == 0 || userColumn == "" {
			return db.Where("1 = 0")
		}
		return db.Where("tenant_id = ?", s.TenantId).Where(userColumn+" = ?", s.UserId)
	default:
		return db.Where("1 = 0")
	}
}
