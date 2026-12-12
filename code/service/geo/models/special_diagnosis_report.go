package models

type SpecialDiagnosisReport struct {
	Version           int                         `json:"version"`
	Metrics           SpecialDiagnosisMetrics     `json:"metrics"`
	Platforms         []SpecialPlatformAnalysis   `json:"platforms"`
	CompetitorSummary []SpecialCompetitorSummary  `json:"competitor_summary,omitempty"`
	Summary           SpecialDiagnosisSummary     `json:"summary"`
	Comparison        *SpecialDiagnosisComparison `json:"comparison,omitempty"`
}

type SpecialDiagnosisMetrics struct {
	AnalyzedPlatforms           int            `json:"analyzed_platforms"`
	Mentioned                   int            `json:"mentioned"`
	MentionRate                 float64        `json:"mention_rate"`
	FirstPosition               int            `json:"first_position"`
	AveragePosition             *float64       `json:"average_position"`
	TopThree                    int            `json:"top_three"`
	RankedPlatforms             int            `json:"ranked_platforms"`
	Recommended                 int            `json:"recommended"`
	FindingCounts               map[string]int `json:"finding_counts"`
	Citations                   int            `json:"citations"`
	TargetOfficialPlatforms     int            `json:"target_official_platforms"`
	CompetitorOfficialPlatforms int            `json:"competitor_official_platforms"`
	AlternativePlatforms        int            `json:"alternative_platforms"`
}

type SpecialPlatformAnalysis struct {
	Platform             string                 `json:"platform"`
	Mentioned            *bool                  `json:"mentioned"`
	Position             *int                   `json:"position"`
	Recommended          *bool                  `json:"recommended"`
	Findings             []SpecialAnswerFinding `json:"findings"`
	Sentiment            string                 `json:"sentiment"`
	Evidence             []string               `json:"evidence"`
	Competitors          []string               `json:"competitors"`
	Citations            []SpecialCitation      `json:"citations"`
	SourceCandidateCount int                    `json:"source_candidate_count,omitempty"`
	SourceSubmittedCount int                    `json:"source_submitted_count,omitempty"`
	AnswerTruncated      bool                   `json:"answer_truncated,omitempty"`
	CoreOnly             bool                   `json:"core_only,omitempty"`
}

type SpecialCitation struct {
	Title       string `json:"title"`
	URL         string `json:"url"`
	Role        string `json:"role,omitempty"`
	Evidence    string `json:"evidence,omitempty"`
	SourceIndex int    `json:"source_index,omitempty"`
	Subject     string `json:"subject,omitempty"`
}

type SpecialDiagnosisSummary struct {
	Conclusion         string                        `json:"conclusion"`
	PlatformGaps       []string                      `json:"platform_gaps"`
	ResearchPoints     []SpecialResearchPoint        `json:"research_points,omitempty"`
	BrandVisibility    []SpecialCrossPlatformFinding `json:"brand_visibility,omitempty"`
	CompetitorInsights []SpecialCrossPlatformFinding `json:"competitor_insights,omitempty"`
	SourceInsights     []SpecialCrossPlatformFinding `json:"source_insights,omitempty"`
	DecisionGaps       []SpecialCrossPlatformFinding `json:"decision_gaps,omitempty"`
	Conflicts          []SpecialCrossPlatformFinding `json:"conflicts,omitempty"`
	SampleLimits       []string                      `json:"sample_limits,omitempty"`
}

type SpecialCrossPlatformFinding struct {
	Subject  string                  `json:"subject"`
	Finding  string                  `json:"finding"`
	Evidence []SpecialReportEvidence `json:"evidence"`
}

type SpecialReportEvidence struct {
	Platform string `json:"platform"`
	Excerpt  string `json:"excerpt"`
}

type SpecialAnswerFinding struct {
	Kind     string `json:"kind"`
	Subject  string `json:"subject"`
	Detail   string `json:"detail"`
	Evidence string `json:"evidence"`
}

type SpecialCompetitorSummary struct {
	Name      string   `json:"name"`
	Platforms []string `json:"platforms"`
}

type SpecialResearchPoint struct {
	Issue     string `json:"issue"`
	Platform  string `json:"platform"`
	Evidence  string `json:"evidence"`
	Direction string `json:"direction"`
}

type SpecialDiagnosisComparison struct {
	TaskID               uint    `json:"task_id"`
	WordID               uint    `json:"word_id"`
	MentionRateChange    float64 `json:"mention_rate_change"`
	RecommendedChange    int     `json:"recommended_change"`
	TargetOfficialChange int     `json:"target_official_change"`
	AlternativeChange    int     `json:"alternative_change"`
}
