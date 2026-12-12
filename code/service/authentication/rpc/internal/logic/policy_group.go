package logic

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/authentication/casbin"
	"sourcebuild.cn/code/microservices/authentication/models"
	"sourcebuild.cn/code/microservices/authentication/rpc/internal/svc"
	"sourcebuild.cn/code/microservices/internal/pb/authenticationpb"

	"strconv"
)

type PolicyGroupLogic struct {
	authenticationpb.UnimplementedPolicyGroupServer
	svcCtx *svc.ServiceContext
}

func NewPolicyGroupLogic(svcCtx *svc.ServiceContext) *PolicyGroupLogic {
	return &PolicyGroupLogic{svcCtx: svcCtx}
}

func (p PolicyGroupLogic) RemoveGroupingPolicies(_ context.Context, request *authenticationpb.PolicyGroupStringRequest) (*authenticationpb.CommonPolicyGroupResponse, error) {
	roles, err := casbin.RBACEnforcer.GetRolesForUser(request.Identifier)
	if err != nil {
		return nil, err
	}

	var rules [][]string
	for _, role := range roles {
		rules = append(rules, []string{request.Identifier, role})
	}

	_, err = casbin.RBACEnforcer.RemoveGroupingPolicies(rules)
	if err != nil {
		return nil, err
	}

	return &authenticationpb.CommonPolicyGroupResponse{
		Code: fres.StatusOK,
	}, nil
}

func (p PolicyGroupLogic) GetRoleForUserById(_ context.Context, request *authenticationpb.GetRoleForUserByIdRequest) (*authenticationpb.GetRoleForUserByIdResponse, error) {
	rest, err := casbin.RBACEnforcer.GetRolesForUser(strconv.FormatUint(request.Id, 10))
	if err != nil {
		return nil, err
	}

	data, err := json.Marshal(&rest)
	if err != nil {
		return nil, err
	}

	return &authenticationpb.GetRoleForUserByIdResponse{
		Code:   0,
		Result: data,
	}, nil
}

func (p PolicyGroupLogic) AddGroupingPolicies(_ context.Context, request *authenticationpb.AddGroupingPoliciesRequest) (*authenticationpb.CommonPolicyGroupResponse, error) {
	if request.Roles == nil {
		return nil, errors.New("角色不能为空")
	}

	var roles []string
	if err := json.Unmarshal(request.Roles, &roles); err != nil {
		return nil, err
	}

	if len(roles) == 0 {
		return nil, errors.New("角色不能为空")
	}

	var rules [][]string
	for _, role := range roles {
		rules = append(rules, []string{strconv.Itoa(int(request.Id)), role})
	}
	rest, err := casbin.RBACEnforcer.AddGroupingPolicies(rules)
	if err != nil {
		flog.Error("", zap.Error(err))
		return nil, err
	}

	if !rest {
		return nil, errors.New("授权失败,角色已存在")
	}

	return &authenticationpb.CommonPolicyGroupResponse{
		Code: fres.StatusOK,
	}, nil
}

func (p PolicyGroupLogic) RemoveGroupingPoliciesForUser(_ context.Context, request *authenticationpb.RemoveGroupingPoliciesForUserRequest) (*authenticationpb.CommonPolicyGroupResponse, error) {
	if request.Roles == nil {
		return nil, errors.New("角色不能为空")
	}

	var roles []string
	if err := json.Unmarshal(request.Roles, &roles); err != nil {
		return nil, err
	}

	if len(roles) == 0 {
		return nil, errors.New("角色不能为空")
	}

	var rules [][]string
	for _, role := range roles {
		rules = append(rules, []string{strconv.Itoa(int(request.Id)), role})
	}

	rest, err := casbin.RBACEnforcer.RemoveGroupingPolicies(rules)
	if err != nil {
		flog.Error("", zap.Error(err))
		return nil, err
	}

	if !rest {
		return nil, errors.New("取消授权失败,角色不存在")
	}

	return &authenticationpb.CommonPolicyGroupResponse{
		Code: fres.StatusOK,
	}, nil
}

func (p PolicyGroupLogic) AddRoleInheritance(_ context.Context, request *authenticationpb.AddRoleInheritanceRequest) (*authenticationpb.AddRoleInheritanceResponse, error) {
	rules := make([][]string, 0, len(request.Rules))
	for _, r := range request.Rules {
		rules = append(rules, r.Items)
	}

	_, err := casbin.RBACEnforcer.AddGroupingPolicies(rules)
	if err != nil {
		flog.Error("", zap.Error(err))
		return nil, err
	}

	return &authenticationpb.AddRoleInheritanceResponse{
		Success: true,
	}, nil
}

func (p PolicyGroupLogic) RemoveRoleInheritance(_ context.Context, request *authenticationpb.RemoveRoleInheritanceRequest) (*authenticationpb.RemoveRoleInheritanceResponse, error) {
	rules := make([][]string, 0, len(request.Rules))
	for _, r := range request.Rules {
		rules = append(rules, r.Items)
	}

	_, err := casbin.RBACEnforcer.RemoveGroupingPolicies(rules)
	if err != nil {
		flog.Error("", zap.Error(err))
		return nil, err
	}

	return &authenticationpb.RemoveRoleInheritanceResponse{
		Success: true,
	}, nil
}

func (p PolicyGroupLogic) UpdateRoleGroupingPoliciesName(ctx context.Context, request *authenticationpb.UpdateRoleGroupingPoliciesNameRequest) (*authenticationpb.CommonPolicyGroupResponse, error) {
	err := p.svcCtx.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		err := tx.Model(&models.ApiRule{}).Where("ptype = 'p' AND v0 = ?", request.OldRoleName).Update("v0", request.NewRoleName).Error
		if err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		err = tx.Model(&models.ApiRule{}).Where("ptype = 'g' AND v0 = ?", request.OldRoleName).Update("v0", request.NewRoleName).Error
		if err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		err = tx.Model(&models.ApiRule{}).Where("ptype = 'g' AND v1 = ?", request.OldRoleName).Update("v1", request.NewRoleName).Error
		if err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		return nil
	})
	if err != nil {
		flog.Error("", zap.Error(err))
		return nil, err
	}

	err = casbin.RBACEnforcer.LoadPolicy()
	if err != nil {
		flog.Error("", zap.Error(err))
	}

	_, err = casbin.RBACEnforcer.AddPolicy("dummy_user", "dummy_data", "dummy_action")
	if err != nil {
		flog.Error("", zap.Error(err))
	}
	_, err = casbin.RBACEnforcer.RemovePolicy("dummy_user", "dummy_data", "dummy_action")
	if err != nil {
		flog.Error("", zap.Error(err))
	}

	return &authenticationpb.CommonPolicyGroupResponse{
		Code: fres.StatusOK,
	}, nil
}

func (p PolicyGroupLogic) RemoveRole(_ context.Context, request *authenticationpb.RemoveRoleRequest) (*authenticationpb.CommonPolicyGroupResponse, error) {
	_, err := casbin.RBACEnforcer.DeleteRole(request.RoleName)
	if err != nil {
		flog.Error("", zap.Error(err))
		return nil, err
	}

	return &authenticationpb.CommonPolicyGroupResponse{
		Code: fres.StatusOK,
	}, nil
}

func (p PolicyGroupLogic) GetPermissionsForUser(_ context.Context, request *authenticationpb.GetPermissionsForUserRequest) (*authenticationpb.GetPermissionsForUserResponse, error) {
	permissions, err := casbin.RBACEnforcer.GetPermissionsForUser(request.RoleName)
	if err != nil {
		flog.Error("", zap.Error(err))
		return nil, err
	}

	result := make([]*authenticationpb.StringList, 0, len(permissions))
	for _, p := range permissions {
		result = append(result, &authenticationpb.StringList{Items: p})
	}

	return &authenticationpb.GetPermissionsForUserResponse{
		Success: true,
		Result:  result,
	}, nil
}

func (p PolicyGroupLogic) AddPolicies(_ context.Context, request *authenticationpb.AddPoliciesRequest) (*authenticationpb.AddPoliciesResponse, error) {
	rules := make([][]string, 0, len(request.Rules))
	for _, r := range request.Rules {
		rules = append(rules, r.Items)
	}

	var newRules [][]string
	for _, rule := range rules {
		var rus []interface{}
		for _, v := range rule {
			rus = append(rus, v)
		}

		if len(rus) > 0 {
			exists, err := casbin.RBACEnforcer.HasNamedPolicy("p", rus...)
			if err != nil {
				flog.Error("", zap.Error(err))
				continue
			}
			if !exists {
				newRules = append(newRules, rule)
			}
		}
	}

	if len(newRules) == 0 {
		return &authenticationpb.AddPoliciesResponse{
			Success: true,
		}, nil
	}

	_, err := casbin.RBACEnforcer.AddNamedPolicies("p", newRules)
	if err != nil {
		flog.Error("", zap.Error(err))
		return nil, err
	}

	return &authenticationpb.AddPoliciesResponse{
		Success: true,
	}, nil
}

func (p PolicyGroupLogic) RemovePolicies(_ context.Context, request *authenticationpb.RemovePoliciesRequest) (*authenticationpb.RemovePoliciesResponse, error) {
	rules := make([][]string, 0, len(request.Rules))
	for _, r := range request.Rules {
		rules = append(rules, r.Items)
	}

	var existingRules [][]string
	for _, rule := range rules {
		var args []interface{}
		for _, v := range rule {
			args = append(args, v)
		}
		if len(args) > 0 {
			exists, err := casbin.RBACEnforcer.HasNamedPolicy("p", args...)
			if err != nil {
				flog.Error("", zap.Error(err))
				continue
			}
			if exists {
				existingRules = append(existingRules, rule)
			}
		}
	}

	if len(existingRules) == 0 {
		return &authenticationpb.RemovePoliciesResponse{
			Success: true,
		}, nil
	}

	_, err := casbin.RBACEnforcer.RemoveNamedPolicies("p", existingRules)
	if err != nil {
		flog.Error("", zap.Error(err))
		return nil, err
	}

	return &authenticationpb.RemovePoliciesResponse{
		Success: true,
	}, nil
}

func (p PolicyGroupLogic) RemovePoliciesByResources(ctx context.Context, request *authenticationpb.RemovePoliciesByResourcesRequest) (*authenticationpb.RemovePoliciesByResourcesResponse, error) {
	if len(request.ResourceNames) == 0 {
		return &authenticationpb.RemovePoliciesByResourcesResponse{Success: true}, nil
	}

	err := p.svcCtx.DB.WithContext(ctx).Where("ptype = 'p' AND v1 IN ?", request.ResourceNames).Delete(&models.ApiRule{}).Error
	if err != nil {
		flog.Error("", zap.Error(err))
		return nil, err
	}

	err = casbin.RBACEnforcer.LoadPolicy()
	if err != nil {
		flog.Error("", zap.Error(err))
	}

	return &authenticationpb.RemovePoliciesByResourcesResponse{
		Success: true,
	}, nil
}

func (p PolicyGroupLogic) GetAllGroupingPolicies(_ context.Context, _ *authenticationpb.GetAllGroupingPoliciesRequest) (*authenticationpb.GetAllGroupingPoliciesResponse, error) {
	policies, err := casbin.RBACEnforcer.GetGroupingPolicy()
	if err != nil {
		flog.Error("", zap.Error(err))
		return nil, err
	}

	result := make([]*authenticationpb.StringList, 0, len(policies))
	for _, policy := range policies {
		result = append(result, &authenticationpb.StringList{Items: policy})
	}

	return &authenticationpb.GetAllGroupingPoliciesResponse{
		Success: true,
		Rules:   result,
	}, nil
}
