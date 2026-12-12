package logic

import (
	"context"
	"fmt"
	"sourcebuild.cn/code/microservices/internal/dbtable"
	"strconv"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"github.com/source-build/go-fit/frpc"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/pb/authenticationpb"
	"sourcebuild.cn/code/microservices/internal/pb/userpb"
	"sourcebuild.cn/code/microservices/internal/utils/sqlutil"
	"sourcebuild.cn/code/microservices/system/api/internal/types"
	"sourcebuild.cn/code/microservices/system/models"
)

type SystemRoleLogic struct {
	DB  *gorm.DB
	Ctx context.Context
}

func isFixedRole(alias string) bool {
	for _, v := range viper.GetStringSlice("role.fixedRoles") {
		if v == alias {
			return true
		}
	}
	return false
}

// CreateSystemRole 创建角色
func (l *SystemRoleLogic) CreateSystemRole(req types.SystemRoleRequest) (any, error) {
	count, err := sqlutil.Count(l.DB.Model(&models.SystemRole{}).Where("alias = ?", req.Alias), 1)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if count > 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "角色别名已存在")
	}

	var parentAlias string
	if req.ParentId > 0 {
		var parent models.SystemRole
		tx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id,alias").Take(&parent, req.ParentId))
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
		}
		if tx.RowsAffected == 0 {
			return fres.ClientErrResp(fres.StatusClientErr, "上级角色不存在")
		}
		parentAlias = parent.Alias
	}

	if err = l.DB.Transaction(func(tx *gorm.DB) error {
		if err = tx.Create(&models.SystemRole{
			Number:   req.Number,
			Type:     1,
			ParentId: req.ParentId,
			Label:    req.Label,
			Alias:    req.Alias,
			Describe: req.Describe,
			Status:   req.Status,
			RoleType: req.RoleType,
		}).Error; err != nil {
			return err
		}

		if parentAlias != "" {
			conn, err := frpc.NewClient("authentication")
			if err != nil {
				return err
			}
			defer conn.Close()

			_, err = authenticationpb.NewPolicyGroupClient(conn).AddRoleInheritance(l.Ctx, &authenticationpb.AddRoleInheritanceRequest{
				Rules: []*authenticationpb.StringList{
					{Items: []string{req.Alias, parentAlias}},
				},
			})
			if err != nil {
				return err
			}
		}

		return nil
	}); err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}

// UpdateSystemRole 编辑角色
func (l *SystemRoleLogic) UpdateSystemRole(id string, req types.SystemRoleRequest) (any, error) {
	var role models.SystemRole
	tx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id,alias,parent_id").Take(&role, id))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "角色不存在")
	}

	if isFixedRole(role.Alias) {
		return fres.ClientErrResp(fres.StatusClientErr, "无法修改内置角色")
	}

	if role.Alias != req.Alias {
		count, err := sqlutil.Count(l.DB.Model(&models.SystemRole{}).Where("alias = ?", req.Alias), 1)
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}
		if count > 0 {
			return fres.ClientErrResp(fres.StatusClientErr, "角色别名已存在")
		}
	}

	var newParentAlias string
	if req.ParentId > 0 {
		c, err := sqlutil.Count(l.DB.Model(&models.SystemRole{}).Where("id = ? AND id != ?", req.ParentId, role.ID), 1)
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}
		if c == 0 {
			return fres.ClientErrResp(fres.StatusClientErr, "上级角色不存在")
		}

		var parent models.SystemRole
		if err := l.DB.Select("alias").Take(&parent, req.ParentId).Error; err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}
		newParentAlias = parent.Alias
	}

	var oldParentAlias string
	if role.ParentId > 0 {
		var oldParent models.SystemRole
		if err := l.DB.Select("alias").Take(&oldParent, role.ParentId).Error; err == nil {
			oldParentAlias = oldParent.Alias
		}
	}

	parentChanged := role.ParentId != req.ParentId
	oldAlias := role.Alias

	conn, err := frpc.NewClient("authentication")
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "认证服务离线")
	}
	defer conn.Close()

	authClient := authenticationpb.NewPolicyGroupClient(conn)

	err = l.DB.Transaction(func(tx *gorm.DB) error {
		if err = tx.Model(&role).Updates(map[string]interface{}{
			"number":    req.Number,
			"parent_id": req.ParentId,
			"label":     req.Label,
			"alias":     req.Alias,
			"describe":  req.Describe,
			"status":    req.Status,
			"role_type": req.RoleType,
		}).Error; err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		if oldAlias != req.Alias {
			_, err = authClient.UpdateRoleGroupingPoliciesName(l.Ctx, &authenticationpb.UpdateRoleGroupingPoliciesNameRequest{
				OldRoleName: oldAlias,
				NewRoleName: req.Alias,
			})
			if err != nil {
				flog.Error("", zap.Error(err))
				return err
			}
		}

		if parentChanged {
			if oldParentAlias != "" {
				_, err = authClient.RemoveRoleInheritance(l.Ctx, &authenticationpb.RemoveRoleInheritanceRequest{
					Rules: []*authenticationpb.StringList{
						{Items: []string{req.Alias, oldParentAlias}},
					},
				})
				if err != nil {
					flog.Error("", zap.Error(err))
					return err
				}
			}
			if newParentAlias != "" {
				_, err = authClient.AddRoleInheritance(l.Ctx, &authenticationpb.AddRoleInheritanceRequest{
					Rules: []*authenticationpb.StringList{
						{Items: []string{req.Alias, newParentAlias}},
					},
				})
				if err != nil {
					flog.Error("", zap.Error(err))
					return err
				}
			}
		}

		return nil
	})
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}

// DeleteSystemRoleLogic 删除角色（级联清理所有关联引用）
func (l *SystemRoleLogic) DeleteSystemRole(id string) (any, error) {
	var role models.SystemRole
	tx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id,alias").Take(&role, id))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "角色不存在")
	}

	if isFixedRole(role.Alias) {
		return fres.ClientErrResp(fres.StatusClientErr, "无法删除内置角色")
	}

	idNum, _ := strconv.ParseUint(id, 10, 64)
	childCount, err := sqlutil.Count(l.DB.Model(&models.SystemRole{}).Where("parent_id = ?", idNum), 1)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if childCount > 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "该角色下存在子角色，无法删除")
	}

	userConn, err := frpc.NewClient("user")
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "用户服务离线")
	}
	defer userConn.Close()

	resp, err := userpb.NewUserInfoClient(userConn).IsRoleUsed(l.Ctx, &userpb.IsRoleUsedRequest{
		RoleName: role.Alias,
	})
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	if resp.Used {
		return fres.ClientErrResp(fres.StatusClientErr, "用户正在使用该角色，无法删除，请取消指定用户授权并确保无引用后再尝试删除")
	}

	authConn, err := frpc.NewClient("authentication")
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "认证服务离线")
	}
	defer authConn.Close()

	err = l.DB.Transaction(func(tx *gorm.DB) error {
		if err = tx.Unscoped().Where("role_id = ?", role.ID).Delete(&models.SystemMenuRole{}).Error; err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		if err = tx.Unscoped().Delete(&role).Error; err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		_, err = authenticationpb.NewPolicyGroupClient(authConn).RemoveRole(l.Ctx, &authenticationpb.RemoveRoleRequest{
			RoleName: role.Alias,
		})
		if err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		return nil
	})
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}

// SystemRoleList 角色列表（传入父级ID时递归查询该父级下所有子孙角色）
func (l *SystemRoleLogic) SystemRoleList(req types.SystemRoleListRequest) (any, error) {
	tableName := dbtable.MySQL(new(models.SystemRole).TableName())
	var roles []map[string]any

	if req.ParentId > 0 {
		query := fmt.Sprintf(`
			WITH RECURSIVE role_tree AS (
				SELECT id FROM %s WHERE id = ?
				UNION ALL
				SELECT sr.id FROM %s sr JOIN role_tree rt ON sr.parent_id = rt.id
			)
			SELECT * FROM %s WHERE id IN (SELECT id FROM role_tree) AND id != ? AND type = 1
		`, tableName, tableName, tableName)
		tx := l.DB.Raw(query, req.ParentId, req.ParentId)
		if req.Keyword != "" {
			tx = tx.Where("label LIKE ?", "%"+req.Keyword+"%")
		}
		tx = tx.Order("number DESC")
		if err := fit.HandleGormQueryError(tx.Find(&roles).Error); err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}
	} else {
		tx := l.DB.Where("type = 1").Model(&models.SystemRole{})
		if req.Keyword != "" {
			tx = tx.Where("label LIKE ?", "%"+req.Keyword+"%")
		}
		if err := fit.HandleGormQueryError(tx.Order("number DESC").Find(&roles).Error); err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: roles,
	}, nil
}

// SystemRoleTree 角色树结构列表，返回平铺结构（前端自行转换为树结构）
func (l *SystemRoleLogic) SystemRoleTree() (any, error) {
	var roles []map[string]any
	if err := fit.HandleGormQueryError(l.DB.Model(&models.SystemRole{}).Order("type DESC, number DESC").Find(&roles).Error); err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: roles,
	}, nil
}

// SystemRoleOptions 角色选项（仅启用的角色）
func (l *SystemRoleLogic) SystemRoleOptions() (any, error) {
	var roles []map[string]any
	if err := fit.HandleGormQueryError(l.DB.Model(&models.SystemRole{}).
		Select("id, parent_id, label, alias, `describe`").
		Where("type = 1 AND status = 1").
		Order("number DESC").
		Find(&roles).Error); err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: roles,
	}, nil
}

// SystemRolePermissions 查询角色拥有的权限策略列表
func (l *SystemRoleLogic) SystemRolePermissions(roleName string) (any, error) {
	conn, err := frpc.NewClient("authentication")
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "认证服务离线")
	}
	defer conn.Close()

	resp, err := authenticationpb.NewPolicyGroupClient(conn).GetPermissionsForUser(l.Ctx, &authenticationpb.GetPermissionsForUserRequest{
		RoleName: roleName,
	})
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "查询权限失败")
	}

	result := make([][]string, 0, len(resp.Result))
	for _, item := range resp.Result {
		result = append(result, item.Items)
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: result,
	}, nil
}

// SystemRoleAssignPermissions 角色授权（根据资源名称）
func (l *SystemRoleLogic) SystemRoleAssignPermissions(req types.SystemRoleAssignPermissionsRequest) (any, error) {
	var resources []models.ResourceMapping
	err := fit.HandleGormQueryError(l.DB.Select("name, method").Where("name IN ? AND type = 2 AND status = 1", req.ResourceNames).Find(&resources).Error)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if len(resources) == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "未找到匹配的资源")
	}

	rules := make([]*authenticationpb.StringList, 0, len(resources))
	for _, res := range resources {
		rules = append(rules, &authenticationpb.StringList{
			Items: []string{req.RoleName, res.Name, res.Method},
		})
	}

	conn, err := frpc.NewClient("authentication")
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "认证服务离线")
	}
	defer conn.Close()

	resp, err := authenticationpb.NewPolicyGroupClient(conn).AddPolicies(l.Ctx, &authenticationpb.AddPoliciesRequest{
		Rules: rules,
	})
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "授权失败")
	}

	if !resp.Success {
		return fres.InternalErrResp(fres.StatusInternalErr, "授权失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "授权成功",
	}, nil
}

// FixedRoles 获取系统内置角色列表
func (l *SystemRoleLogic) FixedRoles() (any, error) {
	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: viper.GetStringSlice("role.fixedRoles"),
	}, nil
}

// SystemRoleRemovePermissions 删除角色授权（根据资源名称查询详情后从Casbin策略中移除）
func (l *SystemRoleLogic) SystemRoleRemovePermissions(req types.SystemRoleRemovePermissionsRequest) (any, error) {
	var resources []models.ResourceMapping
	err := fit.HandleGormQueryError(l.DB.Select("name, method").Where("name IN ? AND type = 2 AND status = 1", req.ResourceNames).Find(&resources).Error)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if len(resources) == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "未找到匹配的资源")
	}

	var role models.SystemRole
	if err := l.DB.Select("id").Where("alias = ?", req.RoleName).Take(&role).Error; err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "角色不存在")
	}

	resourceNames := make([]string, 0, len(resources))
	for _, res := range resources {
		resourceNames = append(resourceNames, res.Name)
	}
	var usedResourceNames []string
	if err := l.DB.Model(&models.SystemMenu{}).
		Select("DISTINCT "+dbtable.MySQL(models.SystemMenu{}.TableName())+".resource_name").
		Joins("JOIN "+dbtable.MySQL(models.SystemMenuRole{}.TableName())+" ON "+dbtable.MySQL(models.SystemMenuRole{}.TableName())+".menu_id = "+dbtable.MySQL(models.SystemMenu{}.TableName())+".id").
		Where(dbtable.MySQL(models.SystemMenu{}.TableName())+".resource_name IN ? AND "+dbtable.MySQL(models.SystemMenu{}.TableName())+".type = 3 AND "+dbtable.MySQL(models.SystemMenu{}.TableName())+".status = 1 AND "+dbtable.MySQL(models.SystemMenuRole{}.TableName())+".role_id = ?", resourceNames, role.ID).
		Pluck("resource_name", &usedResourceNames).Error; err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	usedSet := make(map[string]struct{}, len(usedResourceNames))
	for _, name := range usedResourceNames {
		usedSet[name] = struct{}{}
	}

	filtered := make([]models.ResourceMapping, 0, len(resources))
	for _, res := range resources {
		if _, used := usedSet[res.Name]; !used {
			filtered = append(filtered, res)
		}
	}

	if len(filtered) == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "所选资源均被按钮权限引用，无法移除")
	}

	rules := make([]*authenticationpb.StringList, 0, len(filtered))
	for _, res := range filtered {
		rules = append(rules, &authenticationpb.StringList{
			Items: []string{req.RoleName, res.Name, res.Method},
		})
	}

	conn, err := frpc.NewClient("authentication")
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "认证服务离线")
	}
	defer conn.Close()

	resp, err := authenticationpb.NewPolicyGroupClient(conn).RemovePolicies(l.Ctx, &authenticationpb.RemovePoliciesRequest{
		Rules: rules,
	})
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "删除授权失败")
	}
	if !resp.Success {
		return fres.InternalErrResp(fres.StatusInternalErr, "删除授权失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "删除授权成功",
	}, nil
}
