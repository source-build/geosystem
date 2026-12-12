package cloudfile

import (
	"context"
	"errors"
	"fmt"
	"path"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"sourcebuild.cn/code/microservices/internal/scopes"
	"sourcebuild.cn/code/microservices/user/models"
)

// ErrOverQuota 表示云空间容量不足或用户尚无容量记录。
var ErrOverQuota = errors.New("cloud storage quota exceeded")

// Scope 限定 PostgreSQL 文件元数据的租户和用户；空租户也按精确值查询。
func Scope(tenantID string, userID uint64) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where("tenant_id = ? AND user_id = ?", tenantID, userID)
	}
}

// ValidRelativeKey 检查对象键是否为用户云空间内的规范相对路径。
func ValidRelativeKey(key string) bool {
	return key != "" && key != "." && key != ".." && !strings.HasPrefix(key, "/") &&
		!strings.HasPrefix(key, "../") && path.Clean(key) == key
}

// EscapeLike 将文本作为 LIKE 字面量使用，查询须指定 ESCAPE '!'。
func EscapeLike(value string) string {
	return strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(value)
}

// Save 先在 MySQL 留出容量，再提交 PostgreSQL 元数据；明确写入失败时退回容量。
func Save(db, pg *gorm.DB, tenantID string, userID uint64, size int64, insert func(*gorm.DB) error) error {
	if size < 0 {
		return fmt.Errorf("invalid cloud file size: %d", size)
	}
	if size > 0 {
		result := db.Model(&models.UserSetting{}).Scopes(scopes.WithTenant(tenantID)).
			Where("user_id = ? AND cloud_storage_used <= cloud_storage_quota - ?", userID, size).
			UpdateColumn("cloud_storage_used", gorm.Expr("cloud_storage_used + ?", size))
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return ErrOverQuota
		}
	} else {
		var setting models.UserSetting
		err := db.Scopes(scopes.WithTenant(tenantID)).Select("id").
			Where("user_id = ? AND cloud_storage_used <= cloud_storage_quota", userID).Take(&setting).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrOverQuota
		}
		if err != nil {
			return err
		}
	}

	if err := pg.Transaction(insert); err != nil {
		if size > 0 {
			ctx, cancel := context.WithTimeout(context.WithoutCancel(db.Statement.Context), 5*time.Second)
			defer cancel()
			if _, refundErr := releaseUsed(db.WithContext(ctx), tenantID, userID, size, true); refundErr != nil {
				return errors.Join(err, fmt.Errorf("refund cloud storage quota: %w", refundErr))
			}
		}
		return err
	}
	return nil
}

// Remove 仅删除属于当前租户与用户的记录，并按实际删除的记录释放容量。
func Remove(db, pg *gorm.DB, tenantID string, userID uint64, id string, clamp bool) (models.UserCloudFile, error) {
	var file models.UserCloudFile
	var released int64
	err := pg.Transaction(func(tx *gorm.DB) error {
		result := tx.Scopes(Scope(tenantID, userID)).Where("id = ?", id).
			Clauses(clause.Returning{Columns: []clause.Column{{Name: "id"}, {Name: "storage_key"}, {Name: "file_size"}, {Name: "cover_url"}}}).Delete(&file)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		if file.FileSize == 0 {
			return nil
		}
		var err error
		released, err = releaseUsed(db, tenantID, userID, file.FileSize, clamp)
		return err
	})
	if err != nil && released > 0 {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(db.Statement.Context), 5*time.Second)
		defer cancel()
		if refundErr := db.WithContext(ctx).Model(&models.UserSetting{}).Scopes(scopes.WithTenant(tenantID)).
			Where("user_id = ?", userID).UpdateColumn("cloud_storage_used", gorm.Expr("cloud_storage_used + ?", released)).Error; refundErr != nil {
			return file, errors.Join(err, fmt.Errorf("restore cloud storage quota: %w", refundErr))
		}
	}
	return file, err
}

// releaseUsed 在 MySQL 行锁内扣减用量，返回实际扣减数，以便跨库失败时补偿。
func releaseUsed(db *gorm.DB, tenantID string, userID uint64, size int64, clamp bool) (int64, error) {
	var released int64
	err := db.Transaction(func(tx *gorm.DB) error {
		var setting models.UserSetting
		err := tx.Scopes(scopes.WithTenant(tenantID)).Where("user_id = ?", userID).
			Select("id, cloud_storage_used").Clauses(clause.Locking{Strength: "UPDATE"}).Take(&setting).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		if setting.CloudStorageUsed >= size {
			released = size
		} else if clamp && setting.CloudStorageUsed > 0 {
			released = setting.CloudStorageUsed
		}
		if released == 0 {
			return nil
		}
		return tx.Model(&setting).UpdateColumn("cloud_storage_used", gorm.Expr("cloud_storage_used - ?", released)).Error
	})
	if err != nil {
		return 0, err
	}
	return released, nil
}
