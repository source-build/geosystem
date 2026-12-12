<template>
  <div class="site-analytics">
    <div class="analytics-controls">
      <header class="analytics-header">
        <div class="header-copy">
          <el-button
            link
            icon="ArrowLeft"
            aria-label="返回上一页"
            @click="goBack"
          />
          <h1 :title="projectName">{{ projectName }}</h1>
        </div>
        <el-tabs
          v-model="activeTab"
          class="analysis-tabs"
          aria-label="统计类型"
        >
          <el-tab-pane label="访问分析" name="visits" />
          <el-tab-pane label="请求质量" name="quality" />
          <el-tab-pane label="访问明细" name="events" />
        </el-tabs>
        <div class="date-controls" aria-label="统计筛选">
          <div class="range-presets" aria-label="快捷日期范围">
            <el-button
              v-for="days in [7, 30, 90]"
              :key="days"
              :class="{ 'is-selected': isPreset(days) }"
              :aria-pressed="isPreset(days)"
              @click="range = recentRange(days)"
              >近 {{ days }} 天</el-button
            >
          </div>
          <el-date-picker
            v-model="range"
            type="daterange"
            value-format="YYYY-MM-DD"
            format="YYYY-MM-DD"
            range-separator="至"
            start-placeholder="开始日期"
            end-placeholder="结束日期"
            :clearable="false"
            :disabled-date="disabledDate"
            :shortcuts="shortcuts"
            aria-label="统计日期范围"
          />
          <el-button
            link
            :loading="loading"
            :disabled="!!validationError"
            @click="refresh"
            >刷新</el-button
          >
        </div>
      </header>
    </div>

    <el-alert
      v-if="validationError"
      :title="validationError"
      type="error"
      :closable="false"
      show-icon
    />
    <template v-else-if="activeTab === 'visits'">
      <section
        class="overview-panel"
        :aria-busy="overview.loading"
        aria-label="访问统计概览"
      >
        <div v-if="overview.loading" class="metric-grid">
          <article v-for="item in 4" :key="item" class="metric-card"
            ><el-skeleton :rows="2" animated
          /></article>
        </div>
        <div v-else-if="overview.error" class="section-error" role="alert"
          ><span>{{ overview.error }}</span
          ><el-button link type="primary" @click="loadOverview"
            >重新加载概览</el-button
          ></div
        >
        <div v-else-if="overview.data" class="metric-grid">
          <article class="metric-card"
            ><span class="metric-label">区间浏览量 <b>PV</b></span
            ><strong>{{ formatCount(overview.data.range.pv) }}</strong
            ><small>{{ range[0] }} 至 {{ range[1] }}</small></article
          >
          <article class="metric-card"
            ><span class="metric-label">区间访客数 <b>UV</b></span
            ><strong>{{ formatCount(overview.data.range.uv) }}</strong
            ><small>所选范围内匿名访客去重</small></article
          >
          <article class="metric-card"
            ><span class="metric-label">今日访问</span
            ><div class="paired-values"
              ><div
                ><strong>{{ formatCount(overview.data.today.pv) }}</strong
                ><span>PV</span></div
              ><div
                ><strong>{{ formatCount(overview.data.today.uv) }}</strong
                ><span>UV</span></div
              ></div
            ><small>北京时间今日，不随筛选变化</small></article
          >
          <article class="metric-card"
            ><span class="metric-label">昨日访问</span
            ><div class="paired-values"
              ><div
                ><strong>{{ formatCount(overview.data.yesterday.pv) }}</strong
                ><span>PV</span></div
              ><div
                ><strong>{{ formatCount(overview.data.yesterday.uv) }}</strong
                ><span>UV</span></div
              ></div
            ><small>北京时间昨日，不随筛选变化</small></article
          >
        </div>
      </section>

      <section class="trend-panel" :aria-busy="trend.loading">
        <header class="section-head"
          ><h2>每日访问趋势</h2
          ><span class="period-label"
            >北京时间 · {{ range[0] }} — {{ range[1] }}</span
          ></header
        >
        <el-skeleton
          v-if="trend.loading"
          :rows="5"
          animated
          class="trend-skeleton"
        />
        <div v-else-if="trend.error" class="section-error" role="alert"
          ><span>{{ trend.error }}</span
          ><el-button link type="primary" @click="loadTrend"
            >重新加载趋势</el-button
          ></div
        >
        <el-empty
          v-else-if="!hasVisits"
          description="当前范围暂无访问数据，上线并产生浏览后显示"
          :image-size="76"
        />
        <VisitTrendChart v-else :points="trend.data?.rows || []" />
      </section>

      <div class="distribution-grid">
        <BreakdownPanel
          :state="pages"
          page
          :dimension="dimension"
          @retry="loadPages"
        />
        <BreakdownPanel
          v-model:dimension="dimension"
          :state="distribution"
          @retry="loadDistribution"
        />
      </div>
    </template>
    <RequestQualityPanel
      v-else-if="activeTab === 'quality'"
      :state="quality"
      @retry="loadQuality"
    />
    <VisitEventsPanel
      v-else
      :state="events"
      :page="eventsPage"
      :page-size="eventsPageSize"
      :client-ip="eventsClientIP"
      @retry="loadEvents"
      @search="searchEvents"
      @page="changeEventsPage"
      @page-size="changeEventsPageSize"
    />

    <footer class="analytics-notes">
      <span
        ><el-icon><InfoFilled /></el-icon>统计口径</span
      >
      <p
        >日期统一按北京时间（UTC+8），保留最近 90 天。PV
        为浏览器页面浏览上报，UV
        按浏览器匿名标识去重，并非真实人数；禁用存储或开启隐私保护会影响统计。区间
        UV 不等于每日 UV 之和。刷新本页可获取最新数据。</p
      >
    </footer>
  </div>
</template>

<script setup lang="ts" name="sitebuilderAnalytics">
import { computed } from "vue";
import { useRoute, useRouter } from "vue-router";
import dayjs from "dayjs";
import { goBack as returnToPreviousPage } from "@/utils/route";
import { useSiteAnalytics } from "./composables/useSiteAnalytics";
import {
  analyticsToday,
  formatCount,
  numeric,
  offsetDate,
  recentRange,
} from "./format";
import VisitTrendChart from "./components/VisitTrendChart.vue";
import BreakdownPanel from "./components/BreakdownPanel.vue";
import RequestQualityPanel from "./components/RequestQualityPanel.vue";
import VisitEventsPanel from "./components/VisitEventsPanel.vue";

const route = useRoute();
const router = useRouter();

function goBack() {
  if (window.history.length > 1) returnToPreviousPage();
  else router.replace("/admin/dashboard");
}

const projectId = computed(() =>
  /^\d+$/.test(String(route.params.projectId))
    ? Number(route.params.projectId)
    : NaN,
);
const projectName = computed(() =>
  typeof route.query.name === "string" && route.query.name.trim()
    ? route.query.name
    : `站点 #${route.params.projectId}`,
);
const {
  range,
  activeTab,
  dimension,
  overview,
  trend,
  pages,
  distribution,
  quality,
  events,
  loading,
  validationError,
  eventsPage,
  eventsPageSize,
  eventsClientIP,
  changeEventsPage,
  changeEventsPageSize,
  searchEvents,
  refresh,
  loadOverview,
  loadTrend,
  loadPages,
  loadDistribution,
  loadQuality,
  loadEvents,
} = useSiteAnalytics(projectId);
const hasVisits = computed(() =>
  trend.data?.rows.some(
    (point) => numeric(point.pv) > 0 || numeric(point.uv) > 0,
  ),
);

function disabledDate(date: Date) {
  const value = dayjs(date).format("YYYY-MM-DD");
  const today = analyticsToday();
  return value > today || value < offsetDate(today, -89);
}

function isPreset(days: number) {
  const [start, end] = recentRange(days);
  return range.value?.[0] === start && range.value?.[1] === end;
}

const calendarDate = (value: string) => {
  const [year, month, day] = value.split("-").map(Number);
  return new Date(year, month - 1, day);
};
const shortcuts = [7, 30, 90].map((days) => ({
  text: `最近 ${days} 天`,
  value: () => recentRange(days).map(calendarDate),
}));
</script>

<style scoped lang="scss">
.site-analytics {
  height: 100%;
  min-height: 0;
  min-width: 0;
  box-sizing: border-box;
  overflow-y: auto;
  overflow-x: hidden;
  padding: 12px 14px 14px;
  background: var(--layout-main-bg-color);
}
.analytics-controls {
  padding: 9px 14px;
  margin-bottom: 12px;
  border-radius: 14px;
  background: var(--el-bg-color);
}
.overview-panel {
  padding: 20px;
  margin-bottom: 12px;
  border-radius: 14px;
  background: var(--el-bg-color);
}
.analytics-header {
  display: flex;
  align-items: center;
  justify-content: flex-start;
  flex-wrap: wrap;
  gap: 12px;
  margin-bottom: 0;
}
.header-copy {
  display: flex;
  min-width: 0;
  align-items: center;
  gap: 10px;
  flex: 0 1 auto;
  max-width: 240px;
  > .el-button {
    flex: none;
    padding: 0;
  }
}
h1 {
  min-width: 0;
  margin: 0;
  color: var(--el-text-color-primary);
  font-size: 16px;
  font-weight: 600;
  line-height: 32px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
p {
  margin: 0;
  color: var(--el-text-color-secondary);
  font-size: 12px;
  line-height: 1.7;
}
.analysis-tabs {
  flex-shrink: 0;
  min-width: 0;
}
.analysis-tabs :deep(.el-tabs__header) {
  margin: 0;
  padding: 0;
  border: 0;
  background: transparent;
}
.analysis-tabs :deep(.el-tabs__nav-wrap) {
  padding: 0;
}
.analysis-tabs :deep(.el-tabs__nav-wrap::after),
.analysis-tabs :deep(.el-tabs__active-bar),
.analysis-tabs :deep(.el-tabs__content) {
  display: none;
}
.analysis-tabs :deep(.el-tabs__nav) {
  display: flex;
  gap: 4px;
  padding: 4px;
  border-radius: 9px;
  background: var(--el-fill-color-light);
}
.analysis-tabs :deep(.el-tabs__item) {
  height: 34px;
  padding: 0 18px !important;
  border-radius: 6px;
  color: var(--el-text-color-regular);
  font-size: 13px;
  transition:
    color 0.18s ease,
    background-color 0.18s ease;
}
.analysis-tabs :deep(.el-tabs__item:hover) {
  color: var(--el-color-primary);
}
.analysis-tabs :deep(.el-tabs__item.is-active) {
  color: var(--el-color-primary);
  background: var(--el-bg-color);
  font-weight: 600;
  box-shadow: 0 1px 3px rgb(0 0 0 / 8%);
}
.analysis-tabs :deep(.el-tabs__item:focus-visible) {
  outline: 2px solid var(--el-color-primary);
  outline-offset: -2px;
}
.date-controls {
  display: flex;
  min-width: 0;
  margin-left: auto;
  align-items: center;
  flex-wrap: wrap;
  gap: 12px;
  :deep(.el-date-editor) {
    width: 250px;
    flex: none;
  }
  > .el-button {
    margin: 0;
    font-size: 12px;
  }
}
.range-presets {
  display: flex;
  gap: 12px;
  .el-button {
    margin: 0;
    height: 28px;
    padding: 0;
    border: 0;
    background: transparent;
    color: var(--el-text-color-secondary);
    font-size: 12px;
  }
  .is-selected {
    color: var(--el-color-primary);
    font-weight: 600;
  }
}
.metric-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 24px;
}
.metric-card {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 10px;
  min-width: 0;
  strong {
    color: var(--el-text-color-primary);
    font-size: 30px;
    line-height: 1.2;
    font-weight: 600;
    font-variant-numeric: tabular-nums;
    overflow-wrap: anywhere;
  }
  small {
    color: var(--el-text-color-placeholder);
    font-size: 11px;
    line-height: 1.6;
  }
}
.metric-label {
  display: inline-flex;
  align-items: baseline;
  gap: 6px;
  color: var(--el-text-color-regular);
  font-size: 12px;
  b {
    font-size: 11px;
    font-weight: 400;
    color: var(--el-text-color-placeholder);
  }
}
.paired-values {
  display: flex;
  gap: 24px;
  > div {
    display: flex;
    min-width: 0;
    align-items: baseline;
    gap: 5px;
  }
  strong {
    font-size: 30px;
  }
  span {
    font-size: 11px;
    color: var(--el-text-color-placeholder);
  }
}
.trend-panel {
  min-width: 0;
  padding: 16px 20px;
  margin-bottom: 12px;
  border-radius: 14px;
  background: var(--el-bg-color);
}
.section-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 12px;
  h2 {
    margin: 0;
    color: var(--el-text-color-primary);
    font-size: 14px;
    font-weight: 600;
  }
}
.period-label {
  color: var(--el-text-color-placeholder);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
}
.trend-skeleton {
  padding: 20px 0;
}
.section-error {
  display: flex;
  min-height: 110px;
  align-items: center;
  justify-content: center;
  flex-direction: column;
  gap: 12px;
  padding: 16px 0;
  color: var(--el-color-danger);
  font-size: 13px;
  overflow-wrap: anywhere;
}
.distribution-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  align-items: start;
  gap: 12px;
}
.analytics-notes {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  margin-top: 28px;
  > span {
    display: inline-flex;
    flex: none;
    align-items: center;
    gap: 5px;
    color: var(--el-text-color-secondary);
    font-size: 11px;
    line-height: 1.7;
  }
  p {
    color: var(--el-text-color-placeholder);
    font-size: 11px;
  }
}
@media (max-width: 1100px) {
  .metric-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
@media (max-width: 850px) {
  .distribution-grid {
    grid-template-columns: minmax(0, 1fr);
    gap: 12px;
  }
}
@media (max-width: 680px) {
  .site-analytics {
    padding: 12px 16px 20px;
  }
  .date-controls {
    width: 100%;
    gap: 10px;
    :deep(.el-date-editor) {
      width: 240px;
      max-width: 100%;
      box-sizing: border-box;
    }
  }
  .metric-grid {
    gap: 24px 16px;
  }
  .metric-card strong,
  .paired-values strong {
    font-size: 26px;
  }
  .paired-values {
    flex-wrap: wrap;
    gap: 8px 16px;
  }
  .analytics-notes {
    flex-direction: column;
    gap: 4px;
  }
}
</style>
