package logic

import (
	"context"
	"encoding/json"
	"fmt"
	"sourcebuild.cn/code/microservices/internal/dbtable"
	"strconv"
	"strings"
	"time"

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

type SystemMenuLogic struct {
	DB  *gorm.DB
	Ctx context.Context
}

// AddMenu 创建菜单
func (l *SystemMenuLogic) AddMenu(request types.CommonMenuRequest) (any, error) {
	var menu models.SystemMenu
	count, err := sqlutil.Count(l.DB.Model(&menu).Where("addr != '' AND addr = ?", request.Addr), 1)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if count > 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "菜单已存在")
	}

	if request.Type == 3 && request.ParentId == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "按钮权限必须指定父级菜单")
	}

	if request.Type == 3 && request.ResourceName != "" {
		rmCount, err := sqlutil.Count(l.DB.Model(&menu).Where("parent_id = ? AND resource_name = ?", request.ParentId, request.ResourceName), 1)
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}
		if rmCount > 0 {
			return fres.ClientErrResp(fres.StatusClientErr, "该资源已被关联")
		}

		var mappingCount int64
		if err = l.DB.Model(&models.ResourceMapping{}).Where("name = ? AND status = 1", request.ResourceName).Count(&mappingCount).Error; err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}
		if mappingCount == 0 {
			return fres.ClientErrResp(fres.StatusClientErr, "关联的资源不存在或已禁用")
		}
	}

	if request.ParentId > 0 {
		c, err := sqlutil.Count(l.DB.Model(&menu).Where("id = ?", request.ParentId), 1)
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}

		if c == 0 {
			return fres.ClientErrResp(fres.StatusClientErr, "父级菜单不存在")
		}
	}

	if err = l.DB.Create(&models.SystemMenu{
		Number:       request.Number,
		Name:         request.Name,
		ShortName:    request.ShortName,
		Addr:         request.Addr,
		Path:         request.Path,
		RouteName:    request.RouteName,
		IconType:     request.IconType,
		Icon:         request.Icon,
		Type:         request.Type,
		Show:         request.Show,
		Cache:        request.Cache,
		Status:       request.Status,
		ParentId:     request.ParentId,
		ResourceName: request.ResourceName,
		Describe:     request.Describe,
	}).Error; err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}

// EditMenu 编辑菜单
func (l *SystemMenuLogic) EditMenu(id string, request types.CommonMenuRequest) (any, error) {
	var menu models.SystemMenu
	tx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id").Take(&menu, id))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "菜单不存在")
	}

	if request.Type == 3 && request.ParentId == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "按钮权限必须指定父级菜单")
	}

	if request.Type == 3 && request.ResourceName != "" {
		var rmCount int64
		if err = l.DB.Model(&models.ResourceMapping{}).Where("name = ? AND status = 1", request.ResourceName).Count(&rmCount).Error; err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}
		if rmCount == 0 {
			return fres.ClientErrResp(fres.StatusClientErr, "关联的资源不存在或已禁用")
		}
	}

	params := map[string]interface{}{
		"number":        request.Number,
		"name":          request.Name,
		"short_name":    request.ShortName,
		"addr":          request.Addr,
		"path":          request.Path,
		"icon":          request.Icon,
		"type":          request.Type,
		"show":          request.Show,
		"cache":         request.Cache,
		"status":        request.Status,
		"parent_id":     request.ParentId,
		"route_name":    request.RouteName,
		"icon_type":     request.IconType,
		"resource_name": request.ResourceName,
		"describe":      request.Describe,
	}
	err = l.DB.Model(&menu).Updates(&params).Error
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}

// DelMenu 删除菜单
func (l *SystemMenuLogic) DelMenu(id string) (any, error) {
	count, err := sqlutil.Count(l.DB.Model(&models.SystemMenu{}).Where("parent_id = ?", id), 1)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if count > 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "请先清空下级子菜单")
	}

	menuIdUint64, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, "无效的菜单ID")
	}
	menuIdUint := uint(menuIdUint64)
	descIds, _ := collectDescendantIds(l.DB, menuIdUint)
	allIds := append([]uint{menuIdUint}, descIds...)

	err = l.DB.Transaction(func(tx *gorm.DB) error {
		if err = tx.Unscoped().Where("menu_id IN ?", allIds).Delete(&models.SystemMenuRole{}).Error; err != nil {
			return err
		}

		if err = tx.Unscoped().Where("id IN ?", allIds).Delete(&models.SystemMenu{}).Error; err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		flog.Error("删除菜单失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}

// AllMenuList 所有菜单列表
func (l *SystemMenuLogic) AllMenuList() (any, error) {
	menus := make([]models.SystemMenu, 0)
	err := fit.HandleGormQueryError(l.DB.Order("number DESC").Find(&menus).Error)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "操作成功",
		Result: menus,
	}, nil
}

// UpdateMenuNumber 修改菜单排序
func (l *SystemMenuLogic) UpdateMenuNumber(id string, request types.MenuNumberRequest) (any, error) {
	var menu models.SystemMenu
	tx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id, number").Take(&menu, id))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "菜单不存在")
	}

	if menu.Number == request.Number {
		return fres.ClientErrResp(fres.StatusClientErr, "排序值未变更")
	}

	err = l.DB.Model(&menu).Update("number", request.Number).Error
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}

// QueryUserMenuList 获取用户菜单列表
func (l *SystemMenuLogic) QueryUserMenuList(platformId string, userId uint) (any, error) {
	if userId == 1 {
		var menus []models.SystemMenu
		err := fit.HandleGormQueryError(l.DB.Where("`type` IN ?", []int{1, 2}).Order("number DESC").Find(&menus).Error)
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}

		return fres.ResponseOK{
			Code:   fres.StatusOK,
			Msg:    "操作成功",
			Result: menus,
		}, nil
	}

	conn, err := frpc.NewClient("authentication")
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "服务离线")
	}
	defer conn.Close()

	resultSource := make([]string, 0)

	if strings.HasPrefix(platformId, "3") {
		resultSource = append(resultSource, "tu")
	} else {
		ctx, cancel := context.WithTimeout(l.Ctx, time.Second*10)
		defer cancel()
		result, err := authenticationpb.NewPolicyGroupClient(conn).GetRoleForUserById(ctx, &authenticationpb.GetRoleForUserByIdRequest{Id: uint64(userId)})
		if err != nil {
			return fres.ClientErrResp(fres.StatusClientErr, err.Error())
		}

		if err = json.Unmarshal(result.Result, &resultSource); err != nil {
			return fres.ClientErrResp(fres.StatusClientErr, "操作失败")
		}
	}

	resultSource = applyRoleInheritance(resultSource)
	if len(resultSource) == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "你没有权限，请联系管理员")
	}

	menus := make([]models.SystemMenu, 0)
	tx := l.DB.Table(fmt.Sprintf("%s AS tt1", dbtable.MySQL(new(models.SystemMenu).TableName()))).
		Select("tt1.*").
		Joins("RIGHT JOIN (?) AS tt2 ON tt1.id = tt2.menu_id", l.DB.Table(fmt.Sprintf("%s AS t1", dbtable.MySQL(new(models.SystemMenuRole).TableName()))).
			Select("t1.menu_id").
			Joins(fmt.Sprintf("LEFT JOIN %s AS t2 ON t1.role_id = t2.id", dbtable.MySQL(new(models.SystemRole).TableName()))).
			Where("t2.alias IN ?", resultSource).Group("t1.menu_id")).Where("tt1.`type` IN (?, ?)", 1, 2).Order("number DESC").Find(&menus)
	err = fit.HandleGormQueryError(tx.Error)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "操作成功",
		Result: menus,
	}, nil
}

// QueryUserButtonPermissions 获取用户按钮权限列表
func (l *SystemMenuLogic) QueryUserButtonPermissions(platformId string, userId uint) (any, error) {
	menuTable := dbtable.MySQL(new(models.SystemMenu).TableName())
	menuRoleTable := dbtable.MySQL(new(models.SystemMenuRole).TableName())
	roleTable := dbtable.MySQL(new(models.SystemRole).TableName())

	type buttonRow struct {
		Addr     string
		Name     string
		Describe string
	}

	var rows []buttonRow

	if userId == 1 {
		return fres.ResponseOK{
			Code:   fres.StatusOK,
			Msg:    "操作成功",
			Result: map[string]any{"*": ""},
		}, nil
	} else {
		resultSource := make([]string, 0)

		if strings.HasPrefix(platformId, "3") {
			resultSource = append(resultSource, "tu")
		} else {
			conn, err := frpc.NewClient("authentication")
			if err != nil {
				flog.Error("", zap.Error(err))
				return fres.InternalErrResp(fres.StatusInternalErr, "服务离线")
			}
			defer conn.Close()

			ctx, cancel := context.WithTimeout(l.Ctx, time.Second*10)
			defer cancel()

			result, err := authenticationpb.NewPolicyGroupClient(conn).GetRoleForUserById(ctx, &authenticationpb.GetRoleForUserByIdRequest{Id: uint64(userId)})
			if err != nil {
				return fres.ClientErrResp(fres.StatusClientErr, err.Error())
			}

			if err = json.Unmarshal(result.Result, &resultSource); err != nil {
				return fres.ClientErrResp(fres.StatusClientErr, "操作失败")
			}
		}

		resultSource = applyRoleInheritance(resultSource)
		if len(resultSource) == 0 {
			return fres.ClientErrResp(fres.StatusClientErr, "你没有权限，请联系管理员")
		}

		tx := l.DB.Table(fmt.Sprintf("%s AS btn", menuTable)).
			Select("parent.addr, btn.name, btn.`describe`").
			Joins(fmt.Sprintf("INNER JOIN %s AS parent ON btn.parent_id = parent.id", menuTable)).
			Joins(fmt.Sprintf("INNER JOIN %s AS mr ON btn.id = mr.menu_id", menuRoleTable)).
			Joins(fmt.Sprintf("INNER JOIN %s AS sr ON mr.role_id = sr.id", roleTable)).
			Where("btn.`type` = 3 AND btn.status = 1 AND sr.alias IN ?", resultSource).
			Group("parent.addr, btn.name, btn.`describe`, btn.number").
			Order("btn.number DESC").
			Find(&rows)
		if err := fit.HandleGormQueryError(tx.Error); err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
		}
	}

	type buttonItem struct {
		Name     string `json:"name,omitempty"`
		Describe string `json:"describe,omitempty"`
	}
	result := make(map[string][]buttonItem)
	for _, row := range rows {
		result[row.Addr] = append(result[row.Addr], buttonItem{
			Name:     row.Name,
			Describe: row.Describe,
		})
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "操作成功",
		Result: result,
	}, nil
}

func applyRoleInheritance(roles []string) []string {
	hasSuper, hasTenant := false, false
	for _, r := range roles {
		switch r {
		case "superTenant":
			hasSuper = true
		case "tenant":
			hasTenant = true
		}
	}
	if hasSuper && !hasTenant {
		return append(roles, "tenant")
	}
	return roles
}
