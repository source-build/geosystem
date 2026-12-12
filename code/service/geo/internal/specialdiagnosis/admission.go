package specialdiagnosis

import (
	"context"
	"sourcebuild.cn/code/microservices/internal/dbtable"
	"strings"
	"time"

	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/geo/models"
)

const activeWordLimit = 8

var activeWordCountSQL = `SELECT count(DISTINCT w.id)
	FROM ` + dbtable.Postgres(models.SpecialDiagnosisWord{}.TableName()) + ` w JOIN ` + dbtable.Postgres(models.SpecialDiagnosisCapture{}.TableName()) + ` c ON c.word_id = w.id
	WHERE w.task_id = %s AND w.deleted_at IS NULL AND c.deleted_at IS NULL
	    AND c.status IN ('queued', 'running')`

func activeWordCount(taskIDSQL string) string {
	return strings.Replace(activeWordCountSQL, "%s", taskIDSQL, 1)
}

func (w *Worker) admitWaitingWords(ctx context.Context, taskID uint, wakeTimeout func(uint)) error {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	for i := 0; i < 8 && ctx.Err() == nil; i++ {
		admittedTaskID, err := w.admitTaskWords(ctx, taskID)
		if err != nil || admittedTaskID == 0 {
			return err
		}
		wakeTimeout(admittedTaskID)
	}
	return ctx.Err()
}

func (w *Worker) admitTaskWords(ctx context.Context, taskID uint) (uint, error) {
	var admittedTaskID uint
	err := w.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var task models.SpecialDiagnosisTask
		result := tx.Raw(`SELECT t.id FROM `+dbtable.Postgres(models.SpecialDiagnosisTask{}.TableName())+` t
			WHERE t.deleted_at IS NULL AND t.funding_status = 'active'`+taskCondition("t.id", taskID)+`
			AND t.id IN (SELECT w.task_id FROM `+dbtable.Postgres(models.SpecialDiagnosisCapture{}.TableName())+` c
                JOIN `+dbtable.Postgres(models.SpecialDiagnosisWord{}.TableName())+` w ON w.id = c.word_id AND w.deleted_at IS NULL
                WHERE c.deleted_at IS NULL AND c.status = 'waiting' AND w.status = 'collecting'`+taskCondition("w.task_id", taskID)+`)
			AND (`+activeWordCount("t.id")+`) < ?
			ORDER BY t.id LIMIT 1 FOR UPDATE OF t SKIP LOCKED`, activeWordLimit).Scan(&task)
		if result.Error != nil || task.ID == 0 {
			return result.Error
		}

		var active int
		if err := tx.Raw(activeWordCount("?"), task.ID).Scan(&active).Error; err != nil {
			return err
		}
		if active >= activeWordLimit {
			return nil
		}

		update := tx.Exec(`WITH selected_words AS (
			SELECT w.id FROM `+dbtable.Postgres(models.SpecialDiagnosisWord{}.TableName())+` w
			WHERE w.task_id = ? AND w.deleted_at IS NULL AND w.status = 'collecting'
			AND EXISTS (SELECT 1 FROM `+dbtable.Postgres(models.SpecialDiagnosisCapture{}.TableName())+` c
			    WHERE c.word_id = w.id AND c.deleted_at IS NULL AND c.status = 'waiting')
			ORDER BY w.id LIMIT ?
		)
		UPDATE `+dbtable.Postgres(models.SpecialDiagnosisCapture{}.TableName())+` c
		SET status = 'queued', available_at = now(),
		    wait_until = now() + interval '30 minutes', updated_at = now()
		WHERE c.word_id IN (SELECT id FROM selected_words)
		    AND c.deleted_at IS NULL AND c.status = 'waiting'`, task.ID, activeWordLimit-active)
		if update.RowsAffected > 0 {
			admittedTaskID = task.ID
		}
		return update.Error
	})
	return admittedTaskID, err
}
