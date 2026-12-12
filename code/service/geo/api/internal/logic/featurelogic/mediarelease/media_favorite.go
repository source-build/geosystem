package mediarelease

import (
	"fmt"
	"sourcebuild.cn/code/microservices/internal/dbtable"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
	modulereq "sourcebuild.cn/code/microservices/geo/api/internal/types/featurereq/mediarelease"
	"sourcebuild.cn/code/microservices/geo/models"
	"sourcebuild.cn/code/microservices/internal/scopes"
)

type MediaFavoriteLogic struct {
	PG       *gorm.DB
	Svc      *svc.ServiceContext
	TenantId string
	UserId   uint
}

// CreateMediaFavoriteGroup 新增媒体收藏分组
func (l *MediaFavoriteLogic) CreateMediaFavoriteGroup(req modulereq.CreateMediaFavoriteGroupRequest) (any, error) {
	group := models.MediaFavoriteGroup{
		TenantID: l.TenantId,
		UserID:   l.UserId,
		Name:     req.Name,
	}
	if err := l.PG.Create(&group).Error; err != nil {
		flog.Error("create media_favorite_group failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "新增失败")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "新增成功",
		Result: group,
	}, nil
}

// EditMediaFavoriteGroup 编辑媒体收藏分组
func (l *MediaFavoriteLogic) EditMediaFavoriteGroup(id uint, req modulereq.EditMediaFavoriteGroupRequest) (any, error) {
	result := l.PG.Model(&models.MediaFavoriteGroup{}).Scopes(scopes.WithTenant(l.TenantId)).
		Where("id = ? AND user_id = ?", id, l.UserId).Update("name", req.Name)
	if result.Error != nil {
		flog.Error("update media_favorite_group failed", zap.Error(result.Error))
		return fres.InternalErrResp(fres.StatusInternalErr, "编辑失败")
	}
	if result.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "分组不存在")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "编辑成功",
	}, nil
}

// DeleteMediaFavoriteGroup 删除媒体收藏分组(级联删除组内收藏)
func (l *MediaFavoriteLogic) DeleteMediaFavoriteGroup(id uint) (any, error) {
	if err := l.PG.Transaction(func(tx *gorm.DB) error {
		if err := tx.Unscoped().Model(&models.MediaFavorite{}).Scopes(scopes.WithTenant(l.TenantId)).
			Where("group_id = ? ", id).Delete(&models.MediaFavorite{}).Error; err != nil {
			return err
		}
		groupRes := tx.Unscoped().Scopes(scopes.WithTenant(l.TenantId)).
			Where("id = ? AND user_id = ?", id, l.UserId).Delete(&models.MediaFavoriteGroup{})
		if groupRes.Error != nil {
			return groupRes.Error
		}
		if groupRes.RowsAffected == 0 {
			return fmt.Errorf("分组不存在")
		}
		return nil
	}); err != nil {
		if err.Error() == "分组不存在" {
			return fres.ClientErrResp(fres.StatusClientErr, "分组不存在")
		}
		flog.Error("delete media_favorite_group failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "删除失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "删除成功",
	}, nil
}

// MediaFavoriteGroupList 查询媒体收藏分组列表(带每组收藏数)
func (l *MediaFavoriteLogic) MediaFavoriteGroupList() (any, error) {
	var groups []map[string]any
	if err := fit.HandleGormQueryError(l.PG.Model(&models.MediaFavoriteGroup{}).Scopes(scopes.WithTenant(l.TenantId)).
		Where("user_id = ?", l.UserId).
		Select(fmt.Sprintf("*, (SELECT COUNT(*) FROM %s WHERE group_id = %s.id AND deleted_at IS NULL) AS favorite_count",
			dbtable.Postgres(models.MediaFavorite{}.TableName()), dbtable.Postgres(models.MediaFavoriteGroup{}.TableName()))).
		Order("id DESC").Find(&groups).Error); err != nil {
		flog.Error("query media_favorite_group list failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if groups == nil {
		groups = []map[string]any{}
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: groups,
	}, nil
}

// CreateMediaFavorite 收藏媒体(group_id 优先,否则按 group_name get-or-create,均空则建"默认收藏")
func (l *MediaFavoriteLogic) CreateMediaFavorite(req modulereq.CreateMediaFavoriteRequest) (any, error) {
	var media models.TenantSubmissionMedia
	mediaTx, err := fit.HandleGormQueryErrorFromTx(l.PG.Scopes(scopes.WithTenant(l.TenantId)).
		Where("id = ? AND status = 1", req.MediaID).Select("id").First(&media))
	if err != nil {
		flog.Error("query tenant_submission_media for favorite failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if mediaTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "媒体不存在或已下架")
	}

	groupID := req.GroupID
	if groupID > 0 {
		var group models.MediaFavoriteGroup
		groupTx, err := fit.HandleGormQueryErrorFromTx(l.PG.Scopes(scopes.WithTenant(l.TenantId)).
			Where("id = ? AND user_id = ?", groupID, l.UserId).Select("id").First(&group))
		if err != nil {
			flog.Error("query media_favorite_group for favorite failed", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}
		if groupTx.RowsAffected == 0 {
			return fres.ClientErrResp(fres.StatusClientErr, "分组不存在")
		}
	} else {
		name := req.GroupName
		if name == "" {
			name = "默认收藏"
		}
		group := models.MediaFavoriteGroup{TenantID: l.TenantId, UserID: l.UserId, Name: name}
		if err := l.PG.Scopes(scopes.WithTenant(l.TenantId)).
			Where("user_id = ? AND name = ?", l.UserId, name).
			Attrs(group).FirstOrCreate(&group).Error; err != nil {
			flog.Error("get or create media_favorite_group failed", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}
		groupID = group.ID
	}

	fav := models.MediaFavorite{TenantID: l.TenantId, UserID: l.UserId, GroupID: groupID, MediaID: req.MediaID}
	if err := l.PG.Where("tenant_id = ? AND group_id = ? AND media_id = ?", l.TenantId, groupID, req.MediaID).
		Attrs(fav).FirstOrCreate(&fav).Error; err != nil {
		flog.Error("create media_favorite failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "收藏失败")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "收藏成功",
		Result: fav,
	}, nil
}

// DeleteMediaFavorite 取消收藏(按收藏记录id)
func (l *MediaFavoriteLogic) DeleteMediaFavorite(id uint) (any, error) {
	result := l.PG.Unscoped().Scopes(scopes.WithTenant(l.TenantId)).
		Where("id = ? AND user_id = ?", id, l.UserId).Delete(&models.MediaFavorite{})
	if result.Error != nil {
		flog.Error("delete media_favorite failed", zap.Error(result.Error))
		return fres.InternalErrResp(fres.StatusInternalErr, "取消失败")
	}
	if result.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "收藏不存在")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "取消成功",
	}, nil
}

// DeleteMediaFavoriteByMedia 按媒体id取消收藏(移出该用户所有分组下的此媒体)
func (l *MediaFavoriteLogic) DeleteMediaFavoriteByMedia(mediaID uint) (any, error) {
	result := l.PG.Unscoped().Scopes(scopes.WithTenant(l.TenantId)).
		Where("user_id = ? AND media_id = ?", l.UserId, mediaID).Delete(&models.MediaFavorite{})
	if result.Error != nil {
		flog.Error("delete media_favorite by media failed", zap.Error(result.Error))
		return fres.InternalErrResp(fres.StatusInternalErr, "取消失败")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "取消成功",
		Result: fit.H{"deleted": result.RowsAffected},
	}, nil
}

// MediaFavoriteList 查询媒体收藏列表(JOIN租户媒体)
func (l *MediaFavoriteLogic) MediaFavoriteList(req modulereq.QueryMediaFavoriteListRequest) (any, error) {
	buildQuery := func() *gorm.DB {
		q := l.PG.Table(fmt.Sprintf("%s AS f", dbtable.Postgres(models.MediaFavorite{}.TableName()))).
			Joins(fmt.Sprintf("LEFT JOIN %s AS m ON m.id = f.media_id AND m.tenant_id = f.tenant_id AND m.deleted_at IS NULL",
				dbtable.Postgres(models.TenantSubmissionMedia{}.TableName()))).
			Where("f.tenant_id = ? AND f.user_id = ?", l.TenantId, l.UserId)
		if req.GroupID > 0 {
			q = q.Where("f.group_id = ?", req.GroupID)
		}
		if req.Name != "" {
			q = q.Where("m.name ILIKE ?", "%"+req.Name+"%")
		}
		return q
	}

	var total int64
	if err := fit.HandleGormQueryError(buildQuery().Count(&total).Error); err != nil {
		flog.Error("count media_favorite failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	var rows []map[string]any
	if err := fit.HandleGormQueryError(buildQuery().
		Select("f.id, f.created_at, f.group_id, f.media_id, m.name AS media_name, m.logo_url AS media_logo_url, m.site_url AS media_site_url, m.power AS media_power, m.publish_duration AS media_publish_duration, m.publish_rate AS media_publish_rate, m.status AS media_status").
		Order("f.id DESC").Offset(req.Offset()).Limit(req.PageSize).Find(&rows).Error); err != nil {
		flog.Error("query media_favorite list failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if rows == nil {
		rows = []map[string]any{}
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "查询成功",
		Result: fit.H{
			"total": total,
			"rows":  rows,
		},
	}, nil
}

// MediaFavoriteIds 当前用户已收藏的媒体id列表(去重)
func (l *MediaFavoriteLogic) MediaFavoriteIds() (any, error) {
	var ids []uint
	if err := fit.HandleGormQueryError(l.PG.Model(&models.MediaFavorite{}).Scopes(scopes.WithTenant(l.TenantId)).
		Where("user_id = ?", l.UserId).Pluck("DISTINCT media_id", &ids).Error); err != nil {
		flog.Error("query media_favorite ids failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if ids == nil {
		ids = []uint{}
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: ids,
	}, nil
}
