<template>
  <div class="db-toolbar">
    <div class="db-range-control" role="group" aria-label="统计时间范围">
      <button
        v-for="range in ranges"
        :key="range"
        type="button"
        :class="{ active: modelValue === range }"
        :aria-pressed="modelValue === range"
        @click="$emit('update:modelValue', range)"
        >近 {{ range }} 天</button
      >
    </div>
    <button
      class="db-refresh"
      type="button"
      :disabled="loading"
      aria-label="刷新仪表盘"
      title="刷新仪表盘"
      @click="$emit('refresh')"
      ><DashboardIcon name="refresh" :class="{ spinning: loading }"
    /></button>
  </div>
</template>

<script setup lang="ts">
import type { DashboardDays } from "@/api/dashboard";
import DashboardIcon from "./DashboardIcon.vue";
defineProps<{ modelValue: DashboardDays; loading?: boolean }>();
defineEmits<{ "update:modelValue": [value: DashboardDays]; refresh: [] }>();
const ranges: DashboardDays[] = [7, 30, 90];
</script>
