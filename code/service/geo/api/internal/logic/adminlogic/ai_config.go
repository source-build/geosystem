package adminlogic

import (
	"context"
	"strings"
	"time"

	"github.com/cloudwego/eino/schema"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/geo/api/internal/types/adminreq"
	"sourcebuild.cn/code/microservices/internal/ai/model"
)

type AIConfigLogic struct{}

// TestAIConfig 使用独立模型发送固定问候，不修改全局配置和模型池。
func (l *AIConfigLogic) TestAIConfig(req adminreq.TestAIConfigRequest) (any, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	ml, err := model.NewModelFromConfig(model.ModelConfig{
		Provider: req.Provider, APIKey: req.APIKey, BaseURL: req.BaseURL,
		Model: req.Model, MaxTokens: req.MaxTokens,
	})
	if err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, "AI 模型初始化失败，请检查配置")
	}
	type testResult struct {
		message *schema.Message
		err     error
	}
	resultCh := make(chan testResult, 1)
	go func() {
		message, err := ml.Generate(ctx, []*schema.Message{schema.UserMessage("你好ai")})
		resultCh <- testResult{message: message, err: err}
	}()
	var result testResult
	select {
	case result = <-resultCh:
	case <-ctx.Done():
		return fres.ClientErrResp(fres.StatusClientErr, "AI 测试超时（25秒），请检查服务连接或模型响应速度")
	}
	if ctx.Err() != nil {
		return fres.ClientErrResp(fres.StatusClientErr, "AI 测试超时（25秒），请检查服务连接或模型响应速度")
	}
	if result.err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, "AI 调用失败，请检查 APIKey、BaseURL、模型名称及供应商服务状态 "+result.err.Error())
	}
	if result.message == nil || strings.TrimSpace(result.message.Content) == "" {
		return fres.ClientErrResp(fres.StatusClientErr, "AI 未返回有效文本，请检查模型配置")
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "测试成功，AI 已正常回复"}, nil
}
