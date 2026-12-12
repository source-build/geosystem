package logic

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/source-build/go-fit/fres"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
	"google.golang.org/grpc"
	"sourcebuild.cn/code/microservices/geo/models"
	"sourcebuild.cn/code/microservices/internal/pb/userpb"
)

type articleIllustration struct {
	Name string // 用户另选图库里的图片名称。
	URL  string // 图片的公共读地址。
}

// loadCreationKnowledgeSnapshot 仅解析已选模块的图片引用，并按原任务归属读公共地址。
func loadCreationKnowledgeSnapshot(ctx context.Context, conn grpc.ClientConnInterface, task models.CreationTask) (*models.CreationKnowledgeSnapshot, error) {
	if task.KnowledgeSnapshot == nil {
		return nil, fmt.Errorf("创作任务缺少知识库素材快照")
	}
	var snapshot models.CreationKnowledgeSnapshot
	if err := json.Unmarshal([]byte(*task.KnowledgeSnapshot), &snapshot); err != nil {
		return nil, fmt.Errorf("解析知识库素材快照：%w", err)
	}
	if len(snapshot.Modules) == 0 {
		return nil, fmt.Errorf("所选知识库模块为空")
	}
	var keys []string
	seen := make(map[string]bool)
	for i := range snapshot.Modules {
		for j := range snapshot.Modules[i].Images {
			image := &snapshot.Modules[i].Images[j]
			image.URL = "" // 只采用用户服务重新校验的公开地址，不信任历史快照中的 URL。
			if image.Key != "" && !seen[image.Key] {
				seen[image.Key] = true
				keys = append(keys, image.Key)
			}
		}
	}
	if len(keys) == 0 {
		return &snapshot, nil
	}
	resp, err := userpb.NewCloudFolderClient(conn).GetCloudFilesByKeys(ctx, &userpb.GetCloudFilesByKeysRequest{
		TenantId: task.TenantID, UserId: uint64(task.UserID), StorageKeys: keys, ImagesOnly: true,
	})
	if err != nil {
		return nil, fmt.Errorf("读取知识库公开图片：%w", err)
	}
	if resp == nil || resp.GetCode() != fres.StatusOK || !resp.GetImagesOnly() {
		return nil, fmt.Errorf("用户服务未确认知识库图片类型与归属")
	}
	urls := make(map[string]string)
	for _, file := range resp.GetFiles() {
		if seen[file.GetStorageKey()] {
			urls[file.GetStorageKey()] = publicCreationImageURL(file.GetUrl())
		}
	}
	for i := range snapshot.Modules {
		for j := range snapshot.Modules[i].Images {
			image := &snapshot.Modules[i].Images[j]
			// 删除或不再公开的图片没有返回地址；不让 AI 猜测地址，也不丢掉模块正文。
			image.URL = urls[image.Key]
		}
	}
	return &snapshot, nil
}

func articleIllustrationOptions(items []*userpb.CloudImageItem) []articleIllustration {
	options := make([]articleIllustration, 0, len(items))
	seen := make(map[string]bool)
	for _, item := range items {
		address := publicCreationImageURL(item.GetPresignedUrl()) // 现有图库 RPC 此字段返回公共读地址。
		if address == "" || seen[address] {
			continue
		}
		seen[address] = true
		name := strings.Join(strings.Fields(item.GetFileName()), " ")
		if name == "" {
			name = "文章插图"
		}
		options = append(options, articleIllustration{Name: name, URL: address})
	}
	return options
}

func publicCreationImageURL(raw string) string {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.User != nil || parsed.Hostname() == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return ""
	}
	return parsed.String()
}

// articleIllustrationPrompt 单独追加用户另选的文章插图；不混入知识库资料，不指定位置或强制用完。
func articleIllustrationPrompt(options []articleIllustration) string {
	if len(options) == 0 {
		return ""
	}
	var prompt strings.Builder
	prompt.WriteString("## 文章配图\n以下是用户另选的图库插图，与知识库模块图片分开，不作为企业事实。按正文内容自行选择图片和插入位置，不必用完。直接在正文中用 Markdown 引用下列原始地址，不使用配图占位符，不自行寻找或编造地址。")
	for _, option := range options {
		fmt.Fprintf(&prompt, "\n- 名称：%s；图片地址：%s", option.Name, option.URL)
	}
	return prompt.String()
}

// usedCreationImageURLs 只登记正文中 AI 实际使用的候选图片，不替换、补插或改写正文。
func usedCreationImageURLs(content string, snapshot *models.CreationKnowledgeSnapshot, illustrations []articleIllustration) []string {
	urls := make([]string, 0)
	available := make(map[string]bool)
	if snapshot != nil {
		for _, module := range snapshot.Modules {
			for _, image := range module.Images {
				if image.URL != "" {
					available[image.URL] = true
				}
			}
		}
	}
	for _, illustration := range illustrations {
		available[illustration.URL] = true
	}
	if len(available) == 0 {
		return urls
	}
	doc := goldmark.DefaultParser().Parse(text.NewReader([]byte(content)))
	_ = ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if image, ok := node.(*ast.Image); entering && ok {
			address := publicCreationImageURL(string(image.Destination))
			if available[address] {
				urls = append(urls, address)
				delete(available, address)
			}
		}
		return ast.WalkContinue, nil
	})
	return urls
}
