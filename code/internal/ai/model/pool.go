package model

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino-ext/components/model/claude"
	"github.com/cloudwego/eino-ext/components/model/ollama"
	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino-ext/components/model/openrouter"
	einoModel "github.com/cloudwego/eino/components/model"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

type ModelConfig struct {
	Provider  string `mapstructure:"provider"`
	BaseURL   string `mapstructure:"base_url"`
	APIKey    string `mapstructure:"api_key"`
	Model     string `mapstructure:"model"`
	MaxTokens int    `mapstructure:"max_tokens"`
}

func PickModelFromPool(ctx context.Context) (einoModel.ToolCallingChatModel, error) {
	var pool []ModelConfig
	if err := viper.UnmarshalKey("ai_config.pool", &pool); err != nil {
		flog.Error("[viper] unmarshal ai_config.pool failed", zap.Error(err))
	}
	if len(pool) > 0 {
		idx, err := fit.RDB.Incr(ctx, "ai_creation:model_pool:index").Result()
		if err != nil {
			flog.Error("[redis] incr model pool index failed, fallback to pool[0]", zap.Error(err))
			return NewModelFromConfig(pool[0])
		}
		picked := pool[int((idx-1)%int64(len(pool)))]
		flog.Info("[ai] pick model from pool", zap.String("provider", picked.Provider), zap.String("model", picked.Model))
		return NewModelFromConfig(picked)
	}
	if ml, err := GetSecondaryModel(); err == nil {
		flog.Info("[ai] model pool empty, fallback to secondary model")
		return ml, nil
	}
	flog.Info("[ai] secondary model unavailable, fallback to master model")
	return GetMasterModel()
}

type ModelSelection struct {
	Model     einoModel.ToolCallingChatModel
	Provider  string
	ModelName string
	MaxTokens int
}

func PickModelFromPoolWithoutThinking(ctx context.Context) (einoModel.ToolCallingChatModel, error) {
	selected, err := PickModelSelectionWithoutThinking(ctx)
	if err != nil {
		return nil, err
	}
	return selected.Model, nil
}

func PickModelSelectionWithoutThinking(ctx context.Context) (*ModelSelection, error) {
	create := func(cfg ModelConfig) (*ModelSelection, error) {
		instance, err := NewModelFromConfigWithoutThinking(cfg)
		if err != nil {
			return nil, err
		}
		return &ModelSelection{Model: instance, Provider: cfg.Provider, ModelName: cfg.Model, MaxTokens: cfg.MaxTokens}, nil
	}
	var pool []ModelConfig
	if err := viper.UnmarshalKey("ai_config.pool", &pool); err != nil {
		flog.Error("[viper] unmarshal ai_config.pool failed", zap.Error(err))
	}
	if len(pool) > 0 {
		idx, err := fit.RDB.Incr(ctx, "ai_creation:model_pool:index").Result()
		if err != nil {
			flog.Error("[redis] incr model pool index failed, fallback to pool[0]", zap.Error(err))
			return create(pool[0])
		}
		picked := pool[int((idx-1)%int64(len(pool)))]
		flog.Info("[ai] pick no-thinking model from pool", zap.String("provider", picked.Provider), zap.String("model", picked.Model))
		return create(picked)
	}
	selection := func(instance einoModel.ToolCallingChatModel, prefix string) *ModelSelection {
		return &ModelSelection{Model: instance, Provider: viper.GetString(prefix + ".provider"), ModelName: viper.GetString(prefix + ".model"), MaxTokens: viper.GetInt(prefix + ".max_tokens")}
	}
	if ml, err := GetSecondaryModelWithoutThinking(); err == nil {
		flog.Info("[ai] model pool empty, fallback to no-thinking secondary model")
		return selection(ml, secondaryConfigPrefix), nil
	}
	flog.Info("[ai] secondary model unavailable, fallback to no-thinking master model")
	ml, err := GetMasterModelWithoutThinking()
	if err != nil {
		return nil, err
	}
	return selection(ml, masterConfigPrefix), nil
}

func ResolveModelBindingWithoutThinking(ctx context.Context, provider, name string, maxTokens int) (*ModelSelection, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if provider == "" || name == "" {
		return nil, fmt.Errorf("固定模型标识缺失")
	}
	var candidates []ModelConfig
	if err := viper.UnmarshalKey("ai_config.pool", &candidates); err != nil {
		return nil, fmt.Errorf("读取模型池失败")
	}
	for _, prefix := range []string{secondaryConfigPrefix, masterConfigPrefix} {
		candidates = append(candidates, ModelConfig{Provider: viper.GetString(prefix + ".provider"), Model: viper.GetString(prefix + ".model"), BaseURL: viper.GetString(prefix + ".base_url"), APIKey: viper.GetString(prefix + ".api_key"), MaxTokens: viper.GetInt(prefix + ".max_tokens")})
	}
	for _, cfg := range candidates {
		if cfg.Provider != provider || cfg.Model != name {
			continue
		}
		if maxTokens > 0 {
			if cfg.MaxTokens > 0 && maxTokens > cfg.MaxTokens {
				return nil, fmt.Errorf("固定模型输出预算超过当前配置")
			}
			cfg.MaxTokens = maxTokens
		}
		instance, err := NewModelFromConfigWithoutThinking(cfg)
		if err != nil {
			return nil, err
		}
		return &ModelSelection{Model: instance, Provider: provider, ModelName: name, MaxTokens: cfg.MaxTokens}, nil
	}
	return nil, fmt.Errorf("固定模型配置已不可用: %s/%s", provider, name)
}

func NewModelFromConfig(cfg ModelConfig) (einoModel.ToolCallingChatModel, error) {
	switch cfg.Provider {
	case "openai":
		config := &openai.ChatModelConfig{APIKey: cfg.APIKey, Model: cfg.Model, BaseURL: cfg.BaseURL}
		if cfg.MaxTokens > 0 {
			config.MaxTokens = &cfg.MaxTokens
		}
		return openai.NewChatModel(context.Background(), config)
	case "ollama":
		config := &ollama.ChatModelConfig{BaseURL: cfg.BaseURL, Model: cfg.Model}
		if cfg.MaxTokens > 0 {
			config.Options = &ollama.Options{NumPredict: cfg.MaxTokens}
		}
		return ollama.NewChatModel(context.Background(), config)
	case "openrouter":
		config := &openrouter.Config{APIKey: cfg.APIKey, Model: cfg.Model, BaseURL: cfg.BaseURL, Reasoning: &openrouter.Reasoning{Effort: openrouter.EffortOfMedium}}
		if cfg.MaxTokens > 0 {
			config.MaxTokens = &cfg.MaxTokens
		}
		return openrouter.NewChatModel(context.Background(), config)
	case "anthropic":
		maxTokens := cfg.MaxTokens
		if maxTokens <= 0 {
			maxTokens = 3000
		}
		return claude.NewChatModel(context.Background(), &claude.Config{APIKey: cfg.APIKey, Model: cfg.Model, BaseURL: &cfg.BaseURL, MaxTokens: maxTokens})
	default:
		return nil, fmt.Errorf("unknown provider: %s", cfg.Provider)
	}
}

func NewModelFromConfigWithoutThinking(cfg ModelConfig) (einoModel.ToolCallingChatModel, error) {
	switch cfg.Provider {
	case "anthropic":
		maxTokens := cfg.MaxTokens
		if maxTokens <= 0 {
			maxTokens = 3000
		}
		config := &claude.Config{APIKey: cfg.APIKey, Model: cfg.Model, BaseURL: &cfg.BaseURL, MaxTokens: maxTokens}
		if supportsClaudeThinkingControl(cfg.BaseURL) {
			config.AdditionalRequestFields = map[string]any{"thinking": map[string]any{"type": "disabled"}}
		}
		return claude.NewChatModel(context.Background(), config)
	case "openrouter":
		config := &openrouter.Config{
			APIKey: cfg.APIKey, Model: cfg.Model, BaseURL: cfg.BaseURL,
			Reasoning: &openrouter.Reasoning{Effort: openrouter.EffortOfNone},
		}
		if cfg.MaxTokens > 0 {
			config.MaxTokens = &cfg.MaxTokens
		}
		return openrouter.NewChatModel(context.Background(), config)
	default:
		return NewModelFromConfig(cfg)
	}
}
