<template>
  <div
    class="dashboard-chart"
    :class="{ 'dashboard-chart--calendar': spec.type === 'calendar' }"
  >
    <div class="chart-scroll">
      <div
        v-show="hasData"
        ref="chartElement"
        class="chart-canvas"
        :style="{ height: `${height}px` }"
        role="img"
        :aria-label="
          pending
            ? `${label || '数据图表'}，正在加载数据`
            : `${label || '数据图表'}，下方附数据明细表`
        "
      ></div>
      <div
        v-if="!hasData"
        class="chart-empty"
        :style="{ minHeight: `${height}px` }"
        role="status"
      >
        <svg viewBox="0 0 88 60" fill="none" aria-hidden="true">
          <path
            d="M10 50h68M16 40V27m14 13V17m14 23V9m14 31V23m14 17V14"
            stroke="currentColor"
            stroke-width="5"
            stroke-linecap="round"
          />
          <path
            d="m15 20 15-9 14 3 14-9 14 2"
            stroke="currentColor"
            stroke-width="2"
            stroke-linecap="round"
            stroke-linejoin="round"
          />
        </svg>
        <span>所选范围暂无数据</span>
      </div>
    </div>
    <details
      v-if="tableRows.length"
      class="chart-data"
      :class="{ 'chart-data--inline': summaryInline }"
      :open="detailsOpen"
      :style="{ visibility: pending ? 'hidden' : undefined }"
      :inert="pending"
      :aria-hidden="pending || undefined"
      @toggle="onToggle"
    >
      <summary
        >查看数据<span>{{ tableRows.length }} 条记录</span></summary
      >
      <div v-if="!pending" class="chart-table-wrap">
        <table>
          <caption class="sr-only">{{ label || "图表" }}数据明细</caption>
          <thead
            ><tr
              ><th
                v-for="(column, index) in tableColumns"
                :key="`${column}-${index}`"
                scope="col"
                >{{ column }}</th
              ></tr
            ></thead
          >
          <tbody>
            <tr v-for="(row, index) in tableRows" :key="index">
              <td
                v-for="(value, cellIndex) in row"
                :key="cellIndex"
                :class="{ 'numeric-cell': cellIndex > 0 }"
                >{{ value }}</td
              >
            </tr>
          </tbody>
        </table>
      </div>
    </details>
  </div>
</template>

<script setup lang="ts">
import {
  computed,
  nextTick,
  onActivated,
  onBeforeUnmount,
  onMounted,
  ref,
  watch,
} from "vue";
import {
  useMutationObserver,
  usePreferredDark,
  useResizeObserver,
} from "@vueuse/core";
import * as echarts from "echarts";
import type { ChartSpec } from "@/api/dashboard";
import { getChartTheme } from "./chartTheme";

const props = withDefaults(
  defineProps<{
    spec: ChartSpec;
    height?: number;
    label?: string;
    appearance?: "default" | "classic";
    pending?: boolean;
    summaryInline?: boolean;
  }>(),
  { height: 280, label: "", appearance: "default", summaryInline: false },
);
const chartElement = ref<HTMLElement>();
const detailsOpen = ref(false);
function onToggle(event: Event) {
  detailsOpen.value = (event.target as HTMLDetailsElement).open;
}
defineExpose({
  detailsOpen,
  rowCount: computed(() => tableRows.value.length),
  toggleDetails: () => {
    detailsOpen.value = !detailsOpen.value;
  },
});
const preferredDark = usePreferredDark();
let chart: echarts.ECharts | null = null;
let renderedType: ChartSpec["type"] | null = null;
let frame = 0;
let disposed = false;

const numeric = (value: unknown) => {
  const result = Number(value);
  return Number.isFinite(result) ? result : 0;
};
const format = (value: unknown) =>
  numeric(value).toLocaleString("zh-CN", { maximumFractionDigits: 2 });
const compact = (value: number) =>
  Math.abs(value) >= 10000
    ? `${Number((value / 10000).toFixed(1))}万`
    : format(value);
const hasData = computed(() => {
  const spec = props.spec;
  if (props.appearance === "classic" && spec.type === "donut") return true;
  if (props.appearance === "classic" && spec.type === "calendar")
    return (spec.dates || spec.categories).length > 0;
  if (spec.type === "matrix")
    return (spec.cells || []).some((cell) => numeric(cell[2]) !== 0);
  if (
    props.appearance === "classic" &&
    (spec.type === "line" || spec.type === "bar")
  ) {
    return (
      spec.categories.length > 0 &&
      spec.series.some((series) => series.values.length > 0)
    );
  }
  return spec.series.some((series) =>
    series.values.some((value) => numeric(value) !== 0),
  );
});

const tableColumns = computed(() => {
  const notes = props.spec.notes || [];
  if (props.spec.type === "matrix")
    return [
      "业务",
      ...props.spec.categories,
      ...notes.map((note) => note.name),
    ];
  if (props.spec.type === "calendar")
    return [
      "日期",
      props.spec.series[0]?.name || "任务数",
      ...notes.map((note) => note.name),
    ];
  return [
    props.spec.type === "rank" ||
    props.spec.type === "donut" ||
    props.spec.type === "stacked"
      ? "类别"
      : "日期",
    ...props.spec.series.map((series) => series.name),
    ...notes.map((note) => note.name),
  ];
});
const tableRows = computed<Array<Array<string>>>(() => {
  const spec = props.spec;
  const notes = spec.notes || [];
  const noteCells = (index: number) =>
    notes.map((note) =>
      typeof note.values[index] === "number"
        ? format(note.values[index])
        : String(note.values[index] ?? "—"),
    );
  if (spec.type === "matrix") {
    const values = new Map(
      (spec.cells || []).map(([x, y, value]) => [`${x}-${y}`, value] as const),
    );
    return (spec.rows || []).map((row, y) => [
      row,
      ...spec.categories.map((_, x) => format(values.get(`${x}-${y}`) || 0)),
    ]);
  }
  const categories =
    spec.type === "calendar" ? spec.dates || spec.categories : spec.categories;
  return categories.map((category, index) => [
    category,
    ...spec.series.map((series) => format(series.values[index])),
    ...noteCells(index),
  ]);
});

function createOption(): echarts.EChartsOption {
  if (!chartElement.value) return {};
  const theme = getChartTheme(chartElement.value);
  const spec = props.spec;
  const multiple = spec.series.length > 1;
  const classic = props.appearance === "classic";
  const classicColors: Record<string, string> = theme.dark
    ? {
        diagnosis: "#5c9bff",
        ai_creation: "#b18cff",
        smart_publish: "#ff637c",
        site_build: "#ffc45e",
        tenants: "#5c9bff",
        customers: "#ff637c",
        consumed: "#b18cff",
        "tenant-consumed": "#ff637c",
        "tenant-diagnosis": "#ff637c",
        "geo-visibility": "#ff637c",
      }
    : {
        diagnosis: "#2f7bff",
        ai_creation: "#8b5cf6",
        smart_publish: "#ff2442",
        site_build: "#ffb020",
        tenants: "#2f7bff",
        customers: "#ff2442",
        consumed: "#8b5cf6",
        "tenant-consumed": "#ff2442",
        "tenant-diagnosis": "#ff2442",
        "geo-visibility": "#ff2442",
      };
  const creationKeys: Record<string, string> = {
    商品套图: "ai_creation",
    服饰套图: "smart_publish",
    其他创作: "site_build",
    其他: "site_build",
  };
  const seriesColor = (key: string) =>
    classic
      ? classicColors[creationKeys[key] || key] || theme.seriesColor(key)
      : theme.seriesColor(key);
  const base: echarts.EChartsOption = {
    animation:
      !props.pending &&
      !window.matchMedia("(prefers-reduced-motion: reduce)").matches,
    animationDuration: 420,
    animationDurationUpdate: classic ? 800 : 240,
    animationEasingUpdate: "cubicOut",
    backgroundColor: "transparent",
    textStyle: { fontFamily: "inherit", color: theme.text },
    aria: {
      enabled: true,
      decal: { show: window.matchMedia("(forced-colors: active)").matches },
    },
    tooltip: {
      show: !props.pending,
      trigger: "axis",
      confine: true,
      renderMode: "richText",
      backgroundColor: theme.surface,
      borderColor: theme.border,
      borderWidth: 1,
      padding: [10, 14],
      textStyle: { color: theme.text, fontSize: 12 },
      extraCssText: "box-shadow:0 8px 30px rgba(0,0,0,.08)",
      axisPointer: {
        type: spec.type === "line" ? "line" : "shadow",
        lineStyle: {
          color: classic
            ? new echarts.graphic.LinearGradient(0, 0, 0, 1, [
                { offset: 0, color: "transparent" },
                { offset: 0.5, color: theme.dark ? "#71819b" : "#c8d8ee" },
                { offset: 1, color: "transparent" },
              ])
            : theme.border,
          type: "solid",
          width: 1,
        },
        shadowStyle: {
          color: theme.dark ? "rgba(255,255,255,.035)" : "rgba(30,70,120,.035)",
        },
      },
      valueFormatter: (value) =>
        `${format(value)}${spec.unit ? ` ${spec.unit}` : ""}`,
    },
    legend: {
      show: multiple,
      top: 0,
      left: classic ? undefined : 0,
      right: classic ? 0 : undefined,
      type: "scroll",
      icon: classic ? "circle" : undefined,
      itemWidth: classic ? 8 : 12,
      itemHeight: classic ? 8 : 7,
      itemGap: classic ? 20 : 16,
      textStyle: { color: theme.muted, fontSize: classic ? 12 : 11 },
    },
    grid: {
      top: multiple ? 44 : 20,
      left: 8,
      right: 16,
      bottom: 8,
      containLabel: true,
    },
  };
  const categoryAxis = {
    type: "category" as const,
    data: spec.categories,
    axisLine: { show: false },
    axisTick: { show: false },
    axisLabel: {
      color: theme.muted,
      fontSize: 11,
      margin: 14,
      hideOverlap: true,
    },
  };
  const valueAxis = {
    type: "value" as const,
    minInterval: spec.unit === "算力" ? undefined : 1,
    axisLine: { show: false },
    axisTick: { show: false },
    axisLabel: { color: theme.muted, fontSize: 11, formatter: compact },
    splitNumber: classic ? 4 : undefined,
    splitLine: {
      show: true,
      lineStyle: {
        color: theme.grid,
        type: classic ? ("dashed" as const) : ("solid" as const),
        width: 1,
      },
    },
  };

  if (spec.type === "matrix") {
    const cells = (spec.cells || []).map(([x, y, value]) => [
      x,
      y,
      numeric(value),
    ]);
    const maximum = Math.max(1, ...cells.map((cell) => cell[2]));
    return {
      ...base,
      grid: { left: 8, right: 8, top: 12, bottom: 54, containLabel: true },
      tooltip: {
        ...base.tooltip,
        trigger: "item",
        formatter: (params: any) =>
          `${spec.rows?.[params.value[1]] || ""}\n${spec.categories[params.value[0]] || ""}：${format(params.value[2])}`,
      },
      xAxis: { ...categoryAxis, splitArea: { show: false } },
      yAxis: {
        ...categoryAxis,
        data: spec.rows || [],
        inverse: true,
        axisLabel: {
          ...categoryAxis.axisLabel,
          formatter: (value: string) =>
            value.length > 10 ? `${value.slice(0, 10)}…` : value,
        },
      },
      visualMap: {
        min: 0,
        max: maximum,
        calculable: false,
        orient: "horizontal",
        left: "center",
        bottom: 0,
        itemWidth: 10,
        itemHeight: 110,
        text: [compact(maximum), "0"],
        textStyle: { color: theme.muted, fontSize: 10 },
        inRange: { color: theme.sequential },
      },
      series: [
        {
          type: "heatmap",
          data: cells.map((value) => ({
            value,
            label: {
              color:
                !theme.dark && value[2] >= maximum * 0.65
                  ? "#ffffff"
                  : theme.text,
            },
          })),
          label: {
            show: true,
            fontSize: 12,
            formatter: (params: any) =>
              params.value[2] ? format(params.value[2]) : "—",
          },
          itemStyle: {
            borderColor: theme.surface,
            borderWidth: 5,
            borderRadius: 5,
          },
          emphasis: {
            itemStyle: { borderColor: theme.border, borderWidth: 3 },
          },
        },
      ],
    } as echarts.EChartsOption;
  }

  if (spec.type === "calendar") {
    const dates = spec.dates || spec.categories;
    const values = spec.series[0]?.values || [];
    const maximum = Math.max(1, ...values.map(numeric));
    return {
      ...base,
      tooltip: {
        ...base.tooltip,
        trigger: "item",
        formatter: (params: any) =>
          `${params.value[0]}\n${spec.series[0]?.name || "任务数"}：${format(params.value[1])}`,
      },
      calendar: {
        top: 38,
        left: 32,
        right: 20,
        bottom: 56,
        range: [dates[0], dates[dates.length - 1]],
        cellSize: ["auto", 20],
        splitLine: { show: false },
        itemStyle: {
          color: theme.sequential[0],
          borderWidth: 4,
          borderColor: theme.surface,
        },
        yearLabel: { show: false },
        monthLabel: {
          nameMap: [
            "1月",
            "2月",
            "3月",
            "4月",
            "5月",
            "6月",
            "7月",
            "8月",
            "9月",
            "10月",
            "11月",
            "12月",
          ],
          color: theme.muted,
          fontSize: 11,
          margin: 12,
        },
        dayLabel: {
          firstDay: 1,
          nameMap: ["日", "一", "二", "三", "四", "五", "六"],
          color: theme.muted,
          fontSize: 10,
          margin: 10,
        },
      },
      visualMap: {
        min: 0,
        max: maximum,
        calculable: false,
        orient: "horizontal",
        left: "center",
        bottom: 2,
        itemWidth: 10,
        itemHeight: 110,
        text: ["较多", "较少"],
        textStyle: { color: theme.muted, fontSize: 10 },
        inRange: { color: theme.sequential },
      },
      series: [
        {
          id: "task-activity",
          type: "heatmap",
          coordinateSystem: "calendar",
          data: dates.map((date, index) => [date, numeric(values[index])]),
          emphasis: {
            itemStyle: {
              borderColor: theme.seriesColor("tasks"),
              borderWidth: 2,
            },
          },
        },
      ],
    } as echarts.EChartsOption;
  }

  if (spec.type === "donut") {
    const values = spec.series[0]?.values || [];
    const total = values.reduce((sum, value) => sum + numeric(value), 0);
    const data = spec.categories.map((name, index) => ({
      name,
      value: numeric(values[index]),
      itemStyle: { color: seriesColor(name) },
    }));
    return {
      ...base,
      tooltip: {
        ...base.tooltip,
        trigger: "item",
        formatter: (params: any) =>
          `${params.name}\n${format(params.value)}${spec.unit ? ` ${spec.unit}` : ""} · ${params.percent}%`,
      },
      legend: {
        ...base.legend,
        show: spec.categories.length > 1,
        bottom: 0,
        top: undefined,
        left: "center",
        data: spec.categories,
      },
      title: {
        show: !classic,
        text: format(total),
        subtext: spec.unit ? `合计 / ${spec.unit}` : "合计",
        left: "center",
        top: "35%",
        itemGap: 8,
        textStyle: { color: theme.text, fontSize: 29, fontWeight: 600 },
        subtextStyle: { color: theme.muted, fontSize: 11 },
      },
      series: [
        {
          id: "creation-distribution",
          type: "pie",
          stillShowZeroSum: false,
          showEmptyCircle: true,
          emptyCircleStyle: { color: theme.grid },
          radius: ["55%", "73%"],
          center: ["50%", "44%"],
          avoidLabelOverlap: true,
          minAngle: 3,
          itemStyle: {
            borderColor: theme.surface,
            borderWidth: 3,
            borderRadius: 5,
          },
          label: {
            show: spec.categories.length <= 3,
            color: theme.text,
            fontSize: 10,
            width: 74,
            overflow: "truncate",
            formatter: (params: any) =>
              `${params.name}\n${format(params.value)}`,
          },
          labelLine: {
            show: spec.categories.length <= 3,
            length: 8,
            length2: 5,
            lineStyle: { color: theme.border },
          },
          emphasis: { scale: false },
          data: total > 0 ? data : [],
        },
      ],
    } as echarts.EChartsOption;
  }

  if (spec.type === "rank" || spec.type === "stacked") {
    const ranking = spec.type === "rank";
    return {
      ...base,
      grid: {
        top: multiple ? 42 : 12,
        left: 6,
        right: ranking ? 46 : 14,
        bottom: 5,
        containLabel: true,
      },
      xAxis: valueAxis,
      yAxis: {
        ...categoryAxis,
        inverse: true,
        axisLabel: {
          ...categoryAxis.axisLabel,
          formatter: (value: string) =>
            value.length > 12 ? `${value.slice(0, 12)}…` : value,
        },
      },
      series: spec.series.map((series, index) => ({
        name: series.name,
        type: "bar",
        stack: ranking ? undefined : "status",
        barMaxWidth: ranking ? 13 : 22,
        barCategoryGap: "48%",
        data: series.values.map(numeric),
        itemStyle: {
          color:
            ranking && classic
              ? new echarts.graphic.LinearGradient(0, 0, 1, 0, [
                  {
                    offset: 0,
                    color: echarts.color.modifyAlpha(
                      seriesColor(series.key),
                      0.45,
                    ),
                  },
                  { offset: 1, color: seriesColor(series.key) },
                ])
              : seriesColor(series.key),
          borderRadius:
            ranking || index === spec.series.length - 1 ? [0, 4, 4, 0] : 0,
          borderWidth: ranking ? 0 : 1,
          borderColor: theme.surface,
        },
        label: {
          show: ranking,
          position: "right",
          distance: 10,
          color: theme.text,
          fontSize: 11,
          formatter: (params: any) => compact(numeric(params.value)),
        },
        emphasis: { focus: "series" },
      })),
    } as echarts.EChartsOption;
  }

  const line = spec.type === "line";
  return {
    ...base,
    xAxis: {
      ...categoryAxis,
      boundaryGap: !line,
      axisLabel: {
        ...categoryAxis.axisLabel,
        formatter: (value: string) =>
          /^\d{4}-\d{2}-\d{2}$/.test(value) ? value.slice(5) : value,
      },
    },
    yAxis: valueAxis,
    series: spec.series.map((series, index) => {
      const color = seriesColor(series.key);
      return {
        id: series.key,
        name: series.name,
        type: line ? "line" : "bar",
        stack: !line && multiple ? "activity" : undefined,
        smooth: line ? (classic ? true : 0.25) : undefined,
        smoothMonotone: line ? "x" : undefined,
        showSymbol: classic && line && spec.categories.length <= 7,
        symbol: "circle",
        symbolSize: classic ? 9 : 8,
        lineStyle: {
          width: classic ? 3 : 2,
          color,
          shadowBlur: classic ? 6 : 0,
          shadowColor: echarts.color.modifyAlpha(color, 0.35),
        },
        itemStyle: {
          color,
          borderRadius: line
            ? undefined
            : !multiple || index === spec.series.length - 1
              ? [4, 4, 0, 0]
              : 0,
          borderColor: theme.surface,
          borderWidth: line ? (classic ? 3 : 2) : multiple ? 1 : 0,
        },
        barMaxWidth: multiple ? 15 : 24,
        barGap: "18%",
        areaStyle:
          line && (classic || !multiple)
            ? {
                color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
                  {
                    offset: 0,
                    color: echarts.color.modifyAlpha(
                      color,
                      classic ? 0.26 : 0.18,
                    ),
                  },
                  {
                    offset: 1,
                    color: echarts.color.modifyAlpha(color, classic ? 0 : 0.01),
                  },
                ]),
                shadowBlur: classic ? 12 : 0,
                shadowColor: echarts.color.modifyAlpha(color, 0.1),
              }
            : undefined,
        emphasis: { focus: "series" },
        data: series.values.map(numeric),
      };
    }),
  } as echarts.EChartsOption;
}

function render() {
  if (disposed) return;
  if (!hasData.value) {
    chart?.dispose();
    chart = null;
    return;
  }
  if (!chartElement.value?.clientWidth) return;
  if (!chart) chart = echarts.init(chartElement.value);
  if (
    chart.getWidth() !== chartElement.value.clientWidth ||
    chart.getHeight() !== chartElement.value.clientHeight
  )
    chart.resize();
  chart.setOption(
    createOption(),
    props.appearance === "classic" && renderedType === props.spec.type
      ? { notMerge: false, replaceMerge: ["series"] }
      : { notMerge: true },
  );
  renderedType = props.spec.type;
}

function queueRender() {
  nextTick(() => {
    if (disposed) return;
    cancelAnimationFrame(frame);
    frame = requestAnimationFrame(render);
  });
}

watch(() => props.spec, queueRender, { deep: true });
watch(() => props.height, queueRender);
watch(() => props.pending, queueRender);
watch(() => props.appearance, queueRender);
watch(preferredDark, queueRender);
useResizeObserver(chartElement, queueRender);
useMutationObserver(document.documentElement, queueRender, {
  attributes: true,
  attributeFilter: ["class", "style", "data-theme"],
});
onMounted(queueRender);
onActivated(queueRender);
onBeforeUnmount(() => {
  disposed = true;
  cancelAnimationFrame(frame);
  chart?.dispose();
  chart = null;
});
</script>

<style scoped lang="scss">
.dashboard-chart {
  width: 100%;
  min-width: 0;
  color: var(--db-text, #172033);
}
.chart-scroll {
  width: 100%;
  overflow-x: auto;
  overflow-y: hidden;
}
.chart-canvas {
  width: 100%;
  min-width: 0;
}
.dashboard-chart--calendar .chart-canvas {
  min-width: 420px;
}
.chart-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 14px;
  color: var(--db-muted, #697386);
  font-size: 12px;
}
.chart-empty svg {
  width: 76px;
  height: 54px;
  opacity: 0.22;
}
.chart-data {
  margin-top: 8px;
  border-top: 1px solid var(--db-grid, #edf0f4);
}
.chart-data summary {
  padding-top: 12px;
  color: var(--db-muted, #697386);
  font-size: 11px;
  cursor: pointer;
  user-select: none;
}
.chart-data--inline {
  margin-top: 4px;
}
.chart-data--inline summary {
  display: none;
}
.chart-data summary span {
  margin-left: 10px;
  opacity: 0.75;
}
.chart-data summary:focus-visible {
  outline: 2px solid var(--el-color-primary, #2a78d6);
  outline-offset: 4px;
  border-radius: 3px;
}
.chart-table-wrap {
  max-height: 240px;
  margin-top: 12px;
  overflow: auto;
  border: 1px solid var(--db-border, #e6e9ef);
  border-radius: 8px;
}
table {
  width: 100%;
  border-collapse: collapse;
  font-size: 11px;
  white-space: nowrap;
}
th,
td {
  padding: 9px 12px;
  text-align: left;
  border-bottom: 1px solid var(--db-grid, #edf0f4);
}
th {
  color: var(--db-muted, #697386);
  font-weight: 500;
  background: var(--db-surface, #fcfcfb);
  position: sticky;
  top: 0;
}
th:not(:first-child),
.numeric-cell {
  text-align: right;
  font-variant-numeric: tabular-nums;
}
tbody tr:last-child td {
  border-bottom: 0;
}
.sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  padding: 0;
  margin: -1px;
  overflow: hidden;
  clip: rect(0, 0, 0, 0);
  white-space: nowrap;
  border: 0;
}
@media print {
  .chart-data {
    display: block;
  }
  .chart-data > .chart-table-wrap {
    display: block !important;
    max-height: none;
  }
}
</style>
