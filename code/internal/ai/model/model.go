package model

import (
	"fmt"
	"strconv"
	"strings"

	einoModel "github.com/cloudwego/eino/components/model"
	"github.com/source-build/go-fit/flog"
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

const (
	masterConfigPrefix    = "ai_config.master"
	secondaryConfigPrefix = "ai_config.secondary"
)

var (
	chatModel                       einoModel.ToolCallingChatModel
	lastMasterSig                   string
	secondaryChatModel              einoModel.ToolCallingChatModel
	lastSecondarySig                string
	secondaryWithoutThinkingModel   einoModel.ToolCallingChatModel
	lastSecondaryWithoutThinkingSig string
	masterWithoutThinkingModel      einoModel.ToolCallingChatModel
	lastMasterWithoutThinkingSig    string
)

func GetMasterModel() (einoModel.ToolCallingChatModel, error) {
	return getModel(masterConfigPrefix, &chatModel, &lastMasterSig)
}

func GetSecondaryModel() (einoModel.ToolCallingChatModel, error) {
	return getModel(secondaryConfigPrefix, &secondaryChatModel, &lastSecondarySig)
}

func GetSecondaryModelWithoutThinking() (einoModel.ToolCallingChatModel, error) {
	return getModelWithoutThinking(secondaryConfigPrefix, &secondaryWithoutThinkingModel, &lastSecondaryWithoutThinkingSig)
}

func GetMasterModelWithoutThinking() (einoModel.ToolCallingChatModel, error) {
	return getModelWithoutThinking(masterConfigPrefix, &masterWithoutThinkingModel, &lastMasterWithoutThinkingSig)
}

func getModel(prefix string, cached *einoModel.ToolCallingChatModel, lastSig *string) (einoModel.ToolCallingChatModel, error) {
	sig := modelConfigFingerprint(prefix)
	if *cached != nil && *lastSig == sig {
		return *cached, nil
	}

	provider := viper.GetString(prefix + ".provider")
	m, err := newModelByProvider(provider, prefix)
	if err != nil {
		flog.Error("model init failed", zap.String("prefix", prefix), zap.String("provider", provider), zap.Error(err))
		return nil, err
	}
	*cached = m
	*lastSig = sig
	return m, nil
}

func getModelWithoutThinking(prefix string, cached *einoModel.ToolCallingChatModel, lastSig *string) (einoModel.ToolCallingChatModel, error) {
	sig := modelConfigFingerprint(prefix) + "|no_extended_thinking"
	if *cached != nil && *lastSig == sig {
		return *cached, nil
	}

	provider := viper.GetString(prefix + ".provider")
	m, err := newModelByProviderWithoutThinking(provider, prefix)
	if err != nil {
		flog.Error("model init failed", zap.String("prefix", prefix), zap.String("provider", provider), zap.Error(err))
		return nil, err
	}
	*cached = m
	*lastSig = sig
	return m, nil
}

func modelConfigFingerprint(prefix string) string {
	return strings.Join([]string{
		viper.GetString(prefix + ".provider"),
		viper.GetString(prefix + ".api_key"),
		viper.GetString(prefix + ".base_url"),
		viper.GetString(prefix + ".model"),
		strconv.Itoa(viper.GetInt(prefix + ".max_tokens")),
	}, "|")
}

func newModelByProvider(provider, prefix string) (einoModel.ToolCallingChatModel, error) {
	switch provider {
	case "openai":
		return NewOpenAIModel(prefix)
	case "ollama":
		return NewOllamaModel(prefix)
	case "openrouter":
		return NewOpenRouterModel(prefix)
	case "anthropic":
		return NewClaudeModel(prefix)
	default:
		return nil, fmt.Errorf("unknown provider %s", provider)
	}
}

func newModelByProviderWithoutThinking(provider, prefix string) (einoModel.ToolCallingChatModel, error) {
	switch provider {
	case "anthropic":
		return NewClaudeModelWithoutThinking(prefix)
	case "openrouter":
		return NewOpenRouterModelWithoutThinking(prefix)
	default:
		return newModelByProvider(provider, prefix)
	}
}
