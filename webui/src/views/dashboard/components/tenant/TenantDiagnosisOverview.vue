<template>
  <div class="diagnosis-overview">
    <div class="diagnosis-hero">
      <div class="diagnosis-total"
        ><span>期间诊断任务</span
        ><strong
          ><DashboardNumber :value="task?.total" /><small>个</small></strong
        ></div
      >
      <div class="diagnosis-states">
        <span class="diagnosis-state--running"
          ><i /><em>进行中</em><DashboardNumber :value="task?.states.running"
        /></span>
        <span class="diagnosis-state--succeeded"
          ><i /><em>已完成</em><DashboardNumber :value="task?.states.succeeded"
        /></span>
        <span class="diagnosis-state--failed"
          ><i /><em>失败</em><DashboardNumber :value="task?.states.failed"
        /></span>
      </div>
    </div>
    <DashboardChart
      appearance="classic"
      :pending="loading"
      :spec="spec"
      :height="128"
      label="品牌诊断每日创建任务数"
    />
    <div v-if="recent.length" class="diagnosis-recent">
      <span class="diagnosis-recent-heading">最近诊断</span>
      <ul>
        <li v-for="item in recent" :key="`${item.kind}-${item.id}`">
          <span
            class="diagnosis-recent-name"
            :title="item.title || '未命名诊断'"
            >{{ item.title || "未命名诊断" }}</span
          >
          <span
            class="diagnosis-recent-status"
            :class="`is-${String(item.status)}`"
            >{{ statusLabel(item.status) }}</span
          >
          <time :datetime="item.created_at">{{
            formatTime(item.created_at)
          }}</time>
        </li>
      </ul>
    </div>
    <p v-else class="diagnosis-note">{{
      loading
        ? "正在汇总品牌诊断记录"
        : "所选期间暂无品牌诊断记录，从品牌诊断开始提升 AI 可见度"
    }}</p>
  </div>
</template>

<script setup lang="ts">
import type { ChartSpec, DashboardTask, RecentItem } from "@/api/dashboard";
import { statusLabel } from "../composables/useDashboard";
import dayjs from "dayjs";
import DashboardChart from "../shared/DashboardChart.vue";
import DashboardNumber from "../shared/DashboardNumber.vue";

defineProps<{
  task?: DashboardTask;
  spec: ChartSpec;
  recent: RecentItem[];
  loading?: boolean;
}>();
const formatTime = (value: string) => {
  if (!value) return "—";
  const date = dayjs(value);
  return date.isValid() ? date.format("MM-DD HH:mm") : value;
};
</script>

<style scoped lang="scss">
.diagnosis-overview {
  display: flex;
  flex-direction: column;
  min-height: 258px;
}
.diagnosis-hero {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
}
.diagnosis-total span {
  display: block;
  color: var(--db-muted);
  font-size: 11px;
}
.diagnosis-total strong {
  display: flex;
  align-items: baseline;
  gap: 5px;
  margin-top: 6px;
  color: var(--db-text);
  font-size: 30px;
  line-height: 1.2;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  overflow-wrap: anywhere;
}
.diagnosis-total strong small {
  font-size: 11px;
  color: var(--db-muted);
  font-weight: 400;
}
.diagnosis-states {
  display: flex;
  gap: 14px;
  padding-bottom: 3px;
}
.diagnosis-states > span {
  --state-color: #efa92a;
  display: inline-flex;
  align-items: baseline;
  gap: 5px;
}
.diagnosis-states i {
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: var(--state-color);
  align-self: center;
}
.diagnosis-states em {
  color: var(--db-muted);
  font-style: normal;
  font-size: 10px;
  white-space: nowrap;
}
.diagnosis-states > span > span {
  color: var(--db-text);
  font-size: 14px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}
.diagnosis-state--succeeded {
  --state-color: #14b88a;
}
.diagnosis-state--failed {
  --state-color: #f55270;
}
.diagnosis-recent {
  margin-top: 6px;
}
.diagnosis-recent-heading {
  display: block;
  color: var(--db-muted);
  font-size: 10px;
}
.diagnosis-recent ul {
  list-style: none;
  margin: 4px 0 0;
  padding: 0;
}
.diagnosis-recent li {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 7px 0;
  border-bottom: 1px solid var(--db-grid);
}
.diagnosis-recent li:last-child {
  border-bottom: 0;
}
.diagnosis-recent-name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--db-text);
  font-size: 11px;
}
.diagnosis-recent-status {
  --status-color: var(--db-muted);
  padding: 2px 7px;
  border-radius: 5px;
  color: var(--status-color);
  background: color-mix(in srgb, var(--status-color) 8%, var(--db-surface));
  font-size: 10px;
  white-space: nowrap;
}
.diagnosis-recent-status.is-succeeded {
  --status-color: #14b88a;
}
.diagnosis-recent-status.is-running {
  --status-color: #efa92a;
}
.diagnosis-recent-status.is-failed {
  --status-color: #f55270;
}
.diagnosis-recent time {
  color: var(--db-muted);
  font-size: 10px;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}
.diagnosis-note {
  margin: auto 0 0;
  padding-top: 16px;
  color: var(--db-muted);
  font-size: 11px;
  text-align: center;
  line-height: 1.6;
}
</style>
