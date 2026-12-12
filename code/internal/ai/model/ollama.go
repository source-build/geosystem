package model

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino-ext/components/model/ollama"
	einoModel "github.com/cloudwego/eino/components/model"
	"github.com/spf13/viper"
)

func NewOllamaModel(prefix string) (einoModel.ToolCallingChatModel, error) {
	if viper.GetString(prefix+".model") == "" || viper.GetString(prefix+".base_url") == "" {
		return nil, fmt.Errorf("ollama model or base url is required")
	}
	config := &ollama.ChatModelConfig{BaseURL: viper.GetString(prefix + ".base_url"), Model: viper.GetString(prefix + ".model")}
	if maxTokens := viper.GetInt(prefix + ".max_tokens"); maxTokens > 0 {
		config.Options = &ollama.Options{NumPredict: maxTokens}
	}
	return ollama.NewChatModel(context.Background(), config)
}
