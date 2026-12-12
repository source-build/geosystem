package seodiagnose

import "testing"

func TestDesktopCapturePreservesPartialSnapshot(t *testing.T) {
	query := Query{Keyword: "蓝鲸GEO", Kind: "keyword", Status: "failed", Source: "desktop"}
	payload := `{"keyword":"蓝鲸GEO","status":"challenge","pages":[{"keyword":"蓝鲸GEO","page":1,"rows":[{"pagePosition":2,"type":"organic","title":"蓝鲸GEO","targetUrl":"https://ai.example.com/"},{"pagePosition":3,"type":"organic","title":"未解析","targetUrl":null}]}]}`

	query = decodeDesktopCapture(query, payload, "https://ai.example.com", "蓝鲸GEO", nil, 20)

	if query.Status != "success" || !query.CaptureIncomplete || query.CapturedPages != 1 || query.CaptureError == "" {
		t.Fatalf("capture status or provenance was lost: %+v", query)
	}
	if query.BestRank == nil || *query.BestRank != 2 || query.ResultsCount != 1 || query.UnverifiedCount != 1 {
		t.Fatalf("unexpected desktop results: %+v", query)
	}

	report := Report{Queries: []Query{query}}
	Aggregate(&report, nil)
	if report.Summary.KeywordSuccess != 0 || report.Summary.KeywordPartial != 1 || report.Summary.KeywordMatched != 0 {
		t.Fatalf("incomplete capture contributed to coverage: %+v", report.Summary)
	}
}

func TestDesktopCaptureRejectsMismatchedKeyword(t *testing.T) {
	query := Query{Keyword: "蓝鲸GEO", Kind: "keyword", Status: "failed", Source: "desktop"}
	query = decodeDesktopCapture(query, `{"keyword":"other","status":"success","pages":[]}`, "https://ai.example.com", "", nil, 10)
	if query.Status != "failed" || query.CaptureError == "" || query.ResultsCount != 0 {
		t.Fatalf("unexpected mismatched result: %+v", query)
	}
}

func TestDesktopCaptureCompletePageCanContainFewerResultsThanLimit(t *testing.T) {
	query := Query{Keyword: "蓝鲸GEO", Kind: "keyword", Status: "failed", Source: "desktop"}
	payload := `{"keyword":"蓝鲸GEO","status":"success","pages":[{"keyword":"蓝鲸GEO","page":1,"rows":[{"pagePosition":1,"type":"organic","title":"蓝鲸GEO","targetUrl":"https://ai.example.com/"}]}]}`

	query = decodeDesktopCapture(query, payload, "https://ai.example.com", "蓝鲸GEO", nil, 10)

	if query.Status != "success" || query.CaptureIncomplete || query.CapturedPages != 1 || query.ResultsCount != 1 {
		t.Fatalf("short complete page should remain successful: %+v", query)
	}
}
