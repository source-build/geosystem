package types

import (
	"fmt"
	"strings"
	"time"
)

const (
	AIDiagnoseOptimizeReportTaskSummary           = "summary"
	AIDiagnoseOptimizeReportTaskCitationGap       = "citation_gap"
	AIDiagnoseOptimizeReportTaskContentAsset      = "content_asset"
	AIDiagnoseOptimizeReportTaskAuthorityPlan     = "authority_plan"
	AIDiagnoseOptimizeReportTaskExecutionOverview = "execution_overview"
	AIDiagnoseOptimizeReportTaskExecutionPhase    = "execution_phase"
	AIDiagnoseOptimizeReportTaskReDiagnosisPlan   = "rediagnosis_plan"
)

type AIDiagnoseOptimizeReportContent struct {
	Summary       AIDiagnoseOptimizeSummary         `json:"summary"`
	CitationGaps  []AIDiagnoseOptimizeCitationGap   `json:"citation_gaps"`
	ContentAssets []AIDiagnoseOptimizeContentAsset  `json:"content_assets"`
	AuthorityPlan []AIDiagnoseOptimizeAuthorityPlan `json:"authority_plan"`
	ExecutionPlan AIDiagnoseOptimizeExecutionPlan   `json:"execution_plan"`
	Extensions    map[string]any                    `json:"extensions"`
}

type AIDiagnoseOptimizeReportBlueprint struct {
	StrategyContext AIDiagnoseOptimizeStrategyContext `json:"strategy_context"`
	Tasks           []AIDiagnoseOptimizeReportTask    `json:"tasks"`
}

type AIDiagnoseOptimizeStrategyContext struct {
	BrandPositioning  string                      `json:"brand_positioning"`
	PriorityScenarios []string                    `json:"priority_scenarios"`
	CoreGaps          []AIDiagnoseOptimizeCoreGap `json:"core_gaps"`
	NinetyDayGoal     string                      `json:"ninety_day_goal"`
	Constraints       []string                    `json:"constraints"`
}

type AIDiagnoseOptimizeCoreGap struct {
	ID        string `json:"id"`
	Priority  string `json:"priority"`
	Statement string `json:"statement"`
}

type AIDiagnoseOptimizeReportTask struct {
	ID            string   `json:"id"`
	Type          string   `json:"type"`
	GapIDs        []string `json:"gap_ids,omitempty"`
	Focus         string   `json:"focus"`
	ExpectedCycle string   `json:"expected_cycle,omitempty"`
}

type AIDiagnoseOptimizeReportCheckpoint struct {
	Blueprint        AIDiagnoseOptimizeReportBlueprint `json:"blueprint"`
	NextTaskIndex    int                               `json:"next_task_index"`
	CompletedTaskIDs []string                          `json:"completed_task_ids"`
	RunningTaskID    string                            `json:"running_task_id"`
	LeaseExpiresAt   time.Time                         `json:"lease_expires_at"`
}

type AIDiagnoseOptimizeSummary struct {
	CitationReadinessScore int    `json:"citation_readiness_score"`
	CurrentAssessment      string `json:"current_assessment"`
	PrimaryBlocker         string `json:"primary_blocker"`
	TopOpportunity         string `json:"top_opportunity"`
	CoreStrategy           string `json:"core_strategy"`
	ExpectedOutcome        string `json:"expected_outcome"`
}

type AIDiagnoseOptimizeCitationGap struct {
	Priority            string `json:"priority"`
	GapType             string `json:"gap_type"`
	DiagnosisEvidence   string `json:"diagnosis_evidence"`
	WhyItBlocksCitation string `json:"why_it_blocks_citation"`
	RecommendedAction   string `json:"recommended_action"`
	ExpectedSignal      string `json:"expected_signal"`
	EstimatedCycle      string `json:"estimated_cycle"`
}

type AIDiagnoseOptimizeContentAsset struct {
	Priority           string   `json:"priority"`
	AssetType          string   `json:"asset_type"`
	Title              string   `json:"title"`
	DiagnosisEvidence  string   `json:"diagnosis_evidence"`
	TargetQuestions    []string `json:"target_questions"`
	ContentOutline     []string `json:"content_outline"`
	CitationElements   []string `json:"citation_elements"`
	WhyItHelps         string   `json:"why_it_helps"`
	AcceptanceCriteria string   `json:"acceptance_criteria"`
	EstimatedCycle     string   `json:"estimated_cycle"`
}

type AIDiagnoseOptimizeAuthorityPlan struct {
	Priority          string   `json:"priority"`
	ChannelType       string   `json:"channel_type"`
	TargetDirection   string   `json:"target_direction"`
	DiagnosisEvidence string   `json:"diagnosis_evidence"`
	Action            string   `json:"action"`
	EvidenceToBuild   []string `json:"evidence_to_build"`
	WhyItHelps        string   `json:"why_it_helps"`
	EstimatedCycle    string   `json:"estimated_cycle"`
	SuccessMetric     string   `json:"success_metric"`
}

type AIDiagnoseOptimizeExecutionPlan struct {
	OverallGoal     string                             `json:"overall_goal"`
	Phases          []AIDiagnoseOptimizeExecutionPhase `json:"phases"`
	ReDiagnosisPlan AIDiagnoseOptimizeReDiagnosisPlan  `json:"rediagnosis_plan"`
}

type AIDiagnoseOptimizeExecutionPhase struct {
	Period  string                     `json:"period"`
	Goal    string                     `json:"goal"`
	Actions []AIDiagnoseOptimizeAction `json:"actions"`
}

type AIDiagnoseOptimizeAction struct {
	Priority          string `json:"priority"`
	DiagnosisEvidence string `json:"diagnosis_evidence"`
	Action            string `json:"action"`
	WhyItHelps        string `json:"why_it_helps"`
	OwnerType         string `json:"owner_type"`
	SuccessMetric     string `json:"success_metric"`
	EstimatedCycle    string `json:"estimated_cycle"`
}

type AIDiagnoseOptimizeReDiagnosisPlan struct {
	RecommendedAfter string `json:"recommended_after"`
	Focus            string `json:"focus"`
}

func (r *AIDiagnoseOptimizeReportContent) Validate() error {
	if r == nil {
		return fmt.Errorf("优化报告内容不能为空")
	}
	if err := r.Summary.Validate(); err != nil {
		return err
	}
	if len(r.CitationGaps) == 0 || len(r.ContentAssets) == 0 || len(r.AuthorityPlan) == 0 || len(r.ExecutionPlan.Phases) == 0 {
		return fmt.Errorf("优化报告缺少核心建议")
	}
	for _, item := range r.CitationGaps {
		if err := item.Validate(); err != nil {
			return err
		}
	}
	for _, item := range r.ContentAssets {
		if err := item.Validate(); err != nil {
			return err
		}
	}
	for _, item := range r.AuthorityPlan {
		if err := item.Validate(); err != nil {
			return err
		}
	}
	if err := r.ExecutionPlan.Validate(); err != nil {
		return err
	}
	if r.Extensions == nil {
		r.Extensions = map[string]any{}
	}
	return nil
}

func (b *AIDiagnoseOptimizeReportBlueprint) Validate() error {
	if b == nil || len(b.Tasks) == 0 {
		return fmt.Errorf("优化报告生成任务不能为空")
	}
	if err := requireFields(b.StrategyContext.BrandPositioning, b.StrategyContext.NinetyDayGoal); err != nil || len(b.StrategyContext.PriorityScenarios) == 0 || len(b.StrategyContext.CoreGaps) == 0 || len(b.StrategyContext.Constraints) == 0 {
		return fmt.Errorf("优化报告策略总纲不完整")
	}
	gapIDs := make(map[string]struct{}, len(b.StrategyContext.CoreGaps))
	for _, gap := range b.StrategyContext.CoreGaps {
		if err := validatePriority(gap.Priority); err != nil || requireFields(gap.ID, gap.Statement) != nil {
			return fmt.Errorf("优化报告策略总纲缺口不完整")
		}
		if _, ok := gapIDs[gap.ID]; ok {
			return fmt.Errorf("优化报告策略总纲缺口id重复")
		}
		gapIDs[gap.ID] = struct{}{}
	}
	seenIDs := make(map[string]struct{}, len(b.Tasks))
	counts := make(map[string]int)
	for _, task := range b.Tasks {
		if _, ok := seenIDs[task.ID]; ok {
			return fmt.Errorf("优化报告生成任务id重复")
		}
		seenIDs[task.ID] = struct{}{}
		if err := requireFields(task.ID, task.Type, task.Focus); err != nil {
			return fmt.Errorf("优化报告生成任务不完整")
		}
		if !isAIDiagnoseOptimizeReportTaskType(task.Type) {
			return fmt.Errorf("优化报告生成任务类型无效")
		}
		for _, gapID := range task.GapIDs {
			if _, ok := gapIDs[gapID]; !ok {
				return fmt.Errorf("优化报告生成任务关联未知缺口")
			}
		}
		counts[task.Type]++
	}
	if counts[AIDiagnoseOptimizeReportTaskSummary] != 1 || counts[AIDiagnoseOptimizeReportTaskExecutionOverview] != 1 || counts[AIDiagnoseOptimizeReportTaskReDiagnosisPlan] != 1 || counts[AIDiagnoseOptimizeReportTaskCitationGap] == 0 || counts[AIDiagnoseOptimizeReportTaskContentAsset] == 0 || counts[AIDiagnoseOptimizeReportTaskAuthorityPlan] == 0 || counts[AIDiagnoseOptimizeReportTaskExecutionPhase] == 0 {
		return fmt.Errorf("优化报告生成任务模块不完整")
	}
	return nil
}

func (s AIDiagnoseOptimizeSummary) Validate() error {
	if s.CitationReadinessScore < 0 || s.CitationReadinessScore > 100 {
		return fmt.Errorf("引用准备度评分必须在0到100之间")
	}
	if err := requireFields(s.CurrentAssessment, s.PrimaryBlocker, s.TopOpportunity, s.CoreStrategy, s.ExpectedOutcome); err != nil {
		return fmt.Errorf("优化报告概览不完整")
	}
	return nil
}

func (i AIDiagnoseOptimizeCitationGap) Validate() error {
	if err := validatePriority(i.Priority); err != nil {
		return err
	}
	if err := requireFields(i.GapType, i.DiagnosisEvidence, i.WhyItBlocksCitation, i.RecommendedAction, i.ExpectedSignal, i.EstimatedCycle); err != nil {
		return fmt.Errorf("引用缺口内容不完整")
	}
	return nil
}

func (i AIDiagnoseOptimizeContentAsset) Validate() error {
	if err := validatePriority(i.Priority); err != nil {
		return err
	}
	if err := requireFields(i.AssetType, i.Title, i.DiagnosisEvidence, i.WhyItHelps, i.AcceptanceCriteria, i.EstimatedCycle); err != nil || len(i.TargetQuestions) == 0 || len(i.ContentOutline) == 0 || len(i.CitationElements) == 0 {
		return fmt.Errorf("内容资产建议不完整")
	}
	return nil
}

func (i AIDiagnoseOptimizeAuthorityPlan) Validate() error {
	if err := validatePriority(i.Priority); err != nil {
		return err
	}
	if err := requireFields(i.ChannelType, i.TargetDirection, i.DiagnosisEvidence, i.Action, i.WhyItHelps, i.EstimatedCycle, i.SuccessMetric); err != nil || len(i.EvidenceToBuild) == 0 {
		return fmt.Errorf("权威建设计划不完整")
	}
	return nil
}

func (p AIDiagnoseOptimizeExecutionPlan) Validate() error {
	if err := requireFields(p.OverallGoal, p.ReDiagnosisPlan.RecommendedAfter, p.ReDiagnosisPlan.Focus); err != nil {
		return fmt.Errorf("执行计划不完整")
	}
	for _, phase := range p.Phases {
		if err := requireFields(phase.Period, phase.Goal); err != nil || len(phase.Actions) == 0 {
			return fmt.Errorf("执行阶段不完整")
		}
		for _, action := range phase.Actions {
			if err := validatePriority(action.Priority); err != nil {
				return err
			}
			if err := requireFields(action.DiagnosisEvidence, action.Action, action.WhyItHelps, action.OwnerType, action.SuccessMetric, action.EstimatedCycle); err != nil {
				return fmt.Errorf("执行动作不完整")
			}
		}
	}
	return nil
}

func isAIDiagnoseOptimizeReportTaskType(taskType string) bool {
	switch taskType {
	case AIDiagnoseOptimizeReportTaskSummary, AIDiagnoseOptimizeReportTaskCitationGap, AIDiagnoseOptimizeReportTaskContentAsset, AIDiagnoseOptimizeReportTaskAuthorityPlan, AIDiagnoseOptimizeReportTaskExecutionOverview, AIDiagnoseOptimizeReportTaskExecutionPhase, AIDiagnoseOptimizeReportTaskReDiagnosisPlan:
		return true
	default:
		return false
	}
}

func validatePriority(priority string) error {
	switch priority {
	case "P0", "P1", "P2":
		return nil
	default:
		return fmt.Errorf("建议优先级必须为P0、P1或P2")
	}
}

func requireFields(fields ...string) error {
	for _, field := range fields {
		if strings.TrimSpace(field) == "" {
			return fmt.Errorf("必填字段不能为空")
		}
	}
	return nil
}
