package mediaresourcelogic

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/source-build/go-fit/fres"
	"github.com/source-build/go-fit/frpc"
	"sourcebuild.cn/code/microservices/internal/pb/userpb"
)

func ResolveSubmissionAttachments(ctx context.Context, tenant string, user uint64, body []byte) ([]byte, error) {
	var input struct {
		Images []string `json:"images"`
		Video  string   `json:"video"`
	}
	if err := json.Unmarshal(body, &input); err != nil {
		return nil, Failure{400, "投稿附件格式无效"}
	}
	if len(input.Images) == 0 && input.Video == "" {
		return body, nil
	}
	if user == 0 || len(input.Images) > 18 || (len(input.Images) != 0 && input.Video != "") {
		return nil, Failure{400, "投稿附件无效"}
	}
	keys := input.Images
	if input.Video != "" {
		keys = []string{input.Video}
	}
	prefix := fmt.Sprintf("cloud/%d/", user)
	seen := make(map[string]bool, len(keys))
	for i, raw := range keys {
		key := strings.TrimPrefix(strings.TrimSpace(raw), prefix)
		if key == "" || len(key) > 1024 || strings.Contains(key, "://") || strings.HasPrefix(key, "/") || seen[key] {
			return nil, Failure{400, "投稿附件无效或重复"}
		}
		for _, part := range strings.Split(key, "/") {
			if part == "" || part == "." || part == ".." {
				return nil, Failure{400, "投稿附件无效"}
			}
		}
		keys[i] = key
		seen[key] = true
	}
	conn, err := frpc.NewClient("user")
	if err != nil {
		return nil, Failure{503, "云空间服务暂不可用"}
	}
	defer conn.Close()
	files, err := userpb.NewCloudFolderClient(conn).GetCloudFilesByKeys(ctx, &userpb.GetCloudFilesByKeysRequest{
		TenantId: tenant, UserId: user, StorageKeys: keys, RewriteACL: true,
	})
	if err != nil {
		return nil, Failure{503, "获取投稿附件失败"}
	}
	if files == nil || files.Code != fres.StatusOK || len(files.Files) != len(keys) {
		return nil, Failure{422, "投稿附件不存在或无权访问"}
	}
	urls := make(map[string]string, len(keys))
	for _, file := range files.Files {
		if file != nil {
			urls[file.StorageKey] = file.Url
		}
	}
	for i, key := range keys {
		if urls[key] == "" {
			return nil, Failure{422, "投稿附件不存在或无权访问"}
		}
		keys[i] = urls[key]
	}

	var payload map[string]json.RawMessage
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, Failure{400, "投稿附件格式无效"}
	}
	delete(payload, "video")
	if input.Video != "" {
		delete(payload, "images")
		payload["reprint_url"], _ = json.Marshal(keys[0])
	} else {
		payload["images"], _ = json.Marshal(keys)
	}
	return json.Marshal(payload)
}
