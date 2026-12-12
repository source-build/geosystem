package models

import (
	"encoding/json"
	"time"
)

// DiagnosisReportRow 保存普通 AI 诊断报告，文档字段沿用对外 JSON 结构。
type DiagnosisReportRow struct {
	ReportID  string          `gorm:"column:report_id;primaryKey"`                // 报告 ID，与文档中的 report_id 一致。
	TaskID    uint            `gorm:"column:task_id"`                             // 对应 MySQL 诊断任务的 ID。
	CreatedAt time.Time       `gorm:"column:created_at;autoCreateTime:false"`     // 任务创建时间，用于列表和看板。
	Document  json.RawMessage `gorm:"column:document;type:jsonb;serializer:json"` // 原始报告 JSON，保留未知字段和嵌套结构。
}

func (DiagnosisReportRow) TableName() string { return "sourcebuild-geo-diagnosis-report" }

type DiagnosisReportContextDistribution struct {
	Focus        int `json:"focus,omitempty"`
	Normal       int `json:"normal,omitempty"`
	Brief        int `json:"brief,omitempty"`
	Negative     int `json:"negative,omitempty"`
	NotMentioned int `json:"not_mentioned,omitempty"`
}

type DiagnosisReportAnswer struct {
	Platform     string `json:"platform,omitempty"`
	Question     string `json:"question,omitempty"`
	Angle        string `json:"angle,omitempty"`
	UserScenario string `json:"user_scenario,omitempty"`
	Sequence     int    `json:"sequence,omitempty"`

	AiHasSearch bool `json:"ai_has_search"`

	Mentioned           bool   `json:"mentioned"`
	MentionPosition     *int   `json:"mention_position,omitempty"`
	MentionContextType  string `json:"mention_context_type,omitempty"`
	MentionContextQuote string `json:"mention_context_quote,omitempty"`
	MentionDescription  string `json:"mention_description,omitempty"`

	MentionedBrands      []string                      `json:"mentioned_brands,omitempty"`
	MentionedBrandsCount int                           `json:"mentioned_brands_count,omitempty"`
	CompetitorBrands     []string                      `json:"competitor_brands,omitempty"`
	Sources              []DiagnosisReportAnswerSource `json:"sources,omitempty"`
}

type DiagnosisReportAnswerSource struct {
	Title        string   `json:"title,omitempty"`
	URL          string   `json:"url,omitempty"`
	LinkedBrands []string `json:"linked_brands,omitempty"`
}

type DiagnosisReportCompetitor struct {
	Brand               string                            `json:"brand,omitempty"`
	MentionedCount      int                               `json:"mentioned_count,omitempty"`
	MentionRate         float64                           `json:"mention_rate,omitempty"`
	AvgPosition         float64                           `json:"avg_position,omitempty"`
	MentionedPlatforms  []string                          `json:"mentioned_platforms,omitempty"`
	MentionedAngles     []string                          `json:"mentioned_angles,omitempty"`
	RecommendReasons    []string                          `json:"recommend_reasons,omitempty"`
	AiPositioning       string                            `json:"ai_positioning,omitempty"`
	StrongAngles        []string                          `json:"strong_angles,omitempty"`
	WeakAngles          []string                          `json:"weak_angles,omitempty"`
	AdvantageOverTarget string                            `json:"advantage_over_target,omitempty"`
	TopSources          []DiagnosisReportCompetitorSource `json:"top_sources,omitempty"`
}

type DiagnosisReportCompetitorSource struct {
	Title string `json:"title,omitempty"`
	URL   string `json:"url,omitempty"`
	Count int    `json:"count,omitempty"`
}

type DiagnosisReportPlatformSummary struct {
	Platform       string   `json:"platform,omitempty"`
	Total          int      `json:"total,omitempty"`
	MentionedCount int      `json:"mentioned_count,omitempty"`
	MentionRate    string   `json:"mention_rate,omitempty"`
	AvgPosition    string   `json:"avg_position,omitempty"`
	TopCompetitors []string `json:"top_competitors,omitempty"`
}

type DiagnosisReportAngleSummary struct {
	Angle                 string   `json:"angle,omitempty"`
	Question              string   `json:"question,omitempty"`
	Total                 int      `json:"total,omitempty"`
	MentionedCount        int      `json:"mentioned_count,omitempty"`
	MentionRate           float64  `json:"mention_rate,omitempty"`
	MentionedPlatforms    []string `json:"mentioned_platforms,omitempty"`
	NotMentionedPlatforms []string `json:"not_mentioned_platforms,omitempty"`
}

type DiagnosisReportDirectQuestionAnswer struct {
	Platform         string   `json:"platform,omitempty"`
	Question         string   `json:"question,omitempty"`
	UserScenario     string   `json:"user_scenario,omitempty"`
	AiHasSearch      bool     `json:"ai_has_search"`
	Attitude         string   `json:"attitude,omitempty"`
	Quote            string   `json:"quote,omitempty"`
	Evaluation       string   `json:"evaluation,omitempty"`
	CompetitorBrands []string `json:"competitor_brands,omitempty"`
}

type DiagnosisReportDirectQuestionAnalysis struct {
	Answers       []DiagnosisReportDirectQuestionAnswer `json:"answers,omitempty"`
	PositiveCount int                                   `json:"positive_count,omitempty"`
	NeutralCount  int                                   `json:"neutral_count,omitempty"`
	NegativeCount int                                   `json:"negative_count,omitempty"`
}

type DiagnosisReportPreviousComparison struct {
	PrevReportId           string     `json:"prev_report_id,omitempty"`
	PrevDiagnosedAt        *time.Time `json:"prev_diagnosed_at,omitempty"`
	MentionRateChange      float64    `json:"mention_rate_change,omitempty"`
	AvgPositionChange      float64    `json:"avg_position_change,omitempty"`
	MentionCountChange     int        `json:"mention_count_change,omitempty"`
	NewCompetitors         []string   `json:"new_competitors,omitempty"`
	DisappearedCompetitors []string   `json:"disappeared_competitors,omitempty"`
}

type DiagnosisReportGeneratedQuestion struct {
	Question     string `json:"question,omitempty"`
	Angle        string `json:"angle,omitempty"`
	UserScenario string `json:"user_scenario,omitempty"`
}

type DiagnosisReportBrandGapAnalysis struct {
	ContentGap              []string `json:"content_gap,omitempty"`
	ContextGap              []string `json:"context_gap,omitempty"`
	PositioningGap          string   `json:"positioning_gap,omitempty"`
	RootCauseIfNotMentioned string   `json:"root_cause_if_not_mentioned,omitempty"`
}

type DiagnosisReportPlatformInsight struct {
	Platform       string `json:"platform,omitempty"`
	BrandMentioned bool   `json:"brand_mentioned,omitempty"`
	PossibleReason string `json:"possible_reason,omitempty"`
	BrandDiversity string `json:"brand_diversity,omitempty"`
	ResponseStyle  string `json:"response_style,omitempty"`
}

type DiagnosisReportExecutiveSummary struct {
	OverallPosition string   `json:"overall_position,omitempty"`
	KeyFindings     []string `json:"key_findings,omitempty"`
	PriorityFocus   []string `json:"priority_focus,omitempty"`
}

type DiagnosisReportDocument struct {
	ReportId         string            `json:"report_id,omitempty"`
	TaskId           uint              `json:"task_id,omitempty"`
	BrandName        string            `json:"brand_name,omitempty"`
	CityCode         int64             `json:"city_code,omitempty"`
	CityName         string            `json:"city_name,omitempty"`
	IndustryKeywords []string          `json:"industry_keywords,omitempty"`
	Status           string            `json:"status,omitempty"`
	HandleFailAis    []string          `json:"handle_fail_ais,omitempty"`
	AiPlatforms      []string          `json:"ai_platforms,omitempty"`
	TotalAnswers     int               `json:"total_answers,omitempty"`
	CreatedAt        *time.Time        `json:"created_at,omitempty"`
	FinishedAt       *time.Time        `json:"finished_at,omitempty"`
	AiDurationSec    int64             `json:"ai_duration_sec,omitempty"`
	AiRawResponses   map[string]string `json:"ai_raw_responses,omitempty"`
	AiAnalysis       []interface{}     `json:"ai_analysis,omitempty"`

	BrandMentionCount int     `json:"brand_mention_count,omitempty"`
	BrandMentionRate  float64 `json:"brand_mention_rate,omitempty"`
	BrandAvgPosition  float64 `json:"brand_avg_position,omitempty"`
	BrandFirstCount   int     `json:"brand_first_count,omitempty"`
	BrandTop3Count    int     `json:"brand_top3_count,omitempty"`

	ContextDistribution *DiagnosisReportContextDistribution `json:"context_distribution,omitempty"`

	Answers []DiagnosisReportAnswer `json:"answers,omitempty"`

	Competitors []DiagnosisReportCompetitor `json:"competitors,omitempty"`

	PlatformSummary []DiagnosisReportPlatformSummary `json:"platform_summary,omitempty"`

	AngleSummary []DiagnosisReportAngleSummary `json:"angle_summary,omitempty"`

	DirectQuestionAnalysis *DiagnosisReportDirectQuestionAnalysis `json:"direct_question_analysis,omitempty"`

	PreviousComparison *DiagnosisReportPreviousComparison `json:"previous_comparison,omitempty"`

	BrandGapAnalysis    *DiagnosisReportBrandGapAnalysis `json:"brand_gap_analysis,omitempty"`
	PlatformInsights    []DiagnosisReportPlatformInsight `json:"platform_insights,omitempty"`
	ExecutiveSummary    *DiagnosisReportExecutiveSummary `json:"executive_summary,omitempty"`
	CoreDiagnosisStatus string                           `json:"core_diagnosis_status,omitempty"`
	CoreDiagnosis       *DiagnosisReportCoreDiagnosis    `json:"core_diagnosis,omitempty"`

	GeneratedQuestions []DiagnosisReportGeneratedQuestion `json:"generated_questions,omitempty"`
}
