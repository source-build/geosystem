package types

type AIDiagnosisAcceptDataContent struct {
	Input  AIDiagnosisAcceptDataContentInput  `json:"input"`
	Output AIDiagnosisAcceptDataContentOutput `json:"output"`
}

type AIDiagnosisAcceptDataContentInput struct {
	Question     string `json:"question"`
	Angle        string `json:"angle"`
	UserScenario string `json:"user_scenario"`
}

type AIDiagnosisAcceptDataContentOutput struct {
	Content       string   `json:"content"`
	Brief         string   `json:"brief"`
	Suggestions   []string `json:"suggestions"`
	HasSearch     bool     `json:"hasSearch"`
	SearchResults any      `json:"searchResults"`
}

type AIDiagnosisAcceptData struct {
	TaskID uint   `json:"task_id"`
	Type   string `json:"type"`
	Name   string `json:"name"`
	Finish bool   `json:"finish"`
	Data   string `json:"data"`
}

type PlatformAnalysisResult struct {
	Platform string `json:"platform"`

	Answers []AnswerAnalysisItem `json:"answers"`

	PlatformSummary PlatformSummaryItem `json:"platform_summary"`
}

type AnswerAnalysisItem struct {
	Question string `json:"question"`

	Angle string `json:"angle"`

	Sequence int `json:"sequence"`

	Mentioned bool `json:"mentioned"`

	MentionPosition *int `json:"mention_position"`

	MentionContextType *string `json:"mention_context_type"`

	MentionContextQuote *string `json:"mention_context_quote"`

	MentionDescription *string `json:"mention_description"`

	MentionedBrands []string `json:"mentioned_brands"`

	MentionedBrandsCount int `json:"mentioned_brands_count"`

	CompetitorBrands []string `json:"competitor_brands"`
}

type DiagnosisReferenceSourceCandidate struct {
	Index int    `json:"index"`
	Title string `json:"title"`
	URL   string `json:"url"`
}

type DiagnosisReferenceEnrichmentInput struct {
	Platform      string                              `json:"platform"`
	Sequence      int                                 `json:"sequence"`
	Question      string                              `json:"question"`
	Content       string                              `json:"content"`
	AllowedBrands []string                            `json:"allowed_brands"`
	Candidates    []DiagnosisReferenceSourceCandidate `json:"candidates"`
}

type DiagnosisReferenceEnrichmentResult struct {
	Answers []DiagnosisReferenceEnrichmentAnswer `json:"answers"`
}

type DiagnosisReferenceEnrichmentAnswer struct {
	Platform string                                   `json:"platform"`
	Sequence int                                      `json:"sequence"`
	Sources  []DiagnosisReferenceEnrichmentSourceItem `json:"sources"`
}

type DiagnosisReferenceEnrichmentSourceItem struct {
	SourceIndex  int      `json:"source_index"`
	LinkedBrands []string `json:"linked_brands"`
}

type AIDiagnosisDirectQuestionContent struct {
	Platform     string `json:"platform"`
	Question     string `json:"question"`
	Answer       string `json:"answer"`
	UserScenario string `json:"user_scenario,omitempty"`
	AiHasSearch  bool   `json:"ai_has_search,omitempty"`
}

type DiagnosisDirectQuestionAnalysisResult struct {
	Answers []DiagnosisDirectQuestionAnalysisItem `json:"answers"`
}

type DiagnosisDirectQuestionAnalysisItem struct {
	Platform string `json:"platform"`

	Attitude string `json:"attitude"`

	Quote string `json:"quote"`

	Evaluation string `json:"evaluation"`

	CompetitorBrands []string `json:"competitor_brands"`
}

type PlatformSummaryItem struct {
	Total int `json:"total"`

	MentionedCount int `json:"mentioned_count"`

	MentionRate any `json:"mention_rate"`

	AvgPosition any `json:"avg_position"`

	TopCompetitors []string `json:"top_competitors"`
}
