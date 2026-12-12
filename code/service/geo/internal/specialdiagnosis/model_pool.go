package specialdiagnosis

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sourcebuild.cn/code/microservices/geo/models"
	"sourcebuild.cn/code/microservices/internal/dbtable"
	"strconv"
	"strings"
	"sync"
	"time"

	einomodel "github.com/cloudwego/eino/components/model"
	"github.com/redis/go-redis/v9"
	"github.com/source-build/go-fit"
	"sourcebuild.cn/code/microservices/internal/ai/model"
	"sourcebuild.cn/code/microservices/internal/cache/rediskeys"
	"sourcebuild.cn/code/microservices/internal/utils/uuidutil"
)

var errModelPoolBusy = errors.New("专项诊断模型池没有空闲并发名额")

const (
	modelSnapshotTTL = 7 * 24 * time.Hour
	modelSlotTTL     = 45 * time.Minute
)

type orderModelConfig struct {
	Provider          string          `json:"provider"`
	BaseURL           string          `json:"base_url"`
	APIKey            string          `json:"api_key"`
	Model             string          `json:"model"`
	TaskConcurrency   int             `json:"task_concurrency"`
	GlobalConcurrency int             `json:"global_concurrency"`
	MaxTokens         json.RawMessage `json:"max_tokens"`
}

func (c orderModelConfig) modelConfig() (model.ModelConfig, error) {
	maxTokens, err := strconv.Atoi(strings.Trim(string(c.MaxTokens), ` "`))
	if len(c.MaxTokens) == 0 || string(c.MaxTokens) == `""` || string(c.MaxTokens) == "null" {
		maxTokens, err = 0, nil
	}
	if err != nil || maxTokens < 0 {
		return model.ModelConfig{}, errors.New("专项诊断模型的 MaxTokens 必须为非负整数")
	}
	return model.ModelConfig{Provider: c.Provider, BaseURL: c.BaseURL, APIKey: c.APIKey, Model: c.Model, MaxTokens: maxTokens}, nil
}

func (c orderModelConfig) identity() string {
	fields := strings.Join([]string{c.Provider, strings.TrimRight(c.BaseURL, "/"), c.APIKey, c.Model}, "\x00")
	return fmt.Sprintf("%x", sha256.Sum256([]byte(fields)))
}

func loadOrderModelConfig(ctx context.Context) ([]orderModelConfig, error) {
	result, err := fit.EtcdV3Client.Get(ctx, fmt.Sprintf("/%s/config/global.json", os.Getenv("NAMESPACE")))
	if err != nil {
		return nil, err
	}
	if len(result.Kvs) == 0 {
		return nil, errors.New("读取不到 AI 配置")
	}
	var config struct {
		AI struct {
			Pool []orderModelConfig `json:"special_diagnosis_pool"`
		} `json:"ai_config"`
	}
	if err := json.Unmarshal(result.Kvs[0].Value, &config); err != nil {
		return nil, errors.New("专项诊断模型池配置格式无效")
	}
	if len(config.AI.Pool) == 0 {
		return nil, errors.New("请先配置专项诊断模型池")
	}
	seen := make(map[string]bool, len(config.AI.Pool))
	for i := range config.AI.Pool {
		item := &config.AI.Pool[i]
		item.Provider = strings.TrimSpace(item.Provider)
		item.BaseURL = strings.TrimSpace(item.BaseURL)
		item.Model = strings.TrimSpace(item.Model)
		if item.TaskConcurrency == 0 {
			item.TaskConcurrency = 1
		}
		if item.GlobalConcurrency == 0 {
			item.GlobalConcurrency = max(4, item.TaskConcurrency)
		}
		switch item.Provider {
		case "openai", "openrouter", "anthropic", "ollama":
		default:
			return nil, fmt.Errorf("专项诊断模型池第 %d 项的提供商无效", i+1)
		}
		if item.BaseURL == "" || item.Model == "" || (item.Provider != "ollama" && item.APIKey == "") {
			return nil, fmt.Errorf("请完善专项诊断模型池第 %d 项", i+1)
		}
		if item.TaskConcurrency < 1 || item.GlobalConcurrency < item.TaskConcurrency || item.GlobalConcurrency > 32 {
			return nil, fmt.Errorf("专项诊断模型池第 %d 项的并发上限无效", i+1)
		}
		if _, err := item.modelConfig(); err != nil {
			return nil, err
		}
		id := item.identity()
		if seen[id] {
			return nil, fmt.Errorf("专项诊断模型池第 %d 项与已有模型重复", i+1)
		}
		seen[id] = true
	}
	return config.AI.Pool, nil
}

func CheckOrderModelConfig(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	_, err := loadOrderModelConfig(ctx)
	return err
}

type orderModels struct {
	mu     sync.Mutex
	active map[string]*orderModelPool
}

type orderModelPool struct {
	models []orderModel
	taskID uint
	run    uint
	next   int
}

type orderModel struct {
	client einomodel.ToolCallingChatModel
	config orderModelConfig
}

type modelReservation struct {
	orderModel
	keys  []string
	token string
}

func modelRedisPrefix() string {
	return rediskeys.Namespace + ":{SPECIAL_DIAGNOSIS_MODELS}:"
}

func orderModelKey(taskID, run uint) string {
	return fmt.Sprintf("%sorder:%d:%d", modelRedisPrefix(), taskID, run)
}

func orderSnapshot(ctx context.Context, key string) ([]orderModelConfig, error) {
	cacheKey := key + ":config"
	payload, err := fit.RDB.GetEx(ctx, cacheKey, modelSnapshotTTL).Bytes()
	if errors.Is(err, redis.Nil) {
		config, err := loadOrderModelConfig(ctx)
		if err != nil {
			return nil, err
		}
		payload, err = json.Marshal(config)
		if err != nil {
			return nil, err
		}
		stored, err := fit.RDB.SetNX(ctx, cacheKey, payload, modelSnapshotTTL).Result()
		if err != nil {
			return nil, err
		}
		if !stored {
			payload, err = fit.RDB.GetEx(ctx, cacheKey, modelSnapshotTTL).Bytes()
			if err != nil {
				return nil, err
			}
		}
	} else if err != nil {
		return nil, err
	}
	var config []orderModelConfig
	if err := json.Unmarshal(payload, &config); err != nil {
		return nil, err
	}
	return config, nil
}

func (m *orderModels) pickOrderModels(ctx context.Context, key string, taskID, run uint) (*orderModelPool, int, error) {
	m.mu.Lock()
	pool := m.active[key]
	m.mu.Unlock()
	if pool == nil {
		config, err := orderSnapshot(ctx, key)
		if err != nil {
			return nil, 0, err
		}
		loaded := &orderModelPool{taskID: taskID, run: run}
		for i, item := range config {
			cfg, err := item.modelConfig()
			if err != nil {
				return nil, 0, err
			}
			client, err := model.NewModelFromConfig(cfg)
			if err != nil {
				return nil, 0, fmt.Errorf("初始化专项诊断模型池第 %d 项失败", i+1)
			}
			loaded.models = append(loaded.models, orderModel{client: client, config: item})
		}
		if len(loaded.models) == 0 {
			return nil, 0, errors.New("专项诊断模型池为空")
		}
		m.mu.Lock()
		pool = m.active[key]
		if pool == nil {
			pool = loaded
			m.active[key] = pool
		}
		m.mu.Unlock()
	}
	m.mu.Lock()
	start := pool.next
	pool.next = (start + 1) % len(pool.models)
	m.mu.Unlock()
	return pool, start, nil
}

var reserveModelSlot = redis.NewScript(`
local now = redis.call('TIME')
local ms = now[1] * 1000 + math.floor(now[2] / 1000)
for i = 1, 2 do
  redis.call('ZREMRANGEBYSCORE', KEYS[i], '-inf', ms)
  if redis.call('ZCARD', KEYS[i]) >= tonumber(ARGV[i]) then return 0 end
end
for i = 1, 2 do
  redis.call('ZADD', KEYS[i], ms + tonumber(ARGV[3]), ARGV[4])
  redis.call('PEXPIRE', KEYS[i], ARGV[3])
end
return 1
`)

var releaseModelSlot = redis.NewScript(`
redis.call('ZREM', KEYS[1], ARGV[1])
redis.call('ZREM', KEYS[2], ARGV[1])
return 1
`)

func (m *orderModels) reserve(ctx context.Context, taskID, run uint) (*modelReservation, error) {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	key := orderModelKey(taskID, run)
	pool, start, err := m.pickOrderModels(ctx, key, taskID, run)
	if err != nil {
		return nil, err
	}
	for i := range pool.models {
		item := pool.models[(start+i)%len(pool.models)]
		identity := item.config.identity()
		keys := []string{key + ":slots:" + identity, modelRedisPrefix() + "global:" + identity}
		token := uuidutil.GenerateShort22()
		ok, err := reserveModelSlot.Run(ctx, fit.RDB, keys, item.config.TaskConcurrency, item.config.GlobalConcurrency, modelSlotTTL.Milliseconds(), token).Int()
		if err != nil {
			return nil, err
		}
		if ok == 1 {
			return &modelReservation{orderModel: item, keys: keys, token: token}, nil
		}
	}
	return nil, errModelPoolBusy
}

func (r *modelReservation) release(ctx context.Context) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	logWorkError(ctx, releaseModelSlot.Run(ctx, fit.RDB, r.keys, r.token).Err())
}

func (w *Worker) pendingModelTasks(ctx context.Context) ([]uint, error) {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	var ids []uint
	err := w.DB.WithContext(ctx).Raw(`SELECT DISTINCT w.task_id
		FROM ` + dbtable.Postgres(models.SpecialDiagnosisWord{}.TableName()) + ` w JOIN ` + dbtable.Postgres(models.SpecialDiagnosisTask{}.TableName()) + ` t ON t.id = w.task_id
		WHERE t.deleted_at IS NULL AND t.funding_status = 'active' AND w.deleted_at IS NULL
		AND (w.status = 'pending' OR (w.status = 'collecting' AND EXISTS (
			SELECT 1 FROM ` + dbtable.Postgres(models.SpecialDiagnosisCapture{}.TableName()) + ` c WHERE c.word_id = w.id
				AND c.deleted_at IS NULL AND c.status = 'done' AND c.analysis IS NULL AND c.analysis_attempts < 3
		))) ORDER BY w.task_id`).Scan(&ids).Error
	return ids, err
}

func (w *Worker) releaseFinishedModelPool(ctx context.Context, taskID uint) {
	m := w.modelPools
	m.mu.Lock()
	keys := make(map[string]uint)
	for key, pool := range m.active {
		if pool.taskID == taskID {
			keys[key] = pool.run
		}
	}
	m.mu.Unlock()
	if len(keys) == 0 {
		return
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	var task struct {
		ID           uint
		ModelPoolRun uint
		Finished     bool
	}
	err := w.DB.WithContext(ctx).Raw(`SELECT t.id, t.model_pool_run,
		t.deleted_at IS NOT NULL OR NOT EXISTS (
			SELECT 1 FROM `+dbtable.Postgres(models.SpecialDiagnosisWord{}.TableName())+` w WHERE w.task_id = t.id AND w.deleted_at IS NULL
				AND w.status NOT IN ('done', 'failed', 'closed')
		) AS finished FROM `+dbtable.Postgres(models.SpecialDiagnosisTask{}.TableName())+` t WHERE t.id = ?`, taskID).Scan(&task).Error
	if err != nil {
		logWorkError(ctx, err)
		return
	}
	for key, run := range keys {
		if task.ID != 0 && (run > task.ModelPoolRun || (run == task.ModelPoolRun && !task.Finished)) {
			continue
		}
		m.mu.Lock()
		delete(m.active, key)
		m.mu.Unlock()
		logWorkError(ctx, fit.RDB.Del(ctx, key+":config").Err())
	}
}

func (w *Worker) releaseFinishedModelPools(ctx context.Context) {
	m := w.modelPools
	m.mu.Lock()
	taskIDs := make(map[uint]struct{})
	for _, pool := range m.active {
		taskIDs[pool.taskID] = struct{}{}
	}
	m.mu.Unlock()
	for taskID := range taskIDs {
		w.releaseFinishedModelPool(ctx, taskID)
	}
}
