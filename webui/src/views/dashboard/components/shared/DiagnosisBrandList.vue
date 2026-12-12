<template>
  <div class="brand-list" :aria-busy="loading">
    <div v-if="loading && !rows.length" class="brand-list-pending" role="status"
      >正在汇总品牌明细</div
    >
    <div v-else-if="rows.length" class="brand-list-body">
      <div class="brand-list-columns">
        <span>品牌</span><span>提及率</span><span>被提及</span
        ><span>平均排位</span><span>第一</span><span>前三</span
        ><span>报告</span>
      </div>
      <ul>
        <li v-for="(row, index) in rows" :key="row.brand" class="brand-row">
          <span class="brand-row-name" :title="row.brand">
            <i class="brand-row-medal" :class="{ 'is-top': index === 0 }">{{
              index + 1
            }}</i>
            <em>{{ row.brand || "未命名品牌" }}</em>
          </span>
          <span class="brand-row-rate">
            <i class="brand-row-track" aria-hidden="true"
              ><b
                :class="`rate-level-${level(row.rate)}`"
                :style="{
                  width: `${Math.max(numeric(row.rate) > 0 ? 2 : 0, numeric(row.rate))}%`,
                }"
            /></i>
            <strong>{{ formatNumber(row.rate, 1) }}%</strong>
          </span>
          <span class="brand-row-mentions"
            >{{ formatNumber(row.mentions) }} 次</span
          >
          <span class="brand-row-position">{{
            numeric(row.avg_position) > 0
              ? `${formatNumber(row.avg_position, 1)} 位`
              : "—"
          }}</span>
          <span
            class="brand-row-first"
            :class="{ 'is-zero': numeric(row.first_count) === 0 }"
            >{{ formatNumber(row.first_count) }}</span
          >
          <span
            class="brand-row-top3"
            :class="{ 'is-zero': numeric(row.top3_count) === 0 }"
            >{{ formatNumber(row.top3_count) }}</span
          >
          <span class="brand-row-reports"
            >{{ formatNumber(row.reports) }} 份</span
          >
        </li>
      </ul>
    </div>
    <div v-else class="brand-list-empty" role="status">
      <span><DashboardIcon name="diagnosis" /></span>
      <p>所选期间暂无品牌诊断报告</p>
      <small>完成品牌诊断后，这里按品牌展示提及率明细</small>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { DiagnosisInsight, Numeric } from "@/api/dashboard";
import { formatNumber, numeric } from "../composables/useDashboard";
import DashboardIcon from "./DashboardIcon.vue";

defineProps<{ rows: DiagnosisInsight["brands"]; loading?: boolean }>();
const level = (value: Numeric) =>
  numeric(value) >= 60
    ? 3
    : numeric(value) >= 30
      ? 2
      : numeric(value) > 0
        ? 1
        : 0;
</script>

<style scoped lang="scss">
.brand-list {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-height: 0;
  min-width: 0;
}
.brand-list-body {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-height: 0;
}
.brand-list-columns {
  display: grid;
  grid-template-columns:
    minmax(0, 1.5fr) minmax(0, 1.6fr)
    64px 62px 44px 44px 56px;
  gap: 6px;
  padding: 0 2px 8px;
  color: var(--db-muted);
  font-size: 10px;
}
.brand-list-columns > span:nth-child(n + 3) {
  text-align: right;
}
.brand-list-body ul {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-height: 0;
  list-style: none;
  margin: 0;
  padding: 0 2px 2px;
  overflow-y: auto;
  overscroll-behavior: contain;
  scrollbar-width: thin;
  scrollbar-color: color-mix(in srgb, var(--db-muted) 20%, transparent)
    transparent;
}
.brand-row {
  display: grid;
  grid-template-columns:
    minmax(0, 1.5fr) minmax(0, 1.6fr)
    64px 62px 44px 44px 56px;
  align-items: center;
  gap: 6px;
  padding: 9px 0;
}
.brand-row + .brand-row {
  border-top: 1px solid var(--db-grid);
}
.brand-row-name {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}
.brand-row-medal {
  display: grid;
  place-items: center;
  width: 19px;
  height: 19px;
  flex-shrink: 0;
  border-radius: 6px;
  color: var(--db-muted);
  background: var(--db-soft);
  font-size: 10px;
  font-style: normal;
  font-weight: 500;
  font-variant-numeric: tabular-nums;
}
.brand-row-medal.is-top {
  color: #b77915;
  background: linear-gradient(
    140deg,
    color-mix(in srgb, #f5bd54 25%, var(--db-surface)),
    color-mix(in srgb, #f5bd54 8%, var(--db-surface))
  );
}
.brand-row-name em {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--db-text);
  font-size: 12px;
  font-style: normal;
  font-weight: 500;
}
.brand-row-rate {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}
.brand-row-track {
  position: relative;
  flex: 1;
  height: 6px;
  border-radius: 6px;
  background: var(--db-soft);
  overflow: hidden;
}
.brand-row-track b {
  display: block;
  height: 100%;
  border-radius: inherit;
  transition: width 0.8s cubic-bezier(0.25, 0.8, 0.35, 1);
}
.rate-level-0 {
  background: #cdd6e4;
}
.rate-level-1 {
  background: linear-gradient(
    90deg,
    color-mix(in srgb, #f59e0b 45%, var(--db-surface)),
    #f59e0b
  );
}
.rate-level-2 {
  background: linear-gradient(
    90deg,
    color-mix(in srgb, #2f7bff 45%, var(--db-surface)),
    #2f7bff
  );
}
.rate-level-3 {
  background: linear-gradient(
    90deg,
    color-mix(in srgb, #0ecb8f 45%, var(--db-surface)),
    #0ecb8f
  );
}
.brand-row-rate strong {
  flex-shrink: 0;
  width: 52px;
  text-align: right;
  color: var(--db-text);
  font-size: 12px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}
.brand-row-mentions,
.brand-row-position,
.brand-row-first,
.brand-row-top3,
.brand-row-reports {
  text-align: right;
  color: var(--db-text);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}
.brand-row-first.is-zero,
.brand-row-top3.is-zero,
.brand-row-reports {
  color: var(--db-muted);
}
.brand-list-pending,
.brand-list-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 8px;
  flex: 1;
  min-height: 240px;
  color: var(--db-muted);
  font-size: 12px;
  text-align: center;
}
.brand-list-empty > span {
  display: grid;
  place-items: center;
  width: 54px;
  height: 54px;
  border-radius: 18px;
  color: var(--db-red);
  background: color-mix(in srgb, var(--db-red) 6%, var(--db-surface));
}
.brand-list-empty svg {
  width: 25px;
  height: 25px;
}
.brand-list-empty small {
  font-size: 10px;
}
@media (max-width: 767px) {
  .brand-list-columns,
  .brand-row {
    grid-template-columns: minmax(0, 1.4fr) minmax(0, 1.5fr) 56px 56px;
  }
  .brand-list-columns > span:nth-child(5),
  .brand-list-columns > span:nth-child(6),
  .brand-row-first,
  .brand-row-top3 {
    display: none;
  }
}
@media (prefers-reduced-motion: reduce) {
  .brand-row-track b {
    transition: none;
  }
}
</style>
