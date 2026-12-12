package logic

import (
	"context"
	"encoding/json"
	"time"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"github.com/source-build/go-fit/frpc"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"sourcebuild.cn/code/microservices/internal/pb/authenticationpb"
	"sourcebuild.cn/code/microservices/internal/types"
	"sourcebuild.cn/code/microservices/system/models"
)

type CustomerReceivedNotificationLogic struct {
	PG       *gorm.DB
	Ctx      context.Context
	UserId   uint
	TenantId string
}

// CanViewStationNotifications 校验全站通知查看权限
func (l *CustomerReceivedNotificationLogic) CanViewStationNotifications() (bool, error) {
	if l.UserId == 1 {
		return true, nil
	}
	if l.TenantId == "" {
		return false, nil
	}
	conn, err := frpc.NewClient("authentication")
	if err != nil {
		return false, err
	}
	defer conn.Close()
	ctx, cancel := context.WithTimeout(l.Ctx, 10*time.Second)
	defer cancel()
	result, err := authenticationpb.NewPolicyGroupClient(conn).GetRoleForUserById(ctx, &authenticationpb.GetRoleForUserByIdRequest{Id: uint64(l.UserId)})
	if err != nil {
		return false, err
	}
	if result.GetCode() != fres.StatusOK {
		return false, nil
	}
	var roles []string
	if err := json.Unmarshal(result.GetResult(), &roles); err != nil {
		return false, err
	}
	for _, role := range roles {
		if role == "tenant" || role == "superTenant" {
			return true, nil
		}
	}
	return false, nil
}

func (l *CustomerReceivedNotificationLogic) notificationInboxQuery(db *gorm.DB) *gorm.DB {
	query := db.Model(&models.CustomerReceivedNotificationInbox{})
	if l.UserId == 1 {
		return query.Where("recipient_type = ? AND recipient_id = ?", "admin", "1")
	}
	return query.Where("recipient_type = ? AND recipient_id = ?", "tenant", l.TenantId)
}

// CustomerNotificationUnread 查询未读通知数
func (l *CustomerReceivedNotificationLogic) CustomerNotificationUnread() (any, error) {
	var count int64
	if err := fit.HandleGormQueryError(l.notificationInboxQuery(l.PG).Where("read_at IS NULL").Count(&count).Error); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询未读通知失败", err)
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: fit.H{"count": count}}, nil
}

// CustomerNotificationList 查询客户通知列表
func (l *CustomerReceivedNotificationLogic) CustomerNotificationList(req types.PageRequest) (any, error) {
	var rows []map[string]interface{}
	if err := fit.HandleGormQueryError(l.notificationInboxQuery(l.PG).
		Select("id, delivery_id, notification_type, version_code, version, title, published_at, read_at").
		Order("id DESC").Limit(req.PageSize).Offset(req.Offset()).Find(&rows).Error); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询通知失败", err)
	}
	var total int64
	if !req.NoTotal {
		if err := fit.HandleGormQueryError(l.notificationInboxQuery(l.PG).Count(&total).Error); err != nil {
			return fres.InternalErrResp(fres.StatusInternalErr, "查询通知失败", err)
		}
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: fit.H{"total": total, "rows": rows}}, nil
}

// CustomerNotificationBanner 查询最新未读顶部通知
func (l *CustomerReceivedNotificationLogic) CustomerNotificationBanner() (any, error) {
	var item models.CustomerReceivedNotificationInbox
	query, err := fit.HandleGormQueryErrorFromTx(l.notificationInboxQuery(l.PG).
		Select("id, delivery_id, notification_type, title, banner_color, published_at").
		Where("banner_enabled = ? AND read_at IS NULL AND (banner_expire_at IS NULL OR banner_expire_at > NOW())", true).
		Order("id DESC").First(&item))
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询顶部通知失败", err)
	}
	if query.RowsAffected == 0 {
		return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: nil}, nil
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: fit.H{
		"id": item.ID, "delivery_id": item.DeliveryID, "notification_type": item.NotificationType,
		"title": item.Title, "banner_color": item.BannerColor, "published_at": item.PublishedAt,
	}}, nil
}

// CustomerNotificationDetail 查看客户通知详情
func (l *CustomerReceivedNotificationLogic) CustomerNotificationDetail(id uint) (any, error) {
	var item models.CustomerReceivedNotificationInbox
	var found bool
	err := l.PG.Transaction(func(tx *gorm.DB) error {
		query, err := fit.HandleGormQueryErrorFromTx(l.notificationInboxQuery(tx).Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("id, received_notification_id, delivery_id, notification_type, version_code, version, title, content, banner_enabled, banner_color, banner_expire_at, published_at, read_at").
			Where("id = ?", id).First(&item))
		if err != nil {
			return err
		}
		found = query.RowsAffected > 0
		if !found || item.ReadAt != nil {
			return nil
		}
		now := time.Now().UTC()
		if err := l.notificationInboxQuery(tx).Where("id = ? AND read_at IS NULL", id).
			Updates(map[string]interface{}{"read_at": now}).Error; err != nil {
			return err
		}
		if err := tx.Model(&models.CustomerReceivedNotification{}).
			Where("id = ? AND read_at IS NULL", item.ReceivedNotificationID).
			Updates(map[string]interface{}{"read_at": now, "report_status": "pending", "next_report_at": now}).Error; err != nil {
			return err
		}
		item.ReadAt = &now
		return nil
	})
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查看通知失败", err)
	}
	if !found {
		return fres.ClientErrResp(fres.StatusClientErr, "通知不存在")
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: fit.H{
		"id": item.ID, "delivery_id": item.DeliveryID, "notification_type": item.NotificationType, "version_code": item.VersionCode,
		"version": item.Version, "title": item.Title, "content": item.Content,
		"banner_enabled": item.BannerEnabled, "banner_color": item.BannerColor, "banner_expire_at": item.BannerExpireAt,
		"published_at": item.PublishedAt, "read_at": item.ReadAt,
	}}, nil
}
