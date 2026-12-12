package logic

import (
	"context"
	"fmt"
	"sourcebuild.cn/code/microservices/internal/dbtable"
	"strings"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"github.com/source-build/go-fit/frpc"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/pb/authenticationpb"
	"sourcebuild.cn/code/microservices/internal/utils/sqlutil"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
	"sourcebuild.cn/code/microservices/system/api/internal/types"
	"sourcebuild.cn/code/microservices/system/models"
)

type ResourceMappingLogic struct {
	DB  *gorm.DB
	Ctx context.Context
	Svc *svc.ServiceContext
}

var allowedMethods = map[string]bool{
	"GET": true, "POST": true, "PUT": true, "DELETE": true,
	"PATCH": true, "OPTIONS": true, "TRACE": true, "HEAD": true,
}

func validateMethods(methods []string) (string, error) {
	if len(methods) == 0 {
		return "", fmt.Errorf("请求方法不能为空")
	}
	for _, m := range methods {
		if !allowedMethods[strings.ToUpper(m)] {
			return "", fmt.Errorf("不支持的请求方法: %s", m)
		}
	}
	if len(methods) == 1 {
		return strings.ToUpper(methods[0]), nil
	}
	parts := make([]string, len(methods))
	for i, m := range methods {
		parts[i] = "(" + strings.ToUpper(m) + ")"
	}
	return strings.Join(parts, "|"), nil
}

// SyncResourceMappings 同步资源映射
func (l *ResourceMappingLogic) SyncResourceMappings() (any, error) {
	if err := (&ResourceMappingSyncLogic{DB: l.DB, Svc: l.Svc}).SyncResourceMappingsToEtcd(); err != nil {
		flog.Error("sync resource mapping to etcd failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "同步资源映射失败", err)
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "资源映射已同步到 etcd",
	}, nil
}

// AddResourceMapping 创建资源映射
func (l *ResourceMappingLogic) AddResourceMapping(req types.ResourceMappingRequest) (any, error) {
	method, err := validateMethods(req.Method)
	if err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, err.Error())
	}

	count, err := sqlutil.Count(l.DB.Model(&models.ResourceMapping{}).Where("name = ?", req.Name), 1)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if count > 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "资源名称已存在")
	}

	if req.ParentId > 0 {
		c, err := sqlutil.Count(l.DB.Model(&models.ResourceMapping{}).Where("id = ?", req.ParentId), 1)
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}
		if c == 0 {
			return fres.ClientErrResp(fres.StatusClientErr, "上级资源不存在")
		}
	}

	if err = l.DB.Create(&models.ResourceMapping{
		Number:    req.Number,
		Type:      req.Type,
		ParentId:  req.ParentId,
		Name:      req.Name,
		Path:      req.Path,
		Method:    method,
		RiskLevel: req.RiskLevel,
		Describe:  req.Describe,
		Status:    req.Status,
	}).Error; err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if err := (&ResourceMappingSyncLogic{DB: l.DB, Svc: l.Svc}).SyncResourceMappingsToEtcd(); err != nil {
		flog.Error("sync resource mapping to etcd failed", zap.Error(err))
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}

// EditResourceMapping 编辑资源映射
func (l *ResourceMappingLogic) EditResourceMapping(id string, req types.ResourceMappingRequest) (any, error) {
	var mapping models.ResourceMapping
	tx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id,name,type").Take(&mapping, id))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "资源不存在")
	}

	if mapping.Name != req.Name {
		count, err := sqlutil.Count(l.DB.Model(&models.ResourceMapping{}).Where("name = ?", req.Name), 1)
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}
		if count > 0 {
			return fres.ClientErrResp(fres.StatusClientErr, "资源名称已存在")
		}
	}

	if mapping.Type == 1 {
		err = l.DB.Model(&mapping).Updates(map[string]interface{}{
			"name":     req.Name,
			"describe": req.Describe,
		}).Error
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}
		if err := (&ResourceMappingSyncLogic{DB: l.DB, Svc: l.Svc}).SyncResourceMappingsToEtcd(); err != nil {
			flog.Error("sync resource mapping to etcd failed", zap.Error(err))
		}
		return fres.ResponseOK{
			Code: fres.StatusOK,
			Msg:  "操作成功",
		}, nil
	}

	method, err := validateMethods(req.Method)
	if err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, err.Error())
	}

	if req.ParentId > 0 {
		c, err := sqlutil.Count(l.DB.Model(&models.ResourceMapping{}).Where("id = ? AND id != ?", req.ParentId, mapping.ID), 1)
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}
		if c == 0 {
			return fres.ClientErrResp(fres.StatusClientErr, "上级资源不存在")
		}
	}

	err = l.DB.Model(&mapping).Updates(map[string]interface{}{
		"number":     req.Number,
		"type":       req.Type,
		"parent_id":  req.ParentId,
		"method":     method,
		"risk_level": req.RiskLevel,
		"name":       req.Name,
		"path":       req.Path,
		"describe":   req.Describe,
		"status":     req.Status,
	}).Error
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if err := (&ResourceMappingSyncLogic{DB: l.DB, Svc: l.Svc}).SyncResourceMappingsToEtcd(); err != nil {
		flog.Error("sync resource mapping to etcd failed", zap.Error(err))
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}

// DelResourceMapping 删除资源映射（级联清理所有关联引用）
func (l *ResourceMappingLogic) DelResourceMapping(id string) (any, error) {
	var mapping models.ResourceMapping
	tx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id, name, method, type").Take(&mapping, id))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "资源不存在")
	}

	if mapping.Type == 1 {
		childCount, err := sqlutil.Count(l.DB.Model(&models.ResourceMapping{}).Where("parent_id = ?", mapping.ID), 1)
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}
		if childCount > 0 {
			return fres.ClientErrResp(fres.StatusClientErr, "该目录下存在子资源，无法删除")
		}
		if err = l.DB.Unscoped().Delete(&mapping).Error; err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}
		return fres.ResponseOK{
			Code: fres.StatusOK,
			Msg:  "操作成功",
		}, nil
	}

	deleteMappingIds := []uint{mapping.ID}
	resourceNames := []string{mapping.Name}
	descIds, err := collectResourceDescendantIds(l.DB, mapping.ID)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if len(descIds) > 0 {
		deleteMappingIds = append(deleteMappingIds, descIds...)
		var descendants []models.ResourceMapping
		if err = fit.HandleGormQueryError(l.DB.Select("name").Where("id IN ?", descIds).Find(&descendants).Error); err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}
		for _, d := range descendants {
			resourceNames = append(resourceNames, d.Name)
		}
	}

	var buttonMenus []models.SystemMenu
	if err = fit.HandleGormQueryError(l.DB.Select("id, resource_name").Where("resource_name IN ? AND `type` = 3", resourceNames).Find(&buttonMenus).Error); err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	type casbinRule struct {
		RoleAlias    string
		ResourceName string
		Method       string
	}
	var casbinRules []casbinRule
	if len(buttonMenus) > 0 {
		var menuIds []uint
		for _, bm := range buttonMenus {
			menuIds = append(menuIds, bm.ID)
		}
		var menuRoles []struct {
			MenuId uint
			Alias  string
		}
		menuRoleTable := dbtable.MySQL(new(models.SystemMenuRole).TableName())
		roleTable := dbtable.MySQL(new(models.SystemRole).TableName())
		if err = fit.HandleGormQueryError(l.DB.Table(menuRoleTable+" AS mr").
			Select("mr.menu_id, r.alias").
			Joins("JOIN "+roleTable+" AS r ON mr.role_id = r.id").
			Where("mr.menu_id IN ?", menuIds).
			Find(&menuRoles).Error); err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}

		var resources []models.ResourceMapping
		if err = fit.HandleGormQueryError(l.DB.Select("name, method").Where("name IN ?", resourceNames).Find(&resources).Error); err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}
		resourceMethodMap := make(map[string]string)
		for _, r := range resources {
			resourceMethodMap[r.Name] = r.Method
		}

		ruleSet := make(map[string]casbinRule)
		for _, mr := range menuRoles {
			for _, bm := range buttonMenus {
				if bm.ID == mr.MenuId {
					key := mr.Alias + ":" + bm.ResourceName
					if _, exists := ruleSet[key]; !exists {
						ruleSet[key] = casbinRule{
							RoleAlias:    mr.Alias,
							ResourceName: bm.ResourceName,
							Method:       resourceMethodMap[bm.ResourceName],
						}
					}
				}
			}
		}
		for _, r := range ruleSet {
			casbinRules = append(casbinRules, r)
		}
	}

	err = l.DB.Transaction(func(tx *gorm.DB) error {
		if len(buttonMenus) > 0 {
			var menuIds []uint
			for _, bm := range buttonMenus {
				menuIds = append(menuIds, bm.ID)
			}
			if err = tx.Unscoped().Where("menu_id IN ?", menuIds).Delete(&models.SystemMenuRole{}).Error; err != nil {
				return err
			}
			if err = tx.Unscoped().Where("id IN ?", menuIds).Delete(&models.SystemMenu{}).Error; err != nil {
				return err
			}
		}

		if err = tx.Unscoped().Where("id IN ?", deleteMappingIds).Delete(&models.ResourceMapping{}).Error; err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if len(casbinRules) > 0 {
		conn, rpcErr := frpc.NewClient("authentication")
		if rpcErr == nil {
			defer conn.Close()
			rules := make([]*authenticationpb.StringList, 0, len(casbinRules))
			for _, r := range casbinRules {
				rules = append(rules, &authenticationpb.StringList{
					Items: []string{r.RoleAlias, r.ResourceName, r.Method},
				})
			}
			authenticationpb.NewPolicyGroupClient(conn).RemovePolicies(l.Ctx, &authenticationpb.RemovePoliciesRequest{
				Rules: rules,
			})
		}
	}

	conn, rpcErr := frpc.NewClient("authentication")
	if rpcErr == nil {
		defer conn.Close()
		authenticationpb.NewPolicyGroupClient(conn).RemovePoliciesByResources(l.Ctx, &authenticationpb.RemovePoliciesByResourcesRequest{
			ResourceNames: resourceNames,
		})
	}

	if err := (&ResourceMappingSyncLogic{DB: l.DB, Svc: l.Svc}).SyncResourceMappingsToEtcd(); err != nil {
		flog.Error("sync resource mapping to etcd failed", zap.Error(err))
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}

func collectResourceDescendantIds(tx *gorm.DB, mappingId uint) ([]uint, error) {
	var ids []uint
	tableName := dbtable.MySQL(new(models.ResourceMapping).TableName())
	err := tx.Raw(fmt.Sprintf(`WITH RECURSIVE tree AS (
		SELECT id FROM %s WHERE parent_id = ? AND deleted_at IS NULL
		UNION ALL
		SELECT rm.id FROM %s rm INNER JOIN tree t ON rm.parent_id = t.id WHERE rm.deleted_at IS NULL
	) SELECT id FROM tree`, tableName, tableName), mappingId).Scan(&ids).Error
	return ids, err
}

// ResourceMappingList 资源映射列表（传入目录ID时递归查询该目录下所有子孙数据）
func (l *ResourceMappingLogic) ResourceMappingList(req types.ResourceMappingListRequest) (any, error) {
	tableName := dbtable.MySQL(new(models.ResourceMapping).TableName())
	var list []map[string]interface{}

	if req.ParentId > 0 {
		query := fmt.Sprintf(`
			WITH RECURSIVE dir_tree AS (
				SELECT id FROM %s WHERE id = ?
				UNION ALL
				SELECT rm.id FROM %s rm JOIN dir_tree dt ON rm.parent_id = dt.id
			)
			SELECT * FROM %s WHERE id IN (SELECT id FROM dir_tree) AND id != ?
		`, tableName, tableName, tableName)
		tx := l.DB.Raw(query, req.ParentId, req.ParentId)
		if req.Keyword != "" {
			tx = tx.Where("name LIKE ? OR path LIKE ? OR `describe` LIKE ?", "%"+req.Keyword+"%", "%"+req.Keyword+"%", "%"+req.Keyword+"%")
		}
		tx = tx.Order("number DESC")
		if err := fit.HandleGormQueryError(tx.Find(&list).Error); err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}
	} else {
		tx := l.DB.Model(&models.ResourceMapping{}).Order("number DESC")
		if req.Keyword != "" {
			tx = tx.Where("name LIKE ? OR path LIKE ? OR `describe` LIKE ?", "%"+req.Keyword+"%", "%"+req.Keyword+"%", "%"+req.Keyword+"%")
		}
		if err := fit.HandleGormQueryError(tx.Find(&list).Error); err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: list,
	}, nil
}

// ResourceMappingOptions 资源映射选项
func (l *ResourceMappingLogic) ResourceMappingOptions(keyword string) (any, error) {
	tx := l.DB.Model(&models.ResourceMapping{}).
		Select("id, type, parent_id, name, `describe`, risk_level").
		Where("status = 1 AND type = 2").
		Order("number DESC")
	if keyword != "" {
		k := "%" + keyword + "%"
		tx = tx.Where("name LIKE ? OR `describe` LIKE ? OR path LIKE ?", k, k, k)
	}

	var list []map[string]any
	if err := fit.HandleGormQueryError(tx.Find(&list).Error); err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: list,
	}, nil
}

// ResourceMappingPage 资源映射分页列表（传入parent_id时递归查询所有子孙数据）
func (l *ResourceMappingLogic) ResourceMappingPage(req types.ResourceMappingPageRequest) (any, error) {
	tableName := dbtable.MySQL(new(models.ResourceMapping).TableName())
	var total int64
	var list []map[string]any

	if req.ParentId > 0 {
		cte := fmt.Sprintf(`
			WITH RECURSIVE dir_tree AS (
				SELECT id FROM %s WHERE id = ?
				UNION ALL
				SELECT rm.id FROM %s rm JOIN dir_tree dt ON rm.parent_id = dt.id
			)
		`, tableName, tableName)
		countSQL := cte + fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE id IN (SELECT id FROM dir_tree) AND id != ? AND status = 1 AND type = 2", tableName)
		countTx := l.DB.Raw(countSQL, req.ParentId, req.ParentId)
		if req.Keyword != "" {
			k := "%" + req.Keyword + "%"
			countTx = countTx.Where("name LIKE ? OR `describe` LIKE ? OR path LIKE ?", k, k, k)
		}
		if err := fit.HandleGormQueryError(countTx.Scan(&total).Error); err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}
		dataSQL := cte + fmt.Sprintf("SELECT id, type, parent_id, name, `describe`, risk_level FROM %s WHERE id IN (SELECT id FROM dir_tree) AND id != ? AND status = 1 AND type = 2", tableName)
		dataTx := l.DB.Raw(dataSQL, req.ParentId, req.ParentId)
		if req.Keyword != "" {
			k := "%" + req.Keyword + "%"
			dataTx = dataTx.Where("name LIKE ? OR `describe` LIKE ? OR path LIKE ?", k, k, k)
		}
		if err := fit.HandleGormQueryError(dataTx.Order("number DESC").Limit(req.PageSize).Offset(req.Offset()).Find(&list).Error); err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}
	} else {
		tx := l.DB.Model(&models.ResourceMapping{}).
			Select("id, type, parent_id, name, `describe`, risk_level").
			Where("status = 1 AND type = 2")
		if req.Keyword != "" {
			k := "%" + req.Keyword + "%"
			tx = tx.Where("name LIKE ? OR `describe` LIKE ? OR path LIKE ?", k, k, k)
		}
		err := fit.HandleGormQueryError(tx.Order("number DESC").
			Limit(req.PageSize).Offset(req.Offset()).
			Find(&list).Offset(-1).Limit(-1).Count(&total).Error)
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "查询成功",
		Result: fit.H{
			"total": total,
			"rows":  list,
		},
	}, nil
}

// AddResourceMappingDir 添加目录资源映射
func (l *ResourceMappingLogic) AddResourceMappingDir(req types.ResourceMappingDirRequest) (any, error) {
	count, err := sqlutil.Count(l.DB.Model(&models.ResourceMapping{}).Where("name = ? AND type = 1 AND parent_id = ?", req.Name, req.ParentId), 1)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if count > 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "名称已存在")
	}

	if req.ParentId > 0 {
		var parent models.ResourceMapping
		tx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id,type").Take(&parent, req.ParentId))
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}
		if tx.RowsAffected == 0 {
			return fres.ClientErrResp(fres.StatusClientErr, "上级目录不存在")
		}
		if parent.Type != 1 {
			return fres.ClientErrResp(fres.StatusClientErr, "上级必须为目录类型")
		}
	}

	if err = l.DB.Create(&models.ResourceMapping{
		Number:   req.Number,
		Type:     1,
		ParentId: req.ParentId,
		Name:     req.Name,
		Describe: req.Describe,
		Status:   1,
	}).Error; err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if err := (&ResourceMappingSyncLogic{DB: l.DB, Svc: l.Svc}).SyncResourceMappingsToEtcd(); err != nil {
		flog.Error("sync resource mapping to etcd failed", zap.Error(err))
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}

// ResourceMappingDirList 查询目录列表（仅返回目录类型）
func (l *ResourceMappingLogic) ResourceMappingDirList() (any, error) {
	tableName := dbtable.MySQL(new(models.ResourceMapping).TableName())
	var list []map[string]interface{}
	if err := fit.HandleGormQueryError(l.DB.Raw(fmt.Sprintf(`
		WITH RECURSIVE resource_tree AS (
			SELECT id, id AS root_id, type FROM %s WHERE type = 1
			UNION ALL
			SELECT rm.id, rt.root_id, rm.type FROM %s rm JOIN resource_tree rt ON rm.parent_id = rt.id
		)
		SELECT rm.id, rm.parent_id, rm.name, rm.status,
			(SELECT COUNT(*) FROM resource_tree rt WHERE rt.root_id = rm.id AND rt.type = 2) AS resource_count
		FROM %s rm
		WHERE rm.type = 1
		ORDER BY rm.number DESC
	`, tableName, tableName, tableName)).Find(&list).Error); err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: list,
	}, nil
}
