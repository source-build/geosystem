package logic

import (
	"context"
	"strconv"
	"strings"

	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"github.com/source-build/go-fit/frpc"
	"go.uber.org/zap"
	"sourcebuild.cn/code/microservices/authentication/api/internal/types"
	"sourcebuild.cn/code/microservices/authentication/casbin"
	"sourcebuild.cn/code/microservices/internal/pb/userpb"
)

type PolicyAuthLogic struct{}

// GetRoleForUser 获取用户角色
func (l *PolicyAuthLogic) GetRoleForUser(id string) (any, error) {
	rest, err := casbin.RBACEnforcer.GetRolesForUser(id)
	if err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, "操作失败")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "操作成功",
		Result: rest,
	}, nil
}

// AddUserGroupingPolicy 角色授权(将角色分配给用户)
func (l *PolicyAuthLogic) AddUserGroupingPolicy(request types.CommonUserGroupingPolicyRequest) (any, error) {
	var rules [][]string
	for _, role := range request.Roles {
		rules = append(rules, []string{strconv.Itoa(int(request.Id)), role})
	}

	rest, err := casbin.RBACEnforcer.AddGroupingPolicies(rules)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.ClientErrResp(fres.StatusClientErr, "操作失败")
	}
	if !rest {
		return fres.ClientErrResp(fres.StatusClientErr, "授权失败,规则已存在")
	}

	syncUserRolesToDB(request.Id)
	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}

// RemoveUserGroupingPolicy 取消授权
func (l *PolicyAuthLogic) RemoveUserGroupingPolicy(request types.RemoveUserGroupingPolicyRequest) (any, error) {
	if len(request.NewRoles) == 0 {
		var rules [][]string
		for _, role := range request.OldRoles {
			rules = append(rules, []string{strconv.Itoa(int(request.Id)), role})
		}

		if len(rules) == 0 {
			return fres.ResponseOK{
				Code: fres.StatusOK,
				Msg:  "操作成功",
			}, nil
		}

		_, err := casbin.RBACEnforcer.RemoveGroupingPolicies(rules)
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.ClientErrResp(fres.StatusClientErr, err.Error())
		}

		syncUserRolesToDB(request.Id)
		return fres.ResponseOK{
			Code: fres.StatusOK,
			Msg:  "操作成功",
		}, nil
	}

	if len(request.OldRoles) == 0 && len(request.NewRoles) > 0 {
		var rules [][]string
		for _, role := range request.NewRoles {
			rules = append(rules, []string{strconv.Itoa(int(request.Id)), role})
		}

		if len(rules) == 0 {
			return fres.ResponseOK{
				Code: fres.StatusOK,
				Msg:  "操作成功",
			}, nil
		}

		_, err := casbin.RBACEnforcer.AddGroupingPolicies(rules)
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.ClientErrResp(fres.StatusClientErr, err.Error())
		}

		syncUserRolesToDB(request.Id)
		return fres.ResponseOK{
			Code: fres.StatusOK,
			Msg:  "操作成功",
		}, nil
	}

	var addRules [][]string
	var delRules [][]string
	for _, newRole := range request.NewRoles {
		var role string
		for _, oldRole := range request.OldRoles {
			if oldRole == newRole {
				role = newRole
				break
			}
		}

		if role == "" {
			addRules = append(addRules, []string{strconv.Itoa(int(request.Id)), newRole})
		}
	}

	for _, oldRole := range request.OldRoles {
		var role string
		for _, newRole := range request.NewRoles {
			if oldRole == newRole {
				role = newRole
				break
			}
		}

		if role == "" {
			delRules = append(delRules, []string{strconv.Itoa(int(request.Id)), oldRole})
		}
	}

	if len(delRules) > 0 {
		_, err := casbin.RBACEnforcer.RemoveGroupingPolicies(delRules)
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.ClientErrResp(fres.StatusClientErr, err.Error())
		}
	}

	if len(addRules) > 0 {
		_, err := casbin.RBACEnforcer.AddGroupingPolicies(addRules)
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.ClientErrResp(fres.StatusClientErr, err.Error())
		}
	}

	syncUserRolesToDB(request.Id)
	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}

func syncUserRolesToDB(userId uint) {
	roles, err := casbin.RBACEnforcer.GetRolesForUser(strconv.Itoa(int(userId)))
	if err != nil {
		flog.Error("获取用户Casbin角色失败", zap.Error(err))
		return
	}

	rolesStr := strings.Join(roles, ",")

	conn, err := frpc.NewClient("user")
	if err != nil {
		flog.Error("连接用户服务失败", zap.Error(err))
		return
	}
	defer conn.Close()

	_, err = userpb.NewUserInfoClient(conn).SyncUserRoles(context.Background(), &userpb.SyncUserRolesRequest{
		UserId: uint64(userId),
		Roles:  rolesStr,
	})
	if err != nil {
		flog.Error("同步用户角色到数据库失败", zap.Error(err))
	}
}
