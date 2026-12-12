package seodiagnose

type Result struct {
	Rank                int    `json:"rank"`
	Type                string `json:"type"`
	Title               string `json:"title"`
	URL                 string `json:"url"`
	Domain              string `json:"domain"`
	Snippet             string `json:"snippet"`
	IsOfficial          bool   `json:"is_official"`
	BrandMentioned      bool   `json:"brand_mentioned"`
	TitleKeywordMatch   bool   `json:"title_keyword_match"`
	SnippetKeywordMatch bool   `json:"snippet_keyword_match"`
	IsTrackedURL        bool   `json:"is_tracked_url"`
}

type Query struct {
	upstreamStatus      int
	upstreamRequestID   string
	Keyword             string   `json:"keyword"`
	Kind                string   `json:"kind"`
	Status              string   `json:"status"`
	Error               string   `json:"error"`
	Source              string   `json:"source,omitempty"`
	CapturedPages       int      `json:"captured_pages,omitempty"`
	CaptureIncomplete   bool     `json:"capture_incomplete,omitempty"`
	CaptureError        string   `json:"capture_error,omitempty"`
	UnverifiedCount     int      `json:"unverified_count,omitempty"`
	ResultsCount        int      `json:"results_count"`
	OfficialCount       int      `json:"official_count"`
	BestRank            *int     `json:"best_rank"`
	BrandMentionCount   int      `json:"brand_mention_count"`
	TitleKeywordCount   int      `json:"title_keyword_count"`
	SnippetKeywordCount int      `json:"snippet_keyword_count"`
	Results             []Result `json:"results"`
}

type Summary struct {
	KeywordTotal         int     `json:"keyword_total"`
	KeywordSuccess       int     `json:"keyword_success"`
	KeywordFailed        int     `json:"keyword_failed"`
	KeywordPartial       int     `json:"keyword_partial,omitempty"`
	KeywordMatched       int     `json:"keyword_matched"`
	KeywordCoverageRate  float64 `json:"keyword_coverage_rate"`
	Top3Keywords         int     `json:"top3_keywords"`
	Top10Keywords        int     `json:"top10_keywords"`
	OfficialResultCount  int     `json:"official_result_count"`
	UniqueOfficialPages  int     `json:"unique_official_pages"`
	BrandMentionCount    int     `json:"brand_mention_count"`
	TrackedURLTotal      int     `json:"tracked_url_total"`
	TrackedURLFoundCount int     `json:"tracked_url_found_count"`
}

type Competitor struct {
	Domain       string `json:"domain"`
	KeywordCount int    `json:"keyword_count"`
	ResultCount  int    `json:"result_count"`
	BestRank     int    `json:"best_rank"`
}

type TrackedURL struct {
	URL      string   `json:"url"`
	Found    bool     `json:"found"`
	Keywords []string `json:"keywords"`
	BestRank *int     `json:"best_rank"`
}

type ComparisonItem struct {
	Keyword      string `json:"keyword"`
	PreviousRank *int   `json:"previous_rank"`
	CurrentRank  *int   `json:"current_rank"`
	Change       string `json:"change"`
	Delta        *int   `json:"delta"`
}

type Comparison struct {
	PreviousTaskID *uint            `json:"previous_task_id"`
	Items          []ComparisonItem `json:"items"`
}

type Report struct {
	Summary     Summary      `json:"summary"`
	Queries     []Query      `json:"queries"`
	BrandQuery  *Query       `json:"brand_query"`
	Competitors []Competitor `json:"competitors"`
	TrackedURLs []TrackedURL `json:"tracked_urls"`
	Comparison  Comparison   `json:"comparison"`
	Limitations []string     `json:"limitations"`
}

func EmptyReport() Report {
	return Report{Queries: []Query{}, Competitors: []Competitor{}, TrackedURLs: []TrackedURL{}, Comparison: Comparison{Items: []ComparisonItem{}}, Limitations: []string{
		"报告位置来自 OpenSERP 或桌面浏览器采集，可能受广告及卡片影响；官网排名与竞争域名只使用识别出的自然结果。",
		"关键词覆盖率只统计结果完整的关键词；失败或存在无法核验条目的关键词不参与计算。品牌查询单独统计。",
		"仅分析本次返回的前 N 条结果；未发现不代表未收录，空结果或异常响应按查询失败处理。",
		"品牌及关键词在标题、摘要内分别采用大小写不敏感的连续文本匹配，不是语义判断；提及计数按命中结果条数而非词频；官网按主机精确或子域匹配。",
		"受搜索时间、地区、个性化、反爬及上游解析能力影响；不抓取目标站点，不提供搜索量、指数、权重或虚构总分。",
		"跟踪 URL 规范化去除片段和常见追踪参数、排序查询参数，保留协议与业务参数；跟踪发现只计关键词查询中的 organic 结果。",
	}}
}
