<template>
  <div v-if="tasks.length" class="task-status-overview">
    <div class="status-overview-top">
      <div
        class="status-orbit"
        role="img"
        :aria-label="`期间任务 ${formatNumber(total)} 个，${segments.map((item) => `${item.label} ${formatNumber(item.value)} 个`).join('，')}`"
      >
        <svg viewBox="0 0 160 160" aria-hidden="true">
          <circle class="orbit-track" cx="80" cy="80" r="63" />
          <g transform="rotate(-90 80 80)">
            <circle
              v-for="segment in segments"
              :key="segment.key"
              cx="80"
              cy="80"
              r="63"
              :stroke="segment.color"
              :stroke-dasharray="`${segment.length} ${circumference - segment.length}`"
              :stroke-dashoffset="-segment.offset"
            >
              <title>
                {{ segment.label }}：{{ formatNumber(segment.value) }} 个，{{
                  percentage(segment.value, total)
                }}
              </title>
            </circle>
          </g>
        </svg>
        <div class="orbit-center"
          ><strong><DashboardNumber :value="total" /></strong
          ><span>期间任务</span></div
        >
      </div>
      <div class="status-numbers">
        <div
          v-for="segment in segments"
          :key="segment.key"
          class="status-number"
        >
          <span class="status-number-label"
            ><i :style="{ background: segment.color }" />{{
              segment.label
            }}</span
          >
          <strong><DashboardNumber :value="segment.value" /></strong
          ><small>{{ percentage(segment.value, total) }}</small>
        </div>
      </div>
    </div>
    <div class="business-progress">
      <div
        v-for="task in tasks"
        :key="task.key"
        class="business-progress-item"
        :class="`business-progress-item--${task.key}`"
      >
        <div class="business-progress-heading"
          ><span><i />{{ task.label }}</span
          ><small><DashboardNumber :value="task.total" /> 个任务</small></div
        >
        <div
          class="business-progress-track"
          role="img"
          :aria-label="`${task.label}：${definitions.map((state) => `${state.label} ${formatNumber(task.states[state.key])}`).join('，')}`"
        >
          <span
            v-for="state in definitions"
            :key="state.key"
            :style="{
              width: `${share(task.states[state.key], task.total)}%`,
              background: state.color,
              borderRightWidth:
                numeric(task.states[state.key]) > 0 ? '2px' : '0',
            }"
            :title="`${state.label} ${formatNumber(task.states[state.key])} 个`"
          />
        </div>
      </div>
    </div>
  </div>
  <div v-else class="status-empty"
    ><DashboardIcon name="tasks" /><span>所选期间暂无业务任务</span></div
  >
</template>

<script setup lang="ts">
import { computed } from "vue";
import DashboardNumber from "./DashboardNumber.vue";
import type { DashboardTask, Numeric } from "@/api/dashboard";
import { formatNumber, numeric } from "../composables/useDashboard";
import DashboardIcon from "./DashboardIcon.vue";

const props = defineProps<{ tasks: DashboardTask[] }>();
const definitions = [
  { key: "succeeded", label: "已完成", color: "var(--status-success)" },
  { key: "running", label: "进行中", color: "var(--status-running)" },
  { key: "failed", label: "失败", color: "var(--status-failed)" },
  { key: "cancelled", label: "已取消", color: "var(--status-cancelled)" },
] as const;
const circumference = Math.PI * 126;
const total = computed(() =>
  props.tasks.reduce((sum, task) => sum + Math.max(0, numeric(task.total)), 0),
);
const share = (value: Numeric, sum: Numeric) =>
  numeric(sum) > 0
    ? Math.max(0, Math.min(100, (numeric(value) / numeric(sum)) * 100))
    : 0;
const percentage = (value: Numeric, sum: Numeric) =>
  numeric(sum) > 0 ? `${Number(share(value, sum).toFixed(1))}%` : "—";
const segments = computed(() => {
  let offset = 0;
  return definitions.map((state) => {
    const value = props.tasks.reduce(
      (sum, task) => sum + Math.max(0, numeric(task.states[state.key])),
      0,
    );
    const arc = (share(value, total.value) / 100) * circumference;
    const segment = {
      ...state,
      value,
      offset,
      length: Math.max(0, arc - (arc > 4 && value < total.value ? 3 : 0)),
    };
    offset += arc;
    return segment;
  });
});
</script>

<style scoped lang="scss">
.task-status-overview {
  --status-success: #14b88a;
  --status-running: #efa92a;
  --status-failed: #f55270;
  --status-cancelled: #a7b3c8;
  padding: 4px 0 3px;
}
.status-overview-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 18px;
  padding: 0 0 18px;
}
.status-orbit {
  position: relative;
  flex: 0 0 132px;
  width: 132px;
  height: 132px;
}
.status-orbit svg {
  width: 100%;
  height: 100%;
  overflow: visible;
}
.status-orbit circle {
  fill: none;
  stroke-width: 12;
  transition:
    stroke-dasharray 0.8s ease,
    stroke-dashoffset 0.8s ease;
}
.orbit-track {
  stroke: var(--db-soft);
}
.orbit-center {
  position: absolute;
  inset: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 3px;
  pointer-events: none;
}
.orbit-center strong {
  max-width: 94px;
  font-size: clamp(21px, 2vw, 29px);
  line-height: 1.15;
  font-weight: 650;
  font-variant-numeric: tabular-nums;
  overflow-wrap: anywhere;
  text-align: center;
  color: var(--db-text);
}
.orbit-center > span {
  color: var(--db-muted);
  font-size: 10px;
}
.status-numbers {
  flex: 1;
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px 12px;
  min-width: 0;
}
.status-number-label {
  display: flex;
  align-items: center;
  gap: 5px;
  color: var(--db-muted);
  font-size: 11px;
  white-space: nowrap;
}
.status-number-label i {
  display: block;
  width: 5px;
  height: 5px;
  border-radius: 50%;
  flex-shrink: 0;
}
.status-number strong {
  display: block;
  color: var(--db-text);
  font-size: 19px;
  font-weight: 600;
  line-height: 1.3;
  margin: 3px 0 1px;
  font-variant-numeric: tabular-nums;
  overflow-wrap: anywhere;
}
.status-number small {
  color: var(--db-muted);
  font-size: 10px;
}
.business-progress {
  display: grid;
  gap: 16px;
  padding: 5px 2px 0;
}
.business-progress-item {
  --business-accent: var(--db-blue);
}
.business-progress-item--ai_creation {
  --business-accent: var(--db-violet);
}
.business-progress-item--smart_publish {
  --business-accent: var(--db-red);
}
.business-progress-item--site_build {
  --business-accent: var(--db-orange);
}
.business-progress-heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 9px;
}
.business-progress-heading > span {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  font-size: 11px;
  color: var(--db-text);
}
.business-progress-heading i {
  width: 6px;
  height: 6px;
  flex-shrink: 0;
  border-radius: 2px;
  background: var(--business-accent);
  box-shadow: 0 0 0 3px
    color-mix(in srgb, var(--business-accent) 8%, transparent);
}
.business-progress-heading small {
  font-size: 10px;
  color: var(--db-muted);
  font-variant-numeric: tabular-nums;
}
.business-progress-track {
  display: flex;
  width: 100%;
  height: 6px;
  background: color-mix(in srgb, var(--db-muted) 8%, var(--db-surface));
  border-radius: 4px;
  overflow: hidden;
}
.business-progress-track > span {
  display: block;
  height: 100%;
  flex-shrink: 1;
  border-right: 0 solid var(--db-surface);
  transition: width 0.8s ease;
}
.status-empty {
  min-height: 300px;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-direction: column;
  gap: 12px;
  color: var(--db-muted);
  font-size: 12px;
}
.status-empty svg {
  width: 30px;
  height: 30px;
  opacity: 0.55;
}
@media (max-width: 1350px) and (min-width: 1200px) {
  .status-orbit {
    flex-basis: 108px;
    width: 108px;
    height: 108px;
  }
  .status-overview-top {
    gap: 12px;
  }
  .status-numbers {
    gap: 12px 8px;
  }
}
@media (prefers-reduced-motion: reduce) {
  .business-progress-track > span,
  .status-orbit circle {
    transition: none;
  }
}
</style>
