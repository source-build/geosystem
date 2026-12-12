package material

import (
	"errors"
	"fmt"
	"path"
	"strings"

	"github.com/source-build/go-fit/fres"
	"github.com/source-build/go-fit/frpc"
	"sourcebuild.cn/code/microservices/geo/internal/knowledgemodules"
	"sourcebuild.cn/code/microservices/internal/pb/userpb"
)

var errInvalidKnowledgeImage = errors.New("部分图片不存在、不是图片或不属于当前用户")

// publishKnowledgeModuleImages 校验并公开保存时使用的图片；持久化文件键和显示名称。
func (l *KnowledgeBaseLogic) publishKnowledgeModuleImages(tenantId string, userId uint, modules []knowledgemodules.Module) (any, error) {
	for i := range modules {
		seen := make(map[string]bool, len(modules[i].Images))
		for k, image := range modules[i].Images {
			key, ok := knowledgeImageKey(userId, image.Key)
			if !ok || seen[key] {
				return fres.ClientErrResp(fres.StatusClientErr, "模块中的图片引用无效或重复")
			}
			seen[key] = true
			modules[i].Images[k].Key = key
		}
	}
	if _, err := l.loadKnowledgeModuleImages(tenantId, userId, modules, true); err != nil {
		if errors.Is(err, errInvalidKnowledgeImage) {
			return fres.ClientErrResp(fres.StatusClientErr, err.Error())
		}
		return fres.InternalErrResp(fres.StatusInternalErr, "公开知识库模块图片失败", err)
	}
	return nil, nil
}

// loadKnowledgeModuleImages 通过用户 RPC 批量检查租户、用户和图片类型；只返回永久公共读地址。
func (l *KnowledgeBaseLogic) loadKnowledgeModuleImages(tenantId string, userId uint, modules []knowledgemodules.Module, publish bool) (map[string]string, error) {
	keys := make([]string, 0)
	requested := make(map[string]bool)
	for _, m := range modules {
		for _, image := range m.Images {
			key := image.Key
			if !requested[key] {
				requested[key] = true
				keys = append(keys, key)
			}
		}
	}
	if len(keys) == 0 {
		return nil, nil
	}
	conn, err := frpc.NewClient("user")
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	resp, err := userpb.NewCloudFolderClient(conn).GetCloudFilesByKeys(l.Ctx, &userpb.GetCloudFilesByKeysRequest{
		TenantId: tenantId, UserId: uint64(userId), StorageKeys: keys, ImagesOnly: true, RewriteACL: publish,
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.GetCode() != fres.StatusOK || !resp.GetImagesOnly() {
		return nil, errors.New("用户服务未确认图片类型校验")
	}
	urls := make(map[string]string, len(keys))
	for _, file := range resp.GetFiles() {
		if key, url := file.GetStorageKey(), file.GetUrl(); requested[key] && url != "" {
			urls[key] = url
		}
	}
	if publish && len(urls) != len(keys) {
		return nil, errInvalidKnowledgeImage
	}
	return urls, nil
}

func knowledgeImageKey(userId uint, raw string) (string, bool) {
	key := strings.TrimPrefix(raw, fmt.Sprintf("cloud/%d/", userId))
	return key, key != "" && key != "." && key != ".." && !strings.HasPrefix(key, "../") &&
		!strings.HasPrefix(key, "/") && !strings.Contains(key, "\\") && !strings.Contains(key, "://") && path.Clean(key) == key
}
