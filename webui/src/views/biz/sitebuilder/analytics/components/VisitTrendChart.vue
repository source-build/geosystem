<template>
  <div
    ref="chartElement"
    class="visit-trend"
    role="img"
    :aria-label="`每日 PV 与 UV 趋势，共 ${points.length} 天；具体数据可在下方查看`"
  ></div>
  <el-collapse class="trend-data">
    <el-collapse-item title="查看每日数据" name="data">
      <el-table :data="points" size="small" max-height="260">
        <el-table-column prop="date" label="日期" min-width="120" />
        <el-table-column label="浏览量 PV" min-width="110" align="right"
          ><template #default="{ row }">{{
            formatCount(row.pv)
          }}</template></el-table-column
        >
        <el-table-column label="访客数 UV" min-width="110" align="right"
          ><template #default="{ row }">{{
            formatCount(row.uv)
          }}</template></el-table-column
        >
      </el-table>
    </el-collapse-item>
  </el-collapse>
</template>

<script setup lang="ts">
import {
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
import type { VisitTrendPoint } from "@/api/biz/siteAnalytics";
import { formatCount, numeric } from "../format";

const props = defineProps<{ points: VisitTrendPoint[] }>();
const chartElement = ref<HTMLElement>();
const preferredDark = usePreferredDark();
let chart: echarts.ECharts | null = null;

function render() {
  if (!chartElement.value?.clientWidth) return;
  if (!chart) chart = echarts.init(chartElement.value);
  const style = getComputedStyle(chartElement.value);
  const token = (name: string, fallback: string) =>
    style.getPropertyValue(name).trim() || fallback;
  const text = token("--el-text-color-secondary", "#909399");
  const background = token("--el-bg-color", "#ffffff");
  const colors = ["#005eec", "#ff4d4f"];
  const createSeries = (
    name: string,
    color: string,
    data: number[],
  ): echarts.LineSeriesOption => ({
    name,
    type: "line",
    smooth: true,
    smoothMonotone: "x",
    symbol: "circle",
    showSymbol: props.points.length < 15,
    symbolSize: props.points.length <= 7 ? 15 : 9,
    lineStyle: { width: 3, color },
    itemStyle: { color, borderColor: background, borderWidth: 3 },
    areaStyle: {
      color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
        { offset: 0, color: echarts.color.modifyAlpha(color, 0.2) },
        { offset: 1, color: echarts.color.modifyAlpha(color, 0) },
      ]),
      shadowColor: echarts.color.modifyAlpha(color, 0.3),
      shadowBlur: 20,
    },
    emphasis: { focus: "series" },
    data,
  });
  chart.setOption(
    {
      animation: !window.matchMedia("(prefers-reduced-motion: reduce)").matches,
      color: colors,
      tooltip: {
        trigger: "axis",
        renderMode: "richText",
        confine: true,
        backgroundColor: background,
        borderWidth: 0,
        borderRadius: 10,
        padding: [12, 16],
        textStyle: {
          color: token("--el-text-color-primary", "#303133"),
          fontSize: 12,
        },
        axisPointer: {
          type: "line",
          lineStyle: {
            color: token("--el-border-color", "#dcdfe6"),
            width: 1,
            type: "dashed",
          },
        },
        valueFormatter: (value) => formatCount(Number(value)),
      },
      legend: {
        top: 0,
        right: 0,
        icon: "circle",
        itemWidth: 8,
        itemHeight: 8,
        itemGap: 20,
        data: ["浏览量 PV", "访客数 UV"],
        textStyle: { color: text, fontSize: 12 },
      },
      grid: { left: 16, right: 16, top: 44, bottom: 28 },
      xAxis: {
        type: "category",
        boundaryGap: false,
        data: props.points.map((point) => point.date),
        axisTick: { show: false },
        axisLine: { show: false },
        splitLine: { show: false },
        axisLabel: {
          color: text,
          fontSize: 11,
          margin: 16,
          hideOverlap: true,
          formatter: (date: string) => date.slice(5),
        },
      },
      yAxis: {
        type: "value",
        min: 0,
        minInterval: 1,
        splitNumber: 4,
        axisLabel: { show: false },
        axisLine: { show: false },
        axisTick: { show: false },
        splitLine: { show: false },
      },
      series: [
        createSeries(
          "浏览量 PV",
          colors[0],
          props.points.map((point) => numeric(point.pv)),
        ),
        createSeries(
          "访客数 UV",
          colors[1],
          props.points.map((point) => numeric(point.uv)),
        ),
      ],
    },
    true,
  );
  chart.resize();
}

watch(
  () => props.points,
  () => nextTick(render),
);
watch(preferredDark, () => nextTick(render));
useResizeObserver(chartElement, render);
useMutationObserver(document.documentElement, () => nextTick(render), {
  attributes: true,
  attributeFilter: ["class", "style", "data-theme"],
});
onMounted(() => nextTick(render));
onActivated(() => nextTick(render));
onBeforeUnmount(() => {
  chart?.dispose();
  chart = null;
});
</script>

<style scoped lang="scss">
.visit-trend {
  width: 100%;
  height: 300px;
  min-width: 0;
}
.trend-data {
  margin-top: 8px;
  border: 0;
  --el-collapse-header-height: 32px;
}
.trend-data :deep(.el-collapse-item__header) {
  color: var(--el-text-color-secondary);
  font-size: 12px;
  border-bottom: 0;
}
.trend-data :deep(.el-collapse-item__wrap) {
  border-bottom: 0;
}
</style>
