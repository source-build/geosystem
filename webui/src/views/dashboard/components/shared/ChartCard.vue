<template>
  <section class="db-panel" :aria-busy="loading">
    <header class="db-panel-head">
      <div class="db-panel-heading"
        ><span class="db-panel-mark" /><h2>{{ title }}</h2
        ><span v-if="badge" class="db-panel-badge">{{ badge }}</span></div
      >
      <span v-if="caption" class="db-panel-caption">{{ caption }}</span>
      <span v-if="loading && persistent" class="db-panel-loading" role="status"
        >正在加载数据</span
      >
      <slot name="action" />
    </header>
    <div
      v-if="loading && !persistent"
      class="db-chart-skeleton"
      :style="{ minHeight: `${height}px` }"
      role="status"
      aria-label="正在加载统计数据"
    >
      <span /><span /><span />
    </div>
    <div
      v-else-if="!loading && error && !partial"
      class="db-panel-error"
      :style="{ minHeight: `${height}px` }"
      role="status"
    >
      <span class="db-error-symbol">!</span><p>{{ error }}</p
      ><button type="button" @click="$emit('retry')">重新加载</button>
    </div>
    <template v-else>
      <div v-if="!loading && error" class="db-inline-warning" role="status"
        >{{ error }}，以下仅展示已加载业务
        <button type="button" @click="$emit('retry')">重试</button></div
      >
      <slot />
    </template>
  </section>
</template>

<script setup lang="ts">
withDefaults(
  defineProps<{
    title: string;
    caption?: string;
    badge?: string;
    loading?: boolean;
    error?: string;
    partial?: boolean;
    persistent?: boolean;
    height?: number;
  }>(),
  { height: 280 },
);
defineEmits<{ retry: [] }>();
</script>

<style scoped>
.db-panel-loading {
  margin-left: auto;
  color: var(--db-muted);
  font-size: 11px;
  white-space: nowrap;
}
</style>
