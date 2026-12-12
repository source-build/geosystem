import Request from "@/utils/request";

export type DashboardType = "platform" | "tenant" | "user" | "welcome";
export type DashboardDays = 7 | 30 | 90;
export type Numeric = number | string;

export interface DashboardContext {
  dashboard_type: DashboardType;
  scope_label: string;
}

export interface TrendPoint {
  date: string;
  value: Numeric;
}

export interface PersonnelGroup {
  total: Numeric;
  new: Numeric;
  logged: Numeric;
  enabled: Numeric;
  disabled: Numeric;
  locked: Numeric;
  unbound: Numeric;
  attributes?: {
    male: Numeric;
    female: Numeric;
    unknown: Numeric;
    identified: Numeric;
    regions: Array<{ name: string; value: Numeric }>;
  };
}

export interface AccountOverview {
  scope: DashboardType;
  days: number;
  dates: string[];
  metrics: {
    tenant_count: Numeric;
    customer_count: Numeric;
    new_customer_count: Numeric;
    member_count?: Numeric;
    new_member_count?: Numeric;
    balance: Numeric;
    frozen_balance: Numeric;
    consumed: Numeric;
    customer_consumed: Numeric;
  };
  growth: Array<{
    date: string;
    tenants: Numeric;
    customers: Numeric;
    members?: Numeric;
  }>;
  consumption: Array<{
    date: string;
    tenant: Numeric;
    user: Numeric;
    users?: Numeric;
  }>;
  ranking: Array<{ id?: Numeric; name: string; value: Numeric }>;
  personnel?: { customers?: PersonnelGroup; members?: PersonnelGroup };
  logins?: {
    total: Numeric;
    users: Numeric;
    trend: Array<{ date: string; count: Numeric; users: Numeric }>;
    places: Array<{ name: string; value: Numeric }>;
    methods?: Array<{ name: string; value: Numeric }>;
    deviceTypes?: Array<{ name: string; value: Numeric }>;
    recent?: Array<{
      name?: string;
      platform?: string;
      method?: string;
      place?: string;
      device?: string;
      created_at?: string;
    }>;
  };
}

export interface DashboardTask {
  key: string;
  label: string;
  total: Numeric;
  states: {
    running: Numeric;
    succeeded: Numeric;
    failed: Numeric;
    cancelled: Numeric;
  };
  trend: TrendPoint[];
}

export interface RecentItem {
  id: Numeric;
  title: string;
  kind: string;
  biz_type?: string;
  status: string | number;
  created_at: string;
  cover_url?: string;
}

export interface DiagnosisInsight {
  brand_count: Numeric;
  report_count: Numeric;
  total_answers: Numeric;
  mention_count: Numeric;
  mention_rate: Numeric;
  avg_position: Numeric;
  first_count: Numeric;
  top3_count: Numeric;
  context: {
    focus: Numeric;
    normal: Numeric;
    brief: Numeric;
    negative: Numeric;
    not_mentioned: Numeric;
  };
  trend: Array<{
    date: string;
    answers: Numeric;
    mentions: Numeric;
    reports: Numeric;
    rate: Numeric;
  }>;
  brands: Array<{
    brand: string;
    reports: Numeric;
    answers: Numeric;
    mentions: Numeric;
    rate: Numeric;
    avg_position: Numeric;
    first_count: Numeric;
    top3_count: Numeric;
    trend: Array<{ date: string; rate: Numeric }>;
  }>;
  competitors: Array<{ brand: string; mentions: Numeric; rate: Numeric }>;
  platforms: Array<{
    platform: string;
    total: Numeric;
    mentioned: Numeric;
    rate: Numeric;
  }>;
}

export interface BusinessOverview {
  dates: string[];
  tasks: DashboardTask[];
  recent?: RecentItem[];
  distribution?: Array<{ name: string; value: Numeric }>;
  sites?: { total: Numeric; published: Numeric; unpublished: Numeric };
  diagnosis?: DiagnosisInsight;
  activity?: Array<{ date: string; value: Numeric }>;
}

export interface ChartSeries {
  key: string;
  name: string;
  values: number[];
}

export interface ChartNote {
  name: string;
  values: Array<number | string>;
}

export interface ChartSpec {
  type: "line" | "bar" | "rank" | "stacked" | "donut" | "matrix" | "calendar";
  categories: string[];
  series: ChartSeries[];
  notes?: ChartNote[];
  rows?: string[];
  cells?: Array<[number, number, number]>;
  dates?: string[];
  unit?: string;
}

export function queryDashboardContext(signal?: AbortSignal) {
  return Request.GET("/user/dashboard/context", {}, signal);
}

export function queryAccountDashboard(
  days: DashboardDays,
  signal?: AbortSignal,
) {
  return Request.GET("/user/dashboard/overview", { days }, signal);
}

export function queryBusinessDashboard(
  service: "geo" | "sitebuilder",
  days: DashboardDays,
  signal?: AbortSignal,
) {
  return Request.GET(`/${service}/dashboard/overview`, { days }, signal);
}
