package sitegen

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/cloudwego/eino/schema"
	sharedmodel "sourcebuild.cn/code/microservices/internal/ai/model"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/aibuild/render"
)

var ErrCallBudgetExhausted = errors.New("本页模型调用预算已用尽，已保存页面仍保留")

var transientStatusPattern = regexp.MustCompile(`(?i)(?:status(?: code)?|status_code|error code)[^0-9]{0,8}(?:408|429|5[0-9]{2})\b|\b(?:408 request timeout|429 too many requests|50[0234] |529 overloaded)`)

type generationRuntime struct {
	repository Repository
	binding    *ModelBinding
	selection  *sharedmodel.ModelSelection
}

func newGenerationRuntime(options []Options) *generationRuntime {
	runtime := &generationRuntime{repository: &memoryRepository{pages: make(map[string]*Checkpoint)}}
	if len(options) > 0 {
		if options[0].Repository != nil {
			runtime.repository = options[0].Repository
		}
		if options[0].Model != nil {
			binding := *options[0].Model
			runtime.binding = &binding
		}
	}
	return runtime
}

func (r *generationRuntime) resolveModel(ctx context.Context) error {
	if r.selection != nil {
		return nil
	}
	var err error
	if r.binding != nil {
		r.selection, err = sharedmodel.ResolveModelBindingWithoutThinking(ctx, r.binding.Provider, r.binding.Model, r.binding.MaxTokens)
	} else {
		r.selection, err = sharedmodel.PickModelSelectionWithoutThinking(ctx)
		if err == nil {
			r.binding = &ModelBinding{Provider: r.selection.Provider, Model: r.selection.ModelName, MaxTokens: r.selection.MaxTokens}
		}
	}
	return err
}

func (r *generationRuntime) fillMetadata(metadata *AIMetadata) {
	metadata.PromptVersion = PromptVersion
	if r.binding != nil {
		metadata.Provider = r.binding.Provider
		metadata.Model = r.binding.Model
	}
}

func snapshotHash(value any) (string, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

func (r *generationRuntime) checkpoint(ctx context.Context, state *workflowState, pageID, path string) (*Checkpoint, error) {
	inputHash, err := snapshotHash(struct {
		Input     BuildInput
		Knowledge KnowledgeSnapshot
	}{state.Input, state.Knowledge})
	if err != nil {
		return nil, err
	}
	planHash := ""
	if pageID != PlanCheckpointID {
		planHash, err = snapshotHash(state.Plan)
		if err != nil {
			return nil, err
		}
	}
	cp, err := r.repository.Load(ctx, pageID)
	if err != nil {
		return nil, err
	}
	if cp != nil {
		if cp.PageID != pageID || cp.Path != path || cp.InputHash != inputHash || cp.PlanHash != planHash {
			return nil, fmt.Errorf("页面检查点与冻结输入不匹配")
		}
		if cp.DeadlineAt.IsZero() {
			if !cp.StartedAt.IsZero() || cp.Calls != 0 {
				return nil, fmt.Errorf("页面检查点缺少截止时间")
			}
			cp.StartedAt = time.Now()
			cp.DeadlineAt = cp.StartedAt.Add(PageTimeout)
			if deadline, ok := ctx.Deadline(); ok && deadline.Before(cp.DeadlineAt) {
				cp.DeadlineAt = deadline
			}
			if err := r.repository.Save(ctx, cp); err != nil {
				return nil, err
			}
		} else if !cp.StartedAt.IsZero() {
			deadline := cp.StartedAt.Add(PageTimeout)
			if parentDeadline, ok := ctx.Deadline(); ok && parentDeadline.Before(deadline) {
				deadline = parentDeadline
			}
			if cp.DeadlineAt.Before(deadline) {
				cp.DeadlineAt = deadline
				if err := r.repository.Save(ctx, cp); err != nil {
					return nil, err
				}
			}
		}
		return cp, nil
	}
	now := time.Now()
	cp = &Checkpoint{PageID: pageID, Path: path, State: "pending", InputHash: inputHash, PlanHash: planHash, ContractVersion: PromptVersion, StartedAt: now, DeadlineAt: now.Add(PageTimeout)}
	if deadline, ok := ctx.Deadline(); ok && deadline.Before(cp.DeadlineAt) {
		cp.DeadlineAt = deadline
	}
	if err := r.repository.Save(ctx, cp); err != nil {
		return nil, err
	}
	return cp, nil
}

func IsRetryableError(err error) bool {
	if err == nil || errors.Is(err, context.Canceled) || errors.Is(err, ErrCallBudgetExhausted) {
		return false
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var network net.Error
	if errors.As(err, &network) {
		return true
	}
	var status interface{ StatusCode() int }
	if errors.As(err, &status) {
		code := status.StatusCode()
		return code == 408 || code == 429 || code >= 500 && code <= 599
	}
	text := strings.ToLower(err.Error())
	if transientStatusPattern.MatchString(text) {
		return true
	}
	for _, marker := range []string{"status code: 408", "status code: 429", "status code: 500", "status code: 502", "status code: 503", "status code: 504", "status code: 529", "status_code=429", "status_code=500", "status_code=502", "status_code=503", "status_code=504", "status_code=529", "rate limit", "overloaded", "connection reset", "unexpected eof", "connection refused", "tls handshake timeout", "i/o timeout"} {
		if strings.Contains(text, marker) {
			return true
		}
	}
	return false
}

func boundedCheckpointError(err error) string {
	if err == nil {
		return ""
	}
	text := []rune(strings.ToValidUTF8(err.Error(), "�"))
	if len(text) > 5000 {
		return string(text[:4988]) + "[错误信息已截断]"
	}
	return string(text)
}

var retryAfterPattern = regexp.MustCompile(`(?i)retry-after["\s:=]+([0-9]{1,9})`)

func waitRetry(ctx context.Context, calls int, callErr error) error {
	delay := time.Duration(calls) * time.Second
	var retryAfter interface{ RetryAfter() time.Duration }
	if errors.As(callErr, &retryAfter) {
		delay = max(delay, retryAfter.RetryAfter())
	} else if callErr != nil {
		if match := retryAfterPattern.FindStringSubmatch(callErr.Error()); len(match) == 2 {
			if seconds, err := strconv.Atoi(match[1]); err == nil {
				delay = max(delay, time.Duration(seconds)*time.Second)
			}
		}
	}
	delay = min(delay, 30*time.Second)
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func (r *generationRuntime) call(ctx context.Context, cp *Checkpoint, prompt string, repair bool) (*Checkpoint, error) {
	if err := ctx.Err(); err != nil {
		return cp, err
	}
	if cp.Calls >= MaxModelCalls {
		return cp, ErrCallBudgetExhausted
	}
	if err := r.resolveModel(ctx); err != nil {
		return cp, err
	}
	cp.ResponseSaved = false
	cp.RawResponse = ""
	cp.FinishReason = ""
	cp.State = "pending"
	if repair {
		cp.RepairAttempts++
	}
	if err := r.repository.Save(ctx, cp); err != nil {
		return cp, err
	}
	reserved, err := r.repository.BeginCall(ctx, cp.PageID)
	if err != nil {
		return cp, err
	}
	cp = reserved
	callCtx, cancel := context.WithTimeout(ctx, ModelCallTimeout)
	response, callErr := r.selection.Model.Generate(callCtx, []*schema.Message{schema.UserMessage(prompt)})
	cancel()
	if response != nil {
		cp.RawResponse = response.Content
		if len(cp.RawResponse) > MaxResponseBytes {
			cp.RawResponse = strings.ToValidUTF8(cp.RawResponse[:MaxResponseBytes], "")
			cp.FinishReason = "response_too_large"
		}
		if response.ResponseMeta != nil {
			if cp.FinishReason == "" {
				cp.FinishReason = response.ResponseMeta.FinishReason
			}
			if response.ResponseMeta.Usage != nil {
				cp.Tokens += response.ResponseMeta.Usage.TotalTokens
				if cp.UsageUnknown > 0 {
					cp.UsageUnknown--
				}
			}
		}
		cp.ResponseSaved = true
		cp.State = "response_saved"
	} else if callErr == nil {
		cp.ResponseSaved = true
		cp.State = "response_saved"
	}
	cp.LastError = boundedCheckpointError(callErr)
	persistCtx, persistCancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	persistErr := r.repository.Save(persistCtx, cp)
	persistCancel()
	if persistErr != nil {
		return cp, persistErr
	}
	if err := ctx.Err(); err != nil {
		return cp, err
	}
	if cp.ResponseSaved {
		return cp, nil
	}
	return cp, callErr
}

func responseError(cp *Checkpoint) error {
	if cp.FinishReason == "response_too_large" {
		return fmt.Errorf("模型响应超过大小上限")
	}
	if isTruncated(cp.FinishReason) {
		return fmt.Errorf("模型输出被截断，finish_reason=%s", cp.FinishReason)
	}
	if strings.TrimSpace(cp.RawResponse) == "" {
		return fmt.Errorf("模型返回正文为空")
	}
	return nil
}

func generatePlanCheckpoint(ctx context.Context, state *workflowState, prompt string) (*workflowState, error) {
	r := state.Runtime
	cp, err := r.checkpoint(ctx, state, PlanCheckpointID, "")
	if err != nil {
		return nil, err
	}
	if cp.State == "validated" && cp.Plan != nil && !cp.ResponseSaved {
		if err := ValidateSitePlan(*cp.Plan, state.Input.Draft); err == nil {
			cp.ContractVersion = PromptVersion
			if err := r.repository.Save(ctx, cp); err != nil {
				return nil, err
			}
			state.Plan = *cp.Plan
			state.Result.Metadata.PlanTokens = cp.Tokens
			state.Result.Metadata.ModelCalls = cp.Calls
			state.Result.Metadata.UsageUnknown = cp.UsageUnknown
			r.fillMetadata(&state.Result.Metadata)
			return state, nil
		}
	}
	ctx, cancel := context.WithDeadline(ctx, cp.DeadlineAt)
	defer cancel()
	var lastErr error
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if cp.ResponseSaved {
			lastErr = responseError(cp)
			var plan SitePlan
			if lastErr == nil {
				lastErr = decodeJSON(cp.RawResponse, &plan)
			}
			if lastErr == nil {
				cp.Plan = &plan
			}
			cp.ResponseSaved = false
		} else {
			lastErr = nil
		}
		if lastErr == nil && cp.Plan != nil {
			lastErr = ValidateSitePlan(*cp.Plan, state.Input.Draft)
			if lastErr == nil {
				cp.State = "validated"
				cp.ContractVersion = PromptVersion
				cp.LastError = ""
				if err := r.repository.Save(ctx, cp); err != nil {
					return nil, err
				}
				state.Plan = *cp.Plan
				state.Result.Metadata.PlanTokens = cp.Tokens
				state.Result.Metadata.ModelCalls = cp.Calls
				state.Result.Metadata.UsageUnknown = cp.UsageUnknown
				r.fillMetadata(&state.Result.Metadata)
				return state, nil
			}
		}
		if lastErr != nil {
			cp.LastError = boundedCheckpointError(lastErr)
		}
		if err := r.repository.Save(ctx, cp); err != nil {
			return nil, err
		}
		if cp.Calls >= MaxModelCalls {
			return nil, fmt.Errorf("%w: %s", ErrCallBudgetExhausted, cp.LastError)
		}
		request := prompt
		if cp.LastError != "" {
			request += "\n【上次输出问题，请在本次纠正并返回完整JSON】\n" + cp.LastError
		}
		cp, err = r.call(ctx, cp, request, false)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			if !IsRetryableError(err) || cp.Calls >= MaxModelCalls {
				return nil, err
			}
			if err := waitRetry(ctx, cp.Calls, err); err != nil {
				return nil, err
			}
		}
	}
}

func generatePageCheckpoint(ctx context.Context, state *workflowState, page render.DraftPage, prompt string) (GeneratedPage, render.RenderedPage, *Checkpoint, error) {
	r := state.Runtime
	cp, err := r.checkpoint(ctx, state, page.ID, page.Path)
	if err != nil {
		return GeneratedPage{}, render.RenderedPage{}, cp, err
	}
	if cp.State == "validated" && cp.Candidate != nil && !cp.ResponseSaved && cp.Candidate.PageID == page.ID && cp.Candidate.Path == page.Path {
		rendered, validationErr := safeValidateGeneratedPage(state, *cp.Candidate)
		if validationErr == nil {
			cp.ContractVersion = PromptVersion
			if err := r.repository.Save(ctx, cp); err != nil {
				return GeneratedPage{}, render.RenderedPage{}, cp, err
			}
			return *cp.Candidate, rendered, cp, nil
		}
		if strings.Contains(validationErr.Error(), "校验器异常") {
			return GeneratedPage{}, render.RenderedPage{}, cp, validationErr
		}
	}
	ctx, cancel := context.WithDeadline(ctx, cp.DeadlineAt)
	defer cancel()
	for {
		if err := ctx.Err(); err != nil {
			return GeneratedPage{}, render.RenderedPage{}, cp, err
		}
		var validationErr error
		if cp.ResponseSaved {
			validationErr = responseError(cp)
			var candidate GeneratedPage
			if validationErr == nil {
				validationErr = decodeJSON(cp.RawResponse, &candidate)
			}
			if validationErr == nil && (candidate.PageID != page.ID || candidate.Path != page.Path || strings.TrimSpace(candidate.HTML) == "") {
				validationErr = fmt.Errorf("页面返回身份、路径不匹配或正文为空")
			}
			if validationErr == nil {
				cp.Candidate = &candidate
			}
			cp.ResponseSaved = false
		}
		if validationErr == nil && cp.Candidate != nil {
			var rendered render.RenderedPage
			if cp.Candidate.PageID != page.ID || cp.Candidate.Path != page.Path {
				validationErr = fmt.Errorf("候选页面身份不匹配")
			} else {
				rendered, validationErr = safeValidateGeneratedPage(state, *cp.Candidate)
			}
			if validationErr == nil {
				cp.State = "validated"
				cp.ContractVersion = PromptVersion
				cp.LastError = ""
				if err := r.repository.Save(ctx, cp); err != nil {
					return GeneratedPage{}, render.RenderedPage{}, cp, err
				}
				return *cp.Candidate, rendered, cp, nil
			}
		}
		if validationErr != nil {
			cp.LastError = boundedCheckpointError(validationErr)
		}
		if err := r.repository.Save(ctx, cp); err != nil {
			return GeneratedPage{}, render.RenderedPage{}, cp, err
		}
		if validationErr != nil && strings.Contains(validationErr.Error(), "校验器异常") {
			return GeneratedPage{}, render.RenderedPage{}, cp, validationErr
		}
		if cp.Calls >= MaxModelCalls {
			return GeneratedPage{}, render.RenderedPage{}, cp, fmt.Errorf("%w: %s", ErrCallBudgetExhausted, cp.LastError)
		}
		request := prompt
		repair := cp.Candidate != nil && validationErr != nil
		if repair {
			request = repairPagePrompt(state, *cp.Candidate, validationErr)
		} else if cp.LastError != "" {
			request += "\n【上次输出问题，请纠正并返回完整JSON】\n" + cp.LastError
		}
		cp, err = r.call(ctx, cp, request, repair)
		if err != nil {
			if ctx.Err() != nil {
				return GeneratedPage{}, render.RenderedPage{}, cp, ctx.Err()
			}
			if !IsRetryableError(err) || cp.Calls >= MaxModelCalls {
				return GeneratedPage{}, render.RenderedPage{}, cp, err
			}
			if err := waitRetry(ctx, cp.Calls, err); err != nil {
				return GeneratedPage{}, render.RenderedPage{}, cp, err
			}
		}
	}
}

func safeValidateGeneratedPage(state *workflowState, page GeneratedPage) (rendered render.RenderedPage, err error) {
	defer func() {
		if recover() != nil {
			err = fmt.Errorf("页面校验器异常，已保留候选")
		}
	}()
	if len(page.HTML) > MaxHTMLBytes {
		return rendered, fmt.Errorf("页面HTML超过大小上限")
	}
	return validateGeneratedPage(state, page)
}

type memoryRepository struct {
	mu    sync.Mutex
	pages map[string]*Checkpoint
}

func cloneCheckpoint(cp *Checkpoint) *Checkpoint {
	if cp == nil {
		return nil
	}
	result := *cp
	if cp.Candidate != nil {
		candidate := *cp.Candidate
		result.Candidate = &candidate
	}
	if cp.Plan != nil {
		plan := *cp.Plan
		plan.Pages = append([]PagePlan(nil), cp.Plan.Pages...)
		result.Plan = &plan
	}
	return &result
}

func (r *memoryRepository) Load(ctx context.Context, pageID string) (*Checkpoint, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return cloneCheckpoint(r.pages[pageID]), nil
}

func (r *memoryRepository) Save(ctx context.Context, cp *Checkpoint) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.pages[cp.PageID] = cloneCheckpoint(cp)
	return nil
}

func (r *memoryRepository) BeginCall(ctx context.Context, pageID string) (*Checkpoint, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := r.pages[pageID]
	if cp == nil {
		return nil, fmt.Errorf("页面检查点不存在")
	}
	if cp.Calls >= MaxModelCalls {
		return nil, ErrCallBudgetExhausted
	}
	cp.Calls++
	cp.UsageUnknown++
	cp.State = "calling"
	return cloneCheckpoint(cp), nil
}
