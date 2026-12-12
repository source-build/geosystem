package seodiagnose

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

type upstreamResult struct {
	Rank     int    `json:"rank"`
	Type     string `json:"type"`
	Title    string `json:"title"`
	URL      string `json:"url"`
	Snippet  string `json:"snippet"`
	Position *struct {
		Absolute int `json:"absolute"`
	} `json:"position"`
}

type upstreamEnvelope struct {
	Results []upstreamResult `json:"results"`
	Meta    struct {
		Version       string            `json:"version"`
		EnginesFailed []string          `json:"engines_failed"`
		EngineErrors  []json.RawMessage `json:"engine_errors"`
	} `json:"meta"`
}

func ValidateServiceURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u == nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return errors.New("SEO搜索服务地址未配置或格式错误")
	}
	return nil
}

func Search(ctx context.Context, cfg Config, engine, keyword, kind, website, brand string, tracked []string, limit int) Query {
	q := Query{Keyword: keyword, Kind: kind, Status: "failed", Results: []Result{}}
	fail := func(message string) Query {
		q.Error = message
		return q
	}
	if err := ValidateServiceURL(cfg.OpenSERPURL); err != nil {
		return fail(err.Error())
	}
	engineName := "百度"
	switch engine {
	case "baidu":
	case "bing":
		engineName = "Bing"
	default:
		return fail("不支持的搜索引擎")
	}
	base, _ := url.Parse(strings.TrimRight(cfg.OpenSERPURL, "/") + "/" + engine + "/search")
	params := url.Values{"text": {keyword}, "limit": {strconv.Itoa(limit)}, "start": {"0"}, "format": {"json"}, "extract": {"false"}}
	if engine == "bing" {
		params.Set("region", "zh-CN")
		params.Set("lang", "zh")
	}
	base.RawQuery = params.Encode()
	ctx, cancel := context.WithTimeout(ctx, cfg.QueryTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base.String(), nil)
	if err != nil {
		return fail("无法创建搜索请求")
	}
	req.Header.Set("Accept", "application/json")
	client := &http.Client{Timeout: cfg.QueryTimeout, CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		return fail("搜索服务连接失败或超时")
	}
	defer resp.Body.Close()
	q.upstreamStatus = resp.StatusCode
	q.upstreamRequestID = resp.Header.Get("X-Request-ID")
	if resp.StatusCode == http.StatusTooManyRequests {
		var upstreamError struct {
			Code string `json:"error"`
		}
		if engine == "baidu" && json.NewDecoder(io.LimitReader(resp.Body, 16*1024)).Decode(&upstreamError) == nil && upstreamError.Code == "captcha_detected" {
			return fail("百度要求安全验证，本次查询未取得搜索结果")
		}
		return fail("搜索服务请求受限（HTTP 429），本次查询未取得搜索结果")
	}
	if resp.StatusCode == http.StatusGatewayTimeout {
		return fail("OpenSERP 等待" + engineName + "搜索结果超时（HTTP 504），本次无法判断官网是否出现")
	}
	if resp.StatusCode != http.StatusOK {
		return fail("搜索服务HTTP状态异常：" + strconv.Itoa(resp.StatusCode))
	}
	const maxBody = 4 * 1024 * 1024
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil || len(body) > maxBody {
		return fail("搜索响应读取失败或超过大小限制")
	}
	var envelope upstreamEnvelope
	if err = json.Unmarshal(body, &envelope); err != nil || envelope.Results == nil || envelope.Meta.Version == "" {
		return fail("搜索响应结构异常")
	}
	if len(envelope.Meta.EnginesFailed) > 0 || len(envelope.Meta.EngineErrors) > 0 {
		return fail("搜索引擎报告失败，不能视为前N未发现")
	}
	return summarizeSearchRows(q, envelope.Results, website, brand, tracked, limit)
}

func summarizeSearchRows(q Query, rows []upstreamResult, website, brand string, tracked []string, limit int) Query {
	_, host, err := NormalizeURL(website)
	if err != nil {
		q.Error = "官网地址无效"
		return q
	}
	if len(rows) > limit {
		rows = rows[:limit]
	}
	organic := 0
	for _, row := range rows {
		normalized, domain, e := NormalizeURL(row.URL)
		rank := row.Rank
		if row.Position != nil && row.Position.Absolute > 0 {
			rank = row.Position.Absolute
		}
		typ := strings.TrimSpace(row.Type)
		if typ == "" {
			typ = "unknown"
		}
		if e != nil || strings.TrimSpace(row.Title) == "" || rank <= 0 || len(row.Title) > 8192 || len(row.Snippet) > 32768 {
			if typ == "organic" || typ == "unknown" {
				q.UnverifiedCount++
			}
			continue
		}
		if typ == "organic" && isSearchPlaceholder(normalized, domain) {
			q.UnverifiedCount++
			continue
		}
		if typ == "unknown" {
			q.UnverifiedCount++
		}
		r := Result{Rank: rank, Type: typ, Title: row.Title, URL: normalized, Domain: domain, Snippet: row.Snippet, IsOfficial: officialHost(domain, host), BrandMentioned: contains(row.Title, brand) || contains(row.Snippet, brand), TitleKeywordMatch: contains(row.Title, q.Keyword), SnippetKeywordMatch: contains(row.Snippet, q.Keyword)}
		for _, t := range tracked {
			if normalized == t {
				r.IsTrackedURL = true
				break
			}
		}
		q.Results = append(q.Results, r)
		if typ != "organic" {
			continue
		}
		organic++
		if r.IsOfficial {
			q.OfficialCount++
			minRank(&q.BestRank, rank)
		}
		if r.BrandMentioned {
			q.BrandMentionCount++
		}
		if r.TitleKeywordMatch {
			q.TitleKeywordCount++
		}
		if r.SnippetKeywordMatch {
			q.SnippetKeywordCount++
		}
	}
	if organic == 0 {
		q.Error = "搜索引擎未返回可核验的自然结果"
	} else {
		q.Status = "success"
	}
	q.ResultsCount = len(q.Results)
	return q
}

func isSearchPlaceholder(normalized, domain string) bool {
	if domain == "bing.com" || strings.HasSuffix(domain, ".bing.com") {
		destination, err := url.Parse(normalized)
		return err == nil && destination.Path == "/ck/a"
	}

	if domain == "nourl.ubs.baidu.com" {
		return true
	}
	if domain != "baidu.com" && domain != "www.baidu.com" && domain != "m.baidu.com" {
		return false
	}
	destination, err := url.Parse(normalized)
	return err == nil && destination.Path == "/link"
}

func contains(text, needle string) bool {
	return strings.TrimSpace(needle) != "" && strings.Contains(strings.ToLower(text), strings.ToLower(needle))
}
func minRank(dst **int, n int) {
	if *dst == nil || n < **dst {
		value := n
		*dst = &value
	}
}
