package model

import (
	"context"
	"fmt"
	"strings"

	"github.com/cloudwego/eino-ext/components/model/claude"
	einoModel "github.com/cloudwego/eino/components/model"
	"github.com/spf13/viper"
)

func NewClaudeModel(prefix string) (einoModel.ToolCallingChatModel, error) {
	return newClaudeModel(prefix, false)
}

func NewClaudeModelWithoutThinking(prefix string) (einoModel.ToolCallingChatModel, error) {
	return newClaudeModel(prefix, supportsClaudeThinkingControl(viper.GetString(prefix+".base_url")))
}

func newClaudeModel(prefix string, disableThinking bool) (einoModel.ToolCallingChatModel, error) {
	if viper.GetString(prefix+".api_key") == "" || viper.GetString(prefix+".base_url") == "" || viper.GetString(prefix+".model") == "" {
		return nil, fmt.Errorf("claude api key, base url, model are required")
	}
	maxTokens := viper.GetInt(prefix + ".max_tokens")
	if maxTokens <= 0 {
		maxTokens = 3000
	}
	config := &claude.Config{
		APIKey:    viper.GetString(prefix + ".api_key"),
		Model:     viper.GetString(prefix + ".model"),
		BaseURL:   new(viper.GetString(prefix + ".base_url")),
		MaxTokens: maxTokens,
	}
	if disableThinking {
		config.AdditionalRequestFields = map[string]any{"thinking": map[string]any{"type": "disabled"}}
	}
	return claude.NewChatModel(context.Background(), config)
}

func supportsClaudeThinkingControl(baseURL string) bool {
	return !strings.Contains(strings.ToLower(baseURL), "volces.com")
}
