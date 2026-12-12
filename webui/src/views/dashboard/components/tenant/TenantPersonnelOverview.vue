<template>
  <div class="personnel-overview">
    <div v-if="loading" class="personnel-pending" role="status"
      >正在统计{{ groupLabel }}概况</div
    >
    <template v-else-if="current">
      <div class="personnel-head">
        <div class="personnel-total"
          ><strong><DashboardNumber :value="current.total" /></strong
          ><span>当前{{ groupLabel }} · 人</span></div
        >
        <div class="personnel-period">
          <div
            ><span>期间新增</span
            ><strong><DashboardNumber :value="current.new" /></strong
          ></div>
          <div
            ><span>期间登录</span
            ><strong><DashboardNumber :value="current.logged" /></strong
          ></div>
        </div>
      </div>
      <ul class="personnel-statuses">
        <li
          v-for="state in statuses"
          :key="state.key"
          :class="`personnel-status--${state.key}`"
        >
          <span
            ><i />{{ state.label
            }}<em v-if="state.value > 0">{{ ratio(state.value) }}%</em></span
          >
          <div class="personnel-track" aria-hidden="true"
            ><span :style="{ width: `${ratio(state.value)}%` }"
          /></div>
          <strong><DashboardNumber :value="state.value" /></strong>
        </li>
      </ul>
      <p class="personnel-note">状态为当前快照 · 新增与登录按所选期间统计</p>
    </template>
    <div v-else class="personnel-unavailable" role="status">
      <span><DashboardIcon name="users" /></span>
      <strong>{{ groupLabel }}概况暂不可用</strong>
      <small>重新编译并重启 user 服务后展示</small>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from "vue";
import type { PersonnelGroup } from "@/api/dashboard";
import { numeric } from "../composables/useDashboard";
import DashboardIcon from "../shared/DashboardIcon.vue";
import DashboardNumber from "../shared/DashboardNumber.vue";

const props = withDefaults(
  defineProps<{
    personnel?: { customers?: PersonnelGroup; members?: PersonnelGroup };
    loading?: boolean;
    group?: "customers" | "members";
  }>(),
  { group: "customers" },
);
const current = computed(() =>
  props.loading ? undefined : props.personnel?.[props.group],
);
const groupLabel = computed(() =>
  props.group === "customers" ? "租户用户" : "管理端人员",
);
const total = computed(() =>
  Math.max(0, ...[current.value?.total, 0].map((value) => numeric(value))),
);
const statuses = computed(() => [
  { key: "enabled", label: "启用", value: numeric(current.value?.enabled) },
  { key: "disabled", label: "禁用", value: numeric(current.value?.disabled) },
  { key: "locked", label: "锁定", value: numeric(current.value?.locked) },
  {
    key: "unbound",
    label: "未绑定部门",
    value: numeric(current.value?.unbound),
  },
]);
const ratio = (value: number) =>
  total.value > 0 ? Math.round((value / total.value) * 100) : 0;
</script>

<style scoped lang="scss">
.personnel-overview {
  display: flex;
  flex-direction: column;
  min-height: 200px;
  color: var(--db-text);
}
.personnel-pending {
  flex: 1;
  display: grid;
  place-items: center;
  min-height: 160px;
  color: var(--db-muted);
  font-size: 12px;
}
.personnel-head {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 12px;
}
.personnel-total strong {
  display: flex;
  align-items: baseline;
  gap: 4px;
  font-size: 26px;
  line-height: 1.2;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}
.personnel-total span {
  display: block;
  margin-top: 3px;
  color: var(--db-muted);
  font-size: 11px;
}
.personnel-period {
  display: flex;
  gap: 16px;
}
.personnel-period > div {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 3px;
}
.personnel-period span {
  color: var(--db-muted);
  font-size: 10px;
  white-space: nowrap;
}
.personnel-period strong {
  font-size: 15px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}
.personnel-statuses {
  display: flex;
  flex-direction: column;
  gap: 4px;
  list-style: none;
  margin: 12px 0 0;
  padding: 0;
}
.personnel-statuses li {
  --state-color: #14b88a;
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  align-items: center;
  gap: 4px 10px;
  padding: 3px 0;
}
.personnel-statuses span {
  display: flex;
  align-items: center;
  gap: 6px;
  color: var(--db-muted);
  font-size: 11px;
}
.personnel-statuses i {
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: var(--state-color);
  flex-shrink: 0;
}
.personnel-statuses em {
  margin-left: 2px;
  font-style: normal;
  font-size: 10px;
  font-variant-numeric: tabular-nums;
  opacity: 0.75;
}
.personnel-track {
  grid-column: 1 / -1;
  height: 3px;
  border-radius: 3px;
  background: var(--db-soft);
  overflow: hidden;
}
.personnel-track span {
  display: block;
  height: 100%;
  border-radius: inherit;
  background: var(--state-color);
  opacity: 0.8;
  transition: width 0.8s cubic-bezier(0.25, 0.8, 0.35, 1);
}
.personnel-statuses strong {
  font-size: 12px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}
.personnel-status--disabled {
  --state-color: #efa92a;
}
.personnel-status--locked {
  --state-color: #f55270;
}
.personnel-status--unbound {
  --state-color: #a7b3c8;
}
.personnel-note {
  display: none;
}
.personnel-unavailable {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 6px;
  min-height: 160px;
  text-align: center;
  color: var(--db-muted);
}
.personnel-unavailable > span {
  display: grid;
  place-items: center;
  width: 50px;
  height: 50px;
  border-radius: 16px;
  color: var(--db-blue);
  background: color-mix(in srgb, var(--db-blue) 6%, var(--db-surface));
}
.personnel-unavailable svg {
  width: 24px;
  height: 24px;
}
.personnel-unavailable strong {
  color: var(--db-text);
  font-size: 12px;
  font-weight: 500;
}
.personnel-unavailable small {
  font-size: 10px;
}
@media (prefers-reduced-motion: reduce) {
  .personnel-track span {
    transition: none;
  }
}
</style>
