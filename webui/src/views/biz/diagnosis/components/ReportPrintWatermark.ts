export const reportPrintWatermarkStyles = `
  .report-print-watermark {
    position: fixed;
    top: 50%;
    left: 50%;
    z-index: 2;
    color: #303133;
    font: 700 48px/1 -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
    opacity: 0.08;
    pointer-events: none;
    transform: translate(-50%, -50%) rotate(-30deg);
    user-select: none;
    white-space: nowrap;
    -webkit-print-color-adjust: exact;
    print-color-adjust: exact;
  }
`;

export function appendReportPrintWatermark(doc: Document) {
  const text = import.meta.env.VITE_REPORT_PRINT_WATERMARK?.trim();
  if (!text) return;

  const watermark = doc.createElement("div");
  watermark.className = "report-print-watermark";
  watermark.textContent = text;
  doc.body.append(watermark);
}
