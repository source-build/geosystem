export function isCategoryLabel(value: unknown): value is string {
  return typeof value === "string" && /\p{L}/u.test(value);
}

export function formatCategoryLabels(
  value: unknown,
  names: Record<string, string> = {},
  allowSourceLabels = false,
): string {
  const keys = String(value ?? "").split(/[,，|、]/).map((key) => key.trim());
  const labels = keys.map((key) => names[key] || (allowSourceLabels ? key : ""));
  return [...new Set(labels.filter(isCategoryLabel))].join("、");
}
