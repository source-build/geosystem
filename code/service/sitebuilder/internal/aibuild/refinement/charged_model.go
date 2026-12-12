package refinement

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"go.uber.org/zap"
	"sourcebuild.cn/code/microservices/internal/env"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/aibuild/billing"
	"sourcebuild.cn/code/microservices/sitebuilder/models"
)

type chargedModel struct {
	base            model.ToolCallingChatModel
	runner          *Runner
	maxOutputTokens int
	toolSchemaBytes int
}

func (m *chargedModel) WithTools(infos []*schema.ToolInfo) (model.ToolCallingChatModel, error) {
	definitions := make([]map[string]any, 0, len(infos))
	for _, info := range infos {
		if info == nil {
			return nil, fmt.Errorf("工具定义为空")
		}
		var parameters any
		if info.ParamsOneOf != nil {
			parsed, err := info.ParamsOneOf.ToJSONSchema()
			if err != nil {
				return nil, err
			}
			parameters = parsed
		}
		definitions = append(definitions, map[string]any{"type": "function", "function": map[string]any{"name": info.Name, "description": info.Desc, "parameters": parameters}})
	}
	data, err := json.Marshal(definitions)
	if err != nil {
		return nil, err
	}
	base, err := m.base.WithTools(infos)
	if err != nil {
		return nil, err
	}
	return &chargedModel{base: base, runner: m.runner, maxOutputTokens: m.maxOutputTokens, toolSchemaBytes: len(data)}, nil
}

func (m *chargedModel) Stream(context.Context, []*schema.Message, ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	return nil, fmt.Errorf("优化仅支持非流式计费")
}

func (m *chargedModel) classifyResponse(response *schema.Message) {
	finish := strings.ToLower(response.ResponseMeta.FinishReason)
	if finish == "length" || finish == "max_tokens" {
		m.runner.lastModelOutcome = "模型输出达到本次输出额度，尚未完成候选保存"
		response.ToolCalls = nil
		response.Content = ""
		return
	}
	if len(response.ToolCalls) > 0 {
		m.runner.lastModelOutcome = "模型已发起工具操作，但尚未完成候选保存"
		return
	}
	if strings.TrimSpace(response.Content) == "" {
		if response.ReasoningContent != "" {
			m.runner.lastModelOutcome = "模型只返回了推理内容，没有返回可执行编辑"
		} else {
			m.runner.lastModelOutcome = "模型返回空回复，没有执行编辑"
		}
	} else {
		m.runner.lastModelOutcome = "模型返回了文字说明，但没有完成实际编辑"
	}
}

func (m *chargedModel) Generate(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	response, err := m.generateOnce(ctx, input, opts...)
	if err != nil {
		return nil, err
	}
	r := m.runner
	m.classifyResponse(response)
	if len(response.ToolCalls) > 0 || (len(r.changedPages) > 0 && len(r.editBuffers) == 0) || r.completionCorrectionUsed {
		return response, nil
	}
	r.completionCorrectionUsed = true
	r.debugf("纠正提前结束：%s", r.lastModelOutcome)
	instruction := "本轮尚未完成。" + r.lastModelOutcome + "。继续落实原始指令：优先用 replace_page_fragment 局部添加内容和样式，不要重新输出整页或只描述计划。最新页面原文仍在工具上下文中；需要时用 read_page 的 contains 读取局部。"
	if r.lastToolError != "" {
		instruction += "最近的工具反馈：" + r.lastToolError + "。"
	}
	if len(r.editBuffers) > 0 {
		instruction += "仍有分块缓冲未保存，须 finish_page_edit 完成或 cancel_page_edit 后改用局部修改。"
	}
	messages := append([]*schema.Message(nil), input...)
	messages = append(messages, response, schema.UserMessage(instruction))
	correctionOpts := append([]model.Option(nil), opts...)
	if len(r.editBuffers) == 0 {
		for key := range r.activitySeen {
			if strings.HasPrefix(key, "read:") {
				correctionOpts = append(correctionOpts, model.WithToolChoice(schema.ToolChoiceForced, "replace_page_fragment"))
				break
			}
		}
	}
	response, err = m.generateOnce(ctx, messages, correctionOpts...)
	if err != nil {
		return nil, err
	}
	m.classifyResponse(response)
	return response, nil
}

func (m *chargedModel) generateOnce(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	data, err := json.Marshal(input)
	if err != nil {
		return nil, err
	}
	inputBytes := len(data) + m.toolSchemaBytes
	if inputBytes > maxInputBytes {
		return nil, fmt.Errorf("消息与工具定义合计超过%d字节输入保护，请使用局部读取与局部修改", maxInputBytes)
	}
	if m.maxOutputTokens <= 0 {
		return nil, fmt.Errorf("模型输出额度未配置")
	}
	r := m.runner
	reserveTokens := int64(inputBytes) + int64(inputBytes)/4 + 4096 + int64(m.maxOutputTokens)
	r.debugf("预占估算 input_bytes=%d tool_schema_bytes=%d max_output_tokens=%d reserved_tokens=%d", inputBytes, m.toolSchemaBytes, m.maxOutputTokens, reserveTokens)
	var call models.SiteRefinementCall
	call.SessionID, call.TurnID = r.Session.ID, r.Turn.ID
	call.PricePerMillion = r.Session.PricePerMillion
	call.ReservedAmount = billing.RefinementAmount(reserveTokens, call.PricePerMillion)
	call.BillingStatus = "created"
	if err := fit.HandleGormQueryError(r.DB.WithContext(ctx).Create(&call).Error); err != nil {
		return nil, err
	}
	if err := billing.RefinementPreDeduct(ctx, r.Session.CreatorUserID, call.ID, call.ReservedAmount); err != nil {
		_ = r.DB.WithContext(context.Background()).Model(&call).Updates(map[string]any{"billing_status": "reserve_pending", "billing_error": err.Error()}).Error
		return nil, err
	}
	if err := fit.HandleGormQueryError(r.DB.WithContext(ctx).Model(&call).Updates(map[string]any{"billing_status": "reserved", "billing_error": ""}).Error); err != nil {
		return nil, err
	}
	r.debugf("模型调用 %d 开始，等待响应", call.ID)
	callOpts := append([]model.Option(nil), opts...)
	callOpts = append(callOpts, model.WithMaxTokens(m.maxOutputTokens))
	response, modelErr := m.base.Generate(ctx, input, callOpts...)
	if env.IsDevelopment() && response != nil {
		finishReason := ""
		if response.ResponseMeta != nil {
			finishReason = response.ResponseMeta.FinishReason
		}
		toolNames := make([]string, 0, len(response.ToolCalls))
		for _, toolCall := range response.ToolCalls {
			toolNames = append(toolNames, toolCall.Function.Name)
		}
		flog.Info("[refinement] model response", zap.Uint("session_id", r.Session.ID), zap.Uint("turn_id", r.Turn.ID), zap.Uint("call_id", call.ID), zap.String("finish_reason", finishReason), zap.Int("content_bytes", len(response.Content)), zap.Int("reasoning_bytes", len(response.ReasoningContent)), zap.Int("tool_calls", len(response.ToolCalls)), zap.Strings("tool_names", toolNames))
	}
	if modelErr != nil {
		flog.Error("[refinement] model generate failed", zap.Uint("session_id", r.Session.ID), zap.Uint("turn_id", r.Turn.ID), zap.Uint("call_id", call.ID), zap.Error(modelErr))
	} else if response == nil || response.ResponseMeta == nil || response.ResponseMeta.Usage == nil {
		flog.Error("[refinement] model response missing usage", zap.Uint("session_id", r.Session.ID), zap.Uint("turn_id", r.Turn.ID), zap.Uint("call_id", call.ID))
	}
	if response == nil || response.ResponseMeta == nil || response.ResponseMeta.Usage == nil {
		message := "模型调用未返回可核对的Token用量，预占账务待人工核对"
		detail := ""
		if modelErr != nil {
			message = "模型调用失败且用量无法核对，预占账务待人工核对"
			detail = modelErr.Error()
		} else if response != nil && response.ResponseMeta != nil {
			detail = fmt.Sprintf("finish_reason=%q", response.ResponseMeta.FinishReason)
		}
		billingError := message
		if detail != "" {
			billingError = message + "：" + truncateRunes(detail, 400)
		}
		_ = r.DB.WithContext(context.Background()).Model(&call).Updates(map[string]any{"billing_status": "unknown", "billing_error": billingError}).Error
		return nil, errors.New(message)
	}
	usage := response.ResponseMeta.Usage
	promptTokens, completionTokens := int64(usage.PromptTokens), int64(usage.CompletionTokens)
	totalTokens := int64(usage.TotalTokens)
	if totalTokens == 0 {
		totalTokens = promptTokens + completionTokens
	}
	usageFields := map[string]any{"prompt_tokens": promptTokens, "completion_tokens": completionTokens, "total_tokens": totalTokens}
	if promptTokens < 0 || completionTokens < 0 || totalTokens <= 0 || totalTokens < promptTokens+completionTokens {
		usageFields["billing_status"], usageFields["billing_error"] = "unknown", "供应商Token用量不一致，需人工核对"
		if err := fit.HandleGormQueryError(r.DB.WithContext(context.Background()).Model(&call).Updates(usageFields).Error); err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("供应商Token用量不一致，账务待核对")
	}
	if err := fit.HandleGormQueryError(r.DB.WithContext(context.Background()).Model(&call).Updates(usageFields).Error); err != nil {
		return nil, err
	}
	amount := billing.RefinementAmount(r.Session.TotalTokens+totalTokens, r.Session.PricePerMillion) - r.Session.DeductAmount
	amount = math.Round(amount*100) / 100
	if amount < 0 || amount > call.ReservedAmount {
		if err := fit.HandleGormQueryError(r.DB.WithContext(context.Background()).Model(&call).Updates(map[string]any{"billing_status": "unknown", "billing_error": "实际用量已记录，但预占估算不足或累计费用异常，不能自动划扣"}).Error); err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("实际用量已记录，预占额度不足或费用异常，账务待核对")
	}
	if err := fit.HandleGormQueryError(r.DB.WithContext(context.Background()).Model(&call).Updates(map[string]any{"prompt_tokens": promptTokens, "completion_tokens": completionTokens, "total_tokens": totalTokens, "consumed_amount": amount, "returned_amount": math.Round((call.ReservedAmount-amount)*100) / 100, "billing_status": "usage_recorded"}).Error); err != nil {
		return nil, err
	}
	call.PromptTokens, call.CompletionTokens, call.TotalTokens = promptTokens, completionTokens, totalTokens
	call.ConsumedAmount, call.ReturnedAmount = amount, math.Round((call.ReservedAmount-amount)*100)/100
	call.BillingStatus = "usage_recorded"
	if err := r.settleCall(ctx, &call); err != nil {
		return nil, err
	}
	if modelErr != nil {
		return nil, fmt.Errorf("模型调用返回异常，已记录并结算本次实际Token用量")
	}
	return response, nil
}
