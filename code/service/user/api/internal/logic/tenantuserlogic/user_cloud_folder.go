package tenantuserlogic

import (
	"errors"
	"fmt"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/dbtable"
	"sourcebuild.cn/code/microservices/internal/scopes"
	"sourcebuild.cn/code/microservices/user/api/internal/types/tenantuserreq"
	"sourcebuild.cn/code/microservices/user/common/cloudfile"
	"sourcebuild.cn/code/microservices/user/common/idgen"
	"sourcebuild.cn/code/microservices/user/models"
)

type UserCloudFolderLogic struct {
	DB       *gorm.DB // MySQL 文件夹及用户数据查询。
	PG       *gorm.DB // PostgreSQL 文件元数据查询。
	TenantId string   // 当前租户。
	UserId   uint     // 当前用户。
}

// UserCloudFolderList 获取文件夹列表（按parent_id查子级）
func (l *UserCloudFolderLogic) UserCloudFolderList(req tenantuserreq.QueryUserCloudFolderListRequest) (any, error) {
	parentId := uint(0)
	if req.ParentId != nil {
		parentId = *req.ParentId
	}

	var list []models.UserCloudFolder
	err := fit.HandleGormQueryError(l.DB.Scopes(scopes.WithTenant(l.TenantId)).Where("user_id = ? AND parent_id = ?", l.UserId, parentId).Order("sort DESC, created_at ASC").Find(&list).Error)
	if err != nil {
		flog.Error("[mysql] query user_cloud_folder list failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: list,
	}, nil
}

// UserCloudFolderTree 获取文件夹树结构
func (l *UserCloudFolderLogic) UserCloudFolderTree(req tenantuserreq.QueryUserCloudFolderTreeRequest) (any, error) {
	var rows []map[string]interface{}
	tableName := dbtable.MySQL(models.UserCloudFolder{}.TableName())
	sql := fmt.Sprintf(`
		WITH RECURSIVE folder_tree (id, created_at, parent_id, %s, label, sort, dir_path) AS (
			SELECT id, created_at, parent_id, %s, label, sort, CAST(%s AS CHAR(4096))
			FROM %s WHERE tenant_id = ? AND user_id = ? AND parent_id = 0 AND deleted_at IS NULL
			UNION ALL
			SELECT d.id, d.created_at, d.parent_id, d.%s, d.label, d.sort, CONCAT(dt.dir_path, '/', d.%s)
			FROM %s d JOIN folder_tree dt ON d.parent_id = dt.id
			WHERE d.tenant_id = ? AND d.user_id = ? AND d.deleted_at IS NULL
		)
		SELECT id, created_at, parent_id, %s, label, sort, dir_path FROM folder_tree ORDER BY sort
	`, "`key`", "`key`", "`key`", tableName, "`key`", "`key`", tableName, "`key`")
	err := fit.HandleGormQueryError(l.DB.Raw(sql, l.TenantId, l.UserId, l.TenantId, l.UserId).Scan(&rows).Error)
	if err != nil {
		flog.Error("[mysql] query user_cloud_folder tree failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败")
	}

	if req.WithFileCount && len(rows) > 0 {
		var counts []struct {
			Directory string // 云空间内目录路径。
			FileCount int64  // 当前目录的直属文件数。
		}
		if err := l.PG.Model(&models.UserCloudFile{}).Scopes(cloudfile.Scope(l.TenantId, uint64(l.UserId))).
			Select("directory, COUNT(*) AS file_count").Group("directory").Scan(&counts).Error; err != nil {
			flog.Error("[pg] aggregate file count by directory failed", zap.Error(err))
		} else {
			countMap := make(map[string]int64, len(counts))
			for _, count := range counts {
				countMap[count.Directory] = count.FileCount
			}
			for _, row := range rows {
				var dirPath string
				switch v := row["dir_path"].(type) {
				case string:
					dirPath = v
				case []byte:
					dirPath = string(v)
				}
				row["file_count"] = countMap[dirPath]
			}
		}
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: rows,
	}, nil
}

// CreateUserCloudFolder 新增文件夹
func (l *UserCloudFolderLogic) CreateUserCloudFolder(req tenantuserreq.CreateUserCloudFolderRequest) (any, error) {
	var parentId uint
	if req.ParentId > 0 {
		parentId = req.ParentId
		var count int64
		if err := fit.HandleGormQueryError(l.DB.Model(&models.UserCloudFolder{}).Scopes(scopes.WithTenant(l.TenantId)).Where("user_id = ? AND id = ?", l.UserId, parentId).Count(&count).Error); err != nil {
			flog.Error("query parent folder failed", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
		}

		if count == 0 {
			return fres.ClientErrResp(fres.StatusClientErr, "上级文件夹不存在")
		}
	}

	var count int64
	if err := fit.HandleGormQueryError(l.DB.Model(&models.UserCloudFolder{}).Scopes(scopes.WithTenant(l.TenantId)).Where("user_id = ? AND parent_id = ? AND `key` = ?", l.UserId, parentId, req.Key).Count(&count).Error); err != nil {
		flog.Error("[mysql] query folder key failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if count > 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "文件夹标识已存在")
	}

	if err := fit.HandleGormQueryError(l.DB.Model(&models.UserCloudFolder{}).Scopes(scopes.WithTenant(l.TenantId)).Where("user_id = ? AND parent_id = ? AND label = ?", l.UserId, parentId, req.Label).Count(&count).Error); err != nil {
		flog.Error("[mysql] query folder label failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if count > 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "文件夹名称已存在")
	}

	folder := models.UserCloudFolder{
		TenantId: l.TenantId,
		UserId:   l.UserId,
		ParentId: parentId,
		Key:      req.Key,
		Label:    req.Label,
		Sort:     req.Sort,
	}
	if err := fit.HandleGormQueryError(l.DB.Create(&folder).Error); err != nil {
		flog.Error("[mysql] create user_cloud_folder failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "新增失败")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "新增成功",
		Result: folder,
	}, nil
}

// EditUserCloudFolder 编辑文件夹
func (l *UserCloudFolderLogic) EditUserCloudFolder(id uint, req tenantuserreq.EditUserCloudFolderRequest) (any, error) {
	var folder models.UserCloudFolder
	tx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id, parent_id").Scopes(scopes.WithTenant(l.TenantId)).Where("user_id = ?", l.UserId).Take(&folder, id))
	if err != nil {
		flog.Error("[mysql] query user_cloud_folder failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "文件夹不存在")
	}

	updates := map[string]interface{}{}
	if req.Label != "" {
		var count int64
		if err := fit.HandleGormQueryError(l.DB.Model(&models.UserCloudFolder{}).Scopes(scopes.WithTenant(l.TenantId)).Where("user_id = ? AND parent_id = ? AND label = ? AND id <> ?", l.UserId, folder.ParentId, req.Label, id).Count(&count).Error); err != nil {
			flog.Error("[mysql] query folder label failed", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}
		if count > 0 {
			return fres.ClientErrResp(fres.StatusClientErr, "文件夹名称已存在")
		}
		updates["label"] = req.Label
	}

	updates["sort"] = req.Sort

	if err = fit.HandleGormQueryError(l.DB.Model(&models.UserCloudFolder{}).Scopes(scopes.WithTenant(l.TenantId)).Where("user_id = ? AND id = ?", l.UserId, id).Updates(updates).Error); err != nil {
		flog.Error("[mysql] update "+dbtable.MySQL(models.UserCloudFolder{}.TableName())+" failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "编辑失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "编辑成功",
	}, nil
}

// DeleteUserCloudFolder 删除文件夹（递归删除所有下级，若文件夹下有文件则拒绝）
func (l *UserCloudFolderLogic) DeleteUserCloudFolder(id uint) (any, error) {
	var folder models.UserCloudFolder
	tx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id").Scopes(scopes.WithTenant(l.TenantId)).Where("user_id = ?", l.UserId).Take(&folder, id))
	if err != nil {
		flog.Error("[mysql] query user_cloud_folder failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "文件夹不存在")
	}

	tableName := dbtable.MySQL(models.UserCloudFolder{}.TableName())

	var dirPath string
	pathSQL := fmt.Sprintf(`
		WITH RECURSIVE folder_tree (id, dir_path) AS (
			SELECT id, CAST(%s AS CHAR(4096)) FROM %s
			WHERE parent_id = 0 AND tenant_id = ? AND user_id = ? AND deleted_at IS NULL
			UNION ALL
			SELECT d.id, CONCAT(dt.dir_path, '/', d.%s) FROM %s d JOIN folder_tree dt ON d.parent_id = dt.id
			WHERE d.tenant_id = ? AND d.user_id = ? AND d.deleted_at IS NULL
		)
		SELECT dir_path FROM folder_tree WHERE id = ?
	`, "`key`", tableName, "`key`", tableName)
	if err := l.DB.Raw(pathSQL, l.TenantId, l.UserId, l.TenantId, l.UserId, id).Scan(&dirPath).Error; err != nil {
		flog.Error("[mysql] query folder path failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败", err)
	}

	if dirPath != "" {
		// 后代目录路径都以前缀 dirPath 开头；沿用旧目录前缀检查。
		var match models.UserCloudFile
		err := l.PG.Scopes(cloudfile.Scope(l.TenantId, uint64(l.UserId))).Select("id").
			Where("directory LIKE ? ESCAPE '!'", cloudfile.EscapeLike(dirPath)+"%").Take(&match).Error
		if err == nil {
			return fres.ClientErrResp(fres.StatusClientErr, "文件夹下存在文件，不允许删除")
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			flog.Error("[pg] check folder files failed", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "查询失败", err)
		}
	}

	if err := l.DB.Exec(fmt.Sprintf(`
		WITH RECURSIVE folder_tree AS (
			SELECT id FROM %s WHERE id = ? AND tenant_id = ? AND user_id = ?
			UNION ALL
			SELECT d.id FROM %s d INNER JOIN folder_tree dt ON d.parent_id = dt.id
			WHERE d.tenant_id = ? AND d.user_id = ?
		)
		DELETE FROM %s WHERE id IN (SELECT id FROM folder_tree)
	`, tableName, tableName, tableName), id, l.TenantId, l.UserId, l.TenantId, l.UserId).Error; err != nil {
		flog.Error("[mysql] delete user_cloud_folder failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "删除失败", err)
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "删除成功",
	}, nil
}

// ActivateCloudStorage 开通云空间
func (l *UserCloudFolderLogic) ActivateCloudStorage(req tenantuserreq.ActivateCloudStorageRequest) (any, error) {
	var folderCount int64
	err := fit.HandleGormQueryError(l.DB.Model(&models.UserCloudFolder{}).Scopes(scopes.WithTenant(l.TenantId)).Where("user_id = ?", l.UserId).Count(&folderCount).Error)
	if err != nil {
		flog.Error("[mysql] query user_cloud_folder failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	if folderCount > 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "云空间已开通")
	}

	const expansionCost = 1999.0
	quota := models.DefaultCloudStorageQuota
	if req.UseExpansionPackage {
		quota += 2 * models.DefaultCloudStorageQuota
	}

	if req.UseExpansionPackage {
		var account models.UserAccount
		if err := l.DB.Take(&account, "user_id = ?", l.UserId).Error; err != nil {
			flog.Error("查询用户账户失败", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}
		if account.Balance < expansionCost {
			return fres.ClientErrResp(fres.StatusClientErr, "算力不足")
		}

		err = l.DB.Transaction(func(tx *gorm.DB) error {
			result := tx.Model(&models.UserAccount{}).Where("id = ? AND version = ?", account.ID, account.Version).Updates(map[string]any{
				"balance": account.Balance - expansionCost,
				"outcome": account.Outcome + expansionCost,
				"version": account.Version + 1,
			})
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				return fmt.Errorf("操作冲突，请重试")
			}

			err = tx.Create(&models.UserAccountRecord{
				UserId:        l.UserId,
				UserAccountId: account.ID,
				TenantId:      l.TenantId,
				RecordOn:      idgen.GenerateUserAccountRecordNo(),
				Subject:       "开通云空间-首次专享扩容包",
				BeforeBalance: account.Balance,
				Amount:        -expansionCost,
				AfterBalance:  account.Balance - expansionCost,
				BizType:       "cloud_storage_activate",
				Type:          "consume",
				StatusText:    "开通成功",
				Remarks:       "1GB赠送+2GB扩容包",
			}).Error
			if err != nil {
				flog.Error("写流水失败", zap.Error(err))
				return err
			}

			err = tx.Create(&models.UserCloudFolder{
				UserId:   l.UserId,
				TenantId: l.TenantId,
				ParentId: 0,
				Key:      "default",
				Label:    "默认空间",
				Sort:     0,
			}).Error
			if err != nil {
				flog.Error("写默认文件夹失败", zap.Error(err))
				return err
			}

			err = tx.Model(&models.UserSetting{}).Where("user_id = ?", l.UserId).Update("cloud_storage_quota", quota).Error
			if err != nil {
				flog.Error("更新云空间容量失败", zap.Error(err))
				return err
			}

			return nil
		})
		if err != nil {
			if err.Error() == "操作冲突，请重试" {
				return fres.ClientErrResp(fres.StatusClientErr, "操作冲突，请重试")
			}
			flog.Error("开通云空间（扩容）失败", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}
	} else {
		err = l.DB.Transaction(func(tx *gorm.DB) error {
			err = tx.Create(&models.UserCloudFolder{
				UserId:   l.UserId,
				TenantId: l.TenantId,
				ParentId: 0,
				Key:      "default",
				Label:    "默认空间",
				Sort:     0,
			}).Error
			if err != nil {
				flog.Error("写默认文件夹失败", zap.Error(err))
				return err
			}

			err = tx.Model(&models.UserSetting{}).Where("user_id = ?", l.UserId).Update("cloud_storage_quota", quota).Error
			if err != nil {
				flog.Error("更新云空间容量失败", zap.Error(err))
				return err
			}

			return nil
		})
		if err != nil {
			flog.Error("开通云空间失败", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
		}
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "云空间开通成功",
		Result: fit.H{"quota": quota},
	}, nil
}

// CloudStorageExpansionPackage 查询云空间首开专享扩容包信息
func (l *UserCloudFolderLogic) CloudStorageExpansionPackage() (any, error) {
	const (
		originalCapacity = 1 * models.DefaultCloudStorageQuota
		giftedCapacity   = 2 * models.DefaultCloudStorageQuota
		priceOriginal    = 4000
		priceActual      = 1999
	)

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "查询成功",
		Result: fit.H{
			"original_capacity": originalCapacity,
			"gifted_capacity":   giftedCapacity,
			"total_capacity":    originalCapacity + giftedCapacity,
			"price": fit.H{
				"original": priceOriginal,
				"actual":   priceActual,
			},
		},
	}, nil
}
