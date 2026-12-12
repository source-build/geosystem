import type { SpecialReportProgress } from "@/api/biz/specialDiagnosis";
import { platformNames } from "../aiDiagnosisReportDetail/components/reportData";

export function reportProgressLabel(progress: SpecialReportProgress) {
  if (progress.stage === "summary") {
    return `正在汇总报告 · 已分析 ${progress.completed}/${progress.total} 个平台`;
  }

  if (!progress.platform) {
    const status =
      progress.completed === progress.total ? "等待汇总" : "等待平台分析";
    return `${status} · 已分析 ${progress.completed}/${progress.total} 个平台`;
  }

  const platform = platformNames[progress.platform] ?? progress.platform;
  const action = progress.retrying ? "正在重试" : "正在分析";
  return `${action} ${platform} · 已分析 ${progress.completed}/${progress.total} 个平台`;
}

export function reportProgressPercent(progress: SpecialReportProgress) {
  return Math.floor(
    (100 * Math.max(0, Math.min(progress.completed, progress.total))) /
      (progress.total + 1),
  );
}
