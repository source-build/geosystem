// etcdconfig 首次部署时向 etcd 与 Redis 写入基础配置。
//
// 使用步骤：先填写本文件顶部「部署配置」中的地址与命名空间，再在仓库根目录执行：
//
//	(cd code && go run ./database/init/etcdconfig)
//
// 写入内容：
//   - /<NAMESPACE>/config/global.json：全局配置空模板（storage.s3 等需自行补齐）
//   - /<NAMESPACE>/config/prompts：诊断与创作的默认提示词模板，并缓存到 Redis
//     的 <NAMESPACE 大写>:REMOTE_CONFIG:PROMPTS 哈希（geo 服务实际读取的位置）
//
// 只创建缺失的键，不会覆盖已有配置；重复执行是安全的。
package main

import (
	"bufio"
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
)

// ===================== 部署配置：执行脚本前先填写 =====================

// etcdEndpoints 是 etcd 客户端地址，多个用英文逗号分隔，如 "127.0.0.1:2379"。
const etcdEndpoints = ""

// namespace 是命名空间，必须与各服务 .env 中的 NAMESPACE 一致，如 "sourcebuild"。
const namespace = "sourcebuild"

// redisAddr 是 Redis 地址（host:port），用于写入提示词缓存；无密码时 redisPassword 留空。
const (
	redisAddr     = ""
	redisUsername = ""
	redisPassword = ""
)

// redisDB 是 Redis 库号，与服务 YAML 中 redis.db 一致，默认 0。
const redisDB = 0

// operationTimeout 是连接与写入的超时时间。
const operationTimeout = 10 * time.Second

// =====================================================================

//go:embed prompts.json
var promptFiles embed.FS

// globalConfigTemplate 与 README「etcd 配置键与数据结构」中的字段保持一致，值均为空。
const globalConfigTemplate = `{
  "ai_config": {
    "master":    { "provider": "", "model": "", "base_url": "", "api_key": "", "max_tokens": "" },
    "secondary": { "provider": "", "model": "", "base_url": "", "api_key": "", "max_tokens": "" },
    "pool": [
      { "name": "", "provider": "", "model": "", "base_url": "", "api_key": "", "max_tokens": "" }
    ],
    "special_diagnosis_pool": [
      { "name": "", "provider": "", "model": "", "base_url": "", "api_key": "", "max_tokens": "",
        "task_concurrency": 0, "global_concurrency": 0 }
    ]
  },
  "captcha": {
    "login": {
      "enabled": false,
      "background_image_url": "",
      "challenge_expire_seconds": 0,
      "init_interval_seconds": 0,
      "init_max_count": 0,
      "init_window_seconds": 0,
      "max_verify_attempts": 0,
      "offset_tolerance": 0,
      "token_expire_seconds": 0
    }
  },
  "customer-service": { "link": "" },
  "examine": { "alipay_mp": { "is": false }, "wx_mp": { "is": false } },
  "idAuth": { "use": "", "platforms": { "aliyunmarket": { "apiurl": "", "appcode": "" } } },
  "ip-limit": { "sms-verify-code-max-send-count": 0 },
  "jaeger": { "allowed_user_ids": [] },
  "otel": {
    "enabled": false,
    "exporter": "otlp",
    "otlp": { "endpoint": "" },
    "sample_ratio": 0.1,
    "mysql_enabled": false,
    "redis_enabled": false,
    "ui_url": ""
  },
  "pricing": {
    "ai_diagnose_task_price": 0,
    "ai_diagnose_task_optimize_price": 0,
    "seo_diagnose_task_price": 0,
    "special_diagnose_task_price": 0,
    "ai_distillation_extension_price": 0,
    "ai_creation_base_price": 0,
    "ai_creation_per_article_price": 0,
    "site_build_base_price": 0,
    "site_build_free_pages": 0,
    "site_build_extra_page_price": 0,
    "site_refinement_page_price": 0
  },
  "sms": {
    "use": "",
    "multi": false,
    "platforms": {
      "smsbao": { "url": "", "user": "", "apikey": "", "sign": "" },
      "submail": { "appid": "", "appkey": "" }
    }
  },
  "storage": {
    "use": "",
    "s3": { "endpoint": "", "access_key_id": "", "access_key_secret": "", "bucket": "", "region": "", "url": "" }
  }
}`

func main() {
	if missing := missingDeployConfig(); len(missing) > 0 {
		fmt.Fprintln(os.Stderr, "请先填写 main.go 顶部的部署配置，缺少以下项：")
		for _, item := range missing {
			fmt.Fprintf(os.Stderr, "  - %s\n", item)
		}
		fmt.Fprintln(os.Stderr, "填写完成后再执行本脚本。")
		os.Exit(2)
	}
	ns := namespace

	// 写入前自检模板是合法 JSON，避免把损坏内容写进 etcd。
	var sanity map[string]any
	if err := json.Unmarshal([]byte(globalConfigTemplate), &sanity); err != nil {
		fmt.Fprintf(os.Stderr, "内置全局配置模板不是合法 JSON：%v\n", err)
		os.Exit(1)
	}
	promptsRaw, err := promptFiles.ReadFile("prompts.json")
	if err != nil {
		fmt.Fprintf(os.Stderr, "读取内置提示词模板失败：%v\n", err)
		os.Exit(1)
	}
	var prompts map[string]string
	if err = json.Unmarshal(promptsRaw, &prompts); err != nil || len(prompts) == 0 {
		fmt.Fprintf(os.Stderr, "内置提示词模板不是合法 JSON 或为空：%v\n", err)
		os.Exit(1)
	}

	addresses := make([]string, 0, 4)
	for _, item := range strings.Split(etcdEndpoints, ",") {
		if address := strings.TrimSpace(item); address != "" {
			addresses = append(addresses, address)
		}
	}

	client, err := clientv3.New(clientv3.Config{
		Endpoints:   addresses,
		DialTimeout: operationTimeout,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "创建 etcd 客户端失败：%v\n", err)
		os.Exit(1)
	}
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), operationTimeout)
	defer cancel()

	if done := putIfMissing(ctx, client, fmt.Sprintf("/%s/config/global.json", ns), globalConfigTemplate); done {
		fmt.Printf("已创建 /%s/config/global.json（空模板）。storage.s3 需在启动服务前填写，否则 system、user、sitebuilder、sitehost 会启动失败；ai_config、sms 等其余字段按实际环境补齐。\n", ns)
	} else {
		fmt.Printf("键 /%s/config/global.json 已存在，未修改。\n", ns)
	}

	promptKey := fmt.Sprintf("/%s/config/prompts", ns)
	if done := putIfMissing(ctx, client, promptKey, string(promptsRaw)); done {
		fmt.Printf("已创建 %s（默认提示词模板，共 %d 个）。\n", promptKey, len(prompts))
	} else {
		fmt.Printf("键 %s 已存在，未修改。\n", promptKey)
	}

	written, err := cachePrompts(redisAddr, redisUsername, redisPassword, redisDB, strings.ToUpper(ns)+":REMOTE_CONFIG:PROMPTS", prompts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "写入 Redis 提示词缓存失败：%v\n", err)
		os.Exit(1)
	}
	if written {
		fmt.Printf("已写入 Redis 提示词缓存 %s:REMOTE_CONFIG:PROMPTS（仅首次创建，不覆盖已有内容）。\n", strings.ToUpper(namespace))
	} else {
		fmt.Println("Redis 提示词缓存已存在，未修改。")
	}
}

// missingDeployConfig 汇总尚未填写的部署配置项，提示用户先填写再执行。
func missingDeployConfig() []string {
	var missing []string
	if strings.TrimSpace(etcdEndpoints) == "" {
		missing = append(missing, "etcdEndpoints：etcd 客户端地址，如 127.0.0.1:2379")
	}
	if strings.TrimSpace(namespace) == "" || strings.ContainsAny(namespace, "/ \t") {
		missing = append(missing, "namespace：命名空间，与各服务 .env 中的 NAMESPACE 一致，不能包含空格或斜杠")
	}
	if strings.TrimSpace(redisAddr) == "" {
		missing = append(missing, "redisAddr：Redis 地址，用于写入提示词缓存，如 127.0.0.1:6379")
	}
	return missing
}

// putIfMissing 只在键不存在时写入，返回是否实际创建。
func putIfMissing(ctx context.Context, client *clientv3.Client, key, value string) bool {
	existing, err := client.Get(ctx, key)
	if err != nil {
		fmt.Fprintf(os.Stderr, "读取 etcd 键 %s 失败：%v\n", key, err)
		os.Exit(1)
	}
	if existing.Count > 0 {
		return false
	}
	if _, err = client.Put(ctx, key, value); err != nil {
		fmt.Fprintf(os.Stderr, "写入 %s 失败：%v\n", key, err)
		os.Exit(1)
	}
	return true
}

// cachePrompts 用极简 RESP 协议把提示词写入 Redis 哈希；哈希已存在时跳过。
func cachePrompts(addr, username, password string, db int, key string, prompts map[string]string) (bool, error) {
	conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return false, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
	reader := bufio.NewReader(conn)

	if password != "" {
		if username != "" {
			if _, err = redisCommand(conn, reader, "AUTH", username, password); err != nil {
				return false, err
			}
		} else if _, err = redisCommand(conn, reader, "AUTH", password); err != nil {
			return false, err
		}
	}
	if db != 0 {
		if _, err = redisCommand(conn, reader, "SELECT", strconv.Itoa(db)); err != nil {
			return false, err
		}
	}

	count, err := redisCommand(conn, reader, "EXISTS", key)
	if err != nil {
		return false, err
	}
	if existed, ok := count.(int64); ok && existed != 0 {
		return false, nil // 哈希已存在，不覆盖用户维护的提示词。
	}

	args := make([]string, 0, len(prompts)*2+2)
	args = append(args, "HSET", key)
	for field, value := range prompts {
		args = append(args, field, value)
	}
	if _, err = redisCommand(conn, reader, args...); err != nil {
		return false, err
	}
	return true, nil
}

// redisCommand 发送 RESP 命令并返回简单回复、整数或单行状态。
func redisCommand(conn net.Conn, reader *bufio.Reader, args ...string) (any, error) {
	var request strings.Builder
	fmt.Fprintf(&request, "*%d\r\n", len(args))
	for _, arg := range args {
		fmt.Fprintf(&request, "$%d\r\n%s\r\n", len(arg), arg)
	}
	if _, err := conn.Write([]byte(request.String())); err != nil {
		return nil, err
	}

	line, err := reader.ReadString('\n')
	if err != nil {
		return nil, err
	}
	line = strings.TrimRight(line, "\r\n")
	switch line[0] {
	case '+':
		return line[1:], nil
	case '-':
		return nil, fmt.Errorf("%s", line[1:])
	case ':':
		return strconv.ParseInt(line[1:], 10, 64)
	default:
		return nil, fmt.Errorf("意外的 Redis 回复：%q", line)
	}
}
