package tenantuserlogic

import (
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/types/tenantuserreq"
	"sourcebuild.cn/code/microservices/sitebuilder/models"
)

func (l *SiteLogic) ownedCarouselGroup(tx *gorm.DB, id uint) (*models.SiteCarouselGroup, error) {
	var group models.SiteCarouselGroup
	result, err := fit.HandleGormQueryErrorFromTx(tx.Select("id, project_id, archived").Where("id = ? AND tenant_id = ? AND creator_user_id = ?", id, l.TenantId, l.UserId).Take(&group))
	if err != nil {
		return nil, err
	}
	if result.RowsAffected == 0 {
		return nil, contentMissing("轮播组不存在")
	}
	return &group, nil
}

// SiteCarouselItemList 查询轮播项
func (l *SiteLogic) SiteCarouselItemList(groupID uint, req tenantuserreq.QuerySiteContentRequest) (any, error) {
	group, err := l.ownedCarouselGroup(l.PG, groupID)
	if err != nil {
		return contentResponse(err, nil)
	}
	if err := l.contentProject(l.PG, group.ProjectID); err != nil {
		return contentResponse(err, nil)
	}
	query := l.contentOwned(l.PG, &models.SiteCarouselItem{}, group.ProjectID).Where("group_id = ?", groupID)
	var total int64
	if err := fit.HandleGormQueryError(query.Count(&total).Error); err != nil {
		return contentResponse(err, nil)
	}
	var rows []map[string]any
	if err := fit.HandleGormQueryError(query.Select("id, group_id, title, media_type, image_key, image_url, video_key, video_url, link_url, sort_order, enabled, media_state, created_at, updated_at").Order("sort_order, id").Offset(req.Offset()).Limit(req.PageSize).Find(&rows).Error); err != nil {
		return contentResponse(err, nil)
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: fit.H{"total": total, "rows": rows}}, nil
}

// SaveSiteCarouselItem 保存轮播项
func (l *SiteLogic) SaveSiteCarouselItem(groupID uint, req tenantuserreq.SaveSiteCarouselItemRequest) (any, error) {
	if !validContentLink(req.LinkURL) {
		return contentResponse(contentInvalid("轮播跳转地址无效"), nil)
	}
	if req.MediaType == "" {
		req.MediaType = "image"
	}
	switch req.MediaType {
	case "image":
		if req.ImageKey == "" || req.VideoKey != "" {
			return contentResponse(contentInvalid("图片轮播必须选择图片，不能同时提交视频"), nil)
		}
	case "video":
		if req.VideoKey == "" || req.ImageKey != "" {
			return contentResponse(contentInvalid("视频轮播必须选择视频，不能同时提交图片"), nil)
		}
	default:
		return contentResponse(contentInvalid("轮播素材类型无效"), nil)
	}
	group, err := l.ownedCarouselGroup(l.PG, groupID)
	if err != nil {
		return contentResponse(err, nil)
	}
	if req.ID != 0 {
		if err := l.recoverContentMedia(&models.SiteCarouselItem{}, req.ID, group.ProjectID); err != nil {
			return contentResponse(err, nil)
		}
	}
	token, err := contentMediaToken()
	if err != nil {
		return contentResponse(err, nil)
	}
	id := req.ID
	err = l.PG.Transaction(func(tx *gorm.DB) error {
		if _, err := l.lockContentProject(tx, group.ProjectID); err != nil {
			return err
		}
		current, err := l.ownedCarouselGroup(tx, groupID)
		if err != nil {
			return err
		}
		if current.Archived {
			return contentInvalid("轮播组已停用")
		}
		if id == 0 {
			row := models.SiteCarouselItem{ProjectID: group.ProjectID, TenantID: l.TenantId, CreatorUserID: l.UserId, GroupID: groupID, MediaState: "preparing", MediaOperationID: token, MediaOperations: "[]"}
			if err := fit.HandleGormQueryError(tx.Create(&row).Error); err != nil {
				return err
			}
			id = row.ID
			return nil
		}
		update := l.contentOwned(tx, &models.SiteCarouselItem{}, group.ProjectID).Where("id = ? AND group_id = ? AND media_state = 'idle'", id, groupID).Updates(map[string]any{"media_state": "preparing", "media_operation_id": token, "media_operations": "[]"})
		if err := fit.HandleGormQueryError(update.Error); err != nil {
			return err
		}
		if update.RowsAffected != 1 {
			return contentInvalid("轮播项不存在、归属不符或正在处理中")
		}
		return nil
	})
	if err != nil {
		return contentResponse(err, nil)
	}
	run := &contentMediaRun{model: &models.SiteCarouselItem{}, id: id, projectID: group.ProjectID, token: token}
	var imageURL, videoURL string
	if req.MediaType == "video" {
		videoURL, err = l.copyContentVideo(run, req.VideoKey)
	} else {
		imageURL, err = l.copyContentImage(run, req.ImageKey)
	}
	if err == nil {
		err = l.PG.Transaction(func(tx *gorm.DB) error {
			if _, err := l.lockContentProject(tx, group.ProjectID); err != nil {
				return err
			}
			update := l.contentOwned(tx, &models.SiteCarouselItem{}, group.ProjectID).Where("id = ? AND group_id = ? AND media_state = 'preparing' AND media_operation_id = ?", id, groupID, token).Updates(map[string]any{"title": req.Title, "media_type": req.MediaType, "image_key": req.ImageKey, "image_url": imageURL, "video_key": req.VideoKey, "video_url": videoURL, "link_url": req.LinkURL, "sort_order": req.SortOrder, "enabled": req.Enabled, "media_state": "idle", "media_operations": "[]", "media_operation_id": ""})
			if err := fit.HandleGormQueryError(update.Error); err != nil {
				return err
			}
			if update.RowsAffected != 1 {
				return contentInvalid("轮播素材状态已变化")
			}
			return nil
		})
	}
	if err != nil {
		l.markContentMediaFailed(run)
	}
	return contentResponse(err, fit.H{"id": id})
}

// DeleteSiteCarouselItem 删除轮播项
func (l *SiteLogic) DeleteSiteCarouselItem(id uint) (any, error) {
	var item models.SiteCarouselItem
	if err := fit.HandleGormQueryError(l.PG.Select("id, project_id").Where("id = ? AND tenant_id = ? AND creator_user_id = ?", id, l.TenantId, l.UserId).Take(&item).Error); err != nil {
		return contentResponse(err, nil)
	}
	if item.ID == 0 {
		return contentResponse(contentMissing("轮播项不存在"), nil)
	}
	if err := l.recoverContentMedia(&models.SiteCarouselItem{}, id, item.ProjectID); err != nil {
		return contentResponse(err, nil)
	}
	err := l.PG.Transaction(func(tx *gorm.DB) error {
		if _, err := l.lockContentProject(tx, item.ProjectID); err != nil {
			return err
		}
		update := l.contentOwned(tx, &models.SiteCarouselItem{}, item.ProjectID).Where("id = ? AND media_state = 'idle'", id).Delete(&models.SiteCarouselItem{})
		if err := fit.HandleGormQueryError(update.Error); err != nil {
			return err
		}
		if update.RowsAffected != 1 {
			return contentInvalid("轮播项状态已变化")
		}
		return nil
	})
	return contentResponse(err, nil)
}

// ReconcileSiteCarouselMedia 补偿轮播素材
func (l *SiteLogic) ReconcileSiteCarouselMedia(id uint) (any, error) {
	var item models.SiteCarouselItem
	if err := fit.HandleGormQueryError(l.PG.Select("id, project_id").Where("id = ? AND tenant_id = ? AND creator_user_id = ?", id, l.TenantId, l.UserId).Take(&item).Error); err != nil {
		return contentResponse(err, nil)
	}
	if item.ID == 0 {
		return contentResponse(contentMissing("轮播项不存在"), nil)
	}
	return contentResponse(l.recoverContentMedia(&models.SiteCarouselItem{}, id, item.ProjectID), nil)
}
