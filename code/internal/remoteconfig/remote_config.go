package remoteconfig

import (
	"context"
	"fmt"
	"time"

	"github.com/goccy/go-json"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/spf13/viper"
	clientv3 "go.etcd.io/etcd/client/v3"
	"go.uber.org/zap"
)

type Options struct {
	name      string
	remoteKey string
	onLoad    func(interface{}) error
}

func New(name string, remotePath string, onLoad ...func(interface{}) error) *Options {
	c := Options{
		name:      name,
		remoteKey: remotePath,
	}
	if len(onLoad) > 0 {
		c.onLoad = onLoad[0]
	}
	return &c
}

func (a *Options) Start() error {
	if err := a.load(); err != nil {
		return err
	}

	go a.listen()
	flog.Info(fmt.Sprintf("%s 配置监听中", a.name))

	return nil
}

func (a *Options) load() error {
	resp, err := fit.EtcdV3Client.Get(context.Background(), a.remoteKey)
	if err != nil {
		return fmt.Errorf("etcd get failed: %v", err)
	}

	if len(resp.Kvs) == 0 {
		_, err = fit.EtcdV3Client.Put(context.Background(), a.remoteKey, "{}", clientv3.WithLease(0))
		if err != nil {
			return fmt.Errorf("etcd put failed: %v", err)
		}
		time.Sleep(time.Second)
		err = a.load()
		if err != nil {
			flog.Error(fmt.Sprintf("%s 配置更新失败", a.name), zap.Error(err))
		}
		return nil
	}

	config := make(map[string]interface{})
	if err = json.Unmarshal(resp.Kvs[0].Value, &config); err != nil {
		return fmt.Errorf("config unmarshal failed: %v", err)
	}

	err = viper.MergeConfigMap(config)
	if err != nil {
		return err
	}

	if a.onLoad != nil {
		if err = a.onLoad(config); err != nil {
			return err
		}
	}

	return nil
}

func (a *Options) listen() {
	watchChan := fit.EtcdV3Client.Watch(context.Background(), a.remoteKey)
	for watchResp := range watchChan {
		for _, event := range watchResp.Events {
			if event.Type == clientv3.EventTypePut || event.Type == clientv3.EventTypeDelete {
				flog.Info(fmt.Sprintf("检测到%s 配置变更，尝试更新...", a.name), zap.String("key", string(event.Kv.Key)))
				if err := a.load(); err != nil {
					flog.Error(fmt.Sprintf("%s 配置更新失败", a.name), zap.Error(err))
				}
			}
		}
	}
}
