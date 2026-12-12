import dayjs, { Dayjs } from "dayjs";

export function formatDateYMDhms(input: string | number | Date) {
  if (!input) return "";

  if (typeof input == "string" && input == emptyTimeString) {
    return "-";
  }

  const date = new Date(input);
  const today = new Date();
  const yesterday = new Date(today);
  yesterday.setDate(yesterday.getDate() - 1);

  const year = date.getFullYear();
  const month = ("0" + (date.getMonth() + 1)).slice(-2);
  const day = ("0" + date.getDate()).slice(-2);
  const hour = ("0" + date.getHours()).slice(-2);
  const minute = ("0" + date.getMinutes()).slice(-2);
  const second = ("0" + date.getSeconds()).slice(-2);

  return `${year}-${month}-${day} ${hour}:${minute}:${second}`;
}

export function formatRelativeTime(targetDate: Date | string | number): string {
  const target: Dayjs = dayjs(targetDate);
  const now: Dayjs = dayjs();

  if (!target.isValid()) {
    console.warn(`Invalid target date: ${targetDate}`);
    return "无效时间";
  }

  if (target.isSame(now, "day")) {
    return `今天 ${target.format("HH:mm")}`;
  }

  const yesterday = now.subtract(1, "day");
  if (target.isSame(yesterday, "day")) {
    return `昨天 ${target.format("HH:mm")}`;
  }

  const dayBeforeYesterday = now.subtract(2, "day");
  if (target.isSame(dayBeforeYesterday, "day")) {
    return `前天 ${target.format("HH:mm")}`;
  }

  const currentYear = now.year();
  const targetYear = target.year();

  if (targetYear === currentYear) {
    return target.format("MM-DD HH:mm");
  } else if (targetYear === currentYear - 1) {
    return `去年 ${target.format("MM-DD")}`;
  } else {
    return target.format("YYYY-MM-DD HH:mm");
  }
}

export const emptyTimeString = "0001-01-01T00:00:00Z";
