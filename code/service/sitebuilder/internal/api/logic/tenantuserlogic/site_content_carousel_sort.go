package tenantuserlogic

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/source-build/go-fit"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/types/tenantuserreq"
	"sourcebuild.cn/code/microservices/sitebuilder/models"
)

// SortSiteCarouselItems 调整轮播项顺序
func (l *SiteLogic) SortSiteCarouselItems(groupID uint, req tenantuserreq.SortSiteCarouselItemsRequest) (any, error) {
	if len(req.BeforeIDs) < 2 || len(req.BeforeIDs) > 20 || len(req.BeforeIDs) != len(req.AfterIDs) {
		return contentResponse(contentInvalid("轮播排序参数无效"), nil)
	}
	before := make(map[uint]bool, len(req.BeforeIDs))
	for _, id := range req.BeforeIDs {
		if id == 0 || before[id] {
			return contentResponse(contentInvalid("轮播排序不能包含空ID或重复ID"), nil)
		}
		before[id] = true
	}
	after := make(map[uint]bool, len(req.AfterIDs))
	for _, id := range req.AfterIDs {
		if !before[id] || after[id] {
			return contentResponse(contentInvalid("轮播排序前后的内容必须一致"), nil)
		}
		after[id] = true
	}
	group, err := l.ownedCarouselGroup(l.PG, groupID)
	if err != nil {
		return contentResponse(err, nil)
	}
	err = l.PG.Transaction(func(tx *gorm.DB) error {
		if _, err := l.lockContentProject(tx, group.ProjectID); err != nil {
			return err
		}
		current, err := l.ownedCarouselGroup(tx, groupID)
		if err != nil {
			return err
		}
		if current.ProjectID != group.ProjectID {
			return contentInvalid("轮播图组归属已变化，请重新加载")
		}
		if current.Archived {
			return contentInvalid("轮播图组已停用")
		}
		var rows []map[string]any
		query := l.contentOwned(tx, &models.SiteCarouselItem{}, group.ProjectID).Where("group_id = ?", groupID)
		query = query.Select("id, sort_order, media_state").Order("sort_order, id").Limit(100002)
		if err := fit.HandleGormQueryError(query.Find(&rows).Error); err != nil {
			return err
		}
		if len(rows) > 100001 {
			return contentInvalid("轮播项数量超过排序范围，无法调整顺序")
		}
		ids := make([]uint, len(rows))
		orders := make(map[uint]int, len(rows))
		start := -1
		for index, row := range rows {
			if contentJSONText(row["media_state"]) != "idle" {
				return contentInvalid("轮播素材仍在处理中，请处理完成后再排序")
			}
			id, err := strconv.ParseUint(fmt.Sprint(row["id"]), 10, strconv.IntSize)
			if err != nil {
				return err
			}
			order, err := strconv.Atoi(fmt.Sprint(row["sort_order"]))
			if err != nil {
				return err
			}
			ids[index] = uint(id)
			orders[uint(id)] = order
			if uint(id) == req.BeforeIDs[0] {
				start = index
			}
		}
		if start < 0 || start+len(req.BeforeIDs) > len(ids) {
			return contentInvalid("轮播内容已变化，请重新加载后排序")
		}
		for index, id := range req.BeforeIDs {
			if ids[start+index] != id {
				return contentInvalid("轮播顺序已变化，请重新加载后排序")
			}
		}
		copy(ids[start:start+len(req.AfterIDs)], req.AfterIDs)
		var expression strings.Builder
		var values []any
		var changed []uint
		flush := func() error {
			if len(changed) == 0 {
				return nil
			}
			expression.WriteString(" ELSE sort_order END")
			result := l.contentOwned(tx, &models.SiteCarouselItem{}, group.ProjectID).Where("group_id = ? AND id IN ?", groupID, changed).UpdateColumn("sort_order", gorm.Expr(expression.String(), values...))
			if err := fit.HandleGormQueryError(result.Error); err != nil {
				return err
			}
			if result.RowsAffected != int64(len(changed)) {
				return contentInvalid("轮播内容已变化，请重新加载后排序")
			}
			expression.Reset()
			values = nil
			changed = nil
			return nil
		}
		for index, id := range ids {
			if orders[id] == index {
				continue
			}
			if len(changed) == 0 {
				expression.WriteString("CASE id")
			}
			expression.WriteString(" WHEN ? THEN CAST(? AS integer)")
			values = append(values, id, index)
			changed = append(changed, id)
			if len(changed) == 500 {
				if err := flush(); err != nil {
					return err
				}
			}
		}
		return flush()
	})
	return contentResponse(err, nil)
}
