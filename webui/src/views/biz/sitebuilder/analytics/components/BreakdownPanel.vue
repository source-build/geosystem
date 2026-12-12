<template>
  <section class="breakdown-panel" :aria-busy="state.loading">
    <header class="panel-head">
      <div
        ><h2>{{ page ? "热门页面" : "访问分布" }} <span>Top 20</span></h2
        ><p>{{
          page ? "按页面浏览量排序" : "各维度独立统计，按浏览量排序"
        }}</p></div
      >
      <el-select
        v-if="!page"
        :model-value="dimension"
        class="dimension-select"
        aria-label="统计分布维度"
        @update:model-value="emit('update:dimension', $event)"
      >
        <el-option
          v-for="item in distributionDimensions"
          :key="item.value"
          :label="item.label"
          :value="item.value"
        />
      </el-select>
    </header>
    <el-skeleton
      v-if="state.loading"
      :rows="6"
      animated
      class="panel-skeleton"
    />
    <div v-else-if="state.error" class="panel-error" role="alert"
      ><span>{{ state.error }}</span
      ><el-button link type="primary" @click="emit('retry')"
        >重新加载</el-button
      ></div
    >
    <el-empty
      v-else-if="!state.data?.rows.length"
      description="当前范围暂无访问数据"
      :image-size="64"
    />
    <div v-else class="table-scroll">
      <el-table
        :data="state.data.rows"
        max-height="420"
        class="breakdown-table"
      >
        <el-table-column type="index" label="#" width="42" />
        <el-table-column
          :label="page ? '页面路径' : selectedLabel"
          min-width="170"
        >
          <template #default="{ row }">
            <div class="value-cell" :title="row.value || '未设置'">
              <span class="value-text">{{
                dimensionLabel(page ? "page" : dimension, row.value)
              }}</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="PV" width="88" align="right"
          ><template #default="{ row }">{{
            formatCount(row.pv)
          }}</template></el-table-column
        >
        <el-table-column label="UV" width="88" align="right"
          ><template #default="{ row }">{{
            formatCount(row.uv)
          }}</template></el-table-column
        >
      </el-table>
      <p class="rank-hint">各行 UV 独立去重，不可直接相加。</p>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from "vue";
import type {
  AnalyticsBreakdown,
  AnalyticsDimension,
} from "@/api/biz/siteAnalytics";
import type { AnalyticsResource } from "../composables/useSiteAnalytics";
import { dimensionLabel, distributionDimensions, formatCount } from "../format";

const props = defineProps<{
  state: AnalyticsResource<AnalyticsBreakdown>;
  page?: boolean;
  dimension: Exclude<AnalyticsDimension, "page">;
}>();
const emit = defineEmits<{
  (event: "retry"): void;
  (event: "update:dimension", value: Exclude<AnalyticsDimension, "page">): void;
}>();
const selectedLabel = computed(
  () =>
    distributionDimensions.find((item) => item.value === props.dimension)
      ?.label || "维度值",
);
</script>

<style scoped lang="scss">
.breakdown-panel {
  min-width: 0;
  padding: 16px 20px;
  border-radius: 14px;
  background: var(--el-bg-color);
}
.panel-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 18px;
}
h2 {
  margin: 0;
  color: var(--el-text-color-primary);
  font-size: 15px;
  font-weight: 650;
  span {
    margin-left: 6px;
    color: var(--el-text-color-placeholder);
    font-size: 12px;
    font-weight: 400;
  }
}
p {
  margin: 6px 0 0;
  color: var(--el-text-color-secondary);
  font-size: 12px;
  line-height: 1.6;
}
.dimension-select {
  width: 130px;
}
.panel-skeleton {
  padding: 12px 0;
}
.panel-error {
  display: flex;
  min-height: 180px;
  align-items: center;
  justify-content: center;
  flex-direction: column;
  gap: 12px;
  color: var(--el-color-danger);
  font-size: 13px;
  overflow-wrap: anywhere;
}
.table-scroll {
  max-width: 100%;
  overflow-x: auto;
}
.breakdown-table {
  width: 100%;
  --el-table-header-bg-color: transparent;
  --el-table-border-color: transparent;
}
.value-cell {
  min-width: 0;
  padding: 4px 0;
}
.value-text {
  display: block;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.rank-hint {
  margin-top: 12px;
  color: var(--el-text-color-placeholder);
  font-size: 11px;
}
</style>
