package receiver

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/frpc"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"sourcebuild.cn/code/microservices/internal/pb/userpb"
	"sourcebuild.cn/code/microservices/system/models"
)

var errDeliveryContentConflict = errors.New("投递编号与原内容冲突")

func receiveAndDistribute(ctx context.Context, pg *gorm.DB, item *models.CustomerReceivedNotification) error {
	var existing models.CustomerReceivedNotification
	query, err := fit.HandleGormQueryErrorFromTx(pg.Select("id, payload_hash").
		Where("customer_id = ? AND delivery_id = ?", item.CustomerID, item.DeliveryID).First(&existing))
	if err != nil {
		return err
	}
	if query.RowsAffected > 0 {
		if !strings.EqualFold(existing.PayloadHash, item.PayloadHash) {
			return errDeliveryContentConflict
		}
		return nil
	}

	conn, err := frpc.NewClient("user")
	if err != nil {
		return err
	}
	defer conn.Close()
	requestCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	result, err := userpb.NewTenantInfoClient(conn).ListNotificationTenants(requestCtx, &userpb.ListNotificationTenantsRequest{})
	if err != nil {
		return err
	}
	if result == nil {
		return errors.New("通知租户名单为空响应")
	}

	return pg.Transaction(func(tx *gorm.DB) error {
		created := tx.Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "customer_id"}, {Name: "delivery_id"}}, DoNothing: true,
		}).Create(item)
		if created.Error != nil {
			return created.Error
		}
		if created.RowsAffected == 0 {
			var saved models.CustomerReceivedNotification
			query, err := fit.HandleGormQueryErrorFromTx(tx.Select("id, payload_hash").
				Where("customer_id = ? AND delivery_id = ?", item.CustomerID, item.DeliveryID).First(&saved))
			if err != nil {
				return err
			}
			if query.RowsAffected == 0 {
				return errors.New("原接收通知不存在")
			}
			if !strings.EqualFold(saved.PayloadHash, item.PayloadHash) {
				return errDeliveryContentConflict
			}
			return nil
		}

		inbox := make([]models.CustomerReceivedNotificationInbox, 0, len(result.GetTenants())+1)
		for _, tenant := range result.GetTenants() {
			if tenant.GetTenantId() == "" {
				return errors.New("通知租户编号为空")
			}
			inbox = append(inbox, notificationInbox(item, "tenant", tenant.GetTenantId(), tenant.GetTenantName()))
		}
		inbox = append(inbox, notificationInbox(item, "admin", "1", "超级管理员"))
		return tx.CreateInBatches(&inbox, 100).Error
	})
}

func notificationInbox(item *models.CustomerReceivedNotification, recipientType, recipientID, recipientName string) models.CustomerReceivedNotificationInbox {
	return models.CustomerReceivedNotificationInbox{
		ReceivedNotificationID: item.ID, RecipientType: recipientType, RecipientID: recipientID, RecipientName: recipientName,
		DeliveryID: item.DeliveryID, NotificationType: item.NotificationType, VersionCode: item.VersionCode, Version: item.Version,
		Title: item.Title, Content: item.Content, BannerEnabled: item.BannerEnabled, BannerColor: item.BannerColor,
		BannerExpireAt: item.BannerExpireAt, PublishedAt: item.PublishedAt,
	}
}
