package specialdiagnosis

import (
	"errors"
	"strings"

	"sourcebuild.cn/code/microservices/geo/models"
)

type summaryEvidence struct {
	ID int `json:"id"`
	models.SpecialReportEvidence
}

type indexedFinding struct {
	Subject     string `json:"subject"`
	Finding     string `json:"finding"`
	EvidenceIDs []int  `json:"evidence_ids"`
}

type indexedReportSummary struct {
	Conclusion         string           `json:"conclusion"`
	PlatformGaps       []string         `json:"platform_gaps"`
	SampleLimits       []string         `json:"sample_limits"`
	BrandVisibility    []indexedFinding `json:"brand_visibility"`
	CompetitorInsights []indexedFinding `json:"competitor_insights"`
	SourceInsights     []indexedFinding `json:"source_insights"`
	DecisionGaps       []indexedFinding `json:"decision_gaps"`
	Conflicts          []indexedFinding `json:"conflicts"`
	ResearchPoints     []struct {
		Issue      string `json:"issue"`
		Direction  string `json:"direction"`
		EvidenceID int    `json:"evidence_id"`
	} `json:"research_points"`
}

type indexedPlatformAnalysis struct {
	Platform    string                   `json:"platform"`
	Mentioned   *bool                    `json:"mentioned"`
	Recommended *bool                    `json:"recommended"`
	Position    *int                     `json:"position"`
	Sentiment   string                   `json:"sentiment"`
	Competitors []string                 `json:"competitors"`
	EvidenceIDs []int                    `json:"evidence_ids"`
	Findings    []indexedPlatformFinding `json:"findings"`
	Citations   []indexedCitation        `json:"citations"`
}

type indexedPlatformFinding struct {
	Kind       string `json:"kind"`
	Subject    string `json:"subject"`
	Detail     string `json:"detail"`
	EvidenceID int    `json:"evidence_id"`
}

type indexedCitation struct {
	Title      string `json:"title"`
	URL        string `json:"url"`
	Role       string `json:"role"`
	EvidenceID int    `json:"evidence_id,omitempty"`
}

func buildSummaryEvidence(platforms []models.SpecialPlatformAnalysis, answers map[string]string) ([]indexedPlatformAnalysis, []summaryEvidence) {
	catalog := make([]summaryEvidence, 0)
	analyses := make([]indexedPlatformAnalysis, 0, len(platforms))
	for _, platform := range platforms {
		item := indexedPlatformAnalysis{
			Platform: platform.Platform, Mentioned: platform.Mentioned, Recommended: platform.Recommended,
			Position: platform.Position, Sentiment: platform.Sentiment, Competitors: platform.Competitors,
		}
		ids := make(map[string]int)
		add := func(excerpt string) int {
			if strings.TrimSpace(excerpt) == "" || !strings.Contains(answers[platform.Platform], excerpt) {
				return 0
			}
			if id := ids[excerpt]; id != 0 {
				return id
			}
			id := len(catalog) + 1
			catalog = append(catalog, summaryEvidence{ID: id, SpecialReportEvidence: models.SpecialReportEvidence{
				Platform: platform.Platform, Excerpt: excerpt,
			}})
			ids[excerpt] = id
			return id
		}
		for _, quote := range platform.Evidence {
			if id := add(quote); id != 0 {
				item.EvidenceIDs = append(item.EvidenceIDs, id)
			}
		}
		for _, finding := range platform.Findings {
			item.Findings = append(item.Findings, indexedPlatformFinding{
				Kind: finding.Kind, Subject: finding.Subject, Detail: finding.Detail, EvidenceID: add(finding.Evidence),
			})
		}
		for _, citation := range platform.Citations {
			id := add(citation.Evidence)
			if id == 0 {
				id = add(citation.URL)
			}
			if id == 0 {
				id = add(citation.Title)
			}
			item.Citations = append(item.Citations, indexedCitation{
				Title: citation.Title, URL: citation.URL, Role: citation.Role, EvidenceID: id,
			})
		}
		analyses = append(analyses, item)
	}
	return analyses, catalog
}

func resolveSummaryEvidence(draft indexedReportSummary, catalog []summaryEvidence) (models.SpecialDiagnosisSummary, error) {
	if strings.TrimSpace(draft.Conclusion) == "" {
		return models.SpecialDiagnosisSummary{}, errors.New("专项诊断汇总缺少结论")
	}
	omitted := false
	resolve := func(id int) (models.SpecialReportEvidence, bool) {
		if id < 1 || id > len(catalog) {
			return models.SpecialReportEvidence{}, false
		}
		return catalog[id-1].SpecialReportEvidence, true
	}
	findings := func(items []indexedFinding, minPlatforms int) []models.SpecialCrossPlatformFinding {
		var result []models.SpecialCrossPlatformFinding
		for _, item := range items {
			if strings.TrimSpace(item.Subject) == "" || strings.TrimSpace(item.Finding) == "" {
				omitted = true
				continue
			}
			evidence := make([]models.SpecialReportEvidence, 0, len(item.EvidenceIDs))
			seen := make(map[int]bool)
			platforms := make(map[string]bool)
			valid := true
			for _, id := range item.EvidenceIDs {
				excerpt, ok := resolve(id)
				if !ok {
					valid = false
					break
				}
				if !seen[id] {
					evidence = append(evidence, excerpt)
					seen[id] = true
					platforms[excerpt.Platform] = true
				}
			}
			if !valid || len(platforms) < minPlatforms {
				omitted = true
				continue
			}
			result = append(result, models.SpecialCrossPlatformFinding{Subject: item.Subject, Finding: item.Finding, Evidence: evidence})
		}
		return result
	}
	summary := models.SpecialDiagnosisSummary{
		Conclusion: draft.Conclusion, PlatformGaps: draft.PlatformGaps, SampleLimits: draft.SampleLimits,
		BrandVisibility: findings(draft.BrandVisibility, 1), CompetitorInsights: findings(draft.CompetitorInsights, 1),
		SourceInsights: findings(draft.SourceInsights, 1), DecisionGaps: findings(draft.DecisionGaps, 1),
		Conflicts: findings(draft.Conflicts, 2),
	}
	for _, point := range draft.ResearchPoints {
		excerpt, ok := resolve(point.EvidenceID)
		if !ok || strings.TrimSpace(point.Issue) == "" || strings.TrimSpace(point.Direction) == "" {
			omitted = true
			continue
		}
		summary.ResearchPoints = append(summary.ResearchPoints, models.SpecialResearchPoint{
			Issue: point.Issue, Platform: excerpt.Platform, Evidence: excerpt.Excerpt, Direction: point.Direction,
		})
	}
	if omitted {
		summary.SampleLimits = append(summary.SampleLimits, "部分发现无法关联到足够的原文证据，已省略。")
	}
	return summary, nil
}
