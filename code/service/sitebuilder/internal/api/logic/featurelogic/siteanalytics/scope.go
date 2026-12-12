package siteanalytics

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"github.com/source-build/go-fit/frpc"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/pb/authenticationpb"
	statistics "sourcebuild.cn/code/microservices/internal/siteanalytics"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/svc"
	"sourcebuild.cn/code/microservices/sitebuilder/models"
)

type AnalyticsLogic struct {
	PG         *gorm.DB
	Ctx        context.Context
	Svc        *svc.ServiceContext
	TenantId   string
	UserId     uint
	PlatformId string
}

type analyticsScope uint8

const (
	analyticsScopeOwn analyticsScope = iota
	analyticsScopeTenant
	analyticsScopeAll
)

var errAnalyticsIdentity = errors.New("租户身份缺失或用户平台身份无效")

func (l *AnalyticsLogic) accessScope() (analyticsScope, error) {
	if l.UserId == 0 || l.PlatformId == "" {
		return analyticsScopeOwn, errAnalyticsIdentity
	}
	scope := analyticsScopeOwn
	if strings.HasPrefix(l.PlatformId, "1") {
		conn, err := frpc.NewClient("authentication")
		if err != nil {
			return scope, err
		}
		defer conn.Close()
		ctx, cancel := context.WithTimeout(l.Ctx, 3*time.Second)
		defer cancel()
		resp, err := authenticationpb.NewPolicyGroupClient(conn).GetRoleForUserById(ctx, &authenticationpb.GetRoleForUserByIdRequest{Id: uint64(l.UserId)})
		if err != nil {
			return scope, err
		}
		if resp.GetCode() != fres.StatusOK {
			return scope, errors.New("查询用户角色失败")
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
			scope = analyticsScopeTenant
		} else if admin {
			scope = analyticsScopeAll
		}
	} else if !strings.HasPrefix(l.PlatformId, "2") && !strings.HasPrefix(l.PlatformId, "3") {
		return scope, errAnalyticsIdentity
	}
	if scope != analyticsScopeAll && l.TenantId == "" {
		return scope, errAnalyticsIdentity
	}
	return scope, nil
}

func (l *AnalyticsLogic) analyticsProject(projectID uint) (statistics.Owner, error) {
	var owner statistics.Owner
	scope, err := l.accessScope()
	if err != nil {
		return owner, err
	}
	query := l.PG.Model(&models.SiteProject{}).Select("id, tenant_id, creator_user_id").Where("id = ?", projectID)
	if scope != analyticsScopeAll {
		query = query.Where("tenant_id = ?", l.TenantId)
	}
	if scope == analyticsScopeOwn {
		query = query.Where("creator_user_id = ?", l.UserId)
	}
	var project models.SiteProject
	if err := fit.HandleGormQueryError(query.Limit(1).Find(&project).Error); err != nil {
		return owner, err
	}
	if project.ID == 0 {
		return owner, errAnalyticsProjectMissing
	}
	return statistics.Owner{ProjectID: project.ID, TenantID: project.TenantID, CreatorUserID: project.CreatorUserID}, nil
}
