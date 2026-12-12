package seodiagnose

import "sort"

func Aggregate(report *Report, tracked []string) {
	report.Summary = Summary{KeywordTotal: len(report.Queries), TrackedURLTotal: len(tracked)}
	report.Competitors = []Competitor{}
	report.TrackedURLs = []TrackedURL{}
	pages := map[string]bool{}
	competitors := map[string]*Competitor{}
	competitorKeywords := map[string]map[string]bool{}
	for _, url := range tracked {
		report.TrackedURLs = append(report.TrackedURLs, TrackedURL{URL: url, Keywords: []string{}})
	}
	for _, q := range report.Queries {
		if q.Status != "success" {
			report.Summary.KeywordFailed++
			continue
		}
		if q.UnverifiedCount > 0 || q.CaptureIncomplete {
			report.Summary.KeywordPartial++
		} else {
			report.Summary.KeywordSuccess++
		}
		if q.UnverifiedCount == 0 && !q.CaptureIncomplete && q.BestRank != nil {
			report.Summary.KeywordMatched++
			if *q.BestRank <= 3 {
				report.Summary.Top3Keywords++
			}
			if *q.BestRank <= 10 {
				report.Summary.Top10Keywords++
			}
		}
		report.Summary.OfficialResultCount += q.OfficialCount
		report.Summary.BrandMentionCount += q.BrandMentionCount
		for _, r := range q.Results {
			if r.Type != "organic" {
				continue
			}
			if r.IsOfficial {
				pages[r.URL] = true
			} else {
				c := competitors[r.Domain]
				if c == nil {
					c = &Competitor{Domain: r.Domain, BestRank: r.Rank}
					competitors[r.Domain] = c
					competitorKeywords[r.Domain] = map[string]bool{}
				}
				c.ResultCount++
				if r.Rank < c.BestRank {
					c.BestRank = r.Rank
				}
				competitorKeywords[r.Domain][q.Keyword] = true
			}
			for i := range report.TrackedURLs {
				t := &report.TrackedURLs[i]
				if t.URL != r.URL {
					continue
				}
				t.Found = true
				minRank(&t.BestRank, r.Rank)
				exists := false
				for _, k := range t.Keywords {
					if k == q.Keyword {
						exists = true
					}
				}
				if !exists {
					t.Keywords = append(t.Keywords, q.Keyword)
				}
			}
		}
	}
	if report.Summary.KeywordSuccess > 0 {
		report.Summary.KeywordCoverageRate = float64(report.Summary.KeywordMatched) * 100 / float64(report.Summary.KeywordSuccess)
	}
	report.Summary.UniqueOfficialPages = len(pages)
	for _, t := range report.TrackedURLs {
		if t.Found {
			report.Summary.TrackedURLFoundCount++
		}
	}
	for domain, c := range competitors {
		c.KeywordCount = len(competitorKeywords[domain])
		report.Competitors = append(report.Competitors, *c)
	}
	sort.Slice(report.Competitors, func(i, j int) bool {
		a, b := report.Competitors[i], report.Competitors[j]
		if a.KeywordCount != b.KeywordCount {
			return a.KeywordCount > b.KeywordCount
		}
		if a.BestRank != b.BestRank {
			return a.BestRank < b.BestRank
		}
		return a.Domain < b.Domain
	})
}

func Compare(report *Report, previousID *uint, previous *Report) {
	report.Comparison = Comparison{PreviousTaskID: previousID, Items: []ComparisonItem{}}
	old := map[string]Query{}
	if previous != nil {
		for _, q := range previous.Queries {
			old[q.Keyword] = q
		}
	}
	for _, q := range report.Queries {
		item := ComparisonItem{Keyword: q.Keyword, CurrentRank: q.BestRank, Change: "not_comparable"}
		p, ok := old[q.Keyword]
		if ok {
			item.PreviousRank = p.BestRank
		}
		if previous != nil && ok && q.Status == "success" && p.Status == "success" && q.UnverifiedCount == 0 && p.UnverifiedCount == 0 && !q.CaptureIncomplete && !p.CaptureIncomplete && q.Source == p.Source {
			switch {
			case p.BestRank == nil && q.BestRank == nil:
				item.Change = "not_found"
			case p.BestRank == nil:
				item.Change = "new"
			case q.BestRank == nil:
				item.Change = "lost"
			default:
				delta := *p.BestRank - *q.BestRank
				item.Delta = &delta
				item.Change = "unchanged"
				if delta > 0 {
					item.Change = "up"
				} else if delta < 0 {
					item.Change = "down"
				}
			}
		}
		report.Comparison.Items = append(report.Comparison.Items, item)
	}
}
