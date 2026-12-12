package logic

import (
	"context"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"github.com/spf13/viper"
	"go.etcd.io/etcd/api/v3/mvccpb"
	clientv3 "go.etcd.io/etcd/client/v3"
	"go.uber.org/zap"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
	"sourcebuild.cn/code/microservices/system/api/internal/types"
)

type EtcdKVLogic struct {
	Svc *svc.ServiceContext
	Ctx context.Context
}

// ListEtcdKV 查询etcd键值列表
func (l *EtcdKVLogic) ListEtcdKV(req types.EtcdKVListRequest) (any, error) {
	if resp, err := l.verifySecondaryPassword(req.SecondaryPassword); err != nil {
		return resp, err
	}
	if req.LastKey != "" && !strings.HasPrefix(req.LastKey, req.Prefix) {
		return fres.ClientErrResp(fres.StatusClientErr, "last_key不属于当前prefix")
	}

	key := req.Prefix
	opts := []clientv3.OpOption{clientv3.WithLimit(req.Limit)}
	if req.LastKey == "" {
		opts = append(opts, clientv3.WithPrefix())
	} else {
		key = req.LastKey + "\x00"
		opts = append(opts, clientv3.WithRange(clientv3.GetPrefixRangeEnd(req.Prefix)))
	}

	response, err := l.Svc.Etcd.Get(l.Ctx, key, opts...)
	if err != nil {
		flog.Error("查询etcd键值列表失败", zap.String("prefix", req.Prefix), zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败")
	}

	rows := make([]map[string]interface{}, 0, len(response.Kvs))
	for _, kv := range response.Kvs {
		rows = append(rows, etcdKVSummary(kv))
	}

	var nextKey string
	if response.More && len(response.Kvs) > 0 {
		nextKey = string(response.Kvs[len(response.Kvs)-1].Key)
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "查询成功",
		Result: fit.H{
			"rows":           rows,
			"next_key":       nextKey,
			"revision":       response.Header.Revision,
			"has_more":       response.More,
			"current_prefix": req.Prefix,
		},
	}, nil
}

// GetEtcdKV 查询etcd键值详情
func (l *EtcdKVLogic) GetEtcdKV(req types.EtcdKVDetailRequest) (any, error) {
	if resp, err := l.verifySecondaryPassword(req.SecondaryPassword); err != nil {
		return resp, err
	}

	kv, revision, resp, err := l.getEtcdKV(req.Key)
	if err != nil {
		return resp, err
	}

	leaseTTL, leaseGrantedTTL, resp, err := l.getEtcdLeaseTTL(kv.Lease)
	if err != nil {
		return resp, err
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: etcdKVDetail(kv, revision, leaseTTL, leaseGrantedTTL),
	}, nil
}

// CreateEtcdKV 创建etcd键值
func (l *EtcdKVLogic) CreateEtcdKV(req types.CreateEtcdKVRequest) (any, error) {
	if resp, err := l.verifySecondaryPassword(req.SecondaryPassword); err != nil {
		return resp, err
	}
	if req.LeaseID < 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "lease_id不能小于0")
	}

	putOptions := etcdKVPutOptions(req.LeaseID)
	response, err := l.Svc.Etcd.Txn(l.Ctx).
		If(clientv3.Compare(clientv3.Version(req.Key), "=", 0)).
		Then(clientv3.OpPut(req.Key, req.Value, putOptions...)).
		Commit()
	if err != nil {
		flog.Error("创建etcd键值失败", zap.String("key", req.Key), zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "创建失败")
	}
	if !response.Succeeded {
		return fres.ClientErrResp(fres.StatusClientErr, "键已存在")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "创建成功",
		Result: fit.H{
			"key":          req.Key,
			"mod_revision": response.Header.Revision,
		},
	}, nil
}

// UpdateEtcdKV 更新etcd键值
func (l *EtcdKVLogic) UpdateEtcdKV(req types.UpdateEtcdKVRequest) (any, error) {
	if resp, err := l.verifySecondaryPassword(req.SecondaryPassword); err != nil {
		return resp, err
	}

	kv, _, resp, err := l.getEtcdKV(req.Key)
	if err != nil {
		return resp, err
	}

	leaseID := kv.Lease

	response, err := l.Svc.Etcd.Txn(l.Ctx).
		If(clientv3.Compare(clientv3.ModRevision(req.Key), "=", req.ModRevision)).
		Then(clientv3.OpPut(req.Key, req.Value, etcdKVPutOptions(leaseID)...)).
		Commit()
	if err != nil {
		flog.Error("更新etcd键值失败", zap.String("key", req.Key), zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "更新失败")
	}
	if !response.Succeeded {
		return fres.ClientErrResp(fres.StatusClientErr, "数据已变更，请刷新后重试")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "更新成功",
		Result: fit.H{
			"key":          req.Key,
			"mod_revision": response.Header.Revision,
			"lease_id":     leaseID,
		},
	}, nil
}

// DeleteEtcdKV 删除etcd键值
func (l *EtcdKVLogic) DeleteEtcdKV(req types.DeleteEtcdKVRequest) (any, error) {
	if resp, err := l.verifySecondaryPassword(req.SecondaryPassword); err != nil {
		return resp, err
	}

	if _, _, resp, err := l.getEtcdKV(req.Key); err != nil {
		return resp, err
	}

	response, err := l.Svc.Etcd.Txn(l.Ctx).
		If(clientv3.Compare(clientv3.ModRevision(req.Key), "=", req.ModRevision)).
		Then(clientv3.OpDelete(req.Key)).
		Commit()
	if err != nil {
		flog.Error("删除etcd键值失败", zap.String("key", req.Key), zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "删除失败")
	}
	if !response.Succeeded {
		return fres.ClientErrResp(fres.StatusClientErr, "数据已变更，请刷新后重试")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "删除成功",
		Result: fit.H{
			"key":      req.Key,
			"revision": response.Header.Revision,
		},
	}, nil
}

const etcdStatusTimeout = 5 * time.Second

type etcdStatusMember struct {
	endpoint         string
	memberID         uint64
	clusterID        uint64
	leaderID         uint64
	version          string
	storageVersion   string
	revision         int64
	dbSize           int64
	dbSizeInUse      int64
	dbSizeQuota      int64
	raftIndex        uint64
	raftAppliedIndex uint64
	raftTerm         uint64
	isLearner        bool
	errors           []string
}

// GetEtcdStatus 查询etcd状态
func (l *EtcdKVLogic) GetEtcdStatus(req types.EtcdStatusRequest) (any, error) {
	if resp, err := l.verifySecondaryPassword(req.SecondaryPassword); err != nil {
		return resp, err
	}

	endpoints := l.Svc.Etcd.Endpoints()
	if len(endpoints) == 0 {
		return fres.InternalErrResp(fres.StatusInternalErr, "etcd服务地址未配置")
	}

	membersByID := make(map[uint64]etcdStatusMember)
	members := make([]etcdStatusMember, 0, len(endpoints))
	failedEndpoints := make([]map[string]interface{}, 0)
	for _, endpoint := range endpoints {
		ctx, cancel := context.WithTimeout(l.Ctx, etcdStatusTimeout)
		status, err := l.Svc.Etcd.Status(ctx, endpoint)
		cancel()
		if err != nil || status.Header == nil {
			if err != nil {
				flog.Error("查询etcd节点状态失败", zap.String("endpoint", endpoint), zap.Error(err))
			} else {
				flog.Error("查询etcd节点状态失败", zap.String("endpoint", endpoint), zap.String("reason", "status header为空"))
			}
			failedEndpoints = append(failedEndpoints, map[string]interface{}{
				"endpoint": endpoint,
				"message":  "状态查询失败",
			})
			continue
		}

		memberID := status.Header.MemberId
		if _, exists := membersByID[memberID]; exists {
			continue
		}
		member := etcdStatusMember{
			endpoint:         endpoint,
			memberID:         memberID,
			clusterID:        status.Header.ClusterId,
			leaderID:         status.Leader,
			version:          status.Version,
			storageVersion:   status.StorageVersion,
			revision:         status.Header.Revision,
			dbSize:           status.DbSize,
			dbSizeInUse:      status.DbSizeInUse,
			dbSizeQuota:      status.DbSizeQuota,
			raftIndex:        status.RaftIndex,
			raftAppliedIndex: status.RaftAppliedIndex,
			raftTerm:         status.RaftTerm,
			isLearner:        status.IsLearner,
			errors:           status.Errors,
		}
		membersByID[memberID] = member
		members = append(members, member)
	}

	if len(members) == 0 {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询etcd状态失败")
	}

	versions := make(map[string]struct{})
	clusterIDs := make(map[uint64]struct{})
	leaderIDs := make(map[uint64]struct{})
	memberRows := make([]map[string]interface{}, 0, len(members))
	var totalDBSize, totalDBSizeInUse, totalDBSizeQuota int64
	var clusterDBSize, clusterDBSizeInUse int64
	representative := members[0]
	for _, member := range members {
		versions[member.version] = struct{}{}
		clusterIDs[member.clusterID] = struct{}{}
		leaderIDs[member.leaderID] = struct{}{}
		if member.memberID == member.leaderID {
			representative = member
		}

		totalDBSize += member.dbSize
		totalDBSizeInUse += member.dbSizeInUse
		totalDBSizeQuota += member.dbSizeQuota
		if member.dbSize > clusterDBSize {
			clusterDBSize = member.dbSize
		}
		if member.dbSizeInUse > clusterDBSizeInUse {
			clusterDBSizeInUse = member.dbSizeInUse
		}

		memberRows = append(memberRows, map[string]interface{}{
			"endpoint":           member.endpoint,
			"member_id":          strconv.FormatUint(member.memberID, 10),
			"cluster_id":         strconv.FormatUint(member.clusterID, 10),
			"leader_id":          strconv.FormatUint(member.leaderID, 10),
			"version":            member.version,
			"storage_version":    member.storageVersion,
			"revision":           member.revision,
			"db_size":            member.dbSize,
			"db_size_in_use":     member.dbSizeInUse,
			"db_size_quota":      member.dbSizeQuota,
			"raft_index":         member.raftIndex,
			"raft_applied_index": member.raftAppliedIndex,
			"raft_term":          member.raftTerm,
			"is_learner":         member.isLearner,
			"errors":             member.errors,
		})
	}

	versionList := etcdStatusValues(versions)
	var usedPercent float64
	if totalDBSizeQuota > 0 {
		usedPercent = float64(totalDBSizeInUse) / float64(totalDBSizeQuota) * 100
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "查询成功",
		Result: fit.H{
			"partial":                   len(failedEndpoints) > 0,
			"configured_endpoint_count": len(endpoints),
			"failed_endpoint_count":     len(failedEndpoints),
			"member_count":              len(members),
			"cluster_id":                etcdStatusID(clusterIDs),
			"leader_id":                 etcdStatusID(leaderIDs),
			"cluster_revision":          representative.revision,
			"version":                   etcdStatusValue(versionList),
			"versions":                  versionList,
			"version_consistent":        len(versionList) == 1,
			"storage_version":           representative.storageVersion,
			"physical_db_size":          totalDBSize,
			"physical_db_size_in_use":   totalDBSizeInUse,
			"physical_db_size_quota":    totalDBSizeQuota,
			"physical_db_used_percent":  usedPercent,
			"cluster_db_size":           clusterDBSize,
			"cluster_db_size_in_use":    clusterDBSizeInUse,
			"members":                   memberRows,
			"failed_endpoints":          failedEndpoints,
		},
	}, nil
}

func etcdStatusValues(values map[string]struct{}) []string {
	result := make([]string, 0, len(values))
	for value := range values {
		result = append(result, value)
	}
	sort.Strings(result)
	return result
}

func etcdStatusValue(values []string) string {
	if len(values) != 1 {
		return ""
	}
	return values[0]
}

func etcdStatusID(ids map[uint64]struct{}) string {
	if len(ids) != 1 {
		return ""
	}
	for id := range ids {
		return strconv.FormatUint(id, 10)
	}
	return ""
}

func (l *EtcdKVLogic) verifySecondaryPassword(password string) (any, error) {
	if l.Svc == nil || l.Svc.Etcd == nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "etcd客户端未初始化")
	}

	passwordHash := strings.TrimSpace(viper.GetString("etcd.operation_password_hash"))
	if passwordHash == "" {
		return fres.InternalErrResp(fres.StatusInternalErr, "etcd二级密码未配置")
	}
	if !fit.PasswordVerify(password, passwordHash) {
		return fres.ClientErrResp(fres.StatusClientErr, "二级密码错误")
	}
	return nil, nil
}

func (l *EtcdKVLogic) getEtcdKV(key string) (*mvccpb.KeyValue, int64, any, error) {
	response, err := l.Svc.Etcd.Get(l.Ctx, key)
	if err != nil {
		flog.Error("查询etcd键值失败", zap.String("key", key), zap.Error(err))
		resp, responseErr := fres.InternalErrResp(fres.StatusInternalErr, "查询失败")
		return nil, 0, resp, responseErr
	}
	if len(response.Kvs) == 0 {
		resp, responseErr := fres.ClientErrResp(fres.StatusClientErr, "键不存在")
		return nil, 0, resp, responseErr
	}
	return response.Kvs[0], response.Header.Revision, nil, nil
}

func (l *EtcdKVLogic) getEtcdLeaseTTL(leaseID int64) (int64, int64, any, error) {
	if leaseID == 0 {
		return 0, 0, nil, nil
	}

	response, err := l.Svc.Etcd.TimeToLive(l.Ctx, clientv3.LeaseID(leaseID))
	if err != nil {
		flog.Error("查询etcd租约剩余时间失败", zap.Int64("leaseID", leaseID), zap.Error(err))
		resp, responseErr := fres.InternalErrResp(fres.StatusInternalErr, "查询租约剩余时间失败")
		return 0, 0, resp, responseErr
	}
	return response.TTL, response.GrantedTTL, nil, nil
}

func etcdKVPutOptions(leaseID int64) []clientv3.OpOption {
	if leaseID == 0 {
		return nil
	}
	return []clientv3.OpOption{clientv3.WithLease(clientv3.LeaseID(leaseID))}
}

func etcdKVSummary(kv *mvccpb.KeyValue) map[string]interface{} {
	return map[string]interface{}{
		"key":             string(kv.Key),
		"value_size":      len(kv.Value),
		"create_revision": kv.CreateRevision,
		"mod_revision":    kv.ModRevision,
		"version":         kv.Version,
		"lease_id":        kv.Lease,
	}
}

func etcdKVDetail(kv *mvccpb.KeyValue, revision, leaseTTL, leaseGrantedTTL int64) fit.H {
	return fit.H{
		"key":               string(kv.Key),
		"value":             string(kv.Value),
		"value_size":        len(kv.Value),
		"create_revision":   kv.CreateRevision,
		"mod_revision":      kv.ModRevision,
		"version":           kv.Version,
		"lease_id":          kv.Lease,
		"lease_attached":    kv.Lease != 0,
		"lease_ttl":         leaseTTL,
		"lease_granted_ttl": leaseGrantedTTL,
		"revision":          revision,
	}
}
