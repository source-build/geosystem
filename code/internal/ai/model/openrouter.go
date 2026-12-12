package model

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino-ext/components/model/openrouter"
	einoModel "github.com/cloudwego/eino/components/model"
	"github.com/spf13/viper"
)

func NewOpenRouterModel(prefix string) (einoModel.ToolCallingChatModel, error) {
	return newOpenRouterModel(prefix, openrouter.EffortOfMedium)
}

func NewOpenRouterModelWithoutThinking(prefix string) (einoModel.ToolCallingChatModel, error) {
	return newOpenRouterModel(prefix, openrouter.EffortOfNone)
}

func newOpenRouterModel(prefix string, effort openrouter.Effort) (einoModel.ToolCallingChatModel, error) {
	if viper.GetString(prefix+".api_key") == "" || viper.GetString(prefix+".base_url") == "" || viper.GetString(prefix+".model") == "" {
		return nil, fmt.Errorf("openai api key, base url, model are required")
	}
	config := &openrouter.Config{
		APIKey:    viper.GetString(prefix + ".api_key"),
		Model:     viper.GetString(prefix + ".model"),
		BaseURL:   viper.GetString(prefix + ".base_url"),
		Reasoning: &openrouter.Reasoning{Effort: effort},
	}
	if maxTokens := viper.GetInt(prefix + ".max_tokens"); maxTokens > 0 {
		config.MaxTokens = &maxTokens
	}
	return openrouter.NewChatModel(context.Background(), config)
}
