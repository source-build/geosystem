package logic

import (
	"context"
	"fmt"
	"os"

	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
	"sourcebuild.cn/code/microservices/system/api/internal/types"
)

type CustomerServiceLogic struct {
	Svc *svc.ServiceContext
}

// QueryCustomerService 查询客服信息
func (l *CustomerServiceLogic) QueryCustomerService() (any, error) {
	key := fmt.Sprintf("/%s/config/customerServicConfig", os.Getenv("NAMESPACE"))
	res, err := l.Svc.Etcd.Get(context.Background(), key)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if res.Count == 0 {
		return fres.ResponseOK{
			Code: fres.StatusOK,
			Msg:  "暂无配置",
		}, nil
	}

	var value string
	for _, kv := range res.Kvs {
		value = string(kv.Value)
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: value,
	}, nil
}

// SaveCustomerService 保存客服信息
func (l *CustomerServiceLogic) SaveCustomerService(request types.SaveCustomerServiceRequest) (any, error) {
	key := fmt.Sprintf("/%s/config/customerServicConfig", os.Getenv("NAMESPACE"))
	_, err := l.Svc.Etcd.Put(context.Background(), key, request.Data)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "查询成功",
	}, nil
}
