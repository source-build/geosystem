package logic

import (
	"errors"
	"time"

	"github.com/source-build/go-fit"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/system/api/internal/publisher"
	"sourcebuild.cn/code/microservices/system/models"
)

var errDeliveryBusy = errors.New("投递不可重试")
var errDeliveryMissing = errors.New("投递记录不存在")

func (l *CustomerNotificationLogic) sendCustomerNotificationDelivery(id uint) (int, error) {
	var delivery models.CustomerNotificationDelivery
	tx, err := fit.HandleGormQueryErrorFromTx(l.PG.Select("id, customer_id, delivery_id, target_url, key_id, encrypted_private_key, notification_type, version_code, version, title, content, banner_enabled, banner_color, banner_expire_at, published_at, status").Where("id = ?", id).First(&delivery))
	if err != nil {
		return 0, err
	}
	if tx.RowsAffected == 0 {
		return 0, errDeliveryMissing
	}

	var customer models.Customer
	tx, err = fit.HandleGormQueryErrorFromTx(l.PG.Select("id, enabled").Where("customer_id = ?", delivery.CustomerID).First(&customer))
	if err != nil {
		return 0, err
	}
	if tx.RowsAffected == 0 || !customer.Enabled {
		return 0, errDeliveryBusy
	}

	claim := l.PG.Model(&models.CustomerNotificationDelivery{}).Where("id = ? AND (status IN ? OR (status = ? AND updated_at < ?))", id, []string{"pending", "failed"}, "sending", time.Now().Add(-2*time.Minute)).Updates(map[string]interface{}{
		"status": "sending", "attempts": gorm.Expr("attempts + 1"), "last_attempt_at": time.Now().UTC(),
	})
	if claim.Error != nil {
		return 0, claim.Error
	}
	if claim.RowsAffected == 0 {
		return 0, errDeliveryBusy
	}

	client := l.Publisher
	if client == nil {
		client = publisher.NewClient()
	}
	readToken, sendErr := publisher.ReadReceiptToken(delivery.CustomerID, delivery.DeliveryID)
	var status int
	if sendErr == nil {
		status, sendErr = client.Send(l.Ctx, delivery.TargetURL, delivery.KeyID, delivery.EncryptedPrivateKey, publisher.Notification{
			ProtocolVersion: 3, DeliveryID: delivery.DeliveryID, CustomerID: delivery.CustomerID, ReadToken: readToken,
			NotificationType: delivery.NotificationType, VersionCode: delivery.VersionCode, Version: delivery.Version,
			Title: delivery.Title, Content: delivery.Content,
			BannerEnabled: delivery.BannerEnabled, BannerColor: delivery.BannerColor, BannerExpireAt: delivery.BannerExpireAt,
			PublishedAt: delivery.PublishedAt,
		})
	}
	updates := map[string]interface{}{"http_status": status}
	if sendErr != nil {
		message := []rune(sendErr.Error())
		if len(message) > 512 {
			message = message[:512]
		}
		updates["status"] = "failed"
		updates["last_error"] = string(message)
	} else {
		updates["status"] = "success"
		updates["last_error"] = ""
		updates["acknowledged_at"] = time.Now().UTC()
	}
	final := l.PG.Model(&models.CustomerNotificationDelivery{}).Where("id = ? AND status = ?", id, "sending").Updates(updates)
	if final.Error != nil {
		return status, final.Error
	}
	if final.RowsAffected == 0 {
		return status, errors.New("投递状态已改变，回执未能保存")
	}
	return status, sendErr
}
