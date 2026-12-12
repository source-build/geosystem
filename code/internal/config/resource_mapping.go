package config

import "os"

// ResourceMappingKey 返回基础版的资源映射键。
func ResourceMappingKey() string {
	return "/" + os.Getenv("NAMESPACE") + "/sourcebuild-geo/resource_mapping"
}
