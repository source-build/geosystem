export type MediaDetailKind = "normalWeb" | "selfMedia" | "wechat" | "weibo" | "xiaohongshu" | "shortVideo" | "unknown";

export interface SubmissionOrderDetail {
  id?: number | string;
  order_no?: string;
  order_state?: string;
  pending_action?: string;
  status?: number;
  submission_mode?: number;
  article_title?: string;
  article_content?: string;
  reprint_url?: string;
  remark?: string;
  provider_media_type?: number;
  provider_media_name?: string;
  provider_media_subtype?: string;
  provider_media_snapshot?: Record<string, any> | string | null;
  power?: number | string;
  payer_type?: 0 | 1;
  refund_power?: number | string;
  user_power_status?: number;
  user_power_frozen_at?: string;
  user_power_deducted_at?: string;
  user_power_refunded_at?: string;
  user_power_released_at?: string;
  request_order_number?: string;
  refund_reject_count?: number | string;
  urge_count?: number | string;
  last_urged_at?: string;
  withdraw_requested_at?: string;
  withdrawn_at?: string;
  current_action?: number;
  publish_url?: string;
  provider_case_file?: string;
  provider_status?: number;
  provider_reason?: string;
  provider_updated_at?: string;
  status_polled_at?: string;
  exception_reason?: string;
  exception_from_status?: number;
  error_message?: string;
  power_error_message?: string;
  refund_window_expires_at?: string;
  last_refund_applied_at?: string;
  last_refund_rejected_at?: string;
  refund_apply_count?: number | string;
  created_at?: string;
  updated_at?: string;
  submitted_at?: string;
  published_at?: string;
  provider_published_at?: string;
  refunding_at?: string;
  completed_at?: string;
  refunded_at?: string;
  closed_at?: string;
  [key: string]: any;
}

export const mediaDetailKindMap: Record<number, MediaDetailKind> = {
  1: "normalWeb",
  2: "selfMedia",
  3: "wechat",
  4: "weibo",
  5: "xiaohongshu",
  6: "shortVideo",
};

export const mediaTypeNameMap: Record<number, string> = {
  1: "网媒",
  2: "自媒体",
  3: "公众号",
  4: "微博",
  5: "小红书",
  6: "短视频",
};

export const orderStatusMeta = (status?: number) => {
  const map: Record<number, { label: string; className: string }> = {
    1: { label: "待提交", className: "is-waiting" },
    2: { label: "处理中", className: "is-processing" },
    3: { label: "已出稿", className: "is-published" },
    4: { label: "退款处理中", className: "is-refunding" },
    5: { label: "异常待处理", className: "is-exception" },
    6: { label: "已完成", className: "is-completed" },
    7: { label: "已退款", className: "is-refunded" },
    8: { label: "已关闭", className: "is-closed" },
  };
  return map[Number(status)] || { label: "未知状态", className: "is-closed" };
};

export const submissionModeLabel = (mode?: number) => (
  { 1: "原创", 2: "转载" } as Record<number, string>
)[Number(mode)] || "未知方式";

export const mediaTypeLabel = (type?: number) => mediaTypeNameMap[Number(type)] || "未知媒体类型";

export const providerStatusMeta = (status?: number) => {
  const map: Record<number, { label: string; className: string }> = {
    0: { label: "未知", className: "is-info" },
    1: { label: "未处理", className: "is-info" },
    2: { label: "已收稿", className: "is-processing" },
    3: { label: "已出稿", className: "is-success" },
    4: { label: "申请退款", className: "is-warning" },
    5: { label: "拒绝退款", className: "is-danger" },
    6: { label: "撤稿", className: "is-danger" },
  };
  return map[Number(status)] || map[0];
};

export const powerStatusLabel = (status?: number) => ({
  1: "已冻结",
  2: "扣除中",
  3: "已扣除",
  4: "解冻中",
  5: "已解冻",
  6: "退还中",
  7: "已退还",
  8: "处理异常",
  9: "预扣确认中",
} as Record<number, string>)[Number(status)] || "-";

export const formatDateTime = (value?: string) => value ? value.replace("T", " ").replace(/\+.*$/, "").slice(0, 16) : "-";

export const formatNumber = (value: any) => Number.isFinite(Number(value))
  ? Number(value).toLocaleString("zh-CN", { maximumFractionDigits: 2 })
  : "0";

export const parseDetailObject = (value: unknown): Record<string, any> | null => {
  if (value && typeof value === "object" && !Array.isArray(value)) return value as Record<string, any>;
  if (typeof value !== "string" || !value.trim()) return null;
  try {
    const result = JSON.parse(value);
    return result && typeof result === "object" && !Array.isArray(result) ? result : null;
  } catch {
    return null;
  }
};

export const getDetailValue = (source: Record<string, any> | null | undefined, keys: string[]) => {
  const key = keys.find((item) => {
    const value = source?.[item];
    return value !== undefined && value !== null && String(value).trim() !== "";
  });
  return key ? source?.[key] : undefined;
};

export const isDisplayableUrl = (value: unknown) => {
  if (typeof value !== "string" || !value.trim()) return false;
  try {
    const protocol = new URL(value).protocol;
    return protocol === "http:" || protocol === "https:";
  } catch {
    return false;
  }
};

export const formatCompactCount = (value: unknown) => {
  const number = Number(value);
  if (!Number.isFinite(number)) return "";
  return number >= 10000
    ? `${new Intl.NumberFormat("zh-CN", { maximumFractionDigits: 1 }).format(number / 10000)}万`
    : new Intl.NumberFormat("zh-CN").format(number);
};

export const normalizeDetailMaterialUrls = (value: unknown): string[] => {
  let normalizedValue = value;
  if (typeof value === "string" && !isDisplayableUrl(value)) {
    try {
      normalizedValue = JSON.parse(value);
    } catch {
      normalizedValue = value;
    }
  }

  const source = Array.isArray(normalizedValue) ? normalizedValue : [normalizedValue];
  return source
    .flatMap((item) => {
      if (typeof item === "string") return [item];
      if (!item || typeof item !== "object") return [];
      return [item.url, item.src, item.image_url, item.video_url, item.file_url, item.presigned_url];
    })
    .filter((item): item is string => isDisplayableUrl(item));
};

export const refundPhaseNotice = (detail: any) => {
  const power = formatNumber(detail?.power);
  if (Number(detail?.status) === 2) {
    return `稿件尚未发布，申请退款成功后将解冻已冻结的 ${power} 算力；渠道审核需要时间，退款以最终结果为准；退款申请最多2次`;
  }
  return `已出稿订单在退款期内可申请，退款成功后将退还已扣除的 ${power} 算力；渠道审核需要时间，退款以最终结果为准；退款申请最多2次`;
};
