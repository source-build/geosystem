package casbin

import (
	"context"
	"encoding/json"
	"fmt"
	"sourcebuild.cn/code/microservices/internal/config"
	"strings"
	"sync"

	"github.com/casbin/casbin/v2/util"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	clientv3 "go.etcd.io/etcd/client/v3"
	"go.uber.org/zap"
)

type exactEntry struct {
	name   string
	method string
}

type patternEntry struct {
	name   string
	method string
	path   string
}

type resourceMappingStore struct {
	mu       sync.RWMutex
	exactMap map[string][]exactEntry
	patterns []patternEntry
}

var globalResourceStore = &resourceMappingStore{
	exactMap: make(map[string][]exactEntry),
}

func InitResourceMapping() error {
	key := config.ResourceMappingKey()

	resp, err := fit.EtcdV3Client.Get(context.Background(), key)
	if err != nil {
		return fmt.Errorf("etcd get failed: %w", err)
	}

	if len(resp.Kvs) == 0 {
		return fmt.Errorf("resource mapping not found in etcd (key: %s), please start system API service first", key)
	}

	if err := updateLocalStore(resp.Kvs[0].Value); err != nil {
		return fmt.Errorf("parse resource mapping failed: %w", err)
	}

	go watchResourceMapping(key)
	flog.Info("resource mapping sync started")

	return nil
}

func MatchResourceName(requestPath, requestMethod string) string {
	globalResourceStore.mu.RLock()
	defer globalResourceStore.mu.RUnlock()

	if entries, ok := globalResourceStore.exactMap[requestPath]; ok {
		for _, e := range entries {
			if matchMethod(requestMethod, e.method) {
				return e.name
			}
		}
	}

	var methodMatch string
	var anyMatch string
	for _, p := range globalResourceStore.patterns {
		if util.KeyMatch2(requestPath, p.path) {
			if matchMethod(requestMethod, p.method) && methodMatch == "" {
				methodMatch = p.name
			}
			if anyMatch == "" {
				anyMatch = p.name
			}
		}
	}

	if methodMatch != "" {
		return methodMatch
	}
	return anyMatch
}

func MatchResourceNameByPattern(requestPath, requestMethod string) []string {
	globalResourceStore.mu.RLock()
	defer globalResourceStore.mu.RUnlock()

	seen := make(map[string]bool)
	var names []string
	for _, p := range globalResourceStore.patterns {
		if util.KeyMatch2(requestPath, p.path) && matchMethod(requestMethod, p.method) {
			if !seen[p.name] {
				seen[p.name] = true
				names = append(names, p.name)
			}
		}
	}
	return names
}

func matchMethod(act, resourceMethod string) bool {
	if act == resourceMethod {
		return true
	}
	m := strings.TrimPrefix(resourceMethod, "(")
	m = strings.TrimSuffix(m, ")")
	for _, v := range strings.Split(m, ")|(") {
		if act == v {
			return true
		}
	}
	return false
}

func watchResourceMapping(key string) {
	watchChan := fit.EtcdV3Client.Watch(context.Background(), key)
	for watchResp := range watchChan {
		for _, event := range watchResp.Events {
			switch event.Type {
			case clientv3.EventTypePut:
				if err := updateLocalStore(event.Kv.Value); err != nil {
					flog.Error("resource mapping update failed", zap.Error(err))
					continue
				}
				flog.Info("resource mapping updated from etcd")
			case clientv3.EventTypeDelete:
				globalResourceStore.mu.Lock()
				globalResourceStore.exactMap = make(map[string][]exactEntry)
				globalResourceStore.patterns = nil
				globalResourceStore.mu.Unlock()
				flog.Warn("resource mapping key deleted from etcd")
			}
		}
	}
}

func updateLocalStore(data []byte) error {
	var list []struct {
		Name   string `json:"name"`
		Path   string `json:"path"`
		Method string `json:"method"`
	}

	if err := json.Unmarshal(data, &list); err != nil {
		return err
	}

	exactMap := make(map[string][]exactEntry, len(list))
	var patterns []patternEntry

	for _, v := range list {
		if strings.Contains(v.Path, ":") || strings.Contains(v.Path, "*") {
			patterns = append(patterns, patternEntry{
				name:   v.Name,
				method: v.Method,
				path:   v.Path,
			})
		} else {
			exactMap[v.Path] = append(exactMap[v.Path], exactEntry{
				name:   v.Name,
				method: v.Method,
			})
		}
	}

	globalResourceStore.mu.Lock()
	globalResourceStore.exactMap = exactMap
	globalResourceStore.patterns = patterns
	globalResourceStore.mu.Unlock()

	return nil
}
