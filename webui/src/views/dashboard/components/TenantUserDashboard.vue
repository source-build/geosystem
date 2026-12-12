<template>
  <main class="dashboard-content user-dashboard">
    <section class="user-overview">
      <header class="user-overview-head">
        <div class="user-heading">
          <span class="user-heading-icon"><DashboardIcon name="image" /></span>
          <div>
            <div class="user-title-row"
              ><h1>我的创作工作台</h1
              ><time :datetime="now.toISOString()">{{ currentTime }}</time></div
            >
            <p>个人算力、任务进展与最近作品，一目了然</p>
          </div>
        </div>
        <div class="user-head-actions">
          <el-dropdown v-if="links.length" trigger="click" @command="open">
            <button
              class="user-shortcut-trigger"
              type="button"
              aria-haspopup="menu"
              ><DashboardIcon name="platform" /><span>快捷入口</span
              ><DashboardIcon class="user-shortcut-chevron" name="arrow"
            /></button>
            <template #dropdown
              ><el-dropdown-menu
                ><el-dropdown-item
                  v-for="link in links"
                  :key="link.path"
                  :command="link.path"
                  ><span
                    class="user-quick-menu-item"
                    :class="`user-quick-menu-item--${link.icon}`"
                    ><DashboardIcon :name="link.icon" /><span>{{
                      link.title
                    }}</span
                    ><DashboardIcon
                      name="arrow" /></span></el-dropdown-item></el-dropdown-menu
            ></template>
          </el-dropdown>
          <el-popover placement="bottom-end" :width="276" trigger="click">
            <template #reference
              ><button
                class="user-auto-refresh"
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
            <div class="user-refresh-settings">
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
              <p>默认关闭，仅更新当前数据，不重载页面。请求完成后重新计时。</p>
            </div>
          </el-popover>
          <DateRangeFilter v-model="days" :loading="busy" @refresh="reload" />
        </div>
      </header>
    </section>

    <div class="db-metrics user-metrics">
      <MetricCard
        separator=""
        label="可用算力"
        :value="metrics?.balance"
        icon="wallet"
        unit="算力"
        :loading="account.loading"
        :error="account.error"
        caption="当前个人账户 · 可用于新任务"
      />
      <MetricCard
        separator=""
        label="冻结算力"
        :value="metrics?.frozen_balance"
        icon="freeze"
        tone="orange"
        unit="算力"
        :loading="account.loading"
        :error="account.error"
        caption="当前任务预扣 · 非最终消费"
      />
      <MetricCard
        separator=""
        label="算力净消耗"
        :value="metrics?.consumed"
        icon="trend"
        tone="violet"
        unit="算力"
        :loading="account.loading"
        :error="account.error"
        :caption="`${rangeLabel} · 扣费减退款`"
      />
      <MetricCard
        separator=""
        label="创建任务"
        :value="taskCount"
        icon="tasks"
        tone="red"
        unit="个"
        :loading="tasksLoading"
        :error="taskError"
        :caption="`${rangeLabel} · 本人可见业务`"
      />
    </div>

    <div class="user-grid">
      <ChartCard
        persistent
        class="user-trend"
        title="我的任务趋势"
        :caption="`${rangeLabel} · 每日创建量`"
        :loading="tasksLoading"
        :error="taskError"
        :partial="tasks.length > 0"
        :height="332"
        @retry="reload"
      >
        <div v-if="displayedTasks.length" class="user-business-summary">
          <div
            v-for="task in displayedTasks"
            :key="task.key"
            class="user-business-item"
            :class="`user-business-item--${task.key}`"
            ><span><i />{{ task.label }}</span
            ><strong
              ><DashboardNumber :value="task.total" /><small>个</small></strong
            ></div
          >
        </div>
        <DashboardChart
          appearance="classic"
          :pending="tasksLoading"
          :spec="userTaskTrendSpec"
          :height="264"
          label="本人各业务每日创建任务数"
        />
      </ChartCard>
      <ChartCard
        persistent
        class="user-status"
        title="任务执行状态"
        caption="期间任务 · 当前状态"
        :loading="tasksLoading"
        :error="taskError"
        :partial="tasks.length > 0"
        :height="332"
        @retry="reload"
      >
        <TaskStatusOverview :tasks="displayedTasks" />
      </ChartCard>

      <ChartCard
        persistent
        class="user-consumption"
        title="算力消耗趋势"
        :caption="`${rangeLabel} · 个人账户`"
        :loading="account.loading"
        :error="account.error"
        :partial="!!account.data"
        :height="300"
        @retry="reload"
      >
        <div class="user-chart-summary"
          ><span>已结算净消耗</span
          ><strong
            ><DashboardNumber :value="metrics?.consumed" /><small
              >算力</small
            ></strong
          ><span class="user-summary-note">扣费减退款，不含冻结</span></div
        >
        <DashboardChart
          appearance="classic"
          :pending="account.loading"
          :spec="userConsumeSpec"
          :height="244"
          label="个人账户每日已结算算力净消耗"
        />
      </ChartCard>

      <ChartCard
        class="user-recent"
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
        class="user-activity"
        title="创作活跃度"
        caption="固定近 90 天"
        :loading="activityLoading"
        :error="activityError"
        :partial="activityHasData"
        :height="218"
        @retry="reload"
      >
        <UserActivityHeatmap
          :days="activityDays"
          :loading="activityLoading"
          :partial="!!activityError"
        />
      </ChartCard>
    </div>
    <footer class="user-footer"
      ><span
        ><DashboardIcon name="users" />{{
          scopeLabel || "当前账号个人数据"
        }}</span
      ><span>算力仅统计个人账户 · 任务状态为当前快照</span></footer
    >
  </main>
</template>

<script setup lang="ts">
import { computed } from "vue";
import dayjs from "dayjs";
import type { ChartSpec, DashboardTask } from "@/api/dashboard";
import { useDashboard, useDashboardLinks } from "./composables/useDashboard";
import { useDashboardRefresh } from "./composables/useDashboardRefresh";
import { useCreationActivity } from "./composables/useCreationActivity";
import ChartCard from "./shared/ChartCard.vue";
import DashboardChart from "./shared/DashboardChart.vue";
import DashboardIcon from "./shared/DashboardIcon.vue";
import DashboardNumber from "./shared/DashboardNumber.vue";
import DateRangeFilter from "./shared/DateRangeFilter.vue";
import MetricCard from "./shared/MetricCard.vue";
import RecentActivity from "./shared/RecentActivity.vue";
import TaskStatusOverview from "./shared/TaskStatusOverview.vue";
import UserActivityHeatmap from "./user/UserActivityHeatmap.vue";

defineProps<{ scopeLabel?: string }>();
const {
  days,
  account,
  busy: dashboardBusy,
  tasksLoading,
  tasks,
  taskCount,
  taskError,
  metrics,
  rangeLabel,
  recent,
  consumeSpec,
  taskTrendSpec,
  reload: reloadDashboard,
} = useDashboard("user");
const {
  days: activityDays,
  busy: activityBusy,
  loading: activityLoading,
  hasData: activityHasData,
  error: activityError,
  reload: reloadActivity,
} = useCreationActivity();
const busy = computed(() => dashboardBusy.value || activityBusy.value);
const reload = async () => {
  await Promise.all([reloadDashboard(), reloadActivity()]);
};
const { now, currentTime, autoRefresh, refreshSeconds, countdown } =
  useDashboardRefresh(busy, reload);
const { links, open } = useDashboardLinks();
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
const userTaskTrendSpec = computed<ChartSpec>(() =>
  tasksLoading.value
    ? {
        type: "line",
        unit: "任务",
        categories: pendingDates.value,
        series: displayedTasks.value.map((task) => ({
          key: task.key,
          name: task.label,
          values: pendingDates.value.map(() => 0),
        })),
      }
    : taskTrendSpec(),
);
const userConsumeSpec = computed<ChartSpec>(() => {
  const spec = consumeSpec("user");
  return {
    ...spec,
    categories: account.loading ? pendingDates.value : spec.categories,
    series: spec.series.map((series) => ({
      ...series,
      key: "consumed",
      values: account.loading ? pendingDates.value.map(() => 0) : series.values,
    })),
  };
});
</script>

<style scoped lang="scss">
.user-dashboard {
  max-width: none;
  padding: 14px;
  --db-blue: #005eec;
  --db-red: #ff2442;
  --db-orange: #f59e0b;
  --db-teal: #10b981;
  --db-violet: #7c3aed;
  --db-muted: var(--el-text-color-regular, #64748b);
}
.user-overview {
  margin-bottom: 12px;
  overflow: hidden;
  border-radius: 12px;
  background: var(--db-surface);
  box-shadow: var(--db-shadow);
}
.user-overview-head {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  align-items: center;
  gap: 18px;
  min-height: 80px;
  padding: 16px 20px;
  background: linear-gradient(
    105deg,
    var(--db-surface) 60%,
    color-mix(in srgb, var(--db-violet) 3%, var(--db-surface))
  );
}
.user-heading {
  display: flex;
  align-items: center;
  gap: 12px;
  min-width: 0;
}
.user-heading-icon {
  display: grid;
  place-items: center;
  width: 40px;
  height: 40px;
  flex-shrink: 0;
  border-radius: 11px;
  background: color-mix(in srgb, var(--db-violet) 8%, var(--db-surface));
  color: var(--db-violet);
}
.user-heading-icon svg {
  width: 22px;
  height: 22px;
}
.user-title-row {
  display: flex;
  align-items: baseline;
  flex-wrap: wrap;
  gap: 5px 16px;
}
.user-title-row h1 {
  font-size: 19px;
  line-height: 1.4;
  font-weight: 600;
}
.user-title-row time {
  color: var(--db-muted);
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}
.user-heading p {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 4px;
  color: var(--db-muted);
  font-size: 11px;
}
.user-heading > div {
  min-width: 0;
}
.user-head-actions {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  flex-wrap: wrap;
  gap: 10px;
}
.user-shortcut-trigger {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  min-height: 34px;
  padding: 6px 10px;
  border: 0;
  border-radius: 8px;
  color: var(--db-muted);
  background: var(--db-soft);
  font-size: 11px;
  white-space: nowrap;
  transition:
    color 0.2s,
    background 0.2s;
}
.user-shortcut-trigger:hover,
.user-shortcut-trigger:focus-visible {
  color: var(--db-violet);
  background: color-mix(in srgb, var(--db-violet) 7%, var(--db-surface));
}
.user-shortcut-trigger svg {
  width: 14px;
  height: 14px;
}
.user-shortcut-trigger .user-shortcut-chevron {
  width: 11px;
  height: 11px;
  transform: rotate(90deg);
}
.user-quick-menu-item {
  display: flex;
  align-items: center;
  gap: 9px;
  min-width: 132px;
  padding: 3px 0;
  font-size: 12px;
}
.user-quick-menu-item svg {
  width: 16px;
  height: 16px;
  color: var(--el-color-primary);
}
.user-quick-menu-item--publish svg {
  color: #ff2442;
}
.user-quick-menu-item--site svg {
  color: #f59e0b;
}
.user-quick-menu-item svg:last-child {
  width: 13px;
  height: 13px;
  margin-left: auto;
  color: var(--el-text-color-secondary);
}
.user-auto-refresh {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  width: 112px;
  flex: 0 0 112px;
  min-height: 34px;
  padding: 6px 8px;
  border: 0;
  border-radius: 8px;
  background: var(--db-soft);
  color: var(--db-muted);
  font-size: 11px;
  transition:
    background 0.2s,
    color 0.2s;
}
.user-auto-refresh > span {
  flex: 1;
  text-align: center;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}
.user-auto-refresh svg {
  width: 14px;
  height: 14px;
  flex-shrink: 0;
}
.user-auto-refresh i {
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: currentColor;
  opacity: 0.5;
  flex-shrink: 0;
}
.user-auto-refresh.is-active,
.user-auto-refresh:hover {
  color: var(--db-violet);
  background: color-mix(in srgb, var(--db-violet) 7%, var(--db-surface));
}
.user-refresh-settings > div {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}
.user-refresh-settings strong {
  font-size: 13px;
  font-weight: 600;
}
.user-refresh-settings label {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 14px;
  font-size: 12px;
}
.user-refresh-settings :deep(.el-input-number) {
  width: 120px;
  margin-left: auto;
}
.user-refresh-settings p {
  margin: 14px 0 0;
  color: var(--el-text-color-secondary);
  font-size: 11px;
  line-height: 1.7;
}
.user-head-actions :deep(.db-range-control) {
  border: 0;
  border-radius: 8px;
  padding: 3px;
  background: var(--db-soft);
  box-shadow: none;
}
.user-head-actions :deep(.db-range-control button) {
  padding: 5px 12px;
  border-radius: 5px;
}
.user-head-actions :deep(.db-range-control button.active) {
  color: var(--db-blue);
  background: var(--db-surface);
  box-shadow: 0 1px 5px rgb(0 0 0 / 8%);
}
.user-head-actions :deep(.db-refresh) {
  width: 34px;
  height: 34px;
  border: 0;
  border-radius: 8px;
  background: var(--db-soft);
}
.user-metrics {
  gap: 12px;
  margin-bottom: 12px;
}
.user-metrics :deep(.db-metric) {
  --metric-start: #5493ff;
  display: flex;
  flex-direction: column;
  border: 0;
  border-radius: 12px;
  padding: 17px 20px 14px;
  background: var(--db-surface);
  box-shadow: var(--db-shadow);
}
.user-metrics :deep(.db-metric--orange) {
  --metric-start: #ffd077;
}
.user-metrics :deep(.db-metric--violet) {
  --metric-start: #a077ff;
}
.user-metrics :deep(.db-metric--red) {
  --metric-accent: var(--db-red);
  --metric-start: #ff7188;
}
.user-metrics :deep(.db-metric::after) {
  width: 135px;
  height: 135px;
  right: -45px;
  top: -55px;
  opacity: 0.8;
}
.user-metrics :deep(.db-metric-top) {
  padding-right: 54px;
  min-height: 25px;
}
.user-metrics :deep(.db-metric-label) {
  font-size: 13px;
  color: var(--db-muted);
}
.user-metrics :deep(.db-metric-icon) {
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
.user-metrics :deep(.db-metric-icon svg) {
  width: 23px;
  height: 23px;
}
.user-metrics :deep(.db-metric-number) {
  margin: 9px 0 17px;
  min-height: 39px;
}
.user-metrics :deep(.db-metric-number > span) {
  font-size: clamp(28px, 2.1vw, 33px);
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  letter-spacing: -0.4px;
}
.user-metrics :deep(.db-metric-bottom) {
  padding-top: 11px;
  font-size: 11px;
}
.user-metrics :deep(.db-period-dot) {
  width: 4px;
  height: 4px;
  opacity: 0.65;
}
.user-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  grid-template-areas: "trend trend status" "consumption consumption consumption" "recent recent activity";
  gap: 12px;
  align-items: stretch;
}
.user-trend {
  grid-area: trend;
}
.user-status {
  grid-area: status;
  --panel-accent: var(--db-teal);
}
.user-consumption {
  grid-area: consumption;
  --panel-accent: var(--db-violet);
}
.user-distribution {
  grid-area: distribution;
  --panel-accent: var(--db-red);
}
.user-works {
  grid-area: works;
  --panel-accent: var(--db-violet);
}
.user-recent {
  grid-area: recent;
  --panel-accent: var(--db-orange);
}
.user-activity {
  grid-area: activity;
  --panel-accent: var(--db-violet);
}
.user-grid :deep(.db-panel) {
  border: 0;
  border-radius: 12px;
  padding: 18px 20px 12px;
  box-shadow: var(--db-shadow);
}
.user-grid :deep(.db-panel-head) {
  min-height: 26px;
  margin-bottom: 12px;
  gap: 8px 12px;
}
.user-grid :deep(.db-panel-heading h2) {
  font-size: 16px;
  font-weight: 600;
}
.user-grid :deep(.db-panel-heading::before) {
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
.user-grid :deep(.db-panel-mark) {
  display: none;
}
.user-grid :deep(.db-panel-caption) {
  font-size: 12px;
}
.user-grid :deep(.chart-data) {
  border-top: 0;
  margin-top: 4px;
}
.user-grid :deep(.chart-data summary) {
  width: fit-content;
  padding: 6px 0;
  font-size: 11px;
  opacity: 0.8;
}
.user-grid :deep(.chart-data summary span) {
  display: none;
}
.user-distribution-chart {
  position: relative;
}
.user-distribution :deep(.dashboard-chart) {
  min-height: 300px;
}
.user-distribution-total {
  position: absolute;
  top: 117px;
  left: 50%;
  transform: translate(-50%, -50%);
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 5px;
  pointer-events: none;
}
.user-distribution-total strong {
  font-size: 29px;
  font-weight: 600;
  line-height: 1.2;
  color: var(--db-text);
  font-variant-numeric: tabular-nums;
}
.user-distribution-total > span {
  color: var(--db-muted);
  font-size: 11px;
}
.user-business-summary {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 8px;
  margin-bottom: 12px;
}
.user-business-item {
  --business-color: var(--db-blue);
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  min-height: 48px;
  min-width: 0;
  padding: 9px 12px;
  border-radius: 8px;
  background: color-mix(in srgb, var(--business-color) 4%, var(--db-surface));
}
.user-business-item--ai_creation {
  --business-color: var(--db-violet);
}
.user-business-item--smart_publish {
  --business-color: var(--db-red);
}
.user-business-item--site_build {
  --business-color: var(--db-orange);
}
.user-business-item > span {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 11px;
  color: var(--db-muted);
  white-space: nowrap;
}
.user-business-item i {
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: var(--business-color);
  flex-shrink: 0;
}
.user-business-item strong {
  font-size: 18px;
  font-weight: 600;
  line-height: 1.2;
  color: var(--db-text);
  font-variant-numeric: tabular-nums;
  overflow-wrap: anywhere;
}
.user-business-item small {
  margin-left: 3px;
  font-size: 10px;
  color: var(--db-muted);
  font-weight: 400;
}
.user-chart-summary {
  display: flex;
  align-items: baseline;
  flex-wrap: wrap;
  gap: 5px 12px;
  min-height: 56px;
  padding: 0 3px;
}
.user-chart-summary > span {
  color: var(--db-muted);
  font-size: 12px;
}
.user-chart-summary strong {
  color: var(--db-text);
  font-size: 26px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}
.user-chart-summary small {
  margin-left: 6px;
  color: var(--db-muted);
  font-size: 12px;
  font-weight: 400;
}
.user-chart-summary > .user-summary-note {
  margin-left: auto;
  font-size: 11px;
}
.user-chart-note {
  margin: 2px 0 4px;
  text-align: center;
  color: var(--db-muted);
  font-size: 11px;
}
.user-preview-hint {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 11px;
  color: var(--db-muted);
}
.user-preview-hint svg {
  width: 13px;
  height: 13px;
}
.user-recent :deep(.db-activity-item) {
  padding: 12px 0;
  gap: 10px;
}
.user-recent :deep(.db-activity-icon--ai_creation) {
  color: var(--db-violet);
  background: color-mix(in srgb, var(--db-violet) 8%, var(--db-surface));
}
.user-recent :deep(.db-activity-icon--site) {
  color: var(--db-orange);
  background: color-mix(in srgb, var(--db-orange) 8%, var(--db-surface));
}
.user-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 6px 12px;
  margin-top: 12px;
  padding: 0 4px 4px;
  color: var(--db-muted);
  font-size: 10px;
}
.user-footer > span {
  display: inline-flex;
  align-items: center;
  gap: 5px;
}
.user-footer svg {
  width: 12px;
  height: 12px;
}
@media (max-width: 1199px) {
  .user-overview-head {
    grid-template-columns: minmax(0, 1fr);
    gap: 12px;
  }
  .user-head-actions {
    justify-content: flex-start;
  }
  .user-metrics :deep(.db-metric) {
    padding: 18px;
  }
  .user-metrics :deep(.db-metric-icon) {
    top: 18px;
    right: 18px;
    width: 34px;
    height: 34px;
    border-radius: 10px;
  }
  .user-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    grid-template-areas: "trend trend" "status status" "consumption consumption" "recent activity";
  }
}
@media (max-width: 767px) {
  .user-overview-head {
    gap: 14px;
    padding: 16px;
  }
  .user-title-row h1 {
    font-size: 18px;
  }
  .user-title-row time {
    font-size: 11px;
  }
  .user-head-actions {
    width: 100%;
    justify-content: stretch;
    margin-left: 0;
  }
  .user-head-actions :deep(.db-toolbar) {
    width: 100%;
  }
  .user-metrics {
    gap: 12px;
  }
  .user-metrics :deep(.db-metric) {
    padding: 15px;
  }
  .user-metrics :deep(.db-metric-top) {
    padding-right: 30px;
  }
  .user-metrics :deep(.db-metric-label) {
    font-size: 12px;
  }
  .user-metrics :deep(.db-metric-icon) {
    top: 15px;
    right: 15px;
    width: 28px;
    height: 28px;
    border-radius: 8px;
  }
  .user-metrics :deep(.db-metric-icon svg) {
    width: 17px;
    height: 17px;
  }
  .user-metrics :deep(.db-metric-number > span) {
    font-size: 27px;
  }
  .user-metrics :deep(.db-metric-number) {
    flex-wrap: wrap;
    gap: 2px 5px;
  }
  .user-metrics :deep(.db-metric-bottom) {
    font-size: 10px;
  }
  .user-grid {
    grid-template-columns: minmax(0, 1fr);
    grid-template-areas: none;
  }
  .user-grid > * {
    grid-area: auto;
    grid-column: 1;
  }
  .user-grid :deep(.db-panel) {
    padding: 18px 16px 12px;
  }
  .user-grid :deep(.db-panel-heading h2) {
    font-size: 15px;
  }
  .user-grid :deep(.db-panel-caption) {
    font-size: 11px;
  }
  .user-business-summary {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .user-chart-summary > .user-summary-note {
    display: none;
  }
}
</style>
