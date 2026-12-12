package lock

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
)

type DCSDistributedLock struct {
	client     *clientv3.Client
	lease      clientv3.Lease
	leaseId    clientv3.LeaseID
	ctx        context.Context
	cancelFunc context.CancelFunc

	mu       sync.Mutex
	isLocked bool
	key      string

	keepAliveCh <-chan *clientv3.LeaseKeepAliveResponse
	closeCh     chan struct{}

	lockTime    time.Time
	maxHoldTime time.Duration

	ttl        time.Duration
	retryCount int
	retryDelay time.Duration
	keyPrefix  string
}

func NewDCSLock(client *clientv3.Client) *DCSDistributedLock {
	return &DCSDistributedLock{
		client:      client,
		maxHoldTime: 30 * time.Second,
		ttl:         5 * time.Second,
		retryCount:  10,
		retryDelay:  1000 * time.Millisecond,
		keyPrefix:   "lock_",
	}
}

func (d *DCSDistributedLock) Lock(key string) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.isLocked {
		return errors.New("锁已被获取")
	}

	lockKey := d.keyPrefix + key
	for i := 0; i < d.retryCount; i++ {
		acquired, err := d.acquire(context.Background(), lockKey)
		if err != nil {
			return fmt.Errorf("try lock failed: %w", err)
		}
		if acquired {
			return nil
		}
		if i < d.retryCount-1 {
			time.Sleep(d.retryDelay)
		}
	}
	return errors.New("重试后仍无法获取锁")
}

func (d *DCSDistributedLock) TryLock(ctx context.Context, key string) (bool, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	d.mu.Lock()
	defer d.mu.Unlock()

	if d.isLocked {
		return false, errors.New("锁已被获取")
	}

	return d.acquire(ctx, d.keyPrefix+key)
}

func (d *DCSDistributedLock) acquire(ctx context.Context, key string) (bool, error) {
	if d.client == nil {
		return false, errors.New("etcd client is nil")
	}

	lease := clientv3.NewLease(d.client)
	leaseGrant, err := lease.Grant(ctx, int64(d.ttl.Seconds()))
	if err != nil {
		return false, fmt.Errorf("grant lease failed: %w", err)
	}

	kv := clientv3.NewKV(d.client)
	txnResp, err := kv.Txn(ctx).If(
		clientv3.Compare(clientv3.CreateRevision(key), "=", 0),
	).Then(
		clientv3.OpPut(key, "locked", clientv3.WithLease(leaseGrant.ID)),
	).Commit()
	if err != nil {
		d.revokeLease(lease, leaseGrant.ID)
		return false, fmt.Errorf("transaction failed: %w", err)
	}
	if !txnResp.Succeeded {
		d.revokeLease(lease, leaseGrant.ID)
		return false, nil
	}

	lockCtx, cancel := context.WithCancel(context.Background())
	keepAliveCh, err := lease.KeepAlive(lockCtx, leaseGrant.ID)
	if err != nil {
		cancel()
		d.revokeLease(lease, leaseGrant.ID)
		return false, fmt.Errorf("keep alive failed: %w", err)
	}

	d.lease = lease
	d.leaseId = leaseGrant.ID
	d.ctx = lockCtx
	d.cancelFunc = cancel
	d.keepAliveCh = keepAliveCh
	d.closeCh = make(chan struct{})
	d.key = key
	d.lockTime = time.Now()
	d.isLocked = true
	go d.keepAliveLoop(lockCtx, keepAliveCh, d.closeCh, leaseGrant.ID)
	return true, nil
}

func (d *DCSDistributedLock) keepAliveLoop(ctx context.Context, keepAliveCh <-chan *clientv3.LeaseKeepAliveResponse, closeCh <-chan struct{}, leaseID clientv3.LeaseID) {
	timeoutTicker := time.NewTicker(time.Second)
	defer timeoutTicker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-closeCh:
			return
		case keepAlive, ok := <-keepAliveCh:
			if ok && keepAlive != nil {
				continue
			}
		case <-timeoutTicker.C:
			d.mu.Lock()
			if d.isLocked && d.leaseId == leaseID && time.Since(d.lockTime) > d.maxHoldTime {
				d.releaseLocked()
			}
			d.mu.Unlock()
			continue
		}

		d.mu.Lock()
		if d.isLocked && d.leaseId == leaseID {
			d.releaseLocked()
		}
		d.mu.Unlock()
		return
	}
}

func (d *DCSDistributedLock) Unlock() error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if !d.isLocked {
		return errors.New("锁未被获取")
	}
	d.releaseLocked()
	return nil
}

func (d *DCSDistributedLock) releaseLocked() {
	lease := d.lease
	leaseID := d.leaseId
	cancel := d.cancelFunc
	closeCh := d.closeCh

	d.lease = nil
	d.leaseId = 0
	d.ctx = nil
	d.cancelFunc = nil
	d.keepAliveCh = nil
	d.closeCh = nil
	d.key = ""
	d.isLocked = false

	if cancel != nil {
		cancel()
	}
	if closeCh != nil {
		close(closeCh)
	}
	d.revokeLease(lease, leaseID)
}

func (d *DCSDistributedLock) revokeLease(lease clientv3.Lease, leaseID clientv3.LeaseID) {
	if lease == nil || leaseID == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_, _ = lease.Revoke(ctx, leaseID)
}

func (d *DCSDistributedLock) SetMaxHoldTime(maxTime time.Duration) *DCSDistributedLock {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.maxHoldTime = maxTime
	return d
}

func (d *DCSDistributedLock) WithMaxHoldTime(maxTime time.Duration) *DCSDistributedLock {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.maxHoldTime = maxTime
	return d
}

func (d *DCSDistributedLock) GetLockTime() time.Duration {
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.isLocked {
		return 0
	}
	return time.Since(d.lockTime)
}
