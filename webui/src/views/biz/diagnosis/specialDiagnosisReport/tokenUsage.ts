type TokenAmount = number | string | null | undefined;

function reportedTokens(value: TokenAmount, reported: TokenAmount) {
  if (
    value == null ||
    (typeof value === "string" && !value.trim()) ||
    !(Number(reported) > 0)
  )
    return undefined;
  const tokens = Number(value);
  return Number.isFinite(tokens) && tokens >= 0 ? tokens : undefined;
}

export function tokenValue(value: TokenAmount, reported: TokenAmount) {
  return reportedTokens(value, reported)?.toLocaleString() ?? "—";
}

export function formatTokens(value: TokenAmount, reported: TokenAmount) {
  const tokens = reportedTokens(value, reported);
  if (tokens === undefined) return "—";
  if (tokens < 1000) return String(tokens);
  const thousands = Number((tokens / 1000).toFixed(1));
  if (thousands < 1000) return `${thousands}k`;
  return `${Number((tokens / 1_000_000).toFixed(2))}M`;
}
