package models

type DiagnosisReportCoreDiagnosis struct {
	CoreIssue   string                        `json:"core_issue"`
	Summary     string                        `json:"summary"`
	WhyPriority string                        `json:"why_priority"`
	KeyFindings []string                      `json:"key_findings"`
	Evidence    []DiagnosisReportCoreEvidence `json:"evidence"`
	NextSteps   []DiagnosisReportCoreStep     `json:"next_steps"`
	Limitations []string                      `json:"limitations"`
}

type DiagnosisReportCoreEvidence struct {
	Kind     string `json:"kind"`
	Platform string `json:"platform"`
	Question string `json:"question"`
	Quote    string `json:"quote"`
}

type DiagnosisReportCoreStep struct {
	Title         string `json:"title"`
	Description   string `json:"description"`
	EvidenceIndex int    `json:"evidence_index"`
}
