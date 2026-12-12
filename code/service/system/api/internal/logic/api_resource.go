package logic

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	clientv3 "go.etcd.io/etcd/client/v3"
	"go.uber.org/zap"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
)

type ApiResourceLogic struct {
	Svc *svc.ServiceContext
}

// ApiResourceList 获取所有服务的API路由列表
func (l *ApiResourceLogic) ApiResourceList() (any, error) {
	prefix := fmt.Sprintf("/%s/api-routes/", os.Getenv("NAMESPACE"))
	resp, err := l.Svc.Etcd.Get(context.Background(), prefix, clientv3.WithPrefix())
	if err != nil {
		flog.Error("获取API路由失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	result := make([]map[string]any, 0, len(resp.Kvs))
	for _, kv := range resp.Kvs {
		serviceName := strings.TrimPrefix(string(kv.Key), prefix)
		var routes []any
		if err := json.Unmarshal(kv.Value, &routes); err != nil {
			continue
		}
		result = append(result, map[string]any{
			"service": serviceName,
			"routes":  routes,
		})
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "查询成功",
		Result: fit.H{
			"rows": result,
			"map":  os.Getenv("RESOURCE_MAPPING_NAME"),
		},
	}, nil
}
