export function metricNumber(value: unknown): number | undefined {
  if (
    typeof value !== "number" &&
    (typeof value !== "string" || value.trim() === "")
  )
    return undefined;
  const number = Number(value);
  return Number.isFinite(number) ? number : undefined;
}

export function formatMetric(value: unknown, suffix = "") {
  const number = metricNumber(value);
  return number === undefined ? "—" : `${number.toFixed(1)}${suffix}`;
}

export function formatMetricDelta(value: unknown, precision = 0) {
  const number = metricNumber(value);
  if (number === undefined) return "—";
  const rounded = Number(number.toFixed(precision));
  return rounded > 0 ? `+${rounded}` : String(rounded);
}
