package model

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino-ext/components/model/openai"
	einoModel "github.com/cloudwego/eino/components/model"
	"github.com/spf13/viper"
)

func NewOpenAIModel(prefix string) (einoModel.ToolCallingChatModel, error) {
	if viper.GetString(prefix+".api_key") == "" || viper.GetString(prefix+".base_url") == "" || viper.GetString(prefix+".model") == "" {
		return nil, fmt.Errorf("openai api key, base url, model are required")
	}
	return openai.NewChatModel(context.Background(), &openai.ChatModelConfig{
		APIKey:  viper.GetString(prefix + ".api_key"),
		Model:   viper.GetString(prefix + ".model"),
		BaseURL: viper.GetString(prefix + ".base_url"),
		ByAzure: false,
	})
}
