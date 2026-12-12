package logic

import (
	"crypto/subtle"
	"encoding/hex"
	"time"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"sourcebuild.cn/code/microservices/system/api/internal/publisher"
	"sourcebuild.cn/code/microservices/system/api/internal/types"
	"sourcebuild.cn/code/microservices/system/models"
)

type UpdateNotificationReadLogic struct {
	PG *gorm.DB
}

// ReportUpdateNotificationRead 记录客户首次查看通知
func (l *UpdateNotificationReadLogic) ReportUpdateNotificationRead(req types.ReportUpdateNotificationReadRequest) (any, error) {
	var delivery models.CustomerNotificationDelivery
	tx, err := fit.HandleGormQueryErrorFromTx(l.PG.Select("id, notification_id, customer_id, delivery_id").Where("customer_id = ? AND delivery_id = ?", req.CustomerID, req.DeliveryID).First(&delivery))
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询通知失败", err)
	}
	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "通知或回报凭据无效")
	}

	expected, err := publisher.ReadReceiptToken(delivery.CustomerID, delivery.DeliveryID)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "验证回报凭据失败", err)
	}
	providedBytes, decodeErr := hex.DecodeString(req.ReadToken)
	expectedBytes, _ := hex.DecodeString(expected)
	if decodeErr != nil || subtle.ConstantTimeCompare(providedBytes, expectedBytes) != 1 {
		return fres.ClientErrResp(fres.StatusClientErr, "通知或回报凭据无效")
	}

	read := models.CustomerNotificationRead{
		DeliveryRecordID: delivery.ID, NotificationID: delivery.NotificationID,
		CustomerID: delivery.CustomerID, ReadAt: time.Now().UTC(),
	}
	if err := l.PG.Clauses(clause.OnConflict{DoNothing: true}).Create(&read).Error; err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "记录通知查看失败", err)
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查看已记录"}, nil
}
