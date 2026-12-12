package mediarelease

import (
	"context"
	"fmt"
	"sourcebuild.cn/code/microservices/internal/accountscope"
	"sourcebuild.cn/code/microservices/internal/dbtable"
	"strconv"

	"github.com/shopspring/decimal"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"github.com/source-build/go-fit/frpc"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
	modulereq "sourcebuild.cn/code/microservices/geo/api/internal/types/featurereq/mediarelease"
	"sourcebuild.cn/code/microservices/geo/consts/bizstatus"
	"sourcebuild.cn/code/microservices/geo/internal/idgen"
	"sourcebuild.cn/code/microservices/geo/models"
	"sourcebuild.cn/code/microservices/internal/pb/userpb"
	"sourcebuild.cn/code/microservices/internal/scopes"
)

type SubmissionMediaLogic struct {
	PG       *gorm.DB
	Svc      *svc.ServiceContext
	Ctx      context.Context
	TenantId string
	UserId   uint
}

// SubmissionMediaList 查询投稿媒体列表
func (l *SubmissionMediaLogic) SubmissionMediaList(req modulereq.QuerySubmissionMediaListRequest) (any, error) {
	buildQuery := func() *gorm.DB {
		q := l.PG.Model(&models.TenantSubmissionMedia{}).Scopes(scopes.WithTenant(l.TenantId)).Where("status = 1")
		if req.Name != "" {
			q = q.Where("name ILIKE ?", "%"+req.Name+"%")
		}
		if req.IndustryOptionID > 0 {
			q = q.Where("industry_option_id = ?", req.IndustryOptionID)
		}
		if req.PortalOptionID > 0 {
			q = q.Where("portal_option_id = ?", req.PortalOptionID)
		}
		if req.RegionOptionID > 0 {
			q = q.Where("region_option_id = ?", req.RegionOptionID)
		}
		if req.InclusionOptionID > 0 {
			q = q.Where("inclusion_option_id = ?", req.InclusionOptionID)
		}
		if req.LinkOptionID > 0 {
			q = q.Where("link_option_id = ?", req.LinkOptionID)
		}
		if req.SpeedOptionID > 0 {
			q = q.Where("speed_option_id = ?", req.SpeedOptionID)
		}
		if req.SpecialOptionID > 0 {
			q = q.Where("special_option_id = ?", req.SpecialOptionID)
		}
		return q
	}

	var total int64
	if err := fit.HandleGormQueryError(buildQuery().Count(&total).Error); err != nil {
		flog.Error("count tenant_submission_media failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	var rows []map[string]any
	if err := fit.HandleGormQueryError(buildQuery().
		Select(fmt.Sprintf("%s.*, EXISTS(SELECT 1 FROM %s f WHERE f.media_id = %s.id AND f.tenant_id = %s.tenant_id AND f.user_id = ? AND f.deleted_at IS NULL) AS is_favorited",
			dbtable.Postgres(models.TenantSubmissionMedia{}.TableName()), dbtable.Postgres(models.MediaFavorite{}.TableName()),
			dbtable.Postgres(models.TenantSubmissionMedia{}.TableName()), dbtable.Postgres(models.TenantSubmissionMedia{}.TableName())), l.UserId).
		Order("sort DESC, id DESC").Offset(req.Offset()).Limit(req.PageSize).Find(&rows).Error); err != nil {
		flog.Error("query tenant_submission_media list failed", zap.Error(err))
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

// SubmitSubmissionMedia 用户投稿单个媒体
func (l *SubmissionMediaLogic) SubmitSubmissionMedia(req modulereq.SubmitSubmissionMediaRequest) (any, error) {
	seen := make(map[uint]struct{})
	articleIDs := make([]uint, 0, len(req.ArticleIDs))
	for _, aid := range req.ArticleIDs {
		if aid == 0 {
			continue
		}
		if _, ok := seen[aid]; ok {
			continue
		}
		seen[aid] = struct{}{}
		articleIDs = append(articleIDs, aid)
	}
	if len(articleIDs) == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "文章id不能为空")
	}

	var foundIDs []uint
	if err := fit.HandleGormQueryError(l.PG.Model(&models.Article{}).Scopes(scopes.WithTenant(l.TenantId)).Where("id IN ? AND user_id = ?", articleIDs, l.UserId).Pluck("id", &foundIDs).Error); err != nil {
		flog.Error("query articles for submission failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if len(foundIDs) != len(articleIDs) {
		return fres.ClientErrResp(fres.StatusClientErr, "存在不存在或不属于当前用户的文章")
	}

	var media models.TenantSubmissionMedia
	mediaTx, err := fit.HandleGormQueryErrorFromTx(l.PG.Scopes(scopes.WithTenant(l.TenantId)).Where("id = ? AND status = 1", req.MediaID).Select("id,name,power").First(&media))
	if err != nil {
		flog.Error("query tenant_submission_media for submission failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if mediaTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "媒体不存在或已下架")
	}

	const bizType = "submission_single_media_order"
	amount := decimal.NewFromFloat(media.Power).Mul(decimal.NewFromInt(int64(len(articleIDs)))).InexactFloat64()

	var accountClient userpb.UserAccountClient
	if amount > 0 {
		conn, err := frpc.NewClient("user")
		if err != nil {
			flog.Error("[rpc] connect user service failed", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "用户服务离线")
		}
		defer conn.Close()

		accountClient = userpb.NewUserAccountClient(conn)
		checkResp, err := accountClient.CheckBalance(accountscope.FeatureBalance(l.Ctx), &userpb.CheckBalanceRequest{
			UserId: uint64(l.UserId),
			Amount: amount,
		})
		if err != nil {
			flog.Error("[rpc] check submission balance failed", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
		}
		if !checkResp.Sufficient {
			return fres.ClientErrResp(fres.StatusClientErr, "可用算力不足")
		}
	}

	var orderID uint
	preDeducted := false
	if err = l.PG.Transaction(func(tx *gorm.DB) error {
		order := models.SubmissionSingleMediaOrder{
			OrderNo:      idgen.GenerateSubmissionSingleMediaOrderNo(),
			TenantID:     l.TenantId,
			UserID:       l.UserId,
			MediaID:      req.MediaID,
			Power:        amount,
			ArticleCount: uint(len(articleIDs)),
			Status:       bizstatus.SubmissionSingleMediaOrderStatusPendingClaim,
		}
		if err := tx.Create(&order).Error; err != nil {
			return err
		}
		orderID = order.ID

		items := make([]models.SubmissionSingleMediaOrderItem, 0, len(articleIDs))
		for _, aid := range articleIDs {
			items = append(items, models.SubmissionSingleMediaOrderItem{
				OrderID:        order.ID,
				OrderNo:        order.OrderNo,
				TenantID:       l.TenantId,
				UserID:         l.UserId,
				ArticleID:      aid,
				Power:          media.Power,
				PublishAccount: "{}",
				Status:         bizstatus.SubmissionSingleMediaOrderItemStatusPendingPublishing,
			})
		}
		if err := tx.Create(&items).Error; err != nil {
			return err
		}

		if err := tx.Model(&models.Article{}).
			Where("id IN ?", articleIDs).
			Update("total_submission_count", gorm.Expr("total_submission_count + 1")).Error; err != nil {
			return err
		}

		if amount > 0 {
			deductResp, err := accountClient.PreDeduct(l.Ctx, &userpb.PreDeductRequest{
				UserId:  uint64(l.UserId),
				Amount:  amount,
				Subject: fmt.Sprintf("媒体投稿-%s", media.Name),
				BizType: bizType,
				BizId:   strconv.FormatUint(uint64(order.ID), 10),
			})
			if err != nil {
				flog.Error("[rpc] pre deduct submission power failed", zap.Error(err))
				return err
			}
			if deductResp.Code != fres.StatusOK {
				return fmt.Errorf("预扣款失败 code=%d", deductResp.Code)
			}
			preDeducted = true
		}

		return nil
	}); err != nil {
		flog.Error("create submission_single_media_order failed", zap.Error(err))
		if preDeducted {
			if _, compErr := accountClient.ReturnPreDeduct(l.Ctx, &userpb.PreDeductRequest{
				UserId:  uint64(l.UserId),
				Amount:  amount,
				Subject: fmt.Sprintf("媒体投稿失败退回-%s", media.Name),
				BizType: bizType,
				BizId:   strconv.FormatUint(uint64(orderID), 10),
			}); compErr != nil {
				flog.Error("[rpc] compensate return submission power failed, need manual fix",
					zap.Uint("user_id", l.UserId),
					zap.Uint("order_id", orderID),
					zap.Float64("amount", amount),
					zap.Error(compErr))
			}
		}
		return fres.InternalErrResp(fres.StatusInternalErr, "投稿失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "投稿成功",
	}, nil
}
