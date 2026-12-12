<template>
  <main class="dashboard-content platform-dashboard">
    <section class="platform-overview">
      <header class="platform-overview-head">
        <div class="platform-heading">
          <span class="platform-heading-icon"
            ><DashboardIcon name="platform"
          /></span>
          <div
            ><div class="platform-title-row"
              ><h1>平台运营总览</h1
              ><time :datetime="now.toISOString()">{{ currentTime }}</time></div
            ><p
              >{{ scopeLabel || "全平台数据"
              }}<span />业务、账户与服务运行概览</p
            ></div
          >
        </div>
        <div class="platform-head-actions">
          <span
            v-if="!services.loading && !services.error && serviceList.length"
            class="platform-head-status"
            :class="{ 'has-warning': healthyServices !== serviceList.length }"
            ><i />{{ healthyServices }} /
            {{ serviceList.length }} 服务正常</span
          >
          <el-popover placement="bottom-end" :width="276" trigger="click">
            <template #reference
              ><button
                class="platform-auto-refresh"
                :class="{ 'is-active': autoRefresh }"
                type="button"
                :aria-label="autoRefresh ? '调整自动刷新设置' : '设置自动刷新'"
                ><DashboardIcon name="refresh" /><span>{{
                  autoRefresh
                    ? busy
                      ? "正在更新"
                      : `${countdown} 秒后刷新`
                    : "自动刷新"
                }}</span
                ><i /></button
            ></template>
            <div class="platform-refresh-settings">
              <div
                ><strong>自动刷新数据</strong
                ><el-switch v-model="autoRefresh" aria-label="开启自动刷新"
              /></div>
              <label
                ><span>刷新间隔</span
                ><el-input-number
                  v-model="refreshSeconds"
                  :min="10"
                  :max="3600"
                  :step="10"
                  controls-position="right"
                  size="small"
                  aria-label="自动刷新间隔秒数"
                /><span>秒</span></label
              >
              <p
                >默认关闭，仅原位更新数据。请求完成后重新计时，不会重载页面。</p
              >
            </div>
          </el-popover>
          <DateRangeFilter v-model="days" :loading="busy" @refresh="reload" />
        </div>
      </header>
    </section>
    <div class="db-metrics platform-metrics">
      <MetricCard
        label="租户总数"
        :value="metrics?.tenant_count"
        icon="tenant"
        unit="个"
        :loading="account.loading"
        :error="account.error"
        caption="当前平台规模"
      />
      <MetricCard
        label="客户总数"
        :value="metrics?.customer_count"
        icon="users"
        tone="red"
        unit="人"
        :loading="account.loading"
        :error="account.error"
        caption="当前租户客户 · 不含内部成员"
      />
      <MetricCard
        label="业务任务"
        :value="taskCount"
        icon="tasks"
        tone="teal"
        unit="个"
        :loading="tasksLoading"
        :error="taskError"
        :caption="`${rangeLabel} · 可见业务`"
      />
      <MetricCard
        label="算力净消耗"
        :value="metrics?.consumed"
        icon="wallet"
        tone="violet"
        unit="算力"
        :loading="account.loading"
        :error="account.error"
        :caption="`${rangeLabel} · 租户账户扣费减退款`"
      />
    </div>

    <div class="platform-grid">
      <ChartCard
        persistent
        class="platform-main platform-task-trend"
        title="业务任务趋势"
        :caption="`${rangeLabel} · 每日创建量`"
        :loading="tasksLoading"
        :error="taskError"
        :partial="tasks.length > 0"
        :height="332"
        @retry="reload"
      >
        <div v-if="displayedTasks.length" class="platform-business-summary">
          <div
            v-for="task in displayedTasks"
            :key="task.key"
            class="platform-business-item"
            :class="`platform-business-item--${task.key}`"
            ><span><i />{{ task.label }}</span
            ><strong
              ><DashboardNumber :value="task.total" /><small>个</small></strong
            ></div
          >
        </div>
        <DashboardChart
          appearance="classic"
          :pending="tasksLoading"
          :spec="platformTaskTrendSpec"
          :height="272"
          label="各业务每日创建任务数"
        />
      </ChartCard>
      <ChartCard
        class="platform-aside platform-ranking"
        title="租户消耗排行"
        badge="TOP 10"
        :caption="rangeLabel"
        :loading="account.loading"
        :error="account.error"
        :partial="!!account.data"
        :height="320"
        @retry="reload"
      >
        <PlatformConsumptionRanking :rows="account.data?.ranking || []" />
      </ChartCard>

      <ChartCard
        persistent
        class="platform-main platform-growth"
        title="平台增长趋势"
        :loading="account.loading"
        :error="account.error"
        :partial="!!account.data"
        :height="300"
        @retry="reload"
      >
        <template #action>
          <div
            class="platform-growth-switch"
            role="group"
            aria-label="增长统计类型"
          >
            <button
              type="button"
              class="growth-choice growth-choice--customers"
              :class="{ 'is-active': growthType === 'customers' }"
              :aria-pressed="growthType === 'customers'"
              @click="growthType = 'customers'"
              >客户增长</button
            >
            <button
              type="button"
              class="growth-choice growth-choice--tenants"
              :class="{ 'is-active': growthType === 'tenants' }"
              :aria-pressed="growthType === 'tenants'"
              @click="growthType = 'tenants'"
              >租户增长</button
            >
          </div>
        </template>
        <div class="platform-chart-summary">
          <span
            >{{ rangeLabel }}新增{{
              growthType === "customers" ? "客户" : "租户"
            }}</span
          >
          <strong
            ><DashboardNumber :value="growthTotal" /><small>{{
              growthType === "customers" ? "人" : "个"
            }}</small></strong
          >
        </div>
        <DashboardChart
          appearance="classic"
          :pending="account.loading"
          :spec="platformGrowthSpec"
          :height="244"
          label="平台每日新增租户或客户"
        />
      </ChartCard>
      <ChartCard
        persistent
        class="platform-aside platform-task-status"
        title="任务执行状态"
        caption="期间任务 · 当前状态"
        :loading="tasksLoading"
        :error="taskError"
        :partial="tasks.length > 0"
        :height="300"
        @retry="reload"
      >
        <PlatformTaskStatus :tasks="displayedTasks" />
      </ChartCard>

      <ChartCard
        persistent
        class="platform-main platform-consumption"
        title="算力消耗趋势"
        :caption="`${rangeLabel} · 租户账户净消耗`"
        :loading="account.loading"
        :error="account.error"
        :partial="!!account.data"
        :height="280"
        @retry="reload"
      >
        <div class="platform-chart-summary"
          ><span>已结算净消耗</span
          ><strong
            ><DashboardNumber :value="metrics?.consumed" /><small
              >算力</small
            ></strong
          ></div
        >
        <DashboardChart
          appearance="classic"
          :pending="account.loading"
          :spec="platformConsumeSpec"
          :height="224"
          label="平台租户账户每日已结算净消耗"
        />
      </ChartCard>
      <ChartCard
        class="platform-aside platform-recent"
        title="最近业务动态"
        :caption="rangeLabel"
        :loading="tasksLoading"
        :error="taskError"
        :partial="recent.length > 0"
        :height="280"
        @retry="reload"
      >
        <RecentActivity :items="recent.slice(0, 5)" />
      </ChartCard>

      <ChartCard
        persistent
        class="platform-aside platform-sites"
        title="网站上线概览"
        caption="当前状态"
        :loading="site.loading"
        :error="site.error"
        :partial="!!site.data"
        :height="260"
        @retry="reload"
      >
        <PlatformSiteOverview :sites="site.data?.sites" />
      </ChartCard>
      <ChartCard
        class="platform-main platform-services"
        title="服务运行状态"
        caption="当前注册实例"
        :loading="services.loading"
        :error="services.error"
        :partial="!!services.data"
        :height="210"
        @retry="reload"
      >
        <PlatformServiceHealth :services="serviceList" />
      </ChartCard>
    </div>
  </main>
</template>

<script setup lang="ts">
import { computed, ref } from "vue";
import dayjs from "dayjs";
import type { ChartSpec, DashboardTask } from "@/api/dashboard";
import DashboardNumber from "./shared/DashboardNumber.vue";
import { useDashboardRefresh } from "./composables/useDashboardRefresh";
import { useDashboard, numeric } from "./composables/useDashboard";
import ChartCard from "./shared/ChartCard.vue";
import DashboardChart from "./shared/DashboardChart.vue";
import DashboardIcon from "./shared/DashboardIcon.vue";
import DateRangeFilter from "./shared/DateRangeFilter.vue";
import MetricCard from "./shared/MetricCard.vue";
import RecentActivity from "./shared/RecentActivity.vue";
import PlatformTaskStatus from "./platform/PlatformTaskStatus.vue";
import PlatformSiteOverview from "./platform/PlatformSiteOverview.vue";
import PlatformConsumptionRanking from "./platform/PlatformConsumptionRanking.vue";
import PlatformServiceHealth from "./platform/PlatformServiceHealth.vue";
defineProps<{ scopeLabel?: string }>();
const {
  days,
  account,
  site,
  services,
  busy,
  tasksLoading,
  tasks,
  taskCount,
  taskError,
  metrics,
  rangeLabel,
  serviceList,
  healthyServices,
  recent,
  growthSpec,
  consumeSpec,
  taskTrendSpec,
  reload,
} = useDashboard("platform");
const { now, currentTime, autoRefresh, refreshSeconds, countdown } =
  useDashboardRefresh(busy, reload);
const growthType = ref<"customers" | "tenants">("customers");
const growthTotal = computed(() =>
  account.data
    ? account.data.growth.reduce(
        (total, item) => total + numeric(item[growthType.value]),
        0,
      )
    : undefined,
);
const pendingTasks: DashboardTask[] = [
  { key: "diagnosis", label: "品牌诊断" },
  { key: "ai_creation", label: "AI 创作" },
  { key: "smart_publish", label: "智能发布" },
  { key: "site_build", label: "网站构建" },
].map((task) => ({
  ...task,
  total: 0,
  states: { running: 0, succeeded: 0, failed: 0, cancelled: 0 },
  trend: [],
}));
const displayedTasks = computed(() =>
  tasksLoading.value && !tasks.value.length ? pendingTasks : tasks.value,
);
const pendingDates = computed(() => {
  const end = dayjs().startOf("day");
  return Array.from({ length: days.value }, (_, index) =>
    end.subtract(days.value - index - 1, "day").format("YYYY-MM-DD"),
  );
});

function pendingTrend(spec: ChartSpec, pending: boolean): ChartSpec {
  if (!pending) return spec;
  return {
    ...spec,
    categories: pendingDates.value,
    series: spec.series.map((series) => ({
      ...series,
      values: pendingDates.value.map(() => 0),
    })),
  };
}

const platformTaskTrendSpec = computed(() =>
  pendingTrend(
    tasksLoading.value
      ? {
          type: "line",
          unit: "任务",
          categories: [],
          series: displayedTasks.value.map((task) => ({
            key: task.key,
            name: task.label,
            values: [],
          })),
        }
      : taskTrendSpec(),
    tasksLoading.value,
  ),
);
const platformGrowthSpec = computed(() =>
  pendingTrend(growthSpec(growthType.value), account.loading),
);
const platformConsumeSpec = computed(() => {
  const spec = pendingTrend(consumeSpec("tenant"), account.loading);
  return {
    ...spec,
    series: spec.series.map((series) => ({ ...series, key: "consumed" })),
  };
});
</script>

<style scoped lang="scss">
.platform-dashboard {
  max-width: none;
  padding: 14px;
  --db-blue: #005eec;
  --db-red: #ff2442;
  --db-orange: #f59e0b;
  --db-teal: #10b981;
  --db-violet: #7c3aed;
  --db-muted: var(--el-text-color-regular, #64748b);
}
.platform-overview {
  background: var(--db-surface);
  border: 0;
  border-radius: 12px;
  box-shadow: var(--db-shadow);
  margin-bottom: 12px;
  overflow: hidden;
}
.platform-overview-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  min-height: 80px;
  gap: 20px;
  padding: 16px 20px;
  background: linear-gradient(
    105deg,
    var(--db-surface) 60%,
    color-mix(in srgb, var(--db-blue) 3%, var(--db-surface))
  );
}
.platform-heading {
  display: flex;
  align-items: center;
  gap: 12px;
  min-width: 0;
}
.platform-heading-icon {
  width: 40px;
  height: 40px;
  display: grid;
  place-items: center;
  flex-shrink: 0;
  background: color-mix(in srgb, var(--db-blue) 7%, var(--db-surface));
  color: var(--db-blue);
  border-radius: 11px;
}
.platform-heading-icon svg {
  width: 22px;
  height: 22px;
}
.platform-title-row {
  display: flex;
  align-items: baseline;
  flex-wrap: wrap;
  gap: 5px 16px;
}
.platform-title-row time {
  color: var(--db-muted);
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}
.platform-heading h1 {
  font-size: 19px;
  font-weight: 600;
  line-height: 1.4;
}
.platform-heading p {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 4px;
  color: var(--db-muted);
  font-size: 11px;
}
.platform-heading p > span {
  width: 1px;
  height: 9px;
  background: var(--db-border);
}
.platform-head-actions {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  flex-wrap: wrap;
  gap: 10px;
}
.platform-auto-refresh {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  min-height: 34px;
  padding: 6px 10px;
  border: 0;
  border-radius: 8px;
  background: var(--db-soft);
  color: var(--db-muted);
  font-size: 11px;
  white-space: nowrap;
  cursor: pointer;
  transition:
    background 0.2s,
    color 0.2s;
}
.platform-auto-refresh {
  width: 112px;
  flex: 0 0 112px;
  padding-inline: 8px;
  gap: 4px;
}
.platform-auto-refresh > span {
  flex: 1;
  text-align: center;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}
.platform-auto-refresh svg {
  width: 14px;
  height: 14px;
  flex-shrink: 0;
}
.platform-auto-refresh i {
  flex-shrink: 0;
}
.platform-auto-refresh i {
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: currentColor;
  opacity: 0.5;
}
.platform-auto-refresh.is-active,
.platform-auto-refresh:hover {
  color: var(--db-blue);
  background: color-mix(in srgb, var(--db-blue) 7%, var(--db-surface));
}
.platform-auto-refresh:focus-visible {
  outline: 2px solid var(--db-blue);
  outline-offset: 3px;
}
.platform-refresh-settings > div {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}
.platform-refresh-settings strong {
  font-size: 13px;
  font-weight: 600;
}
.platform-refresh-settings label {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 14px;
  font-size: 12px;
}
.platform-refresh-settings :deep(.el-input-number) {
  width: 120px;
  margin-left: auto;
}
.platform-refresh-settings p {
  margin: 14px 0 0;
  color: var(--el-text-color-secondary);
  font-size: 11px;
  line-height: 1.7;
}
.platform-head-status {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  color: var(--db-muted);
  font-size: 11px;
  white-space: nowrap;
}
.platform-head-status i {
  width: 6px;
  height: 6px;
  background: #20b27a;
  border-radius: 50%;
  box-shadow: 0 0 0 3px rgb(32 178 122 / 8%);
}
.platform-head-status.has-warning i {
  background: #e5a126;
  box-shadow: 0 0 0 3px rgb(229 161 38 / 8%);
}
.platform-metrics {
  gap: 12px;
  margin: 0 0 12px;
  padding: 0;
}
.platform-metrics :deep(.db-metric) {
  display: flex;
  flex-direction: column;
  border: 0;
  border-radius: 12px;
  padding: 17px 20px 14px;
  background: var(--db-surface);
  box-shadow: var(--db-shadow);
}
.platform-metrics :deep(.db-metric) {
  --metric-start: #5493ff;
}
.platform-metrics :deep(.db-metric--red) {
  --metric-accent: var(--db-red);
  --metric-start: #ff7188;
}
.platform-metrics :deep(.db-metric--teal) {
  --metric-start: #35d3b3;
}
.platform-metrics :deep(.db-metric--violet) {
  --metric-start: #a077ff;
}
.platform-metrics :deep(.db-metric::after) {
  width: 135px;
  height: 135px;
  right: -45px;
  top: -55px;
  opacity: 0.8;
}
.platform-metrics :deep(.db-metric-top) {
  padding-right: 54px;
  min-height: 25px;
}
.platform-metrics :deep(.db-metric-label) {
  color: var(--db-muted);
  font-size: 13px;
}
.platform-metrics :deep(.db-metric-icon) {
  position: absolute;
  top: 20px;
  right: 20px;
  width: 44px;
  height: 44px;
  border-radius: 13px;
  color: #fff;
  background: linear-gradient(
    140deg,
    var(--metric-start),
    var(--metric-accent)
  );
  box-shadow:
    0 5px 12px color-mix(in srgb, var(--metric-accent) 18%, transparent),
    inset 0 1px 0 rgb(255 255 255 / 20%);
}
.platform-metrics :deep(.db-metric-icon svg) {
  width: 23px;
  height: 23px;
}
.platform-metrics :deep(.db-metric-number) {
  margin: 9px 0 17px;
  min-height: 39px;
}
.platform-metrics :deep(.db-metric-number > span) {
  font-size: clamp(28px, 2.4vw, 36px);
  font-weight: 650;
  font-variant-numeric: tabular-nums;
  letter-spacing: -0.7px;
}
.platform-metrics :deep(.db-metric-bottom) {
  font-size: 11px;
  padding-top: 11px;
}
.platform-metrics :deep(.db-period-dot) {
  width: 4px;
  height: 4px;
  opacity: 0.65;
}
.platform-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  grid-template-areas: "trend trend ranking" "growth growth status" "consumption consumption recent" "sites services services";
  gap: 12px;
  align-items: stretch;
}
.platform-task-trend {
  grid-area: trend;
}
.platform-ranking {
  grid-area: ranking;
}
.platform-growth {
  grid-area: growth;
}
.platform-task-status {
  grid-area: status;
}
.platform-consumption {
  grid-area: consumption;
}
.platform-recent {
  grid-area: recent;
}
.platform-sites {
  grid-area: sites;
}
.platform-services {
  grid-area: services;
}
.platform-grid :deep(.db-panel) {
  padding: 18px 20px 12px;
  border: 0;
  border-radius: 12px;
  box-shadow: var(--db-shadow);
}
.platform-grid :deep(.db-panel-head) {
  min-height: 26px;
  margin-bottom: 12px;
  gap: 8px 12px;
}
.platform-grid :deep(.db-panel-heading h2) {
  font-size: 16px;
  font-weight: 600;
}
.platform-grid :deep(.db-panel-heading::before) {
  content: "";
  width: 6px;
  height: 6px;
  border-radius: 2px;
  background: var(--panel-accent, var(--db-blue));
  box-shadow: 0 0 0 4px
    color-mix(in srgb, var(--panel-accent, var(--db-blue)) 8%, transparent);
  margin-right: 3px;
  flex-shrink: 0;
}
.platform-growth {
  --panel-accent: var(--db-red);
}
.platform-growth-switch {
  display: inline-flex;
  gap: 3px;
  padding: 3px;
  border-radius: 9px;
  background: var(--db-soft);
}
.growth-choice {
  --growth-color: var(--db-blue);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  padding: 7px 11px;
  border: 0;
  border-radius: 6px;
  background: transparent;
  color: var(--db-muted);
  box-shadow: none;
  font-size: 11px;
  font-weight: 400;
  line-height: 1.3;
  cursor: pointer;
  transition:
    background 0.2s,
    color 0.2s;
}
.growth-choice--customers {
  --growth-color: var(--db-red);
}
.growth-choice::before {
  content: "";
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: currentColor;
  opacity: 0;
}
.growth-choice:not(.is-active):hover {
  color: var(--db-text);
}
.growth-choice.is-active {
  background: color-mix(in srgb, var(--growth-color) 9%, var(--db-surface));
  color: var(--growth-color);
  font-weight: 600;
}
.growth-choice.is-active::before {
  opacity: 1;
}
.growth-choice:focus-visible {
  outline: 2px solid var(--growth-color);
  outline-offset: 2px;
}
@media (prefers-reduced-motion: reduce) {
  .growth-choice {
    transition: none;
  }
}
.platform-consumption,
.platform-recent {
  --panel-accent: var(--db-violet);
}
.platform-task-status,
.platform-services {
  --panel-accent: var(--db-teal);
}
.platform-ranking {
  --panel-accent: var(--db-orange);
}
.platform-grid :deep(.db-panel-mark) {
  display: none;
}
.platform-grid :deep(.db-panel-caption) {
  font-size: 12px;
}
.platform-grid :deep(.db-panel-badge) {
  background: color-mix(in srgb, var(--db-blue) 8%, var(--db-surface));
  color: var(--db-blue);
  font-size: 10px;
  font-weight: 600;
  padding: 3px 7px;
}
.platform-grid :deep(.chart-data) {
  border-top: 0;
  margin-top: 4px;
}
.platform-grid :deep(.chart-data summary) {
  display: list-item;
  width: fit-content;
  padding: 6px 0;
  font-size: 11px;
  opacity: 0.8;
}
.platform-grid :deep(.chart-data summary span) {
  display: none;
}
.platform-business-summary {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 8px;
  margin-bottom: 12px;
}
.platform-business-item {
  --business-color: var(--db-blue);
  min-width: 0;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  min-height: 48px;
  padding: 9px 12px;
  border-radius: 8px;
  background: color-mix(in srgb, var(--business-color) 4%, var(--db-surface));
}
.platform-business-item--ai_creation {
  --business-color: var(--db-violet);
}
.platform-business-item--smart_publish {
  --business-color: var(--db-red);
}
.platform-business-item--site_build {
  --business-color: var(--db-orange);
}
.platform-business-item > span {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 11px;
  color: var(--db-muted);
  white-space: nowrap;
}
.platform-business-item i {
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: var(--business-color);
  flex-shrink: 0;
}
.platform-business-item strong {
  color: var(--db-text);
  font-size: 18px;
  font-weight: 600;
  line-height: 1.2;
  font-variant-numeric: tabular-nums;
  overflow-wrap: anywhere;
}
.platform-business-item small {
  margin-left: 3px;
  font-size: 10px;
  color: var(--db-muted);
  font-weight: 400;
}
.platform-recent :deep(.db-activity-item) {
  gap: 10px;
  padding: 12px 0;
}
.platform-recent :deep(.db-activity-icon) {
  background: color-mix(in srgb, var(--db-blue) 8%, var(--db-surface));
}
.platform-recent :deep(.db-activity-icon--ai_creation) {
  color: var(--db-violet);
  background: color-mix(in srgb, var(--db-violet) 8%, var(--db-surface));
}
.platform-recent :deep(.db-activity-icon--site) {
  color: var(--db-orange);
  background: color-mix(in srgb, var(--db-orange) 8%, var(--db-surface));
}
.platform-recent :deep(.db-activity-info h3) {
  font-size: 12px;
}
.platform-recent :deep(.db-activity-info > span) {
  font-size: 10px;
}
.platform-chart-summary {
  height: 56px;
  display: flex;
  align-items: baseline;
  gap: 12px;
  padding: 0 3px;
}
.platform-chart-summary > span {
  color: var(--db-muted);
  font-size: 12px;
}
.platform-chart-summary strong {
  color: var(--db-text);
  font-size: 26px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}
.platform-chart-summary small {
  font-size: 12px;
  font-weight: 400;
  color: var(--db-muted);
  margin-left: 6px;
}
.platform-head-actions :deep(.db-range-control) {
  background: var(--db-soft);
  border: 1px solid var(--db-border);
  box-shadow: none;
  border-radius: 8px;
  padding: 3px;
}
.platform-head-actions :deep(.db-range-control button) {
  padding: 5px 12px;
  border-radius: 5px;
}
.platform-head-actions :deep(.db-range-control button.active) {
  background: var(--db-surface);
  color: var(--db-blue);
  box-shadow: 0 1px 5px rgb(0 0 0 / 8%);
}
.platform-head-actions :deep(.db-refresh) {
  width: 34px;
  height: 34px;
  border-radius: 8px;
}
@media (max-width: 1199px) {
  .platform-overview-head {
    padding: 16px 18px;
  }
  .platform-head-status {
    display: none;
  }
  .platform-metrics {
    gap: 12px;
  }
  .platform-metrics :deep(.db-metric) {
    padding: 18px;
  }
  .platform-metrics :deep(.db-metric-icon) {
    width: 34px;
    height: 34px;
    right: 18px;
    top: 18px;
  }
  .platform-metrics :deep(.db-metric-bottom) {
    font-size: 11px;
  }
  .platform-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    grid-template-areas: "trend trend" "ranking status" "growth growth" "consumption consumption" "recent sites" "services services";
  }
}
@media (max-width: 767px) {
  .platform-dashboard {
    padding: 14px;
  }
  .platform-overview-head {
    min-height: 0;
    align-items: stretch;
    flex-direction: column;
    gap: 14px;
    padding: 16px;
  }
  .platform-heading h1 {
    font-size: 18px;
  }
  .platform-heading p {
    font-size: 11px;
  }
  .platform-head-actions {
    justify-content: stretch;
  }
  .platform-head-actions :deep(.db-toolbar) {
    width: 100%;
  }
  .platform-metrics {
    padding: 0;
    gap: 12px;
  }
  .platform-metrics :deep(.db-metric) {
    padding: 16px;
  }
  .platform-metrics :deep(.db-metric-label) {
    font-size: 12px;
  }
  .platform-metrics :deep(.db-metric-icon) {
    width: 30px;
    height: 30px;
  }
  .platform-metrics :deep(.db-metric-number > span) {
    font-size: 27px;
  }
  .platform-business-summary {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .platform-grid {
    grid-template-columns: minmax(0, 1fr);
    grid-template-areas: none;
    gap: 12px;
  }
  .platform-grid > * {
    grid-area: auto;
    grid-column: 1;
  }
  .platform-grid :deep(.db-panel) {
    padding: 18px 16px 12px;
  }
  .platform-grid :deep(.db-panel-heading h2) {
    font-size: 15px;
  }
  .platform-grid :deep(.db-panel-caption) {
    font-size: 11px;
  }
}
</style>
