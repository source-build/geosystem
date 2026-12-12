package receiver

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/source-build/go-fit"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/system/models"
)

func RunReports(ctx context.Context, pg *gorm.DB) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		if ctx.Err() != nil {
			return
		}
		config, err := LoadConfig()
		if err == nil {
			if err := sendPendingReports(ctx, pg, config); err != nil && ctx.Err() == nil {
				log.Printf("[update notification] 查询待回报记录失败: %v", err)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func sendPendingReports(ctx context.Context, pg *gorm.DB, config *Config) error {
	var due []models.CustomerReceivedNotification
	now := time.Now().UTC()
	if err := fit.HandleGormQueryError(pg.WithContext(ctx).Select("id").Where("read_at IS NOT NULL AND report_status IN ? AND next_report_at <= ?", []string{"pending", "sending"}, now).Order("next_report_at ASC").Limit(20).Find(&due).Error); err != nil {
		return err
	}
	for _, candidate := range due {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		lease := time.Now().UTC().Add(45 * time.Second)
		claimed := pg.WithContext(ctx).Model(&models.CustomerReceivedNotification{}).Where("id = ? AND report_status IN ? AND next_report_at <= ?", candidate.ID, []string{"pending", "sending"}, time.Now().UTC()).Updates(map[string]interface{}{
			"report_status": "sending", "next_report_at": lease, "report_attempts": gorm.Expr("report_attempts + 1"),
		})
		if claimed.Error != nil {
			return claimed.Error
		}
		if claimed.RowsAffected == 0 {
			continue
		}
		var item models.CustomerReceivedNotification
		query, err := fit.HandleGormQueryErrorFromTx(pg.WithContext(ctx).Select("id, customer_id, delivery_id, read_token, report_attempts").Where("id = ?", candidate.ID).First(&item))
		if err != nil || query.RowsAffected == 0 {
			if err == nil {
				err = errors.New("待回报记录不存在")
			}
			return err
		}
		reportErr := sendReadReport(ctx, config, item)
		fields := map[string]interface{}{"report_error": "", "next_report_at": nil}
		if reportErr == nil {
			fields["report_status"] = "success"
		} else {
			seconds := 30 << min(item.ReportAttempts-1, 8)
			fields["report_status"] = "pending"
			fields["next_report_at"] = time.Now().UTC().Add(time.Duration(seconds) * time.Second)
			fields["report_error"] = fmt.Sprintf("回报失败: %.400s", reportErr.Error())
		}
		if err := pg.WithContext(ctx).Model(&models.CustomerReceivedNotification{}).Where("id = ? AND report_status = ? AND report_attempts = ?", item.ID, "sending", item.ReportAttempts).Updates(fields).Error; err != nil {
			return err
		}
	}
	return nil
}

func sendReadReport(ctx context.Context, config *Config, item models.CustomerReceivedNotification) error {
	endpoint := config.MainAPIEndpoint + ReadReportPath
	requestCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	client, err := NewPinnedClient(requestCtx, endpoint)
	if err != nil {
		return err
	}
	defer client.CloseIdleConnections()
	body, err := json.Marshal(struct {
		CustomerID string `json:"customer_id"`
		DeliveryID string `json:"delivery_id"`
		ReadToken  string `json:"read_token"`
	}{item.CustomerID, item.DeliveryID, item.ReadToken})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(requestCtx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	response, err := client.Do(req)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return fmt.Errorf("总站返回 HTTP %d", response.StatusCode)
	}
	var result struct {
		Code *int `json:"code"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 4096)).Decode(&result); err != nil || result.Code == nil || *result.Code != 0 {
		return errors.New("总站回报回执无效")
	}
	return nil
}
