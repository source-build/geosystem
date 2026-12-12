package admlogic

import (
	"context"
	"fmt"
	"sourcebuild.cn/code/microservices/internal/dbtable"
	"strconv"
	"strings"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"github.com/source-build/go-fit/frpc"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/pb/onlinepb"
	"sourcebuild.cn/code/microservices/user/api/internal/types/admreq"
	"sourcebuild.cn/code/microservices/user/consts/biztype"
	"sourcebuild.cn/code/microservices/user/models"
)

type UserLogic struct {
	DB *gorm.DB
}

// QueryUserList 查询用户列表
func (l *UserLogic) QueryUserList(request admreq.QueryUserListRequest) (any, error) {
	var rows []map[string]interface{}
	userTable := dbtable.MySQL(new(models.User).TableName())
	userAuthTable := dbtable.MySQL(models.UserAuth{}.TableName())
	loginRecordTable := dbtable.MySQL(models.LoginRecord{}.TableName())
	loginDeviceManageTable := dbtable.MySQL(models.LoginDeviceManage{}.TableName())
	tenantTable := dbtable.MySQL(models.Tenant{}.TableName())
	db := l.DB.
		Table(fmt.Sprintf("%s AS u", userTable)).
		Select(fmt.Sprintf(`u.*,
			(
				SELECT JSON_ARRAYAGG(
					JSON_OBJECT(
						'id', ua.id,
						'user_id', ua.user_id,
						'identifier', ua.identifier,
						'identity_type', ua.identity_type
					)
				)
				FROM %s AS ua
				WHERE ua.user_id = u.id
			) as user_auths,
			(
				SELECT JSON_OBJECT(
					'id', lr.id,
					'user_id', lr.user_id,
					'place', lr.place,
					'ip', lr.ip,
					'device_id', lr.device_id,
					'login_method', lr.login_method,
					'device_type', lr.device_type,
					'created_at', lr.created_at
				)
				FROM %s AS lr
				WHERE lr.user_id = u.id
				ORDER BY lr.created_at DESC
				LIMIT 1
			) as last_login_record,
			(
				SELECT JSON_OBJECT(
					'device_id', ldm.device_id,
					'device_name', ldm.device_name,
					'login_count', ldm.login_count
				)
				FROM %s AS ldm
				WHERE ldm.user_id = u.id
				ORDER BY ldm.updated_at DESC
				LIMIT 1
			) as last_login_device,
			(
				SELECT t.tenant_name
				FROM %s AS t
				WHERE t.tenant_id = u.tenant_id
				LIMIT 1
			) as tenant_name
		`, userAuthTable, loginRecordTable, loginDeviceManageTable, tenantTable)).
		Order("u.created_at DESC")

	if request.NickName != "" {
		db.Where("u.nick_name LIKE ?", "%"+request.NickName+"%")
	}

	if request.Phone != "" {
		db.Joins(fmt.Sprintf("INNER JOIN %s AS ua ON ua.user_id = u.id AND ua.identifier = ?", userAuthTable), request.Phone)
	}

	if request.PlatformID != "" {
		db.Where("u.platform_id = ?", request.PlatformID)
	}

	if request.TenantId != "" {
		db.Where("u.tenant_id = ?", request.TenantId)
	}

	if request.Status >= 0 {
		db.Where("u.status = ?", request.Status)
	}

	if request.Gender > 0 {
		db.Where("u.gender = ?", request.Gender)
	}

	if request.PlatformType > 0 {
		var prefix string
		switch request.PlatformType {
		case 1:
			prefix = string(biztype.PlatformIDPrefixAdmin)
		case 2:
			prefix = string(biztype.PlatformIDPrefixUser)
		case 3:
			prefix = string(biztype.PlatformIDPrefixMerchant)
		}
		if prefix != "" {
			db.Where("u.platform_id LIKE ?", prefix+"%")
		}
	}

	var total int64
	err := fit.HandleGormQueryError(db.Offset(request.Offset()).Limit(request.PageSize).Find(&rows).Offset(-1).Limit(-1).Count(&total).Error)
	if err != nil {
		flog.Error("查询用户列表失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "获取用户列表失败")
	}

	var onlineUserIds []string
	for _, row := range rows {
		platformID := row["platform_id"].(string)
		if platformID == "" {
			continue
		}

		if strings.HasPrefix(platformID, string(biztype.PlatformIDPrefixAdmin)) || strings.HasPrefix(platformID, string(biztype.PlatformIDPrefixMerchant)) {
			onlineUserIds = append(onlineUserIds, platformID)
		}
	}

	if len(onlineUserIds) > 0 {
		onlineConn, err := frpc.NewClient("online")
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
		}
		defer onlineConn.Close()

		resp, _ := onlinepb.NewSseClient(onlineConn).GetUserOnlineInfo(context.Background(), &onlinepb.GetUserOnlineInfoRequest{
			Uids: onlineUserIds,
		})
		if resp != nil {
			for k, v := range resp.UserOnlineInfos {
				for _, row := range rows {
					if row["platform_id"].(string) == k {
						row["online_at"] = v
						break
					}
				}
			}
		}
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "查询成功",
		Result: map[string]interface{}{
			"rows":  rows,
			"total": total,
		},
	}, nil
}

// GetUserStatusCount 获取用户状态统计
func (l *UserLogic) GetUserStatusCount(request admreq.GetUserStatusCountRequest) (any, error) {
	var statusCounts []struct {
		Status int8  `json:"status"`
		Count  int64 `json:"count"`
	}

	db := l.DB.Table(fmt.Sprintf("%s AS u", dbtable.MySQL(new(models.User).TableName()))).Select("status, COUNT(*) as count")

	if request.NickName != "" {
		db.Where("u.nick_name LIKE ?", "%"+request.NickName+"%")
	}

	if request.Phone != "" {
		db.Joins(fmt.Sprintf("INNER JOIN %s AS ua ON ua.user_id = u.id AND ua.identifier = ?", dbtable.MySQL(models.UserAuth{}.TableName())), request.Phone)
	}

	if request.PlatformID != "" {
		db.Where("u.platform_id = ?", request.PlatformID)
	}

	if request.TenantId != "" {
		db.Where("u.tenant_id = ?", request.TenantId)
	}

	if request.Gender > 0 {
		db.Where("u.gender = ?", request.Gender)
	}

	if request.PlatformType > 0 {
		var prefix string
		switch request.PlatformType {
		case 1:
			prefix = string(biztype.PlatformIDPrefixAdmin)
		case 2:
			prefix = string(biztype.PlatformIDPrefixUser)
		case 3:
			prefix = string(biztype.PlatformIDPrefixMerchant)
		}
		if prefix != "" {
			db.Where("u.platform_id LIKE ?", prefix+"%")
		}
	}

	err := fit.HandleGormQueryError(db.Group("status").Scan(&statusCounts).Error)
	if err != nil {
		flog.Error("查询用户状态统计失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	result := make(map[string]interface{})
	statusMap := make(map[int8]int64)

	for _, item := range statusCounts {
		statusMap[item.Status] = item.Count
	}

	for s, count := range statusMap {
		result[fmt.Sprintf("%d", s)] = count
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: result,
	}, nil
}

// GetUserPlatformTypeCount 获取各平台类型用户统计
func (l *UserLogic) GetUserPlatformTypeCount() (any, error) {
	var platformTypeCounts []struct {
		PlatformType string `json:"platform_type"`
		Count        int64  `json:"count"`
	}

	db := l.DB.Model(&models.User{}).Select(`
		CASE
			WHEN platform_id LIKE '1%' THEN '1'
			WHEN platform_id LIKE '2%' THEN '2'
			WHEN platform_id LIKE '3%' THEN '3'
			ELSE '0'
		END as platform_type,
		COUNT(*) as count
	`)

	err := fit.HandleGormQueryError(db.Group("platform_type").Scan(&platformTypeCounts).Error)
	if err != nil {
		flog.Error("查询平台类型统计失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	var count int64
	result := map[string]interface{}{}
	for _, item := range platformTypeCounts {
		result[item.PlatformType] = item.Count
		count += item.Count
	}
	result["count"] = count

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: result,
	}, nil
}

// QueryLoginRecordList 查询登录记录列表
func (l *UserLogic) QueryLoginRecordList(request admreq.QueryLoginRecordListRequest) (any, error) {
	var rows []map[string]interface{}
	userTable := dbtable.MySQL(new(models.User).TableName())
	loginRecordTable := dbtable.MySQL(models.LoginRecord{}.TableName())
	loginDeviceManageTable := dbtable.MySQL(models.LoginDeviceManage{}.TableName())

	db := l.DB.
		Table(fmt.Sprintf("%s AS lr", loginRecordTable)).
		Select(fmt.Sprintf(`lr.*,
			u.id as user_id,
			u.avatar as user_avatar,
			u.nick_name as user_nick_name,
			u.platform_id as user_platform_id,
			(
				SELECT JSON_OBJECT(
					'id', ldm.id,
					'user_id', ldm.user_id,
					'device_id', ldm.device_id,
					'device_name', ldm.device_name,
					'login_count', ldm.login_count
				)
				FROM %s AS ldm
				WHERE ldm.id = lr.device_id
				LIMIT 1
			) as device_info
		`, loginDeviceManageTable)).
		Joins(fmt.Sprintf("INNER JOIN %s AS u ON u.id = lr.user_id", userTable)).
		Order("lr.created_at DESC")

	if request.UserID > 0 {
		db.Where("lr.user_id = ?", request.UserID)
	}

	if request.NickName != "" {
		db.Where("u.nick_name LIKE ?", "%"+request.NickName+"%")
	}

	if request.PlatformID != "" {
		db.Where("u.platform_id = ?", request.PlatformID)
	}

	if request.TenantId != "" {
		db.Where("u.tenant_id = ?", request.TenantId)
	}

	if request.LoginMethod != "" {
		db.Where("lr.login_method = ?", request.LoginMethod)
	}

	if request.DeviceType != "" {
		db.Where("lr.device_type = ?", request.DeviceType)
	}

	if request.StartTime != "" {
		db.Where("lr.created_at >= ?", request.StartTime)
	}

	if request.EndTime != "" {
		db.Where("lr.created_at <= ?", request.EndTime)
	}

	var total int64
	err := fit.HandleGormQueryError(db.Offset(request.Offset()).Limit(request.PageSize).Find(&rows).Offset(-1).Limit(-1).Count(&total).Error)
	if err != nil {
		flog.Error("查询登录记录列表失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "获取登录记录列表失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "查询成功",
		Result: map[string]interface{}{
			"rows":  rows,
			"total": total,
		},
	}, nil
}

// BatchUserInfo 批量查询用户基本信息（只返回 id/昵称/头像）
func (l *UserLogic) BatchUserInfo(request admreq.BatchUserInfoRequest) (any, error) {
	var ids []uint
	for _, s := range strings.Split(request.Ids, ",") {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		id, err := strconv.ParseUint(s, 10, 64)
		if err != nil {
			continue
		}
		ids = append(ids, uint(id))
	}
	if len(ids) == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "无效的用户ID")
	}

	var rows []map[string]interface{}
	err := fit.HandleGormQueryError(
		l.DB.Model(&models.User{}).
			Select("id, nick_name, avatar").
			Where("id IN ?", ids).
			Find(&rows).Error,
	)
	if err != nil {
		flog.Error("批量查询用户信息失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: rows,
	}, nil
}

// SearchUser 搜索后台用户（只返回 id/昵称/头像，按登录账号搜索，仅管理端和租户端）
func (l *UserLogic) SearchUser(request admreq.SearchUserRequest) (any, error) {
	userTable := dbtable.MySQL(new(models.User).TableName())
	userAuthTable := dbtable.MySQL(models.UserAuth{}.TableName())

	db := l.DB.Table(fmt.Sprintf("%s AS u", userTable)).
		Joins(fmt.Sprintf("INNER JOIN %s AS ua ON ua.user_id = u.id", userAuthTable)).
		Where("ua.identity_type IN ?", []biztype.UserIdentityType{biztype.UserIdentityTypeAdmin, biztype.UserIdentityTypeTenant}).
		Where("u.id = ua.user_id")

	if request.Account != "" {
		db = db.Where("ua.identifier LIKE ?", "%"+request.Account+"%")
	}

	db = db.Group("u.id")

	var total int64
	db.Count(&total)

	var rows []map[string]interface{}
	err := fit.HandleGormQueryError(
		db.Select("u.id, u.nick_name, u.avatar").
			Order("u.id DESC").
			Offset(request.Offset()).
			Limit(request.PageSize).
			Find(&rows).Error,
	)
	if err != nil {
		flog.Error("搜索后台用户失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: fit.H{"rows": rows, "total": total},
	}, nil
}
