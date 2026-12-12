package specialdiagnosis

import (
	"encoding/json"
	"strings"

	special "sourcebuild.cn/code/microservices/geo/internal/specialdiagnosis"

	"sourcebuild.cn/code/microservices/geo/models"
)

type wordCaptureProgress struct {
	Total      int `json:"total"`
	Finished   int `json:"finished"`
	Successful int `json:"successful"`
}

type wordPlatformResult struct {
	Mentioned   *bool    `json:"mentioned"`
	Position    *int     `json:"position"`
	Recommended *bool    `json:"recommended"`
	Sentiment   string   `json:"sentiment"`
	Competitors []string `json:"competitors,omitempty"`
	Citations   int      `json:"citations"`
}

type wordPlatformSummary struct {
	WordID               uint                `json:"-"`
	Platform             string              `json:"platform"`
	Status               string              `json:"status"`
	CaptureFailureReason string              `json:"capture_failure_reason,omitempty"`
	Analyzed             bool                `json:"-"`
	Analyzing            bool                `json:"-"`
	AnalysisAttempts     int                 `json:"-"`
	Result               *wordPlatformResult `json:"result,omitempty" gorm:"-"`
}

func platformBatchProgress(word models.SpecialDiagnosisWord, captures []wordPlatformSummary) *special.ReportProgress {
	if word.Status != "pending" && word.Status != "collecting" {
		return nil
	}
	result := special.ReportProgress{Stage: "platform"}
	for _, capture := range captures {
		if capture.Status != "done" {
			continue
		}
		result.Total++
		if capture.Analyzed {
			result.Completed++
		} else if capture.Analyzing {
			result.Platform = capture.Platform
			result.Retrying = capture.AnalysisAttempts > 1
		}
	}
	if result.Total == 0 {
		return nil
	}
	return &result
}

type wordInsightFinding struct {
	Subject string `json:"subject"`
	Finding string `json:"finding"`
}

type wordInsightSummary struct {
	Conclusion     string                               `json:"conclusion,omitempty"`
	PlatformGaps   []string                             `json:"platform_gaps,omitempty"`
	KeyFindings    []wordInsightFinding                 `json:"key_findings,omitempty"`
	Competitors    []string                             `json:"competitors,omitempty"`
	ResearchCount  int                                  `json:"research_count"`
	ResearchPoints []models.SpecialResearchPoint        `json:"research_points,omitempty"`
	ConflictCount  int                                  `json:"conflict_count"`
	Conflicts      []models.SpecialCrossPlatformFinding `json:"conflicts,omitempty"`
	Comparison     *models.SpecialDiagnosisComparison   `json:"comparison,omitempty"`
}

type wordSummary struct {
	specialWordResponse
	Metrics         *models.SpecialDiagnosisMetrics `json:"metrics,omitempty"`
	ReportVersion   int                             `json:"report_version,omitempty"`
	CompetitorCount *int                            `json:"competitor_count,omitempty"`
	CaptureProgress *wordCaptureProgress            `json:"capture_progress,omitempty"`
	Platforms       []wordPlatformSummary           `json:"platform_summaries,omitempty"`
	Insight         *wordInsightSummary             `json:"insight,omitempty"`
}

func (item *wordSummary) addMetrics(rawReport string, captures []wordPlatformSummary) {
	item.Platforms = captures
	progress := wordCaptureProgress{Total: len(captures)}
	for _, capture := range captures {
		switch capture.Status {
		case "done":
			progress.Successful++
			progress.Finished++
		case "failed", "timeout", "unavailable":
			progress.Finished++
		}
	}
	item.CaptureProgress = &progress

	var report struct {
		Version   int
		Metrics   *models.SpecialDiagnosisMetrics
		Platforms []struct {
			Platform    string
			Mentioned   *bool
			Position    *int
			Recommended *bool
			Sentiment   string
			Competitors []string
			Citations   []json.RawMessage
		}
		CompetitorSummary []struct {
			Name string
		} `json:"competitor_summary"`
		Summary struct {
			Conclusion         string
			PlatformGaps       []string                      `json:"platform_gaps"`
			BrandVisibility    []wordInsightFinding          `json:"brand_visibility"`
			CompetitorInsights []wordInsightFinding          `json:"competitor_insights"`
			SourceInsights     []wordInsightFinding          `json:"source_insights"`
			ResearchPoints     []models.SpecialResearchPoint `json:"research_points"`
			Conflicts          []models.SpecialCrossPlatformFinding
		}
		Comparison *models.SpecialDiagnosisComparison
	}
	if rawReport == "" || json.Unmarshal([]byte(rawReport), &report) != nil || report.Version < 1 || report.Version > 3 || report.Metrics == nil {
		return
	}
	item.Metrics = report.Metrics
	item.ReportVersion = report.Version

	results := make(map[string]*wordPlatformResult, len(report.Platforms))
	for _, platform := range report.Platforms {
		results[platform.Platform] = &wordPlatformResult{
			Mentioned: platform.Mentioned, Position: platform.Position, Recommended: platform.Recommended,
			Sentiment: platform.Sentiment, Competitors: previewTexts(platform.Competitors, 2), Citations: len(platform.Citations),
		}
	}
	for i := range item.Platforms {
		if item.Platforms[i].Status == "done" {
			item.Platforms[i].Result = results[item.Platforms[i].Platform]
		}
	}

	item.Insight = &wordInsightSummary{
		Conclusion: strings.TrimSpace(report.Summary.Conclusion), PlatformGaps: previewTexts(report.Summary.PlatformGaps, 3),
		ResearchCount: len(report.Summary.ResearchPoints), ConflictCount: len(report.Summary.Conflicts), Comparison: report.Comparison,
	}
	item.Insight.Conflicts = report.Summary.Conflicts[:min(len(report.Summary.Conflicts), 3)]
	item.Insight.ResearchPoints = report.Summary.ResearchPoints[:min(len(report.Summary.ResearchPoints), 3)]
	for _, group := range [][]wordInsightFinding{report.Summary.BrandVisibility, report.Summary.CompetitorInsights, report.Summary.SourceInsights} {
		for _, finding := range group {
			if strings.TrimSpace(finding.Finding) != "" {
				item.Insight.KeyFindings = append(item.Insight.KeyFindings, finding)
				break
			}
		}
	}
	if report.Version >= 2 {
		count := len(report.CompetitorSummary)
		item.CompetitorCount = &count
		var names []string
		for _, competitor := range report.CompetitorSummary {
			names = append(names, competitor.Name)
		}
		item.Insight.Competitors = previewTexts(names, 4)
	}
}

func previewTexts(values []string, limit int) []string {
	var result []string
	for _, value := range values {
		if text := strings.TrimSpace(value); text != "" {
			result = append(result, text)
			if len(result) == limit {
				break
			}
		}
	}
	return result
}
