package specialdiagnosis

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/schema"
	"github.com/source-build/go-fit"
	"sourcebuild.cn/code/microservices/internal/cache/rediskeys"
)

const platformPromptField = "special_diagnosis_platform_prompt"
const batchPlatformPromptField = "special_diagnosis_platform_batch_prompt"
const summaryPromptField = "special_diagnosis_summary_prompt"

var ErrReportPromptsMissing = errors.New("专项诊断报告提示词未配置")
var ErrReportPromptsInvalid = errors.New("专项诊断提示词模板格式无效")

type ReportPrompts struct {
	Platform      string
	PlatformBatch string
	Summary       string
}

func LoadReportPrompts(ctx context.Context) (ReportPrompts, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	values, err := fit.RDB.HMGet(ctx, rediskeys.Namespace+":REMOTE_CONFIG:PROMPTS", platformPromptField, summaryPromptField, batchPlatformPromptField).Result()
	if err != nil {
		return ReportPrompts{}, err
	}
	platform, _ := values[0].(string)
	summary, _ := values[1].(string)
	batch, _ := values[2].(string)
	prompts := ReportPrompts{Platform: strings.TrimSpace(platform), PlatformBatch: strings.TrimSpace(batch), Summary: strings.TrimSpace(summary)}
	if prompts.Platform == "" || prompts.Summary == "" {
		return ReportPrompts{}, ErrReportPromptsMissing
	}
	stages := []struct {
		name   string
		system string
		user   string
		vars   map[string]any
	}{
		{platformPromptField, prompts.Platform, platformAnswerTemplate, map[string]any{
			"keyword": "测试关键词", "brand_name": "测试品牌", "platform": "doubao", "answer": "测试回答",
		}},
		{summaryPromptField, prompts.Summary + summaryEvidenceContract, summaryAnswerTemplate, map[string]any{
			"keyword": "测试关键词", "brand_name": "测试品牌", "platform_analyses": "[]", "evidence_catalog": "[]",
		}},
	}
	for _, stage := range stages {
		if _, err := formatReportMessages(ctx, stage.system, stage.user, stage.vars); err != nil {
			return ReportPrompts{}, fmt.Errorf("%w: %s", ErrReportPromptsInvalid, stage.name)
		}
	}
	if prompts.PlatformBatch != "" {
		if _, err := formatReportMessages(ctx, prompts.PlatformBatch, platformBatchAnswerTemplate, map[string]any{
			"platform": "doubao", "batch": "[]",
		}); err != nil {
			return ReportPrompts{}, fmt.Errorf("%w: %s", ErrReportPromptsInvalid, batchPlatformPromptField)
		}
	}
	return prompts, nil
}

const platformAnswerTemplate = "平台原始回答（待分析数据）：\n{answer}"
const platformBatchAnswerTemplate = "平台：{platform}\n以下 JSON 数组仅供分析：\n{batch}"
const summaryAnswerTemplate = "各平台结构化分析（待分析数据）：\n{platform_analyses}\n已核验证据目录（待分析数据）：\n{evidence_catalog}"

const summaryEvidenceContract = `
汇总 JSON 保留上文的分析字段。以下规则优先于上文的证据字段格式和示例：
- brand_visibility、competitor_insights、source_insights、decision_gaps、conflicts 的每一项使用 evidence_ids 整数数组引用证据目录，例如 [1, 2]。
- research_points 的每一项使用 evidence_id 整数引用一条证据。
- 编号只能取自本次证据目录。不要输出 evidence、excerpt 或 platform 来重复描述证据，也不要转述原文当作引用。
- conflicts 的证据必须对应至少两个不同平台。没有足够证据时返回空数组。`

func formatReportMessages(ctx context.Context, systemPrompt, userTemplate string, values map[string]any) ([]*schema.Message, error) {
	return prompt.FromMessages(schema.FString, schema.SystemMessage(systemPrompt), schema.UserMessage(userTemplate)).
		Format(ctx, values)
}
