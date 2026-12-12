import Request from "@/utils/request";

export type AnalyticsCount = number | string;
export type AnalyticsDimension =
  "page" | "referrer" | "source" | "medium" | "campaign" | "device" | "host";

export interface AnalyticsQuery {
  start_date: string;
  end_date: string;
}

export interface AnalyticsPeriod extends AnalyticsQuery {
  timezone: string;
}

export interface VisitTotals {
  pv: AnalyticsCount;
  uv: AnalyticsCount;
}

export interface AnalyticsOverview extends AnalyticsPeriod {
  range: VisitTotals;
  today: VisitTotals;
  yesterday: VisitTotals;
}

export interface VisitTrendPoint extends VisitTotals {
  date: string;
}

export interface AnalyticsTrend extends AnalyticsPeriod {
  rows: VisitTrendPoint[];
}

export interface VisitBreakdownRow extends VisitTotals {
  value: string;
}

export interface AnalyticsBreakdown extends AnalyticsPeriod {
  dimension: AnalyticsDimension;
  limit: number;
  rows: VisitBreakdownRow[];
}

export interface RequestQualityTotals {
  requests: AnalyticsCount;
  not_found: AnalyticsCount;
  server_errors: AnalyticsCount;
  duration_ms: AnalyticsCount;
  max_duration_ms: AnalyticsCount;
  avg_duration_ms: AnalyticsCount;
}

export interface RequestQualityRow extends RequestQualityTotals {
  path: string;
}

export interface AnalyticsQuality extends AnalyticsPeriod {
  summary: RequestQualityTotals | null;
  limit: number;
  rows: RequestQualityRow[];
}

export interface VisitEventRow {
  id: AnalyticsCount;
  created_at: string;
  client_ip: string | null;
  path: string;
  host: string;
}

export interface AnalyticsEventsQuery extends AnalyticsQuery {
  page: number;
  page_size: number;
  client_ip?: string;
}

export interface AnalyticsEvents extends AnalyticsPeriod {
  page: number;
  page_size: number;
  total: AnalyticsCount;
  rows: VisitEventRow[];
}

async function queryAnalytics<T>(
  path: string,
  projectId: number,
  params: AnalyticsQuery & {
    dimension?: AnalyticsDimension;
    limit?: number;
    page?: number;
    page_size?: number;
    client_ip?: string;
  },
  signal?: AbortSignal,
): Promise<T> {
  const { data } = await Request.GET(
    `/sitebuilder/site/analytics/${path}/${projectId}`,
    params,
    signal,
  );
  if (data.code !== 0 || !data.result)
    throw new Error(data.err_msg || data.msg || "查询访问统计失败");
  return data.result as T;
}

export function getSiteAnalyticsOverview(
  projectId: number,
  params: AnalyticsQuery,
  signal?: AbortSignal,
) {
  return queryAnalytics<AnalyticsOverview>(
    "overview",
    projectId,
    params,
    signal,
  );
}

export function getSiteAnalyticsTrend(
  projectId: number,
  params: AnalyticsQuery,
  signal?: AbortSignal,
) {
  return queryAnalytics<AnalyticsTrend>("trend", projectId, params, signal);
}

export function getSiteAnalyticsBreakdown(
  projectId: number,
  params: AnalyticsQuery & { dimension: AnalyticsDimension; limit?: number },
  signal?: AbortSignal,
) {
  return queryAnalytics<AnalyticsBreakdown>(
    "breakdown",
    projectId,
    params,
    signal,
  );
}

export function getSiteAnalyticsQuality(
  projectId: number,
  params: AnalyticsQuery & { limit?: number },
  signal?: AbortSignal,
) {
  return queryAnalytics<AnalyticsQuality>("quality", projectId, params, signal);
}

export function getSiteAnalyticsEvents(
  projectId: number,
  params: AnalyticsEventsQuery,
  signal?: AbortSignal,
) {
  return queryAnalytics<AnalyticsEvents>("events", projectId, params, signal);
}
