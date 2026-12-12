package mediaresourcelogic

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
	"sourcebuild.cn/code/microservices/internal/mediaresources"
)

type PlatformStore interface {
	Token(context.Context) (string, error)
	OwnsOrder(context.Context, string, string) (bool, error)
	RecordOrder(context.Context, string, OrderRow, OrderSnapshot) error
	OrderSnapshot(context.Context, string, string) (OrderSnapshot, error)
	OrderRows(context.Context, string) ([]OrderRow, error)
	OrderRow(context.Context, string, string) (OrderRow, error)
	UpdateOrderStatus(context.Context, string, string, json.RawMessage) (OrderRow, error)
}

type etcdPlatformStore struct {
	kv     clientv3.KV
	prefix string
}

func NewPlatformStore(kv clientv3.KV) PlatformStore {
	return etcdPlatformStore{kv: kv, prefix: mediaresources.PlatformPrefix()}
}

func (p etcdPlatformStore) Token(ctx context.Context) (string, error) {
	return mediaresources.Token(ctx, p.kv)
}

func (p etcdPlatformStore) OwnsOrder(ctx context.Context, tenant, order string) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	result, err := p.kv.Get(ctx, p.orderKey(tenant, order), clientv3.WithCountOnly())
	return err == nil && result.Count > 0, err
}

func (p etcdPlatformStore) RecordOrder(ctx context.Context, tenant string, order OrderRow, snapshot OrderSnapshot) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 4*time.Second)
	defer cancel()
	data, err := json.Marshal(order)
	if err != nil {
		return err
	}
	snapshotData, err := json.Marshal(snapshot)
	if err != nil {
		return err
	}
	key := p.orderKey(tenant, order.ID)
	snapshotKey := p.snapshotKey(tenant, order.ID)
	_, err = p.kv.Txn(ctx).If(clientv3.Compare(clientv3.Version(key), "=", 0)).
		Then(clientv3.OpPut(key, string(data)), clientv3.OpPut(snapshotKey, string(snapshotData))).
		Commit()
	return err
}

func (p etcdPlatformStore) orderKey(tenant, order string) string {
	digest := sha256.Sum256([]byte(tenant))
	return p.prefix + "/media-resources/orders/" + hex.EncodeToString(digest[:]) + "/" + order
}

func (p etcdPlatformStore) snapshotKey(tenant, order string) string {
	digest := sha256.Sum256([]byte(tenant))
	return p.prefix + "/media-resources/order-snapshots/" + hex.EncodeToString(digest[:]) + "/" + order
}

func (p etcdPlatformStore) OrderSnapshot(ctx context.Context, tenant, id string) (OrderSnapshot, error) {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	var snapshot OrderSnapshot
	result, err := p.kv.Get(ctx, p.snapshotKey(tenant, id))
	if err != nil || len(result.Kvs) == 0 {
		return snapshot, err
	}
	err = json.Unmarshal(result.Kvs[0].Value, &snapshot)
	return snapshot, err
}

func (p etcdPlatformStore) OrderRows(ctx context.Context, tenant string) ([]OrderRow, error) {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	prefix := p.orderKey(tenant, "")
	result, err := p.kv.Get(ctx, prefix, clientv3.WithPrefix())
	if err != nil {
		return nil, err
	}
	rows := make([]OrderRow, 0, len(result.Kvs))
	for _, entry := range result.Kvs {
		row := decodeOrderRow(strings.TrimPrefix(string(entry.Key), prefix), entry.Value)
		rows = append(rows, row)
	}
	return rows, nil
}

func (p etcdPlatformStore) OrderRow(ctx context.Context, tenant, id string) (OrderRow, error) {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	result, err := p.kv.Get(ctx, p.orderKey(tenant, id))
	if err != nil || len(result.Kvs) == 0 {
		return OrderRow{}, err
	}
	return decodeOrderRow(id, result.Kvs[0].Value), nil
}

func decodeOrderRow(id string, data []byte) OrderRow {
	var row OrderRow
	_ = json.Unmarshal(data, &row)
	row.ID, row.OrderNo = id, id
	return row
}

func (p etcdPlatformStore) UpdateOrderStatus(ctx context.Context, tenant, id string, payload json.RawMessage) (OrderRow, error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 4*time.Second)
	defer cancel()
	key := p.orderKey(tenant, id)
	for {
		result, err := p.kv.Get(ctx, key)
		if err != nil {
			return OrderRow{}, err
		}
		if len(result.Kvs) == 0 {
			return OrderRow{}, Failure{404, "订单不存在"}
		}
		entry := result.Kvs[0]
		row := decodeOrderRow(id, entry.Value)
		if row.Status == 6 || row.Status == 7 || row.Status == 8 {
			return row, nil
		}
		row, err = applyOrderStatus(row, payload)
		if err != nil {
			return OrderRow{}, err
		}
		data, err := json.Marshal(row)
		if err != nil {
			return OrderRow{}, err
		}
		updated, err := p.kv.Txn(ctx).If(clientv3.Compare(clientv3.ModRevision(key), "=", entry.ModRevision)).
			Then(clientv3.OpPut(key, string(data))).Commit()
		if err != nil {
			return OrderRow{}, err
		}
		if updated.Succeeded {
			return row, nil
		}
	}
}
