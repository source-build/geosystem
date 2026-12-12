import type {
  AnalyticsCount,
  AnalyticsDimension,
} from "@/api/biz/siteAnalytics";

export function analyticsToday() {
  return new Date(Date.now() + 8 * 60 * 60 * 1000).toISOString().slice(0, 10);
}

export function offsetDate(date: string, days: number) {
  const value = new Date(`${date}T00:00:00Z`);
  value.setUTCDate(value.getUTCDate() + days);
  return value.toISOString().slice(0, 10);
}

export function recentRange(days: number): [string, string] {
  const end = analyticsToday();
  return [offsetDate(end, 1 - days), end];
}

export function numeric(value?: AnalyticsCount | null) {
  const parsed = Number(value ?? 0);
  return Number.isFinite(parsed) ? Math.max(0, parsed) : 0;
}

export function formatCount(value?: AnalyticsCount | null) {
  return numeric(value).toLocaleString("zh-CN", { maximumFractionDigits: 0 });
}

export function formatDuration(value?: AnalyticsCount | null) {
  return `${numeric(value).toLocaleString("zh-CN", { maximumFractionDigits: 2 })} ms`;
}

export const distributionDimensions: {
  value: Exclude<AnalyticsDimension, "page">;
  label: string;
}[] = [
  { value: "referrer", label: "来源域名" },
  { value: "source", label: "UTM 来源" },
  { value: "medium", label: "UTM 媒介" },
  { value: "campaign", label: "UTM 活动" },
  { value: "device", label: "设备" },
  { value: "host", label: "访问域名" },
];

export function dimensionLabel(dimension: AnalyticsDimension, value: string) {
  if (value === "other") return "其他";
  if (dimension === "device") {
    return (
      (
        {
          desktop: "桌面设备",
          mobile: "手机",
          tablet: "平板",
          unknown: "未知设备",
        } as Record<string, string>
      )[value] || value
    );
  }
  if (dimension === "referrer") {
    if (value === "direct") return "直接访问";
    if (value === "internal") return "站内来源";
  }
  return value || "未设置";
}

export function requestPathLabel(path: string) {
  return (
    (
      {
        "/__not_found__/": "未找到页面（404）",
        "/__error__/": "其他错误页面",
        "/__other__/": "其他路径",
      } as Record<string, string>
    )[path] || path
  );
}
