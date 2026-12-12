import {
  appendReportPrintWatermark,
  reportPrintWatermarkStyles,
} from "../../components/ReportPrintWatermark";

function getReportPrintStyles() {
  return `
    @page { size: A4 portrait; margin: 14mm 12mm; }
    html, body { width: auto !important; margin: 0 !important; background: #fff; box-sizing: border-box; }
    body {
      -webkit-print-color-adjust: exact;
      print-color-adjust: exact;
    }
    [data-pdf-exclude] { display: none !important; }
    ${reportPrintWatermarkStyles}
    .rd {
      width: 100% !important;
      box-sizing: border-box !important;
      padding: 0 4mm !important;
      -webkit-box-decoration-break: clone;
      box-decoration-break: clone;
      background: #fff !important;
      overflow: visible !important;
    }
    .diagnosis-report-detail .card,
    .diagnosis-report-detail .research-grid,
    .diagnosis-report-detail .question-panel,
    .diagnosis-report-detail .platform-grid {
      break-inside: auto !important;
      page-break-inside: auto !important;
      overflow: visible !important;
      height: auto !important;
      max-height: none !important;
      contain: none !important;
      box-shadow: none !important;
    }
    .diagnosis-report-detail .card { padding: 10px 0 !important; margin-bottom: 12px !important; }
    .diagnosis-report-detail .section-heading { margin-bottom: 10px !important; }
    .diagnosis-report-detail h2 { font-size: 15px !important; }
    .diagnosis-report-detail h3 { break-after: avoid; page-break-after: avoid; }
    .diagnosis-report-detail .competitor-grid { display: block !important; column-count: 2; column-gap: 16px; }
    .diagnosis-report-detail .competitor-item { display: inline-flex !important; width: 100%; box-sizing: border-box; margin-bottom: 10px; padding: 10px !important; box-shadow: none !important; break-inside: avoid; }
    .diagnosis-report-detail .sources-grid,
    .diagnosis-report-detail .direct-grid,
    .diagnosis-report-detail .platform-insights,
    .diagnosis-report-detail .insight-columns,
    .diagnosis-report-detail .questions,
    .diagnosis-report-detail .gap-grid { display: block !important; }
    .diagnosis-report-detail .source-item,
    .diagnosis-report-detail .direct-item,
    .diagnosis-report-detail .platform-insight,
    .diagnosis-report-detail .insight-panel,
    .diagnosis-report-detail .questions article,
    .diagnosis-report-detail .gap-item { margin-bottom: 10px; padding: 10px !important; box-shadow: none !important; break-inside: auto !important; }
    .diagnosis-report-detail .research-grid { display: block !important; }
    .diagnosis-report-detail .brand-scroll { max-height: none !important; overflow: visible !important; }
    .diagnosis-report-detail .brand-table { font-size: 10px !important; }
    .diagnosis-report-detail .brand-table th,
    .diagnosis-report-detail .brand-table td { padding: 4px 8px !important; }
    .diagnosis-report-detail .brand-table thead { display: table-header-group; }
    .diagnosis-report-detail .brand-table tr { break-inside: avoid; }
    .diagnosis-report-detail .answer-item { padding: 10px !important; margin-top: 8px !important; box-shadow: none !important; break-inside: auto !important; }
    .diagnosis-report-detail .answer-head { position: static !important; margin: 0 0 6px !important; padding: 4px 0 !important; }
    .diagnosis-report-detail .source-summary { display: block !important; overflow: visible !important; -webkit-line-clamp: unset !important; }
    .diagnosis-report-detail .competitor-metrics { margin: 8px 0 !important; }
    .diagnosis-report-detail .competitor-coverage { padding-bottom: 0 !important; gap: 6px !important; }
    .diagnosis-report-detail .competitor-item {
      border-radius: 0 !important;
      border-bottom: 1px solid #e4e7ec;
      padding: 10px 4px 12px !important;
      vertical-align: top;
    }
    .diagnosis-report-detail .competitor-head { gap: 7px !important; }
    .diagnosis-report-detail .competitor-head h3 { font-size: 13px !important; line-height: 1.5 !important; }
    .diagnosis-report-detail .competitor-number { background: #f1f3f6; color: #555; border-radius: 3px; padding: 1px 5px; font-size: 10px; }
    .diagnosis-report-detail .competitor-platform-count { font-size: 9px; }
    .diagnosis-report-detail .competitor-platform-count strong { font-size: 11px; }
    .diagnosis-report-detail .competitor-metrics { gap: 8px 16px !important; }
    .diagnosis-report-detail .competitor-metrics > div { flex-direction: row !important; align-items: baseline !important; gap: 5px !important; }
    .diagnosis-report-detail .competitor-metrics span { order: 0 !important; font-size: 9px !important; }
    .diagnosis-report-detail .competitor-metrics strong { font-size: 15px !important; line-height: 1.3 !important; }
    .diagnosis-report-detail .competitor-metrics small { font-size: 9px !important; margin-left: 2px !important; }
    .diagnosis-report-detail .competitor-coverage .coverage-row { grid-template-columns: 44px minmax(0, 1fr); gap: 6px; }
    .diagnosis-report-detail .competitor-coverage .coverage-label { font-size: 9px; }
    .diagnosis-report-detail .competitor-coverage .platform { font-size: 10px; }
    .diagnosis-report-detail .competitor-coverage .platform img { width: 13px; height: 13px; }
    .diagnosis-report-detail .competitor-coverage .tag { padding: 1px 4px; font-size: 9px; }

    .diagnosis-report-detail .source-title-row { display: block !important; }
    .diagnosis-report-detail .print-source-url { display: block; margin-top: 4px; font-size: 9px; line-height: 1.5; color: #555; overflow-wrap: anywhere; word-break: break-all; white-space: normal; grid-column: 2 / -1; }
    .print-question-heading { margin: 20px 0 12px; padding: 10px 0; border-top: 1px solid #dfe3e9; break-inside: avoid; break-after: avoid; }
    .print-question-index { font-size: 11px; font-weight: 600; color: #555; margin-bottom: 6px; }
    .diagnosis-report-detail .print-question-heading h2 { display: block; margin: 0 0 6px; font-size: 16px !important; line-height: 1.6; }
    .print-question-heading p { margin: 4px 0; font-size: 10px; line-height: 1.6; color: #555; }
    .diagnosis-report-detail .question-panel { display: block !important; margin-bottom: 20px; }
    .diagnosis-report-detail .answer-details { display: block; break-inside: auto !important; margin-top: 8px; }
    .diagnosis-report-detail .answer-details summary { font-size: 11px; font-weight: 600; break-after: avoid; }
    .diagnosis-report-detail .answer-markdown,
    .diagnosis-report-detail .md-editor,
    .diagnosis-report-detail .md-editor-preview-wrapper,
    .diagnosis-report-detail .md-editor-preview { height: auto !important; max-height: none !important; overflow: visible !important; font-size: 11px !important; line-height: 1.65 !important; }
    .diagnosis-report-detail .md-editor-preview pre { white-space: pre-wrap !important; overflow-wrap: anywhere; overflow: visible !important; }
    .diagnosis-report-detail .answer-source-list { display: block !important; }
    .diagnosis-report-detail .answer-source { break-inside: auto !important; padding-top: 6px !important; padding-bottom: 6px !important; }
    .diagnosis-report-detail .direct-source-list { max-height: none !important; overflow: visible !important; }
    .diagnosis-report-detail #platform-overview,
    .diagnosis-report-detail #competitor-analysis,
    .diagnosis-report-detail #direct-question,
    .diagnosis-report-detail #deep-insights {
      break-before: page;
      page-break-before: always;
    }
    .diagnosis-report-detail #direct-question .direct-item + .direct-item {
      break-before: page;
      page-break-before: always;
    }
    .diagnosis-report-detail #direct-question > .section-heading,
    .diagnosis-report-detail #direct-question .direct-question-block {
      break-after: avoid;
      page-break-after: avoid;
    }
    .print-locked-message { margin: 10px 0 0; font-size: 12px; color: #667085; line-height: 1.7; }
    .diagnosis-report-detail #deep-insights > .insight-details {
      break-before: page;
      page-break-before: always;
      border-top: 0 !important;
      padding-top: 0 !important;
    }
    .diagnosis-report-detail #deep-insights > .insight-details > summary {
      break-after: avoid;
      page-break-after: avoid;
    }
    .diagnosis-report-detail .question-panel {
      break-before: page;
      page-break-before: always;
    }
    .diagnosis-report-detail #deep-insights > .insight-details:first-of-type {
      break-before: auto;
      page-break-before: auto;
    }
    .report-print-note { margin: 0 0 12px; color: #667085; font-size: 10px; line-height: 1.6; }
    * {
      animation: none !important;
      transition: none !important;
    }
    @media print {
      .rd-hero-meta {
        display: grid;
        grid-template-columns: repeat(2, minmax(0, 1fr));
        gap: 10px 18px;
        white-space: normal;
      }
      .rd-hero-meta-item {
        display: flex;
        flex-direction: column;
        gap: 3px;
        min-width: 0;
      }
      .rd-hero-meta-label {
        color: #909399;
        font-size: 10px;
      }
      .rd-hero-meta-label::after { content: ""; }
      .rd-hero-meta-value {
        color: #303133;
        font-size: 11px;
        font-weight: 600;
        white-space: nowrap;
      }
      .plat-card .pf-badge-plain {
        flex-direction: column;
        gap: 4px;
        line-height: 1.2;
        text-align: center;
        white-space: nowrap;
      }
      .card,
      .rd-hero {
        -webkit-box-decoration-break: clone;
        box-decoration-break: clone;
      }
    }
  `;
}

function createPreviewError(message: string) {
  return Object.assign(new Error(message), { err_msg: message });
}

async function waitForPrintAssets(printWindow: Window) {
  const images = Array.from(printWindow.document.images);
  await Promise.all(
    images.map((image) => {
      if (image.complete) return image.decode?.().catch(() => undefined);
      return new Promise<void>((resolve) => {
        image.addEventListener("load", () => resolve(), { once: true });
        image.addEventListener("error", () => resolve(), { once: true });
      });
    }),
  );
  await printWindow.document.fonts?.ready;
  await new Promise<void>((resolve) =>
    printWindow.requestAnimationFrame(() => {
      printWindow.requestAnimationFrame(() => resolve());
    }),
  );
}

function prepareAiDiagnosisPrintClone(reportClone: HTMLElement) {
  reportClone
    .querySelectorAll<HTMLElement>(".optimize-card.card--locked")
    .forEach((card) => {
      card.classList.remove("card--locked");
      const title = document.createElement("h2");
      title.textContent = "优化方案 · 未解锁";
      const message = document.createElement("p");
      message.className = "print-locked-message";
      message.textContent =
        "本次诊断尚未解锁优化方案，当前报告未包含该部分内容。";
      card.replaceChildren(title, message);
    });
  reportClone
    .querySelectorAll<HTMLElement>("[data-report-final]")
    .forEach((element) => {
      element.textContent = element.dataset.reportFinal || "0";
    });
  reportClone
    .querySelectorAll<HTMLElement>("[data-report-growth]")
    .forEach((element) => {
      element.style.transform = `scaleX(${element.dataset.reportGrowth || "0"})`;
    });
  reportClone
    .querySelectorAll(
      ".competitor-detail, .source-actions, .question-research .check-section, .research-grid .check-section, #generated-questions, #reference-materials",
    )
    .forEach((element) => element.remove());
  const printNote = document.createElement("p");
  printNote.className = "report-print-note";
  printNote.textContent =
    "诊断报告打印版：按问题编号依次呈现品牌统计、各平台完整回答及对应参考来源。来源仅表示记录中的关联网页，不等同于已核验引用。";
  reportClone.prepend(printNote);
  reportClone
    .querySelectorAll<HTMLAnchorElement>("a.source-link")
    .forEach((link) => {
      const url = link.getAttribute("href");
      if (!url) return;
      const action = link.querySelector<HTMLElement>(
        ".source-open, .direct-source-open",
      );
      action?.remove();
      const address = document.createElement("span");
      address.className = "print-source-url";
      address.textContent = url;
      link.append(address);
    });
  const panels = Array.from(
    reportClone.querySelectorAll<HTMLElement>(".question-panel"),
  );
  panels.forEach((panel, index) => {
    const question =
      panel.querySelector(".question-intro h3")?.textContent?.trim() || "";
    const scenario = panel
      .querySelector(".question-scenario dd")
      ?.textContent?.trim();
    const result = panel
      .querySelector(".question-result")
      ?.textContent?.replace(/\s+/g, " ")
      .trim();
    const header = document.createElement("header");
    header.className = "print-question-heading";
    const label = document.createElement("div");
    label.className = "print-question-index";
    label.textContent = `问题 ${index + 1} / ${panels.length} · ${panel.getAttribute("aria-label") || "推荐问题"}`;
    const title = document.createElement("h2");
    title.textContent = question;
    header.append(label, title);
    for (const text of [scenario ? `提问场景：${scenario}` : "", result]) {
      if (!text) continue;
      const paragraph = document.createElement("p");
      paragraph.textContent = text;
      header.append(paragraph);
    }
    panel.querySelector(".question-summary")?.replaceWith(header);
    panel.classList.remove("question-panel--inactive");
    panel.removeAttribute("role");
    panel.removeAttribute("aria-labelledby");
    panel.querySelectorAll(".answer-details summary").forEach((summary) => {
      if (summary.textContent?.includes("完整原始回答"))
        summary.textContent = "原始回答";
    });
  });
  const questionSectionTitle = reportClone.querySelector(
    "#question-analysis .section-heading h2",
  );
  if (questionSectionTitle)
    questionSectionTitle.textContent = "推荐问题诊断：逐题结果与平台回答";
}

export async function openReportPrintPreview(
  reportElement: HTMLElement,
  filename: string,
  variant: "standard" | "special" = "standard",
) {
  const printWindow = window.open("", "_blank");
  if (!printWindow)
    throw createPreviewError("浏览器拦截了打印窗口，请允许弹窗后重试");

  try {
    const copiedStyles = Array.from(
      document.head.querySelectorAll("style, link[rel='stylesheet']"),
    )
      .map((node) => node.outerHTML)
      .join("");
    const reportClone = reportElement.cloneNode(true) as HTMLElement;
    reportClone
      .querySelectorAll<HTMLElement>("[data-pdf-exclude]")
      .forEach((element) => element.remove());
    if (variant === "standard") prepareAiDiagnosisPrintClone(reportClone);

    reportClone.querySelectorAll("details").forEach((element) => {
      element.setAttribute("open", "");
    });
    printWindow.document.open();
    printWindow.document.write(`<!doctype html>
      <html lang="zh-CN">
        <head>
          <base href="${window.location.origin}">
          <title></title>
          ${copiedStyles}
          <style>${getReportPrintStyles()}</style>
        </head>
        <body></body>
      </html>`);
    printWindow.document.close();
    printWindow.document.title = filename.replace(/\.pdf$/i, "");

    printWindow.document.body.appendChild(reportClone);
    appendReportPrintWatermark(printWindow.document);

    await waitForPrintAssets(printWindow);
    printWindow.onafterprint = () => printWindow.close();
    printWindow.focus();
    printWindow.print();
  } catch (error) {
    printWindow.close();
    throw error;
  }
}
