package specialdiagnosis

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/geo/models"
	"sourcebuild.cn/code/microservices/internal/utils/uuidutil"
)

var ErrRetryInProgress = errors.New("原专项诊断还在进行中，完成后可重试")

var ErrInvalidSelection = errors.New("请选择 1 至 100 个有效关键词和至少一个有效平台")

func ValidSelectionSize(keywords, platforms int) bool {
	return keywords > 0 && keywords <= 100 && platforms > 0 && platforms <= 8
}

func Create(ctx context.Context, db *gorm.DB, tenant string, user uint, platformID string, unitPrice float64, ids, topicIDs []uint, platforms []string, allowMemberTopics bool, sourceWords []models.SpecialDiagnosisWord) (models.SpecialDiagnosisTask, error) {
	var task models.SpecialDiagnosisTask
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		words := append([]models.SpecialDiagnosisWord(nil), sourceWords...)
		if len(ids) > 0 {
			var keywords []models.Keyword
			if err := tx.Select("id", "main_keyword", "brand_name").
				Where("id IN ? AND tenant_id = ? AND user_id = ? AND status = 0", ids, tenant, user).
				Order("id").Find(&keywords).Error; err != nil {
				return err
			}
			if len(keywords) != len(ids) {
				return ErrInvalidSelection
			}
			for _, keyword := range keywords {
				words = append(words, models.SpecialDiagnosisWord{Keyword: keyword.MainKeyword, Brand: keyword.BrandName})
			}
		}

		if len(topicIDs) > 0 {
			var topics []SelectableTopic
			owner := user
			if allowMemberTopics {
				owner = 0
			}
			if err := topicQuery(tx, tenant, owner).Where("t.id IN ?", topicIDs).
				Select(topicSelect).Order("t.id").Scan(&topics).Error; err != nil {
				return err
			}
			if len(topics) != len(topicIDs) {
				return ErrInvalidSelection
			}
			for _, topic := range topics {
				words = append(words, models.SpecialDiagnosisWord{Keyword: topic.Content, Brand: topic.BrandName})
			}
		}

		var err error
		task, err = CreateFromSnapshot(tx, tenant, user, platformID, unitPrice, words, platforms)
		return err
	})
	return task, err
}

func RetrySnapshot(db *gorm.DB, tenant string, user, taskID uint) ([]models.SpecialDiagnosisWord, []string, error) {
	var task models.SpecialDiagnosisTask
	if err := db.Select("id", "funding_status").Where("id = ? AND tenant_id = ? AND user_id = ?", taskID, tenant, user).Take(&task).Error; err != nil {
		return nil, nil, err
	}
	var words []models.SpecialDiagnosisWord
	if err := db.Select("id", "keyword", "brand", "status").Where("task_id = ?", task.ID).Order("id").Find(&words).Error; err != nil {
		return nil, nil, err
	}
	if task.FundingStatus != "rejected" {
		for _, word := range words {
			if word.Status != "done" && word.Status != "failed" && word.Status != "closed" {
				return nil, nil, ErrRetryInProgress
			}
		}
	}
	platforms, err := TaskPlatforms(db, task.ID)
	return words, platforms, err
}

func TaskPlatforms(db *gorm.DB, taskID uint) ([]string, error) {
	var platforms []string
	err := db.Model(&models.SpecialDiagnosisCapture{}).Distinct("platform").
		Where("word_id IN (?)", db.Model(&models.SpecialDiagnosisWord{}).Select("id").Where("task_id = ?", taskID)).
		Order("platform").Pluck("platform", &platforms).Error
	return platforms, err
}

func CreateFromSnapshot(db *gorm.DB, tenant string, user uint, platformID string, unitPrice float64, words []models.SpecialDiagnosisWord, platforms []string) (models.SpecialDiagnosisTask, error) {
	validPlatforms := map[string]bool{"doubao": true, "deepseek": true, "yiyan": true, "qianwen": true, "yuanbao": true, "kimi": true, "glm": true, "nano": true}
	if !ValidSelectionSize(len(words), len(platforms)) {
		return models.SpecialDiagnosisTask{}, ErrInvalidSelection
	}
	for _, platform := range platforms {
		if !validPlatforms[platform] {
			return models.SpecialDiagnosisTask{}, ErrInvalidSelection
		}
		delete(validPlatforms, platform)
	}

	task := models.SpecialDiagnosisTask{TenantID: tenant, UserID: user, PlatformID: platformID, UnitPrice: unitPrice, FundingStatus: "active"}
	if unitPrice > 0 {
		task.FundingStatus = "funding"
	}

	err := db.Transaction(func(tx *gorm.DB) error {

		if err := tx.Create(&task).Error; err != nil {
			return err
		}
		for i := range words {
			word := &words[i]
			*word = models.SpecialDiagnosisWord{Keyword: word.Keyword, Brand: word.Brand}
			if strings.TrimSpace(word.Keyword) == "" || utf8.RuneCountInString(word.Keyword) > 255 {
				return ErrInvalidSelection
			}
			word.TaskID = task.ID
			word.Status = "collecting"
			word.DocumentID = uuidutil.GenerateShort22()
		}
		if err := tx.Omit("LeaseToken", "Report", "ModelUsageEvents").Create(&words).Error; err != nil {
			return err
		}

		captures := make([]models.SpecialDiagnosisCapture, 0, len(words)*len(platforms))
		for _, word := range words {
			for _, platform := range platforms {
				captures = append(captures, models.SpecialDiagnosisCapture{WordID: word.ID, Platform: platform, Status: "waiting", WaitUntil: &task.CreatedAt, DocumentID: uuidutil.GenerateShort22()})
			}
		}
		return tx.Omit("LeaseToken", "LeaseUntil", "Answer", "Analysis").CreateInBatches(&captures, 100).Error
	})
	return task, err
}
