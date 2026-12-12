<template>
  <div class="visibility-panel">
    <header class="visibility-head">
      <div class="visibility-head-heading"><h3>品牌可见度</h3></div>
      <span class="visibility-head-caption">GEO 核心指标 · 已完成诊断报告</span>
      <span v-if="loading" class="visibility-head-loading" role="status"
        >正在加载数据</span
      >
      <span
        v-else-if="unavailable"
        class="visibility-head-unavailable"
        role="status"
        >诊断洞察暂不可用</span
      >
    </header>
    <div class="visibility-grid">
      <div class="visibility-tile">
        <span class="visibility-tile-icon"><DashboardIcon name="trend" /></span>
        <span class="visibility-label">平均提及率</span>
        <strong v-if="hasData"
          ><DashboardNumber
            :value="insight?.mention_rate"
            :decimals="1"
            separator=""
          /><small>%</small></strong
        >
        <strong v-else>—</strong>
        <span class="visibility-note"
          >被提及 {{ formatNumber(insight?.mention_count) }} /
          {{ formatNumber(insight?.total_answers) }} 个回答</span
        >
      </div>
      <div class="visibility-tile">
        <span class="visibility-tile-icon"
          ><DashboardIcon name="diagnosis"
        /></span>
        <span class="visibility-label">诊断品牌</span>
        <strong
          ><DashboardNumber :value="insight?.brand_count" separator="" /><small
            >个</small
          ></strong
        >
        <span class="visibility-note"
          >{{ rangeLabel }}完成报告
          {{ formatNumber(insight?.report_count) }} 份</span
        >
      </div>
      <div class="visibility-tile">
        <span class="visibility-tile-icon"
          ><DashboardIcon name="activity"
        /></span>
        <span class="visibility-label">平均排位</span>
        <strong v-if="hasPosition"
          ><DashboardNumber
            :value="insight?.avg_position"
            :decimals="1"
            separator=""
          /><small>位</small></strong
        >
        <strong v-else>—</strong>
        <span class="visibility-note"
          >第一 {{ formatNumber(insight?.first_count) }} 次 · 前三
          {{ formatNumber(insight?.top3_count) }} 次</span
        >
      </div>
      <div class="visibility-tile">
        <span v-if="hasData" class="context-mini-donut" aria-hidden="true">
          <svg
            viewBox="0 0 120 120"
            role="img"
            :aria-label="`语境分布：${contextParts
              .filter((part) => part.value > 0)
              .map((part) => `${part.label} ${formatNumber(part.value)} 次`)
              .join('，')}`"
          >
            <g transform="rotate(-90 60 60)">
              <circle
                class="context-seg context-seg--track"
                cx="60"
                cy="60"
                r="42"
              />
              <circle
                v-for="part in donutParts"
                :key="part.key"
                class="context-seg"
                :class="`context-seg--${part.key}`"
                cx="60"
                cy="60"
                r="42"
                :stroke-dasharray="`${part.length} ${circumference - part.length}`"
                :stroke-dashoffset="-part.offset"
              />
            </g>
          </svg>
        </span>
        <span v-else class="visibility-tile-icon"
          ><DashboardIcon name="tasks"
        /></span>
        <span class="visibility-label">语境分布</span>
        <strong v-if="hasData"
          ><DashboardNumber
            :value="insight?.mention_count"
            separator=""
          /><small>次被提及</small></strong
        >
        <strong v-else>—</strong>
        <div v-if="hasData" class="context-mini-chips">
          <span
            v-for="part in contextParts"
            :key="part.key"
            :class="`visibility-context-item visibility-context-item--${part.key}`"
            ><i />{{ part.short }} {{ formatNumber(part.value) }}</span
          >
        </div>
        <span v-else class="visibility-note">暂无语境数据</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from "vue";
import type { DiagnosisInsight } from "@/api/dashboard";
import { formatNumber, numeric } from "../composables/useDashboard";
import DashboardIcon from "./DashboardIcon.vue";
import DashboardNumber from "./DashboardNumber.vue";

const props = defineProps<{
  insight?: DiagnosisInsight;
  loading?: boolean;
  unavailable?: boolean;
  rangeLabel?: string;
}>();
const hasData = computed(
  () =>
    !props.loading &&
    !!props.insight &&
    numeric(props.insight.total_answers) > 0,
);
const hasPosition = computed(
  () =>
    !props.loading &&
    !!props.insight &&
    numeric(props.insight.avg_position) > 0,
);
const contextParts = computed(() => {
  const context = props.insight?.context;
  return [
    {
      key: "focus",
      label: "重点推荐",
      short: "重点",
      value: numeric(context?.focus),
    },
    {
      key: "normal",
      label: "一般推荐",
      short: "一般",
      value: numeric(context?.normal),
    },
    {
      key: "brief",
      label: "顺带提及",
      short: "顺带",
      value: numeric(context?.brief),
    },
    {
      key: "negative",
      label: "负面评价",
      short: "负面",
      value: numeric(context?.negative),
    },
    {
      key: "not",
      label: "未提及",
      short: "未提及",
      value: numeric(context?.not_mentioned),
    },
  ];
});
const circumference = 2 * Math.PI * 42;
const donutParts = computed(() => {
  const total = contextParts.value.reduce((sum, part) => sum + part.value, 0);
  if (!total) return [];
  let offset = 0;
  return contextParts.value.map((part) => {
    const length = (part.value / total) * circumference;
    const segment = { ...part, length, offset };
    offset += length;
    return segment;
  });
});
</script>

<style scoped lang="scss">
.visibility-panel {
  min-width: 0;
}
.visibility-head {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px 12px;
  min-height: 26px;
  margin-bottom: 14px;
}
.visibility-head-heading {
  display: flex;
  align-items: center;
}
.visibility-head-heading::before {
  content: "";
  width: 6px;
  height: 6px;
  border-radius: 2px;
  background: var(--db-red);
  box-shadow: 0 0 0 4px color-mix(in srgb, var(--db-red) 8%, transparent);
  margin-right: 9px;
  flex-shrink: 0;
}
.visibility-head-heading h3 {
  font-size: 16px;
  font-weight: 600;
  color: var(--db-text);
}
.visibility-head-caption {
  color: var(--db-muted);
  font-size: 12px;
}
.visibility-head-loading,
.visibility-head-unavailable {
  margin-left: auto;
  color: var(--db-muted);
  font-size: 11px;
  white-space: nowrap;
}
.visibility-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 0 22px;
}
.visibility-tile {
  --tile-accent: var(--db-red);
  --tile-start: #ff7188;
  position: relative;
  display: flex;
  flex-direction: column;
  gap: 8px;
  min-width: 0;
}
.visibility-tile::after {
  content: "";
  position: absolute;
  width: 92px;
  height: 92px;
  right: -26px;
  top: -26px;
  border-radius: 50%;
  background: radial-gradient(
    circle,
    color-mix(in srgb, var(--tile-accent) 11%, transparent) 0%,
    transparent 68%
  );
  pointer-events: none;
}
.visibility-tile:nth-child(4)::after {
  display: none;
}
.visibility-tile + .visibility-tile {
  border-left: 1px solid var(--db-grid);
  padding-left: 22px;
}
.visibility-tile:nth-child(2) {
  --tile-accent: var(--db-blue);
  --tile-start: #5493ff;
}
.visibility-tile:nth-child(3) {
  --tile-accent: var(--db-violet);
  --tile-start: #a077ff;
}
.visibility-tile:nth-child(4) {
  --tile-accent: var(--db-teal);
  --tile-start: #63e6b0;
}
.visibility-tile-icon {
  position: absolute;
  top: 0;
  right: 0;
  display: grid;
  place-items: center;
  width: 40px;
  height: 40px;
  border-radius: 12px;
  color: #fff;
  background: linear-gradient(140deg, var(--tile-start), var(--tile-accent));
  box-shadow:
    0 5px 12px color-mix(in srgb, var(--tile-accent) 20%, transparent),
    inset 0 1px 0 rgb(255 255 255 / 22%);
}
.visibility-tile-icon svg {
  width: 21px;
  height: 21px;
}
.visibility-label {
  color: var(--db-muted);
  font-size: 13px;
  padding-right: 46px;
  min-height: 21px;
}
.visibility-tile > strong {
  display: flex;
  align-items: baseline;
  gap: 6px;
  color: var(--db-text);
  font-size: clamp(24px, 1.8vw, 29px);
  line-height: 1.2;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  letter-spacing: -0.4px;
}
.visibility-tile > strong small {
  color: var(--db-muted);
  font-size: 11px;
  font-weight: 400;
  letter-spacing: 0;
}
.visibility-note {
  color: var(--db-muted);
  font-size: 10px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.context-mini-donut {
  position: absolute;
  top: 0;
  right: 0;
  width: 42px;
  height: 42px;
}
.context-mini-donut svg {
  width: 100%;
  height: 100%;
}
.context-seg {
  fill: none;
  stroke-width: 17;
  transition:
    stroke-dasharray 0.8s cubic-bezier(0.25, 0.8, 0.35, 1),
    stroke-dashoffset 0.8s cubic-bezier(0.25, 0.8, 0.35, 1);
}
.context-seg--track {
  stroke: var(--db-soft);
  stroke-dasharray: none;
}
.context-seg--focus {
  stroke: var(--db-red);
}
.context-seg--normal {
  stroke: var(--db-blue);
}
.context-seg--brief {
  stroke: var(--db-violet);
}
.context-seg--negative {
  stroke: var(--db-orange);
}
.context-seg--not {
  stroke: color-mix(in srgb, var(--db-muted) 30%, var(--db-surface));
}
.context-mini-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 3px 9px;
  min-width: 0;
}
.visibility-context-item {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  color: var(--db-muted);
  font-size: 10px;
  white-space: nowrap;
  font-variant-numeric: tabular-nums;
}
.visibility-context-item i {
  width: 5px;
  height: 5px;
  border-radius: 50%;
  flex-shrink: 0;
}
.visibility-context-item--focus i {
  background: var(--db-red);
}
.visibility-context-item--normal i {
  background: var(--db-blue);
}
.visibility-context-item--brief i {
  background: var(--db-violet);
}
.visibility-context-item--negative i {
  background: var(--db-orange);
}
.visibility-context-item--not i {
  background: color-mix(in srgb, var(--db-muted) 30%, var(--db-surface));
}
@media (max-width: 1199px) {
  .visibility-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 16px 22px;
  }
  .visibility-tile + .visibility-tile {
    border-left: 0;
    padding-left: 0;
  }
  .visibility-tile:nth-child(even) {
    border-left: 1px solid var(--db-grid);
    padding-left: 22px;
  }
}
@media (max-width: 767px) {
  .visibility-grid {
    grid-template-columns: minmax(0, 1fr);
    gap: 16px;
  }
  .visibility-tile:nth-child(even) {
    border-left: 0;
    padding-left: 0;
  }
  .visibility-tile + .visibility-tile {
    border-top: 1px solid var(--db-grid);
    padding-top: 14px;
  }
  .visibility-note {
    white-space: normal;
  }
}
@media (prefers-reduced-motion: reduce) {
  .context-seg {
    transition: none;
  }
}
</style>
