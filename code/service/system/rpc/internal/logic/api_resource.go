package logic

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	clientv3 "go.etcd.io/etcd/client/v3"
	"google.golang.org/protobuf/types/known/emptypb"
	"sourcebuild.cn/code/microservices/internal/pb/systempb"
	"sourcebuild.cn/code/microservices/system/rpc/internal/svc"
)

type ApiResourceLogic struct {
	systempb.UnimplementedApiResourceServer
	svcCtx *svc.ServiceContext
}

func NewApiResourceLogic(svcCtx *svc.ServiceContext) *ApiResourceLogic {
	return &ApiResourceLogic{svcCtx: svcCtx}
}

func (l *ApiResourceLogic) ReportApiRoutes(_ context.Context, req *systempb.ReportApiRoutesRequest) (*emptypb.Empty, error) {
	if req.Service == "" {
		return nil, errors.New("service name is required")
	}

	key := fmt.Sprintf("/%s/api-routes/%s", os.Getenv("NAMESPACE"), req.Service)

	data, err := json.Marshal(req.Routes)
	if err != nil {
		return nil, err
	}

	_, err = l.svcCtx.Etcd.Put(context.Background(), key, string(data))
	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (l *ApiResourceLogic) GetApiRoutes(_ context.Context, _ *emptypb.Empty) (*systempb.GetApiRoutesResponse, error) {
	prefix := fmt.Sprintf("/%s/api-routes/", os.Getenv("NAMESPACE"))
	resp, err := l.svcCtx.Etcd.Get(context.Background(), prefix, clientv3.WithPrefix())
	if err != nil {
		return nil, err
	}

	result := make([]map[string]any, 0, len(resp.Kvs))
	for _, kv := range resp.Kvs {
		serviceName := strings.TrimPrefix(string(kv.Key), prefix)
		var routes []map[string]string
		if err := json.Unmarshal(kv.Value, &routes); err != nil {
			continue
		}
		result = append(result, map[string]any{
			"service": serviceName,
			"routes":  routes,
		})
	}

	rest, err := json.Marshal(&result)
	if err != nil {
		return nil, err
	}

	return &systempb.GetApiRoutesResponse{
		Result: rest,
	}, nil
}
