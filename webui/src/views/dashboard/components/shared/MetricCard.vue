<template>
  <article
    class="db-metric"
    :class="[`db-metric--${tone}`, { 'is-loading': loading }]"
    :aria-busy="loading"
  >
    <div class="db-metric-top">
      <span class="db-metric-label">{{ label }}</span>
      <span class="db-metric-icon"><DashboardIcon :name="icon" /></span>
    </div>
    <div class="db-metric-number">
      <span
        v-if="!loading && error && value == null"
        class="db-metric-unavailable"
        >暂不可用</span
      >
      <span v-else
        ><DashboardNumber
          :value="value"
          :decimals="digits"
          :separator="separator"
      /></span>
      <small v-if="unit && (loading || value != null)">{{ unit }}</small>
    </div>
    <div class="db-metric-bottom">
      <span class="db-period-dot" />
      <span>{{
        loading
          ? "正在加载"
          : error
            ? value != null
              ? "更新失败 · 保留上次数据"
              : "暂不可用"
            : caption
      }}</span>
      <el-tooltip v-if="error" :content="error" placement="top"
        ><span class="db-metric-help" tabindex="0" aria-label="查看加载错误"
          >!</span
        ></el-tooltip
      >
    </div>
  </article>
</template>

<script setup lang="ts">
import type { Numeric } from "@/api/dashboard";
import DashboardNumber from "./DashboardNumber.vue";
import DashboardIcon from "./DashboardIcon.vue";
withDefaults(
  defineProps<{
    label: string;
    value?: Numeric | null;
    unit?: string;
    icon?: string;
    tone?: "blue" | "red" | "orange" | "teal" | "violet";
    caption?: string;
    loading?: boolean;
    error?: string;
    digits?: number;
    separator?: string;
  }>(),
  { icon: "tasks", tone: "blue", caption: "当前", digits: 0, separator: "," },
);
</script>

<style scoped lang="scss">
.db-metric-number .db-metric-unavailable {
  font-size: 18px;
  font-weight: 500;
  letter-spacing: 0;
  color: var(--db-muted);
}
</style>
