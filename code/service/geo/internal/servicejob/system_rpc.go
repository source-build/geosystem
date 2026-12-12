package servicejob

import (
	"context"
	"fmt"
	"time"

	"github.com/source-build/go-fit/frpc"
	"sourcebuild.cn/code/microservices/internal/job"
	"sourcebuild.cn/code/microservices/internal/pb/systempb"
)

func LoadSystemJobSnapshot(ctx context.Context, serviceCode string) (job.Snapshot, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	conn, err := frpc.NewClient("system")
	if err != nil {
		return job.Snapshot{}, fmt.Errorf("connect to system rpc failed: %w", err)
	}
	defer conn.Close()

	rpcCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	response, err := systempb.NewJobConfigServiceClient(conn).GetServiceJobs(rpcCtx, &systempb.GetServiceJobsRequest{
		ServiceCode: serviceCode,
	})
	if err != nil {
		return job.Snapshot{}, fmt.Errorf("call GetServiceJobs failed: %w", err)
	}
	if response == nil {
		return job.Snapshot{}, fmt.Errorf("system rpc returned empty response")
	}

	tasks := make([]job.TaskConfig, 0, len(response.Tasks))
	for _, item := range response.Tasks {
		if item == nil {
			continue
		}
		tasks = append(tasks, job.TaskConfig{
			ID:       uint(item.Id),
			JobCode:  item.JobCode,
			JobName:  item.JobName,
			CronSpec: item.CronSpec,
			Enabled:  item.Enabled,
			Version:  item.Version,
		})
	}

	return job.Snapshot{
		SchemaVersion: 1,
		Revision:      response.Revision,
		ServiceCode:   serviceCode,
		Tasks:         tasks,
	}, nil
}
