package tenantmemberlogic

import (
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
	"sourcebuild.cn/code/microservices/geo/api/internal/types/tenantmemberreq"
	"sourcebuild.cn/code/microservices/geo/consts/bizstatus"
	"sourcebuild.cn/code/microservices/geo/models"
)

type SubmissionOptionLogic struct {
	PG  *gorm.DB
	Svc *svc.ServiceContext
}

// SubmissionOptionOptions 查询投稿筛选项
func (l *SubmissionOptionLogic) SubmissionOptionOptions(req tenantmemberreq.QuerySubmissionOptionOptionsRequest) (any, error) {
	q := l.PG.Model(&models.SubmissionOption{}).Where("status = 1")
	if req.Type > 0 {
		q = q.Where("type = ?", req.Type)
	}

	var rows []models.SubmissionOption
	if err := fit.HandleGormQueryError(q.Order("type ASC, sort ASC, id ASC").Find(&rows).Error); err != nil {
		flog.Error("query submission_option options failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	optsByType := make(map[bizstatus.SubmissionType][]fit.H)
	for _, r := range rows {
		optsByType[r.Type] = append(optsByType[r.Type], fit.H{"id": r.ID, "name": r.Name})
	}

	groups := make([]fit.H, 0, len(bizstatus.SubmissionTypeOrder))
	for _, t := range bizstatus.SubmissionTypeOrder {
		opts, ok := optsByType[t]
		if !ok {
			continue
		}
		groups = append(groups, fit.H{
			"type":    int(t),
			"name":    bizstatus.SubmissionTypeNames[t],
			"options": opts,
		})
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: groups,
	}, nil
}
