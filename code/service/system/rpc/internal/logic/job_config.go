package logic

import (
	"context"
	"errors"

	"github.com/source-build/go-fit"
	"sourcebuild.cn/code/microservices/internal/pb/systempb"
	"sourcebuild.cn/code/microservices/system/models"
	"sourcebuild.cn/code/microservices/system/rpc/internal/svc"
)

type JobConfigLogic struct {
	systempb.UnimplementedJobConfigServiceServer
	svcCtx *svc.ServiceContext
}

func NewJobConfigLogic(svcCtx *svc.ServiceContext) *JobConfigLogic {
	return &JobConfigLogic{svcCtx: svcCtx}
}

func (l *JobConfigLogic) GetServiceJobs(ctx context.Context, request *systempb.GetServiceJobsRequest) (*systempb.GetServiceJobsResponse, error) {
	if request == nil || request.ServiceCode == "" {
		return nil, errors.New("service_code is required")
	}

	var jobs []models.SystemJob
	if err := fit.HandleGormQueryError(l.svcCtx.PG.WithContext(ctx).
		Where("service_code = ?", request.ServiceCode).
		Select("id, job_code, job_name, cron_spec, enabled, version").
		Order("id ASC").
		Find(&jobs).Error); err != nil {
		return nil, err
	}

	tasks := make([]*systempb.JobConfig, 0, len(jobs))
	var revision int64
	for _, item := range jobs {
		if int64(item.Version) > revision {
			revision = int64(item.Version)
		}
		tasks = append(tasks, &systempb.JobConfig{
			Id:       uint64(item.ID),
			JobCode:  item.JobCode,
			JobName:  item.JobName,
			CronSpec: item.CronSpec,
			Enabled:  item.Enabled,
			Version:  item.Version,
		})
	}

	return &systempb.GetServiceJobsResponse{
		Revision: revision,
		Tasks:    tasks,
	}, nil
}
