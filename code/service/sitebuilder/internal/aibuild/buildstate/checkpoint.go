package buildstate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/source-build/go-fit"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/aibuild/sitegen"
	"sourcebuild.cn/code/microservices/sitebuilder/models"
)

var ErrLeaseLost = errors.New("构建执行权已失效")

type Repository struct {
	DB      *gorm.DB
	BuildID uint
	Token   string
}

func (r *Repository) LockBuild(ctx context.Context, tx *gorm.DB) error {
	var build models.SiteBuild
	result, err := fit.HandleGormQueryErrorFromTx(tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").Where("id = ?", r.BuildID).Take(&build))
	if err != nil {
		return err
	}
	if result.RowsAffected == 0 {
		return ErrLeaseLost
	}
	result, err = fit.HandleGormQueryErrorFromTx(tx.WithContext(ctx).Select("id").Where("id = ? AND lease_token = ? AND lease_expires_at > clock_timestamp() AND status NOT IN ?", r.BuildID, r.Token, []string{"failed", "cancelled", "completed", "cancelling"}).Take(&build))
	if err != nil {
		return err
	}
	if result.RowsAffected == 0 {
		return ErrLeaseLost
	}
	return nil
}

func (r *Repository) Load(ctx context.Context, pageID string) (*sitegen.Checkpoint, error) {
	var row models.SiteBuildPage
	if err := fit.HandleGormQueryError(r.DB.WithContext(ctx).Where("build_id = ? AND page_id = ?", r.BuildID, pageID).Take(&row).Error); err != nil {
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	var checkpoint sitegen.Checkpoint
	if err := json.Unmarshal([]byte(row.Payload), &checkpoint); err != nil {
		return nil, fmt.Errorf("检查点损坏: %w", err)
	}
	if checkpoint.PageID != pageID || checkpoint.Calls != row.Calls {
		return nil, fmt.Errorf("检查点身份或调用次数不匹配")
	}
	return &checkpoint, nil
}

func (r *Repository) Save(ctx context.Context, checkpoint *sitegen.Checkpoint) error {
	if checkpoint == nil || checkpoint.PageID == "" || len(checkpoint.RawResponse) > sitegen.MaxResponseBytes {
		return fmt.Errorf("页面检查点参数无效")
	}
	payload, err := json.Marshal(checkpoint)
	if err != nil {
		return err
	}
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := r.LockBuild(ctx, tx); err != nil {
			return err
		}
		var previous models.SiteBuildPage
		if err := fit.HandleGormQueryError(tx.Where("build_id = ? AND page_id = ?", r.BuildID, checkpoint.PageID).Take(&previous).Error); err != nil {
			return err
		}
		if previous.ID > 0 && previous.Calls != checkpoint.Calls {
			return fmt.Errorf("检查点调用预算已变化")
		}
		row := models.SiteBuildPage{BuildID: r.BuildID, PageID: checkpoint.PageID, State: checkpoint.State, Calls: checkpoint.Calls, Payload: string(payload)}
		if err := fit.HandleGormQueryError(tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "build_id"}, {Name: "page_id"}}, DoUpdates: clause.AssignmentColumns([]string{"state", "payload", "updated_at"})}).Create(&row).Error); err != nil {
			return err
		}
		var count int64
		if err := fit.HandleGormQueryError(tx.Model(&models.SiteBuildPage{}).Where("build_id = ? AND page_id <> ? AND state = ?", r.BuildID, sitegen.PlanCheckpointID, "validated").Count(&count).Error); err != nil {
			return err
		}
		return fit.HandleGormQueryError(tx.Model(&models.SiteBuild{}).Where("id = ?", r.BuildID).Updates(map[string]any{"saved_pages": count, "current_page": checkpoint.PageID, "current_operation": checkpoint.State}).Error)
	})
}

func (r *Repository) BeginCall(ctx context.Context, pageID string) (*sitegen.Checkpoint, error) {
	var cp *sitegen.Checkpoint
	err := r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := r.LockBuild(ctx, tx); err != nil {
			return err
		}
		var row models.SiteBuildPage
		if err := fit.HandleGormQueryError(tx.Where("build_id = ? AND page_id = ?", r.BuildID, pageID).Take(&row).Error); err != nil {
			return err
		}
		if row.ID == 0 {
			return fmt.Errorf("调用前缺少检查点")
		}
		cp = &sitegen.Checkpoint{}
		if err := json.Unmarshal([]byte(row.Payload), cp); err != nil {
			return err
		}
		if cp.Calls >= sitegen.MaxModelCalls {
			return fmt.Errorf("页面模型调用预算已用尽")
		}
		cp.Calls++
		cp.UsageUnknown++
		cp.State = "calling"
		payload, err := json.Marshal(cp)
		if err != nil {
			return err
		}
		return fit.HandleGormQueryError(tx.Model(&models.SiteBuildPage{}).Where("id = ? AND calls = ?", row.ID, row.Calls).Updates(map[string]any{"calls": cp.Calls, "state": cp.State, "payload": string(payload)}).Error)
	})
	return cp, err
}
