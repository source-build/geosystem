import Request from "@/utils/request";

export type SeoTaskId = string | number;
export type SeoTaskStatus = 0 | 1 | 2 | 3 | 4;
export type SeoReportScope = "platform" | "tenant" | "user" | "welcome";

export interface SeoOptions {
  power_per_engine: number;
  available_power?: number;
  engines: { label: string; value: string; enabled: boolean }[];
  max_keywords: number;
  max_result_limit: number;
  max_tracked_urls: number;
}

export interface SeoCreateTask {
  website: string;
  brand_name: string;
  keywords: string[];
  engine: string;
  result_limit: number;
  tracked_urls: string[];
}

export interface SeoResult {
  rank: number;
  type: string;
  title: string;
  url: string;
  domain: string;
  snippet: string;
  is_official: boolean;
  brand_mentioned: boolean;
  title_keyword_match: boolean;
  snippet_keyword_match: boolean;
  is_tracked_url: boolean;
}

export interface SeoQuery {
  keyword: string;
  kind: "keyword" | "brand";
  status: "success" | "failed";
  error: string;
  source?: "desktop";
  captured_pages?: number;
  capture_incomplete?: boolean;
  capture_error?: string;
  unverified_count?: number;
  results_count: number;
  official_count: number;
  best_rank: number | null;
  brand_mention_count: number;
  title_keyword_count: number;
  snippet_keyword_count: number;
  results: SeoResult[];
}

export interface SeoReport {
  summary: {
    keyword_total: number;
    keyword_success: number;
    keyword_failed: number;
    keyword_matched: number;
    keyword_coverage_rate: number;
    top3_keywords: number;
    top10_keywords: number;
    official_result_count: number;
    unique_official_pages: number;
    brand_mention_count: number;
    tracked_url_total: number;
    tracked_url_found_count: number;
  };
  queries: SeoQuery[];
  brand_query: SeoQuery | null;
  competitors: {
    domain: string;
    keyword_count: number;
    result_count: number;
    best_rank: number;
  }[];
  tracked_urls: {
    url: string;
    found: boolean;
    keywords: string[];
    best_rank: number | null;
  }[];
  comparison: {
    previous_task_id: SeoTaskId | null;
    items: {
      keyword: string;
      previous_rank: number | null;
      current_rank: number | null;
      change:
        | "up"
        | "down"
        | "unchanged"
        | "new"
        | "lost"
        | "not_found"
        | "not_comparable";
      delta: number | null;
    }[];
  };
  limitations: string[];
}

export interface SeoTask extends SeoCreateTask {
  id: SeoTaskId;
  user_id?: SeoTaskId;
  tenant_id?: string;
  initiator_name?: string;
  status: SeoTaskStatus;
  total_queries: number;
  completed_queries: number;
  failed_queries: number;
  error_message: string;
  created_at: string | number;
  started_at: string | number | null;
  completed_at: string | number | null;
  report: SeoReport | null;
}

export function getSeoOptions(signal?: AbortSignal) {
  return Request.GET("/geo/seo-diagnose/options", {}, signal);
}

export function createSeoTask(data: SeoCreateTask) {
  return Request.POST("/geo/seo-diagnose/task/create", data);
}

export function getSeoTaskList(
  params: { page: number; page_size: number; own_only?: boolean },
  signal?: AbortSignal,
) {
  return Request.GET("/geo/seo-diagnose/task/list", params, signal);
}

export function getSeoTaskDetail(id: SeoTaskId, signal?: AbortSignal) {
  return Request.GET(
    `/geo/seo-diagnose/task/detail/${encodeURIComponent(String(id))}`,
    {},
    signal,
  );
}
