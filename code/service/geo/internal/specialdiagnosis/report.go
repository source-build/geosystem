package specialdiagnosis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"sourcebuild.cn/code/microservices/geo/models"
)

const continueJSONPrompt = "上一条 JSON 被截断。请从最后一个字符继续，只返回缺失的后缀，不重复已有字符，不使用 Markdown。"

func decodeReportJSON(content string, target any) error {
	return json.Unmarshal([]byte(reportJSONBody(content)), target)
}

func reportJSONBody(content string) string {
	content = strings.TrimSpace(content)
	if strings.HasPrefix(content, "```") {
		if _, body, ok := strings.Cut(content, "\n"); ok {
			content = strings.TrimSpace(strings.TrimSuffix(body, "```"))
		}
	}
	return content
}

func validatePlatformAnalysis(item *models.SpecialPlatformAnalysis, answer string) error {
	if item.Mentioned == nil {
		return errors.New("缺少品牌提及判断")
	}
	if item.Recommended == nil {
		return errors.New("缺少是否明确推荐的判断")
	}
	switch item.Sentiment {
	case "positive", "neutral", "negative", "unknown":
	default:
		return errors.New("情感倾向无效")
	}
	if (!*item.Mentioned && *item.Recommended) ||
		(item.Position != nil && (!*item.Recommended || *item.Position < 1)) {
		return errors.New("品牌提及与推荐位置不一致")
	}
	inAnswer := func(value string) bool {
		return strings.TrimSpace(value) != "" && strings.Contains(answer, value)
	}
	item.Evidence = slices.DeleteFunc(item.Evidence, func(evidence string) bool {
		return !inAnswer(evidence)
	})
	if *item.Mentioned && len(item.Evidence) == 0 {
		return errors.New("缺少品牌提及依据")
	}

	seenSources := make(map[string]bool)
	item.Citations = slices.DeleteFunc(item.Citations, func(citation models.SpecialCitation) bool {
		switch citation.Role {
		case "target_official", "competitor_official":
			if !inAnswer(citation.Evidence) {
				return true
			}
		case "third_party", "unknown":
		default:
			return true
		}
		if citation.SourceIndex != 0 {
			if citation.SourceIndex < 1 || citation.Title == "" || citation.URL == "" ||
				strings.TrimSpace(citation.Subject) == "" || !inAnswer(citation.Evidence) || seenSources[citation.URL] {
				return true
			}
			seenSources[citation.URL] = true
			return false
		}
		return (citation.Title == "" && citation.URL == "") ||
			(citation.Title != "" && !inAnswer(citation.Title)) ||
			(citation.URL != "" && !inAnswer(citation.URL))
	})
	for i := range item.Citations {
		if !inAnswer(item.Citations[i].Evidence) {
			item.Citations[i].Evidence = ""
		}
	}
	item.Competitors = slices.DeleteFunc(item.Competitors, func(competitor string) bool {
		return !inAnswer(competitor)
	})
	item.Findings = slices.DeleteFunc(item.Findings, func(finding models.SpecialAnswerFinding) bool {
		switch finding.Kind {
		case "strength", "limitation", "comparison", "specification", "price", "decision_factor", "verification", "inclusion", "exclusion", "alternative", "decision_gap":
			return strings.TrimSpace(finding.Detail) == "" || strings.TrimSpace(finding.Subject) == "" || !inAnswer(finding.Evidence)
		default:
			return true
		}
	})
	return nil
}

func summarizeSinglePlatform(platform models.SpecialPlatformAnalysis, brand string) models.SpecialDiagnosisSummary {
	target := strings.TrimSpace(brand)
	if target == "" {
		target = "目标品牌"
	}
	observation := "未提及" + target
	if *platform.Mentioned {
		observation = "提及" + target + "，未明确推荐"
	}
	if *platform.Recommended {
		observation = "明确推荐" + target
		if platform.Position != nil {
			observation += fmt.Sprintf("，推荐位置第 %d", *platform.Position)
		}
	}
	summary := models.SpecialDiagnosisSummary{
		Conclusion:   "本次有效平台回答" + observation + "。",
		PlatformGaps: []string{},
		SampleLimits: []string{"本次只有一个平台的有效回答，结论限于该回答。"},
	}
	for _, finding := range platform.Findings {
		item := models.SpecialCrossPlatformFinding{
			Subject: finding.Subject, Finding: finding.Detail,
			Evidence: []models.SpecialReportEvidence{{Platform: platform.Platform, Excerpt: finding.Evidence}},
		}
		switch finding.Kind {
		case "inclusion", "exclusion":
			summary.BrandVisibility = append(summary.BrandVisibility, item)
		case "comparison", "alternative":
			summary.CompetitorInsights = append(summary.CompetitorInsights, item)
		case "limitation", "decision_gap", "verification":
			summary.DecisionGaps = append(summary.DecisionGaps, item)
		default:
		}
	}
	return summary
}

func analysisFailureReason(err error) string {
	var syntax *json.SyntaxError
	var invalidType *json.UnmarshalTypeError
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return "模型调用超时"
	case errors.As(err, &syntax), errors.As(err, &invalidType), errors.Is(err, io.ErrUnexpectedEOF):
		return "模型返回的数据格式无效"
	default:
		return "模型调用失败或分析结果未通过校验"
	}
}

func completeBatchEntries(raw string) []json.RawMessage {
	decoder := json.NewDecoder(strings.NewReader(reportJSONBody(raw)))
	if token, err := decoder.Token(); err != nil || token != json.Delim('{') {
		return nil
	}
	for decoder.More() {
		field, err := decoder.Token()
		if err != nil {
			return nil
		}
		if field != "results" {
			var ignored json.RawMessage
			if decoder.Decode(&ignored) != nil {
				return nil
			}
			continue
		}
		if token, err := decoder.Token(); err != nil || token != json.Delim('[') {
			return nil
		}
		var results []json.RawMessage
		for decoder.More() {
			var entry json.RawMessage
			if decoder.Decode(&entry) != nil {
				break
			}
			results = append(results, entry)
		}
		return results
	}
	return nil
}
