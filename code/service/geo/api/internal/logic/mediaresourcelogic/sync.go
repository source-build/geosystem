package mediaresourcelogic

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/source-build/go-fit/flog"
	clientv3 "go.etcd.io/etcd/client/v3"
	"go.uber.org/zap"
	"sourcebuild.cn/code/microservices/internal/mediaresources"
)

func StartOrderSync(kv clientv3.KV) func() {
	store := etcdPlatformStore{kv: kv, prefix: mediaresources.PlatformPrefix()}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for {
			if err := store.syncOrders(ctx); err != nil && ctx.Err() == nil {
				flog.Warn("媒体资源订单同步失败", zap.Error(err))
			}
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
	return func() {
		cancel()
		<-done
	}
}

func (p etcdPlatformStore) syncOrders(ctx context.Context) error {
	token, err := p.Token(ctx)
	if err != nil || token == "" {
		return err
	}
	queryCtx, stop := context.WithTimeout(ctx, 5*time.Second)
	result, err := p.kv.Get(queryCtx, p.prefix+"/media-resources/orders/", clientv3.WithPrefix())
	stop()
	if err != nil {
		return err
	}
	for _, entry := range result.Kvs {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		key := string(entry.Key)
		slash := strings.LastIndexByte(key, '/')
		id := key[slash+1:]
		if _, err := uuid.Parse(id); err != nil {
			continue
		}
		row := decodeOrderRow(id, entry.Value)
		if row.Status == 6 || row.Status == 7 || row.Status == 8 {
			continue
		}
		requestCtx, stop := context.WithTimeout(ctx, 10*time.Second)
		payload, err := mediaresources.Request(requestCtx, mediaresources.DefaultClient, token, http.MethodGet, "/orders/"+id, "", "", nil)
		stop()
		if err != nil {
			continue
		}
		row, err = applyOrderStatus(row, payload)
		if err != nil {
			continue
		}
		data, err := json.Marshal(row)
		if err != nil || string(data) == string(entry.Value) {
			continue
		}
		writeCtx, stop := context.WithTimeout(ctx, 4*time.Second)
		_, err = p.kv.Txn(writeCtx).If(clientv3.Compare(clientv3.ModRevision(key), "=", entry.ModRevision)).
			Then(clientv3.OpPut(key, string(data))).Commit()
		stop()
		if err != nil {
			return err
		}
	}
	return nil
}
