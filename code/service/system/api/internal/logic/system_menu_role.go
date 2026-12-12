package logic

import (
	"context"
	"fmt"
	"sourcebuild.cn/code/microservices/internal/dbtable"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"github.com/source-build/go-fit/frpc"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/pb/authenticationpb"
	"sourcebuild.cn/code/microservices/internal/utils/sqlutil"
	"sourcebuild.cn/code/microservices/system/api/internal/types"
	"sourcebuild.cn/code/microservices/system/models"
)

type SystemMenuRoleLogic struct {
	DB  *gorm.DB
	Ctx context.Context
}

func collectDescendantIds(tx *gorm.DB, menuId uint) ([]uint, error) {
	var ids []uint
	menuTable := dbtable.MySQL(new(models.SystemMenu).TableName())
	err := tx.Raw(fmt.Sprintf(`WITH RECURSIVE tree AS (
		SELECT id FROM %s WHERE parent_id = ? AND deleted_at IS NULL
		UNION ALL
		SELECT sm.id FROM %s sm INNER JOIN tree t ON sm.parent_id = t.id WHERE sm.deleted_at IS NULL
	) SELECT id FROM tree`, menuTable, menuTable), menuId).Scan(&ids).Error
	return ids, err
}

func (l *SystemMenuRoleLogic) ensureAncestorsAuthorized(tx *gorm.DB, parentId uint, roleId uint) error {
	currentId := parentId
	for currentId > 0 {
		count, err := sqlutil.Count(tx.Model(&models.SystemMenuRole{}).Where("menu_id = ? AND role_id = ?", currentId, roleId), 1)
		if err != nil {
			return err
		}
		if count == 0 {
			if err = tx.Create(&models.SystemMenuRole{MenuId: currentId, RoleId: roleId}).Error; err != nil {
				return err
			}
		}
		var m models.SystemMenu
		if err := tx.Select("parent_id").Take(&m, currentId).Error; err != nil {
			return err
		}
		currentId = m.ParentId
	}
	return nil
}

func (l *SystemMenuRoleLogic) cascadeRemoveEmptyAncestors(tx *gorm.DB, startParentId uint, roleId uint) error {
	currentId := startParentId
	for currentId > 0 {
		var currentMenu models.SystemMenu
		if err := tx.Select("type, parent_id").Take(&currentMenu, currentId).Error; err != nil {
			return err
		}

		if currentMenu.Type == 2 {
			break
		}

		var authCount int64
		menuTable := dbtable.MySQL(new(models.SystemMenu).TableName())
		menuRoleTable := dbtable.MySQL(new(models.SystemMenuRole).TableName())
		err := tx.Raw(fmt.Sprintf(`WITH RECURSIVE tree AS (
			SELECT id FROM %s WHERE parent_id = ? AND deleted_at IS NULL
			UNION ALL
			SELECT sm.id FROM %s sm INNER JOIN tree t ON sm.parent_id = t.id WHERE sm.deleted_at IS NULL
		) SELECT COUNT(*) FROM %s WHERE role_id = ? AND deleted_at IS NULL AND menu_id IN (SELECT id FROM tree)`, menuTable, menuTable, menuRoleTable), currentId, roleId).Scan(&authCount).Error
		if err != nil {
			return err
		}

		if authCount > 0 {
			break
		}

		if err = tx.Unscoped().Where("menu_id = ? AND role_id = ?", currentId, roleId).Delete(&models.SystemMenuRole{}).Error; err != nil {
			return err
		}

		currentId = currentMenu.ParentId
	}
	return nil
}

// QueryRoleMenu 查询角色菜单（根据角色ID）
func (l *SystemMenuRoleLogic) QueryRoleMenu(rid string) (any, error) {
	var menus []map[string]interface{}
	tx := l.DB.Table("(?) AS t1", l.DB.Model(&models.SystemMenuRole{}).Select("menu_id AS id,deleted_at").Where("role_id = ?", rid)).
		Select("t2.id, t2.type, t2.name, t2.parent_id").
		Joins(fmt.Sprintf("LEFT JOIN %s AS t2 ON t1.id = t2.id", dbtable.MySQL(new(models.SystemMenu).TableName()))).Find(&menus)
	err := fit.HandleGormQueryError(tx.Error)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: menus,
	}, nil
}

// AddMenuRoleAuth 增加权限
func (l *SystemMenuRoleLogic) AddMenuRoleAuth(request types.CommonMenuRoleAuthRequest) (any, error) {
	db := l.DB
	var menu models.SystemMenu
	menuTx, err := fit.HandleGormQueryErrorFromTx(db.Select("id,type,parent_id,resource_name").Take(&menu, "id = ?", request.MenuId))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if menuTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "菜单不存在")
	}

	var role models.SystemRole
	roleTx, err := fit.HandleGormQueryErrorFromTx(db.Select("id,alias").Take(&role, "id = ?", request.RoleId))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if roleTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "角色不存在")
	}

	menuRoleCount, err := sqlutil.Count(db.Model(&models.SystemMenuRole{}).Where("menu_id = ? AND role_id = ?", request.MenuId, request.RoleId), 1)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if menuRoleCount > 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "权限已存在")
	}

	err = db.Transaction(func(tx *gorm.DB) error {
		if menu.ParentId > 0 {
			if err = l.ensureAncestorsAuthorized(tx, menu.ParentId, role.ID); err != nil {
				return err
			}
		}

		if err = tx.Create(&models.SystemMenuRole{MenuId: menu.ID, RoleId: role.ID}).Error; err != nil {
			return err
		}

		descendantIds, err := collectDescendantIds(tx, menu.ID)
		if err != nil {
			return err
		}
		if len(descendantIds) > 0 {
			var nonButtonIds []uint
			menuTable := new(models.SystemMenu).TableName()
			if err = tx.Table(menuTable).Where("id IN ? AND `type` != 3", descendantIds).Pluck("id", &nonButtonIds).Error; err != nil {
				return err
			}

			if len(nonButtonIds) > 0 {
				var existingIds []uint
				if err = tx.Model(&models.SystemMenuRole{}).Where("role_id = ? AND menu_id IN ?", role.ID, nonButtonIds).Pluck("menu_id", &existingIds).Error; err != nil {
					return err
				}
				existingMap := make(map[uint]struct{}, len(existingIds))
				for _, id := range existingIds {
					existingMap[id] = struct{}{}
				}
				var toCreate []models.SystemMenuRole
				for _, did := range nonButtonIds {
					if _, ok := existingMap[did]; !ok {
						toCreate = append(toCreate, models.SystemMenuRole{MenuId: did, RoleId: role.ID})
					}
				}
				if len(toCreate) > 0 {
					if err = tx.Create(&toCreate).Error; err != nil {
						return err
					}
				}
			}
		}

		return nil
	})
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	var buttonMenus []models.SystemMenu
	if menu.Type == 3 && menu.ResourceName != "" {
		buttonMenus = []models.SystemMenu{{ResourceName: menu.ResourceName}}
	}
	if len(buttonMenus) > 0 {
		resourceNames := make([]string, 0, len(buttonMenus))
		for _, bm := range buttonMenus {
			resourceNames = append(resourceNames, bm.ResourceName)
		}
		var resources []models.ResourceMapping
		db.Select("name, method").Where("name IN ? AND status = 1", resourceNames).Find(&resources)
		if len(resources) > 0 {
			conn, rpcErr := frpc.NewClient("authentication")
			if rpcErr == nil {
				defer conn.Close()
				rules := make([]*authenticationpb.StringList, 0, len(resources))
				for _, res := range resources {
					rules = append(rules, &authenticationpb.StringList{
						Items: []string{role.Alias, res.Name, res.Method},
					})
				}
				_, err = authenticationpb.NewPolicyGroupClient(conn).AddPolicies(l.Ctx, &authenticationpb.AddPoliciesRequest{
					Rules: rules,
				})
				if err != nil {
					flog.Error("", zap.Error(err))
				}
			}
		}
	}
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}

// DelMenuRoleAuth 删除权限
func (l *SystemMenuRoleLogic) DelMenuRoleAuth(request types.CommonMenuRoleAuthRequest) (any, error) {
	var menu models.SystemMenu
	menuTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id,type,parent_id").Take(&menu, "id = ?", request.MenuId))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if menuTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "菜单不存在")
	}

	var role models.SystemRole
	if err = l.DB.Select("alias").Take(&role, request.RoleId).Error; err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	deleteDescIds, _ := collectDescendantIds(l.DB, menu.ID)
	allDeleteIds := append([]uint{menu.ID}, deleteDescIds...)
	var buttonMenus []models.SystemMenu
	l.DB.Select("resource_name").Where("id IN ? AND `type` = 3 AND resource_name != ''", allDeleteIds).Find(&buttonMenus)

	err = l.DB.Transaction(func(tx *gorm.DB) error {
		if err = tx.Unscoped().Where("role_id = ?", request.RoleId).Where("menu_id IN ?", allDeleteIds).Delete(&models.SystemMenuRole{}).Error; err != nil {
			return err
		}

		if menu.ParentId > 0 {
			if err = l.cascadeRemoveEmptyAncestors(tx, menu.ParentId, request.RoleId); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if len(buttonMenus) > 0 {
		resourceNames := make([]string, 0, len(buttonMenus))
		for _, bm := range buttonMenus {
			resourceNames = append(resourceNames, bm.ResourceName)
		}
		var resources []models.ResourceMapping
		l.DB.Select("name, method").Where("name IN ? AND status = 1", resourceNames).Find(&resources)
		if len(resources) > 0 {
			conn, rpcErr := frpc.NewClient("authentication")
			if rpcErr == nil {
				defer conn.Close()
				rules := make([]*authenticationpb.StringList, 0, len(resources))
				for _, res := range resources {
					rules = append(rules, &authenticationpb.StringList{
						Items: []string{role.Alias, res.Name, res.Method},
					})
				}
				_, err = authenticationpb.NewPolicyGroupClient(conn).RemovePolicies(l.Ctx, &authenticationpb.RemovePoliciesRequest{
					Rules: rules,
				})
				if err != nil {
					flog.Error("", zap.Error(err))
				}
			}
		}
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}
