const lightSeries = [
  "#2f7bff",
  "#ff7a3d",
  "#0ecb8f",
  "#ffc531",
  "#ff6fa5",
  "#8b5cf6",
];
const darkSeries = [
  "#4f9aff",
  "#ff8a5c",
  "#19d3a0",
  "#ffd042",
  "#ff7fae",
  "#a78bfa",
];

const seriesSlots: Record<string, number> = {
  diagnosis: 0,
  ai_creation: 1,
  smart_publish: 2,
  site_build: 3,
  tenants: 0,
  customers: 1,
  tenant: 0,
  user: 1,
  consumed: 0,
  "tenant-consumed": 2,
  "customer-consumed": 5,
  "customer-growth": 2,
  "competitor-mentions": 5,
  "platform-visibility": 0,
  "login-count": 1,
  members: 5,
  tasks: 0,
  published: 0,
  unpublished: 1,
  商品套图: 0,
  服饰套图: 1,
  AI生图: 2,
  "AI 生图": 2,
  生图: 2,
  AI视频: 3,
  "AI 视频": 3,
  视频: 3,
  其他: 2,
  其他创作: 2,
};

function colorIsDark(color: string): boolean {
  const channels = color.startsWith("#")
    ? color
        .replace("#", "")
        .match(/.{2}/g)
        ?.slice(0, 3)
        .map((value) => parseInt(value, 16))
    : color
        .match(/[\d.]+/g)
        ?.slice(0, 3)
        .map(Number);
  if (!channels || channels.length !== 3) return false;
  return (
    channels[0] * 0.2126 + channels[1] * 0.7152 + channels[2] * 0.0722 < 128
  );
}

export function getChartTheme(element: HTMLElement) {
  const style = getComputedStyle(element);
  const token = (name: string, fallback: string) =>
    style.getPropertyValue(name).trim() || fallback;
  const surface = token("--db-surface", "#fcfcfb");
  const dark = colorIsDark(surface);
  const palette = dark ? darkSeries : lightSeries;
  const neutral = dark ? "#8791a0" : "#8791a0";
  const states: Record<string, string> = {
    running: "#fab219",
    succeeded: "#0ca30c",
    failed: "#d03b3b",
    cancelled: neutral,
  };
  const seriesColor = (key: string) => {
    if (states[key]) return states[key];
    if (seriesSlots[key] !== undefined) return palette[seriesSlots[key]];
    let hash = 0;
    for (let index = 0; index < key.length; index++)
      hash = (hash * 31 + key.charCodeAt(index)) >>> 0;
    return palette[hash % palette.length];
  };
  return {
    dark,
    surface,
    text: token("--db-text", dark ? "#ffffff" : "#172033"),
    muted: token("--db-muted", dark ? "#b4bdca" : "#697386"),
    border: token("--db-border", dark ? "#353a42" : "#e6e9ef"),
    grid: token("--db-grid", dark ? "#2d323a" : "#edf0f4"),
    palette,
    seriesColor,
    sequential: dark
      ? ["#202b3b", "#184f95", "#5598e7"]
      : ["#edf4fd", "#9ec5f4", "#2a78d6"],
  };
}
