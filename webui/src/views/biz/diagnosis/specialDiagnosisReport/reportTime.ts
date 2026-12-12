import dayjs from "dayjs";
import type { SpecialCompletionEstimate } from "@/api/biz/specialDiagnosis";

export function formatDuration(start?: string | null, end?: string | null) {
  if (!start || !end) return "—";
  const seconds = dayjs(end).diff(dayjs(start), "second");
  if (!Number.isFinite(seconds) || seconds < 0) return "—";
  const minutes = Math.floor(seconds / 60);
  if (minutes >= 60)
    return `${Math.floor(minutes / 60)} 小时 ${minutes % 60} 分`;
  if (minutes > 0) return `${minutes} 分 ${seconds % 60} 秒`;
  return `${seconds} 秒`;
}

export function exceedsOneHour(start?: string | null, end?: string | null) {
  return !!start && !!end && dayjs(end).diff(dayjs(start)) > 60 * 60 * 1000;
}

export function formatCompletionEstimate(estimate: SpecialCompletionEstimate) {
  const earliest = dayjs(estimate.earliest);
  const latest = dayjs(estimate.latest);
  const today = dayjs();
  const start = earliest.format(
    earliest.isSame(today, "day") ? "HH:mm" : "MM-DD HH:mm",
  );
  const end = latest.format(
    latest.isSame(earliest, "day") ? "HH:mm" : "MM-DD HH:mm",
  );
  return start === end ? start : `${start}～${end}`;
}
