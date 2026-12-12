import { dayjs } from "element-plus";
import type { SmartPublishTask } from "./types";

export function toNumber(value?: number | string) {
  const result = Number(value || 0);
  return Number.isFinite(result) ? result : 0;
}

export function formatDateTime(value?: string) {
  return value ? dayjs(value).format("YYYY-MM-DD HH:mm") : "-";
}

export function formatTaskCycle(task: SmartPublishTask) {
  return `${formatDateTime(task.start_time)} 至 ${formatDateTime(task.end_time)}`;
}

export function formatPower(value?: number | string) {
  return toNumber(value).toLocaleString("zh-CN", { maximumFractionDigits: 2 });
}

export function formatPublishDuration(value?: number | string) {
  const seconds = toNumber(value);
  if (seconds <= 0) return "时效未设置";
  if (seconds < 3600) return `${Math.ceil(seconds / 60)} 分钟`;
  if (seconds < 86400) return `${Math.ceil((seconds / 3600) * 10) / 10} 小时`;
  return `${Math.ceil((seconds / 86400) * 10) / 10} 天`;
}

export function formatPublishRate(value?: number | string) {
  return value === undefined || value === null || value === ""
    ? "-"
    : `${value}%`;
}
