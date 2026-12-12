import { dayjs } from "element-plus";
import type { SeoQuery, SeoReport, SeoTask } from "@/api/biz/seoDiagnose";
import {
  appendReportPrintWatermark,
  reportPrintWatermarkStyles,
} from "../../components/ReportPrintWatermark";

const printStyles = `
  ${reportPrintWatermarkStyles}
  @page { size: A4 portrait; margin: 8mm; }
  html { color-scheme: light; }
  body { margin: 0 auto; color: #1f2925; background: #fff; font: 10.5pt/1.55 system-ui, sans-serif; overflow-wrap: anywhere; }
  @media print {
    main { padding: 10mm; -webkit-box-decoration-break: clone; box-decoration-break: clone; }
  }
  h1 { margin: 0 0 8px; font-size: 22pt; }
  h2 { margin: 20px 0 8px; padding-top: 8px; border-top: 2px solid #315447; font-size: 14pt; }
  h3 { margin: 12px 0 4px; font-size: 11pt; }
  h1, h2, h3, caption { break-after: avoid; }
  p { margin: 4px 0 8px; }
  .muted { color: #485650; }
  .notice { padding-left: 10px; border-left: 3px solid #886321; }
  table { width: 100%; border-collapse: collapse; table-layout: fixed; }
  thead { display: table-header-group; }
  th, td { border: 1px solid #cad5ce; padding: 5px 7px; text-align: left; vertical-align: top; }
  tr { break-inside: avoid; }
  ol, ul { margin: 6px 0; padding-left: 24px; }
  li { margin-bottom: 8px; }
  .result { break-inside: avoid; }
  .result p { margin: 0; }
  .result .muted { font-size: 9pt; }
  @media screen { body { max-width: 820px; padding: 24px 16px; } }
`;

const changeLabels: Record<string, string> = {
  up: "上升",
  down: "下降",
  unchanged: "持平",
  new: "本次新发现",
  lost: "本次未发现",
  not_found: "两次均未发现",
  not_comparable: "不可比较",
};

function fullyVerified(query?: SeoQuery): boolean {
  return (
    query?.status === "success" &&
    !query.capture_incomplete &&
    !query.unverified_count
  );
}

export function renderSeoReportForPrint(
  doc: Document,
  task: SeoTask,
  report: SeoReport,
) {
  const engine =
    ({ baidu: "百度", bing: "Bing" } as Record<string, string>)[task.engine] ??
    task.engine;
  const status =
    task.status === 2
      ? "已完成"
      : task.status === 3
        ? task.failed_queries > 0
          ? "部分成功"
          : "结果待核验"
        : "失败";
  const formatTime = (value: SeoTask["completed_at"]) =>
    value != null && dayjs(value).isValid()
      ? dayjs(value).format("YYYY-MM-DD HH:mm:ss")
      : "—";
  const add = (
    parent: HTMLElement,
    tag: string,
    text?: string,
    className?: string,
  ) => {
    const node = doc.createElement(tag);
    if (className) node.className = className;
    if (text !== undefined) node.textContent = text;
    parent.append(node);
    return node;
  };
  const root = add(doc.body, "main");
  const section = (heading: string) => {
    const node = add(root, "section");
    add(node, "h2", heading);
    return node;
  };
  const table = (
    parent: HTMLElement,
    headings: string[],
    rows: (string | number | null)[][],
    empty: string,
  ) => {
    if (!rows.length) {
      add(parent, "p", empty, "muted");
      return;
    }
    const element = add(parent, "table");
    const header = add(add(element, "thead"), "tr");
    for (const heading of headings)
      add(header, "th", heading).setAttribute("scope", "col");
    const body = add(element, "tbody");
    for (const cells of rows) {
      const row = add(body, "tr");
      for (const value of cells) add(row, "td", String(value ?? "—"));
    }
  };
  const queryDetails = (parent: HTMLElement, query?: SeoQuery) => {
    if (!query) {
      add(parent, "p", "没有可用的查询结果，无法确认。", "notice");
      return;
    }
    const incomplete = !!query.capture_incomplete || !!query.unverified_count;
    const position =
      query.best_rank == null
        ? fullyVerified(query)
          ? "未发现官网"
          : "无法确认官网是否出现"
        : `${incomplete || query.status === "failed" ? "已核验结果中" : "本次结果中"}第 ${query.best_rank} 位`;
    add(
      parent,
      "p",
      `官网位置：${position}；返回 ${query.results_count} 条，官网 ${query.official_count} 条。`,
    );
    add(
      parent,
      "p",
      `品牌提及 ${query.brand_mention_count} 条 · 标题匹配 ${query.title_keyword_count} 条 · 摘要匹配 ${query.snippet_keyword_count} 条`,
      "muted",
    );
    if (query.status === "failed")
      add(
        parent,
        "p",
        query.error ? `查询失败：${query.error}` : "查询失败。",
        "notice",
      );
    if (query.source === "desktop")
      add(parent, "p", `桌面补采 · ${query.captured_pages ?? 0} 页`, "muted");
    if (query.capture_incomplete || query.capture_error)
      add(parent, "p", query.capture_error || "补采覆盖不完整。", "notice");
    if (query.unverified_count)
      add(parent, "p", `${query.unverified_count} 条结果无法核验。`, "notice");
    if (!query.results.length) return;
    const list = add(parent, "ul");
    for (const result of query.results) {
      const item = add(list, "li", undefined, "result");
      const type =
        result.type === "organic"
          ? "自然结果"
          : result.type === "ad"
            ? "广告"
            : "其他结果";
      const labels = [
        type,
        result.is_official && "官网",
        result.is_tracked_url && "跟踪 URL",
      ]
        .filter(Boolean)
        .join(" / ");
      add(
        item,
        "strong",
        `来源位置 ${result.rank} · ${result.title || "无标题结果"}`,
      );
      add(item, "p", labels, "muted");
      if (result.url) add(item, "p", result.url, "muted");
      if (result.snippet) add(item, "p", result.snippet);
    }
  };

  add(root, "h1", `${task.brand_name || "网站"}的 SEO 检测报告`);
  add(
    root,
    "p",
    `${task.website} · ${engine} · 最多 ${task.result_limit} 条结果／词`,
  );
  add(
    root,
    "p",
    `任务 #${task.id} · ${status} · 提交 ${formatTime(task.created_at)} · 结束 ${formatTime(task.completed_at)}`,
    "muted",
  );
  if (task.error_message) add(root, "p", task.error_message, "notice");

  const queries = new Map(
    report.queries.map((query) => [query.keyword, query]),
  );
  const keywordQueries = task.keywords.map((keyword) => queries.get(keyword));
  const checked = keywordQueries.filter(fullyVerified).length;
  const found = keywordQueries.filter(
    (query) => query?.best_rank != null,
  ).length;
  const overview = section("检测概览");
  add(
    overview,
    "p",
    `${found} 个关键词发现官网；${checked} / ${task.keywords.length} 个关键词完成核验。`,
  );
  add(
    overview,
    "p",
    `查询进度：${task.completed_queries + task.failed_queries} / ${task.total_queries}，其中 ${task.failed_queries} 条失败。`,
  );
  add(
    overview,
    "p",
    "结果仅代表本次查询范围，受时间和地区影响。未发现不等于未收录；广告和其他非自然结果不计入官网位置统计。",
    "notice",
  );
  for (const limitation of report.limitations)
    add(overview, "p", limitation, "muted");

  const keywords = section("关键词结论与搜索结果");
  task.keywords.forEach((keyword, index) => {
    add(keywords, "h3", `${index + 1}. ${keyword}`);
    queryDetails(keywords, keywordQueries[index]);
  });

  const brand = section("品牌独立查询");
  if (report.brand_query)
    add(brand, "h3", `实际搜索词：${report.brand_query.keyword}`);
  queryDetails(brand, report.brand_query ?? undefined);

  const comparison = section("历史变化");
  add(
    comparison,
    "p",
    report.comparison.previous_task_id != null
      ? `对比任务 #${report.comparison.previous_task_id}。仅比较同网站、引擎、深度与关键词集合的检测，查询失败不记作排名下降。`
      : "尚无同口径历史任务。",
    "muted",
  );
  table(
    comparison,
    ["关键词", "上次位置", "本次位置", "变化"],
    report.comparison.items.map((row) => [
      row.keyword,
      row.previous_rank,
      row.current_rank,
      `${changeLabels[row.change] ?? "不可比较"}${row.delta ? ` · ${Math.abs(row.delta)} 位` : ""}`,
    ]),
    "暂无可比记录",
  );

  const competitors = section("竞争域名");
  add(competitors, "p", "按已核验的非官网自然结果汇总。", "muted");
  table(
    competitors,
    ["域名", "出现关键词数", "结果条数", "最佳来源位置"],
    report.competitors.map((row) => [
      row.domain,
      row.keyword_count,
      row.result_count,
      row.best_rank,
    ]),
    "暂无竞争域名",
  );

  const tracked = section("跟踪 URL");
  add(
    tracked,
    "p",
    "仅检查本次关键词查询的自然结果；未发现不代表未收录。",
    "muted",
  );
  table(
    tracked,
    ["跟踪 URL", "检测结果", "最佳来源位置", "出现关键词"],
    report.tracked_urls.map((row) => [
      row.url,
      row.found
        ? "已发现"
        : checked > 0 && checked === task.keywords.length
          ? "未发现"
          : "无法确认",
      row.best_rank,
      row.keywords.join("、") || "—",
    ]),
    "本次未设置跟踪 URL",
  );
}

export function openSeoReportPrintPreview(task: SeoTask) {
  if (task.status < 2 || !task.report) return;
  const preview = window.open("", "_blank");
  if (!preview) throw new Error("浏览器拦截了打印窗口，请允许弹窗后重试");

  try {
    preview.opener = null;
    const doc = preview.document;
    doc.open();
    doc.write(
      '<!doctype html><html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"></head><body></body></html>',
    );
    doc.close();
    const brand = (task.brand_name || "网站")
      .replace(/[<>:"/\\|?*\u0000-\u001f]/g, "-")
      .trim();
    doc.title = `${brand}-SEO检测报告-${task.id}`;
    const style = doc.createElement("style");
    style.textContent = printStyles;
    doc.head.append(style);
    renderSeoReportForPrint(doc, task, task.report);
    appendReportPrintWatermark(doc);
    preview.addEventListener("afterprint", () => preview.close(), {
      once: true,
    });
    preview.focus();
    preview.print();
  } catch (error) {
    preview.close();
    throw error;
  }
}
