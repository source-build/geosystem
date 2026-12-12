<template>
  <div class="account-panel" :aria-busy="loading">
    <header class="account-head">
      <div class="account-head-heading"><h3>算力账户</h3></div>
      <span class="account-head-caption">当前余额 · 期间净消耗</span>
      <span v-if="loading" class="account-head-loading" role="status"
        >正在加载数据</span
      >
    </header>
    <div
      v-if="!loading && error && !metrics"
      class="account-error"
      role="status"
    >
      <span class="account-error-symbol">!</span>
      <p>{{ error }}</p>
      <button type="button" @click="$emit('retry')">重新加载</button>
    </div>
    <template v-else>
      <div v-if="!loading && error" class="account-warning" role="status"
        >{{ error }}，以下为上次数据
        <button type="button" @click="$emit('retry')">重试</button></div
      >
      <div class="account-grid">
        <div class="account-tile">
          <span class="account-tile-icon"><DashboardIcon name="wallet" /></span>
          <span class="account-label">可用算力</span>
          <strong
            ><DashboardNumber :value="metrics?.balance" separator="" /><small
              >算力</small
            ></strong
          >
          <span class="account-note">当前租户账户 · 可用于业务预扣</span>
        </div>
        <div class="account-tile">
          <span class="account-tile-icon"><DashboardIcon name="freeze" /></span>
          <span class="account-label">冻结算力</span>
          <strong
            ><DashboardNumber
              :value="metrics?.frozen_balance"
              separator=""
            /><small>算力</small></strong
          >
          <div class="account-note-row">
            <span class="account-note">执行中任务预扣 · 非最终消费</span>
            <span class="account-hold">
              <span class="account-hold-bar"
                ><span :style="{ width: `${holdWidth}%` }"
              /></span>
              {{ loading ? "—" : `预扣占比 ${holdPercent}%` }}
            </span>
          </div>
        </div>
        <div class="account-tile">
          <span class="account-tile-icon"><DashboardIcon name="tenant" /></span>
          <span class="account-label">租户账户净消耗</span>
          <strong
            ><DashboardNumber :value="metrics?.consumed" separator="" /><small
              >算力</small
            ></strong
          >
          <span class="account-note">{{ rangeLabel }} · 扣费减退款</span>
        </div>
        <div class="account-tile">
          <span class="account-tile-icon"><DashboardIcon name="users" /></span>
          <span class="account-label">租户用户净消耗</span>
          <strong
            ><DashboardNumber
              :value="metrics?.customer_consumed"
              separator=""
            /><small>算力</small></strong
          >
          <span class="account-note"
            >{{ rangeLabel }} · 个人账户 · 独立结算</span
          >
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed } from "vue";
import type { AccountOverview } from "@/api/dashboard";
import { numeric } from "../composables/useDashboard";
import DashboardIcon from "../shared/DashboardIcon.vue";
import DashboardNumber from "../shared/DashboardNumber.vue";

const props = defineProps<{
  metrics?: AccountOverview["metrics"];
  loading?: boolean;
  error?: string;
  rangeLabel?: string;
}>();
defineEmits<{ retry: [] }>();
const holdPercent = computed(() => {
  const balance = Math.max(0, numeric(props.metrics?.balance));
  const frozen = Math.max(0, numeric(props.metrics?.frozen_balance));
  const total = balance + frozen;
  if (!total || frozen <= 0) return 0;
  const percent = (frozen / total) * 100;
  return percent < 1 ? Number(percent.toFixed(2)) : Math.round(percent);
});
const holdWidth = computed(() =>
  numeric(props.metrics?.frozen_balance) > 0
    ? Math.max(2, holdPercent.value)
    : 0,
);
</script>

<style scoped lang="scss">
.account-panel {
  min-width: 0;
}
.account-head {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px 12px;
  min-height: 26px;
  margin-bottom: 14px;
}
.account-head-heading {
  display: flex;
  align-items: center;
}
.account-head-heading::before {
  content: "";
  width: 6px;
  height: 6px;
  border-radius: 2px;
  background: var(--db-blue);
  box-shadow: 0 0 0 4px color-mix(in srgb, var(--db-blue) 8%, transparent);
  margin-right: 9px;
  flex-shrink: 0;
}
.account-head-heading h3 {
  font-size: 16px;
  font-weight: 600;
  color: var(--db-text);
}
.account-head-caption {
  color: var(--db-muted);
  font-size: 12px;
}
.account-head-loading {
  margin-left: auto;
  color: var(--db-muted);
  font-size: 11px;
  white-space: nowrap;
}
.account-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 0 22px;
  align-items: stretch;
}
.account-tile {
  --tile-accent: var(--db-blue);
  --tile-start: #5493ff;
  position: relative;
  display: flex;
  flex-direction: column;
  gap: 8px;
  min-width: 0;
  padding: 2px 0 0;
}
.account-tile + .account-tile {
  border-left: 1px solid var(--db-grid);
  padding-left: 22px;
}
.account-tile::after {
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
.account-tile:nth-child(2) {
  --tile-accent: var(--db-orange);
  --tile-start: #ffd077;
}
.account-tile:nth-child(3) {
  --tile-accent: var(--db-red);
  --tile-start: #ff7188;
}
.account-tile:nth-child(4) {
  --tile-accent: var(--db-violet);
  --tile-start: #a077ff;
}
.account-tile-icon {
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
.account-tile-icon svg {
  width: 21px;
  height: 21px;
}
.account-label {
  color: var(--db-muted);
  font-size: 13px;
  padding-right: 46px;
  min-height: 21px;
}
.account-tile strong {
  display: flex;
  align-items: baseline;
  gap: 6px;
  color: var(--db-text);
  font-size: clamp(25px, 1.9vw, 30px);
  line-height: 1.2;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  letter-spacing: -0.4px;
  overflow-wrap: anywhere;
}
.account-tile strong small {
  color: var(--db-muted);
  font-size: 11px;
  font-weight: 400;
  letter-spacing: 0;
}
.account-note-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  min-width: 0;
}
.account-note {
  color: var(--db-muted);
  font-size: 10px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  min-width: 0;
}
.account-hold {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  color: var(--db-muted);
  font-size: 10px;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
  flex-shrink: 0;
}
.account-hold-bar {
  width: 48px;
  height: 4px;
  border-radius: 4px;
  background: var(--db-soft);
  overflow: hidden;
  flex-shrink: 0;
}
.account-hold-bar span {
  display: block;
  height: 100%;
  border-radius: inherit;
  background: linear-gradient(
    90deg,
    color-mix(in srgb, var(--db-orange) 55%, var(--db-surface)),
    var(--db-orange)
  );
  transition: width 0.8s cubic-bezier(0.25, 0.8, 0.35, 1);
}
.account-error {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 10px;
  min-height: 120px;
  text-align: center;
  color: var(--db-muted);
  font-size: 12px;
}
.account-error-symbol {
  display: grid;
  place-items: center;
  width: 36px;
  height: 36px;
  border-radius: 12px;
  background: var(--db-soft);
  font-size: 20px;
}
.account-error button {
  padding: 5px 14px;
  border: 0;
  border-radius: 7px;
  color: var(--db-blue);
  background: color-mix(in srgb, var(--db-blue) 8%, var(--db-surface));
  font-size: 11px;
}
.account-warning {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  margin-bottom: 10px;
  padding: 6px 9px;
  border-radius: 6px;
  color: var(--db-muted);
  font-size: 11px;
  background: var(--db-soft);
}
.account-warning button {
  padding: 2px 8px;
  border: 0;
  border-radius: 5px;
  color: var(--db-blue);
  background: var(--db-surface);
  font-size: 10px;
}
@media (max-width: 1199px) {
  .account-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 16px 22px;
  }
  .account-tile + .account-tile {
    border-left: 0;
    padding-left: 0;
  }
  .account-tile:nth-child(even) {
    border-left: 1px solid var(--db-grid);
    padding-left: 22px;
  }
}
@media (max-width: 767px) {
  .account-grid {
    grid-template-columns: minmax(0, 1fr);
    gap: 16px;
  }
  .account-tile:nth-child(even) {
    border-left: 0;
    padding-left: 0;
  }
  .account-tile + .account-tile {
    border-top: 1px solid var(--db-grid);
    padding-top: 14px;
  }
  .account-note {
    white-space: normal;
  }
}
@media (prefers-reduced-motion: reduce) {
  .account-hold-bar span {
    transition: none;
  }
}
</style>
