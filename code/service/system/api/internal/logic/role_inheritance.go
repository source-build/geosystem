package logic

import (
	"context"
	"strconv"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"github.com/source-build/go-fit/frpc"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/pb/authenticationpb"
	"sourcebuild.cn/code/microservices/internal/pb/userpb"
	"sourcebuild.cn/code/microservices/internal/utils/sqlutil"
	"sourcebuild.cn/code/microservices/system/api/internal/types"
	"sourcebuild.cn/code/microservices/system/models"
)

type RoleInheritanceLogic struct {
	DB  *gorm.DB
	Ctx context.Context
}

// RoleInheritanceList 查询所有角色继承关系
func (l *RoleInheritanceLogic) RoleInheritanceList() (any, error) {
	conn, err := frpc.NewClient("authentication")
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "认证服务离线")
	}
	defer conn.Close()

	resp, err := authenticationpb.NewPolicyGroupClient(conn).GetAllGroupingPolicies(l.Ctx, &authenticationpb.GetAllGroupingPoliciesRequest{})
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "查询继承关系失败")
	}

	var roles []models.SystemRole
	if err := l.DB.Select("id, label, alias").Find(&roles).Error; err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	roleMap := make(map[string]models.SystemRole, len(roles))
	for _, r := range roles {
		roleMap[r.Alias] = r
	}

	type inheritanceItem struct {
		ChildId     uint   `json:"child_id"`
		ChildLabel  string `json:"child_label"`
		ChildAlias  string `json:"child_alias"`
		ParentId    uint   `json:"parent_id"`
		ParentLabel string `json:"parent_label"`
		ParentAlias string `json:"parent_alias"`
	}

	result := make([]inheritanceItem, 0)
	for _, rule := range resp.Rules {
		if len(rule.Items) < 2 {
			continue
		}
		v0, v1 := rule.Items[0], rule.Items[1]
		if isNumeric(v0) {
			continue
		}
		if _, ok := roleMap[v0]; !ok {
			continue
		}
		if _, ok := roleMap[v1]; !ok {
			continue
		}
		child := roleMap[v0]
		parent := roleMap[v1]
		result = append(result, inheritanceItem{
			ChildId:     child.ID,
			ChildLabel:  child.Label,
			ChildAlias:  child.Alias,
			ParentId:    parent.ID,
			ParentLabel: parent.Label,
			ParentAlias: parent.Alias,
		})
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: result,
	}, nil
}

// AddRoleInheritance 添加角色继承关系
func (l *RoleInheritanceLogic) AddRoleInheritance(request types.RoleInheritanceRequest) (any, error) {
	if request.ChildRole == request.ParentRole {
		return fres.ClientErrResp(fres.StatusClientErr, "不能继承自己")
	}

	var childRole models.SystemRole
	childTx, err := fit.HandleGormQueryErrorFromTx(
		l.DB.Select("id, label, alias, type, status").Where("alias = ?", request.ChildRole).Take(&childRole),
	)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if childTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "子角色不存在")
	}
	if childRole.Type != 1 {
		return fres.ClientErrResp(fres.StatusClientErr, "只能对普通角色进行继承操作")
	}
	if childRole.Status != 1 {
		return fres.ClientErrResp(fres.StatusClientErr, "子角色未启用")
	}

	var parentRole models.SystemRole
	parentTx, err := fit.HandleGormQueryErrorFromTx(
		l.DB.Select("id, label, alias, type, status").Where("alias = ?", request.ParentRole).Take(&parentRole),
	)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if parentTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "父角色不存在")
	}
	if parentRole.Type != 1 {
		return fres.ClientErrResp(fres.StatusClientErr, "只能继承普通角色")
	}
	if parentRole.Status != 1 {
		return fres.ClientErrResp(fres.StatusClientErr, "父角色未启用")
	}

	conn, err := frpc.NewClient("authentication")
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "认证服务离线")
	}
	defer conn.Close()

	authClient := authenticationpb.NewPolicyGroupClient(conn)

	gpResp, err := authClient.GetAllGroupingPolicies(l.Ctx, &authenticationpb.GetAllGroupingPoliciesRequest{})
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "查询继承关系失败")
	}

	graph := buildRoleInheritanceGraph(gpResp.Rules)

	for _, parents := range graph {
		for _, p := range parents {
			if p == request.ParentRole {
				if hasDirectParent(graph, request.ChildRole, request.ParentRole) {
					return fres.ClientErrResp(fres.StatusClientErr, "该继承关系已存在")
				}
			}
		}
	}
	if hasDirectParent(graph, request.ChildRole, request.ParentRole) {
		return fres.ClientErrResp(fres.StatusClientErr, "该继承关系已存在")
	}

	if hasAncestor(graph, request.ParentRole, request.ChildRole) {
		return fres.ClientErrResp(fres.StatusClientErr, "会产生循环依赖，无法继承")
	}

	_, err = authClient.AddRoleInheritance(l.Ctx, &authenticationpb.AddRoleInheritanceRequest{
		Rules: []*authenticationpb.StringList{
			{Items: []string{request.ChildRole, request.ParentRole}},
		},
	})
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "添加继承失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}

// RemoveRoleInheritance 取消角色继承关系
func (l *RoleInheritanceLogic) RemoveRoleInheritance(request types.RoleInheritanceRequest) (any, error) {
	var childRole models.SystemRole
	childTx, err := fit.HandleGormQueryErrorFromTx(
		l.DB.Select("id, alias, parent_id").Where("alias = ?", request.ChildRole).Take(&childRole),
	)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if childTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "子角色不存在")
	}

	parentCount, err := sqlutil.Count(l.DB.Model(&models.SystemRole{}).Where("alias = ?", request.ParentRole), 1)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if parentCount == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "父角色不存在")
	}

	conn, err := frpc.NewClient("authentication")
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "认证服务离线")
	}
	defer conn.Close()

	authClient := authenticationpb.NewPolicyGroupClient(conn)

	gpResp, err := authClient.GetAllGroupingPolicies(l.Ctx, &authenticationpb.GetAllGroupingPoliciesRequest{})
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "查询继承关系失败")
	}
	graph := buildRoleInheritanceGraph(gpResp.Rules)
	if !hasDirectParent(graph, request.ChildRole, request.ParentRole) {
		return fres.ClientErrResp(fres.StatusClientErr, "该继承关系不存在")
	}

	isTreeBased := false
	if childRole.ParentId > 0 {
		var parentRole models.SystemRole
		if err := l.DB.Select("id, alias").Take(&parentRole, childRole.ParentId).Error; err == nil {
			if parentRole.Alias == request.ParentRole {
				isTreeBased = true
			}
		} else {
			isTreeBased = true
		}
	}

	if isTreeBased {
		childCount, err := sqlutil.Count(l.DB.Model(&models.SystemRole{}).Where("parent_id = ?", childRole.ID), 1)
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}
		if childCount > 0 {
			return fres.ClientErrResp(fres.StatusClientErr, "该角色下存在子角色，无法取消继承")
		}

		userConn, err := frpc.NewClient("user")
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "用户服务离线")
		}
		defer userConn.Close()

		resp, err := userpb.NewUserInfoClient(userConn).IsRoleUsed(l.Ctx, &userpb.IsRoleUsedRequest{
			RoleName: request.ChildRole,
		})
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
		}
		if resp.Used {
			return fres.ClientErrResp(fres.StatusClientErr, "用户正在使用该角色，无法取消继承，请取消指定用户授权后再尝试")
		}
	}

	_, err = authClient.RemoveRoleInheritance(l.Ctx, &authenticationpb.RemoveRoleInheritanceRequest{
		Rules: []*authenticationpb.StringList{
			{Items: []string{request.ChildRole, request.ParentRole}},
		},
	})
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "取消继承失败")
	}

	if isTreeBased {
		_ = l.DB.Model(&models.SystemRole{}).Where("id = ?", childRole.ID).Update("parent_id", 0)
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}

func isNumeric(s string) bool {
	if s == "" {
		return false
	}
	_, err := strconv.ParseUint(s, 10, 64)
	return err == nil
}

func buildRoleInheritanceGraph(rules []*authenticationpb.StringList) map[string][]string {
	graph := make(map[string][]string)
	for _, rule := range rules {
		if len(rule.Items) < 2 {
			continue
		}
		v0, v1 := rule.Items[0], rule.Items[1]
		if isNumeric(v0) {
			continue
		}
		graph[v0] = append(graph[v0], v1)
	}
	return graph
}

func hasDirectParent(graph map[string][]string, child, parent string) bool {
	parents := graph[child]
	for _, p := range parents {
		if p == parent {
			return true
		}
	}
	return false
}

func hasAncestor(graph map[string][]string, node, target string) bool {
	visited := make(map[string]bool)
	var dfs func(current string) bool
	dfs = func(current string) bool {
		parents := graph[current]
		for _, p := range parents {
			if p == target {
				return true
			}
			if visited[p] {
				continue
			}
			visited[p] = true
			if dfs(p) {
				return true
			}
		}
		return false
	}
	return dfs(node)
}
