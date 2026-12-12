package logic

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"strings"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	clientv3 "go.etcd.io/etcd/client/v3"
	"go.uber.org/zap"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
)

type ServiceStatusLogic struct {
	Svc *svc.ServiceContext
}

type serviceStatusCatalogItem struct {
	Key          string   `json:"key"`
	Desc         string   `json:"desc"`
	ServiceTypes []string `json:"service_types"`
}

type serviceStatusItem struct {
	Key           string                  `json:"key"`
	Label         string                  `json:"label"`
	Desc          string                  `json:"desc"`
	ServiceTypes  []string                `json:"service_types"`
	Status        int                     `json:"status"`
	ShutDownTypes []string                `json:"shut_down_types"`
	Instances     []serviceStatusInstance `json:"instances"`
}

type serviceStatusInstance struct {
	Key         string `json:"key"`
	Namespace   string `json:"namespace"`
	ServiceType string `json:"service_type"`
	ServiceName string `json:"service_name"`
	InstanceID  string `json:"instance_id"`
	IP          string `json:"ip"`
	Port        string `json:"port"`
	Timestamp   int64  `json:"timestamp"`
}

// QueryServiceStatus 查询服务状态
func (l *ServiceStatusLogic) QueryServiceStatus() (any, error) {
	resp, err := l.Svc.Etcd.Get(context.Background(), "/"+path.Join(os.Getenv("NAMESPACE"), "services"), clientv3.WithPrefix())
	if err != nil {
		flog.Error("获取数据失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "获取服务状态失败")
	}

	var values []map[string]interface{}
	for _, kv := range resp.Kvs {
		values = append(values, map[string]interface{}{
			"key":   string(kv.Key),
			"value": string(kv.Value),
		})
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: values,
	}, nil
}

// QueryServiceStatusOverview 查询服务状态概览
func (l *ServiceStatusLogic) QueryServiceStatusOverview() (any, error) {
	catalog, names, err := loadServiceStatusCatalog()
	if err != nil {
		flog.Error("服务状态配置无效", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "服务状态配置无效")
	}

	namespace := os.Getenv("NAMESPACE")
	prefix := fmt.Sprintf("/%s/services/", namespace)
	resp, err := l.Svc.Etcd.Get(context.Background(), prefix, clientv3.WithPrefix())
	if err != nil {
		flog.Error("获取服务状态失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "获取服务状态失败")
	}

	services := make([]serviceStatusItem, 0, len(catalog))
	serviceIndexes := make(map[string]int, len(catalog))
	expectedTypes := make(map[string]map[string]struct{}, len(catalog))
	registeredTypes := make(map[string]map[string]struct{}, len(catalog))
	for _, item := range catalog {
		serviceIndexes[item.Key] = len(services)
		types := make(map[string]struct{}, len(item.ServiceTypes))
		for _, serviceType := range item.ServiceTypes {
			types[serviceType] = struct{}{}
		}
		expectedTypes[item.Key] = types
		registeredTypes[item.Key] = make(map[string]struct{}, len(item.ServiceTypes))
		services = append(services, serviceStatusItem{
			Key:           item.Key,
			Label:         names[item.Key],
			Desc:          item.Desc,
			ServiceTypes:  item.ServiceTypes,
			ShutDownTypes: make([]string, 0, len(item.ServiceTypes)),
			Instances:     make([]serviceStatusInstance, 0),
		})
	}

	for _, kv := range resp.Kvs {
		instance, err := parseServiceStatusInstance(prefix, string(kv.Key), kv.Value, expectedTypes)
		if err != nil {
			flog.Warn("忽略异常服务注册记录", zap.String("key", string(kv.Key)), zap.Error(err))
			continue
		}
		index := serviceIndexes[instance.ServiceName]
		services[index].Instances = append(services[index].Instances, instance)
		registeredTypes[instance.ServiceName][instance.ServiceType] = struct{}{}
	}

	for i := range services {
		for _, serviceType := range services[i].ServiceTypes {
			if _, ok := registeredTypes[services[i].Key][serviceType]; !ok {
				services[i].ShutDownTypes = append(services[i].ShutDownTypes, serviceType)
			}
		}
		switch len(services[i].ShutDownTypes) {
		case 0:
			services[i].Status = 0
		case len(services[i].ServiceTypes):
			services[i].Status = 2
		default:
			services[i].Status = 1
		}
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "查询成功",
		Result: fit.H{
			"services": services,
		},
	}, nil
}

func loadServiceStatusCatalog() ([]serviceStatusCatalogItem, map[string]string, error) {
	var names map[string]string
	if err := json.Unmarshal([]byte(os.Getenv("RESOURCE_MAPPING_NAME")), &names); err != nil {
		return nil, nil, fmt.Errorf("解析服务名称映射失败: %w", err)
	}

	var catalog []serviceStatusCatalogItem
	if err := json.Unmarshal([]byte(os.Getenv("SERVICE_STATUS_CATALOG")), &catalog); err != nil {
		return nil, nil, fmt.Errorf("解析服务状态目录失败: %w", err)
	}
	if len(catalog) == 0 {
		return nil, nil, fmt.Errorf("服务状态目录为空")
	}

	seenServices := make(map[string]struct{}, len(catalog))
	for _, item := range catalog {
		if item.Key == "" {
			return nil, nil, fmt.Errorf("服务状态目录包含空服务标识")
		}
		if _, ok := seenServices[item.Key]; ok {
			return nil, nil, fmt.Errorf("服务状态目录包含重复服务[%s]", item.Key)
		}
		seenServices[item.Key] = struct{}{}
		if strings.TrimSpace(names[item.Key]) == "" {
			return nil, nil, fmt.Errorf("服务[%s]缺少名称映射", item.Key)
		}
		if len(item.ServiceTypes) == 0 {
			return nil, nil, fmt.Errorf("服务[%s]缺少预期类型", item.Key)
		}
		seenTypes := make(map[string]struct{}, len(item.ServiceTypes))
		for _, serviceType := range item.ServiceTypes {
			if serviceType != "api" && serviceType != "rpc" {
				return nil, nil, fmt.Errorf("服务[%s]包含不支持的类型[%s]", item.Key, serviceType)
			}
			if _, ok := seenTypes[serviceType]; ok {
				return nil, nil, fmt.Errorf("服务[%s]包含重复类型[%s]", item.Key, serviceType)
			}
			seenTypes[serviceType] = struct{}{}
		}
	}
	return catalog, names, nil
}

func parseServiceStatusInstance(prefix, key string, value []byte, expectedTypes map[string]map[string]struct{}) (serviceStatusInstance, error) {
	relativeKey := strings.TrimPrefix(key, prefix)
	if relativeKey == key {
		return serviceStatusInstance{}, fmt.Errorf("注册键前缀不匹配")
	}
	parts := strings.Split(relativeKey, "/")
	if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
		return serviceStatusInstance{}, fmt.Errorf("注册键格式不正确")
	}
	serviceType, serviceName, instanceID := parts[0], parts[1], parts[2]
	serviceTypes, ok := expectedTypes[serviceName]
	if !ok {
		return serviceStatusInstance{}, fmt.Errorf("服务未配置")
	}
	if _, ok = serviceTypes[serviceType]; !ok {
		return serviceStatusInstance{}, fmt.Errorf("服务类型未配置")
	}

	var registerValue fit.RegisterValue
	if err := json.Unmarshal(value, &registerValue); err != nil {
		return serviceStatusInstance{}, fmt.Errorf("解析注册信息失败: %w", err)
	}
	if registerValue.IP == "" || registerValue.Port == "" {
		return serviceStatusInstance{}, fmt.Errorf("注册信息不完整")
	}

	namespace := strings.TrimSuffix(strings.TrimPrefix(prefix, "/"), "/services/")
	return serviceStatusInstance{
		Key:         key,
		Namespace:   namespace,
		ServiceType: serviceType,
		ServiceName: serviceName,
		InstanceID:  instanceID,
		IP:          registerValue.IP,
		Port:        registerValue.Port,
		Timestamp:   registerValue.Timestamp,
	}, nil
}
