package specialdiagnosis

import (
	"sourcebuild.cn/code/microservices/internal/dbtable"
	"time"

	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/geo/models"
)

type SelectableTopic struct {
	CreatedAt   *time.Time `json:"created_at"`
	OwnerName   string     `json:"owner_name,omitempty"`
	OwnerID     uint       `json:"owner_id"`
	ID          uint       `json:"id"`
	KeywordID   uint       `json:"keyword_id"`
	Content     string     `json:"content"`
	MainKeyword string     `json:"main_keyword"`
	BrandName   string     `json:"brand_name"`
}

const topicSelect = "t.id, t.created_at, t.user_id AS owner_id, t.keyword_id, t.content, k.main_keyword, k.brand_name"

func topicQuery(db *gorm.DB, tenant string, user uint) *gorm.DB {
	query := db.Table(dbtable.Postgres(models.Topics{}.TableName())+" AS t").
		Joins("JOIN "+dbtable.Postgres(models.Keyword{}.TableName())+" k ON k.id = t.keyword_id AND k.tenant_id = t.tenant_id AND k.user_id = t.user_id AND k.deleted_at IS NULL AND k.status = 0").
		Where("t.tenant_id = ? AND t.deleted_at IS NULL", tenant)
	if user != 0 {
		query = query.Where("t.user_id = ?", user)
	}
	return query
}

func ListTopics(db *gorm.DB, tenant string, user, keywordID uint, content string, offset, limit int) ([]SelectableTopic, int64, error) {
	build := func() *gorm.DB {
		query := topicQuery(db, tenant, user).Where("t.content IS NOT NULL AND BTRIM(t.content) <> ''")
		if keywordID != 0 {
			query = query.Where("t.keyword_id = ?", keywordID)
		}
		if content != "" {
			query = query.Where("t.content ILIKE ?", "%"+content+"%")
		}
		return query
	}
	var total int64
	if err := build().Count(&total).Error; err != nil {
		return nil, 0, err
	}
	rows := make([]SelectableTopic, 0)
	err := build().Select(topicSelect).Order("t.id DESC").Offset(offset).Limit(limit).Scan(&rows).Error
	return rows, total, err
}

type SelectableMainKeyword struct {
	ID          uint   `json:"id"`
	MainKeyword string `json:"main_keyword"`
}

func ListMainKeywords(db *gorm.DB, tenant string, user uint, text string, offset, limit int) ([]SelectableMainKeyword, int64, error) {
	build := func() *gorm.DB {
		query := db.Model(&models.Keyword{}).Where("tenant_id = ? AND status = 0", tenant)
		if user != 0 {
			query = query.Where("user_id = ?", user)
		}
		if text != "" {
			query = query.Where("main_keyword ILIKE ?", "%"+text+"%")
		}
		return query
	}
	var total int64
	if err := build().Count(&total).Error; err != nil {
		return nil, 0, err
	}
	rows := make([]SelectableMainKeyword, 0)
	err := build().Select("id", "main_keyword").Order("id DESC").Offset(offset).Limit(limit).Find(&rows).Error
	return rows, total, err
}
