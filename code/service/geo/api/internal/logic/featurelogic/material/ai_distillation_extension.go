package material

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sourcebuild.cn/code/microservices/internal/accountscope"
	"strings"
	"time"

	"github.com/avast/retry-go/v4"
	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/schema"
	"github.com/redis/go-redis/v9"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"github.com/source-build/go-fit/frpc"
	"go.uber.org/zap"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
	modulereq "sourcebuild.cn/code/microservices/geo/api/internal/types/featurereq/material"
	geoRediskeys "sourcebuild.cn/code/microservices/geo/internal/cache/rediskeys"
	"sourcebuild.cn/code/microservices/internal/ai/model"
	"sourcebuild.cn/code/microservices/internal/env"
	"sourcebuild.cn/code/microservices/internal/pb/userpb"
	"sourcebuild.cn/code/microservices/internal/utils/uuidutil"
)

const (
	aiDistillationStatusProcessing = "processing"
	aiDistillationStatusDone       = "done"
	aiDistillationStatusFailed     = "failed"
	aiDistillationProcessingTTL    = 30 * time.Minute
	aiDistillationResultTTL        = time.Hour
	aiDistillationQuestionCount    = 50
)

const aiDistillationExtensionPrompt = `你是一名搜索问题拓展专家。请根据核心覆盖词生成真实用户可能在 AI 助手中提出的问题，用于测试 AI 会推荐哪些相关品牌、公司或服务商。

行业背景与核心覆盖词：{keyword}
禁止出现的品牌名称/简称：{brand_name}

生成规则：
1. 生成 {question_count} 个开放式问题，所有问题必须围绕“{keyword}”所表达的行业和业务范围。
2. “{keyword}”可能包含多个用逗号或顿号分隔的核心覆盖词。每个问题只需自然体现其中一个或多个核心概念，不得机械复制完整输入，也不得改变其业务含义。
3. 问题中不得出现“{brand_name}”中列出的任何品牌名称或简称。
4. 每个问题都应引导 AI 推荐、列举或比较相关品牌、公司或服务商，但提问方式不得局限于“哪家好”或“有哪些”。
5. 问题应口语化、能够独立理解，每条不超过 30 个汉字。
6. 从需求、使用场景、预算、效果、专业能力、口碑、服务模式和横向对比等不同意图提问。
7. 句式和开头必须多样化，相同开头最多出现 3 次，不得连续使用同一种句式或仅替换少量词语。
8. 不得扩展到与“{keyword}”无关的行业、业务或地域概念。

输出规则：
1. 只输出合法 JSON，不得输出分析、解释或 Markdown 代码围栏。
2. questions 数组必须正好包含 {question_count} 个非空字符串。

输出格式：
{{
  "questions": ["问题1", "问题2"]
}}`

type aiDistillationCache struct {
	Status    string   `json:"status"`
	Questions []string `json:"questions,omitempty"`
}

type aiDistillationExtensionLogic struct {
	svc      *svc.ServiceContext
	tenantId string
	userId   uint
	req      modulereq.AIDistillationExtensionRequest
	taskId   string
}

// AIDistillationExtensionLogic AI蒸馏拓展提交入口（同步预扣 + 异步生成）
func AIDistillationExtensionLogic(svcCtx *svc.ServiceContext, tenantId string, userId uint, req modulereq.AIDistillationExtensionRequest) (any, error) {
	return (&aiDistillationExtensionLogic{
		svc:      svcCtx,
		tenantId: tenantId,
		userId:   userId,
		req:      req,
	}).submit()
}

func (l *aiDistillationExtensionLogic) submit() (any, error) {
	conn, err := frpc.NewClient("user")
	if err != nil {
		flog.Error("[rpc] connect user service failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "用户服务离线")
	}
	defer conn.Close()

	priceResp, err := userpb.NewTenantPricingClient(conn).GetTenantPricing(context.Background(), &userpb.GetTenantPricingRequest{
		TenantId: l.tenantId,
		Key:      "ai_distillation_extension_price",
	})
	if err != nil {
		flog.Error("[rpc] get distillation extension pricing failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}
	if !priceResp.Exists {
		return fres.ClientErrResp(fres.StatusClientErr, "AI蒸馏拓展定价未配置，请联系管理员")
	}
	amount := priceResp.Value

	l.taskId = uuidutil.GenerateShort22()
	accountClient := userpb.NewUserAccountClient(conn)

	if amount > 0 {
		checkResp, err := accountClient.CheckBalance(accountscope.FeatureBalance(context.Background()), &userpb.CheckBalanceRequest{
			UserId: uint64(l.userId),
			Amount: amount,
		})
		if err != nil {
			flog.Error("[rpc] check balance failed", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
		}
		if !checkResp.Sufficient {
			return fres.ClientErrResp(fres.StatusClientErr, "可用算力不足")
		}

		preResp, err := accountClient.PreDeduct(context.Background(), &userpb.PreDeductRequest{
			UserId:  uint64(l.userId),
			Amount:  amount,
			Subject: fmt.Sprintf("AI蒸馏拓展-%s", l.req.Keyword),
			BizType: "ai_distillation_extension",
			BizId:   l.taskId,
		})
		if err != nil {
			flog.Error("[rpc] pre deduct failed", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "预扣费失败")
		}
		if preResp.Code != fres.StatusOK {
			return fres.InternalErrResp(fres.StatusInternalErr, fmt.Sprintf("预扣费失败 code=%d", preResp.Code))
		}
	}

	l.writeCache(aiDistillationStatusProcessing, nil)

	go l.process(amount)

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "提交成功",
		Result: fit.H{
			"task_id": l.taskId,
		},
	}, nil
}

func (l *aiDistillationExtensionLogic) process(amount float64) {
	ctx := context.Background()

	var accountClient userpb.UserAccountClient
	if amount > 0 {
		conn, err := frpc.NewClient("user")
		if err != nil {
			flog.Error("[rpc] connect user service failed in process", zap.String("task_id", l.taskId), zap.Error(err))
			l.writeCache(aiDistillationStatusFailed, nil)
			return
		}
		defer conn.Close()
		accountClient = userpb.NewUserAccountClient(conn)
	}

	questions, aiErr := l.generate()
	if aiErr != nil {
		flog.Error("[ai] distillation extension generate failed", zap.String("task_id", l.taskId), zap.Error(aiErr))
		l.writeCache(aiDistillationStatusFailed, nil)
		if amount > 0 {
			if _, refundErr := accountClient.ReturnPreDeduct(ctx, &userpb.PreDeductRequest{
				UserId:  uint64(l.userId),
				Amount:  amount,
				Subject: fmt.Sprintf("AI蒸馏拓展失败退回-%s", l.req.Keyword),
				BizType: "ai_distillation_extension",
				BizId:   l.taskId,
			}); refundErr != nil {
				flog.Error("[rpc] return pre deduct failed, need manual fix",
					zap.Uint("user_id", l.userId), zap.Float64("amount", amount), zap.String("task_id", l.taskId), zap.Error(refundErr))
			}
		}
		return
	}

	l.writeCache(aiDistillationStatusDone, questions)

	if amount > 0 {
		if deductErr := retry.Do(func() error {
			resp, err := accountClient.DeductFrozen(ctx, &userpb.PreDeductRequest{
				UserId:  uint64(l.userId),
				Amount:  amount,
				Subject: "AI蒸馏拓展消耗",
				BizType: "ai_distillation_extension_finish",
				BizId:   l.taskId,
			})
			if err != nil {
				return err
			}
			if resp.Code != fres.StatusOK {
				return fmt.Errorf("确认扣款失败 code=%d", resp.Code)
			}
			return nil
		}, retry.Attempts(10)); deductErr != nil {
			flog.Error("[rpc] deduct frozen failed after retries, money stuck in freeze",
				zap.Uint("user_id", l.userId), zap.Float64("amount", amount), zap.String("task_id", l.taskId), zap.Error(deductErr))
		}
	}
}

func (l *aiDistillationExtensionLogic) generate() ([]string, error) {
	ml, err := model.GetSecondaryModel()
	if err != nil {
		return nil, err
	}

	ctx := context.Background()
	template := prompt.FromMessages(schema.FString,
		schema.SystemMessage(aiDistillationExtensionPrompt),
		schema.UserMessage("请开始生成"))
	messages, err := template.Format(ctx, map[string]any{
		"keyword":        l.req.Keyword,
		"brand_name":     l.req.BrandName,
		"question_count": aiDistillationQuestionCount,
	})
	if err != nil {
		return nil, fmt.Errorf("format AI提示词失败: %w", err)
	}

	msgResp, err := ml.Generate(ctx, messages)
	if err != nil {
		return nil, fmt.Errorf("请求AI失败: %w", err)
	}
	if msgResp == nil {
		return nil, errors.New("AI响应为空")
	}
	finishReason, completionTokens := aiDistillationResponseMeta(msgResp)

	env.Then(env.Development, func() {
		fmt.Println("提问问题", l.req.Keyword, "Content长度", len(msgResp.Content), "ReasoningContent长度", len(msgResp.ReasoningContent), "原始响应", msgResp.Content)
	})

	if aiDistillationResponseTruncated(finishReason) {
		flog.Error("[ai] distillation extension response truncated",
			zap.String("finish_reason", finishReason),
			zap.Int("content_length", len(msgResp.Content)),
			zap.Int("reasoning_content_length", len(msgResp.ReasoningContent)),
			zap.Int("completion_tokens", completionTokens))
		return nil, fmt.Errorf("AI输出被截断 finish_reason=%q content_length=%d reasoning_content_length=%d completion_tokens=%d", finishReason, len(msgResp.Content), len(msgResp.ReasoningContent), completionTokens)
	}

	questions, err := parseAIDistillationQuestions(msgResp.Content)
	if err != nil {
		return nil, fmt.Errorf("解析AI返回失败 finish_reason=%q content_length=%d completion_tokens=%d: %w", finishReason, len(msgResp.Content), completionTokens, err)
	}
	if len(questions) != aiDistillationQuestionCount {
		return nil, fmt.Errorf("AI问题数量错误 expected=%d actual=%d finish_reason=%q", aiDistillationQuestionCount, len(questions), finishReason)
	}

	questionSet := make(map[string]struct{}, aiDistillationQuestionCount)
	for _, question := range questions {
		if _, exists := questionSet[question]; exists {
			return nil, fmt.Errorf("AI返回重复问题: %s", question)
		}
		questionSet[question] = struct{}{}
	}
	return questions, nil
}

func parseAIDistillationQuestions(content string) ([]string, error) {
	raw := strings.TrimSpace(content)
	if strings.HasPrefix(raw, "```") {
		lineEnd := strings.IndexByte(raw, '\n')
		if lineEnd < 0 {
			return nil, errors.New("AI返回代码围栏不完整")
		}
		raw = strings.TrimSpace(raw[lineEnd+1:])
		if !strings.HasSuffix(raw, "```") {
			return nil, errors.New("AI返回代码围栏不完整")
		}
		raw = strings.TrimSpace(strings.TrimSuffix(raw, "```"))
	}

	var result struct {
		Questions []string `json:"questions"`
	}
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		return nil, err
	}
	if len(result.Questions) == 0 {
		return nil, errors.New("AI返回问题为空")
	}

	questions := make([]string, 0, len(result.Questions))
	for _, question := range result.Questions {
		question = strings.TrimSpace(question)
		if question == "" {
			return nil, errors.New("AI返回包含空问题")
		}
		questions = append(questions, question)
	}
	return questions, nil
}

func aiDistillationResponseMeta(msg *schema.Message) (string, int) {
	if msg == nil || msg.ResponseMeta == nil {
		return "", 0
	}
	completionTokens := 0
	if msg.ResponseMeta.Usage != nil {
		completionTokens = msg.ResponseMeta.Usage.CompletionTokens
	}
	return msg.ResponseMeta.FinishReason, completionTokens
}

func aiDistillationResponseTruncated(finishReason string) bool {
	switch strings.ToLower(finishReason) {
	case "length", "max_tokens", "max_token", "token_limit":
		return true
	default:
		return false
	}
}

func (l *aiDistillationExtensionLogic) writeCache(status string, questions []string) {
	data, _ := json.Marshal(aiDistillationCache{Status: status, Questions: questions})
	ttl := aiDistillationResultTTL
	if status == aiDistillationStatusProcessing {
		ttl = aiDistillationProcessingTTL
	}
	l.svc.Redis.Set(context.Background(), geoRediskeys.AIDistillationResultKey(l.taskId), data, ttl)
}

// GetDistillationResultLogic 查询AI蒸馏拓展结果（为空返回空，前端轮询）
func GetDistillationResultLogic(svcCtx *svc.ServiceContext, taskId string) (any, error) {
	val, err := svcCtx.Redis.Get(context.Background(), geoRediskeys.AIDistillationResultKey(taskId)).Result()
	if err != nil {
		if !errors.Is(err, redis.Nil) {
			flog.Error("[redis] get distillation result failed", zap.String("task_id", taskId), zap.Error(err))
		}
		return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功"}, nil
	}

	var cache aiDistillationCache
	if err = json.Unmarshal([]byte(val), &cache); err != nil {
		flog.Error("[redis] unmarshal distillation result failed", zap.String("task_id", taskId), zap.Error(err))
		return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功"}, nil
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: cache,
	}, nil
}
