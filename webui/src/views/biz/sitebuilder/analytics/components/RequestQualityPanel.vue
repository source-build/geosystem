<template>
  <section class="quality-workspace" :aria-busy="state.loading">
    <p class="quality-note"
      >sitehost 页面 GET 请求数不等于
      PV；耗时仅指服务端处理时间，不包含浏览器加载及 Nginx 自身故障。</p
    >
    <el-skeleton
      v-if="state.loading"
      class="quality-skeleton"
      :rows="8"
      animated
    />
    <div v-else-if="state.error" class="quality-error" role="alert"
      ><span>{{ state.error }}</span
      ><el-button type="primary" plain @click="emit('retry')"
        >重新加载</el-button
      ></div
    >
    <template v-else-if="state.data">
      <div class="quality-metrics">
        <article
          ><span>页面请求数</span
          ><strong>{{ formatCount(state.data.summary?.requests) }}</strong
          ><small>当前日期范围</small></article
        >
        <article
          ><span>未找到页面</span
          ><strong>{{ formatCount(state.data.summary?.not_found) }}</strong
          ><small>HTTP 404</small></article
        >
        <article
          ><span>服务端错误</span
          ><strong>{{ formatCount(state.data.summary?.server_errors) }}</strong
          ><small>HTTP 5xx</small></article
        >
        <article
          ><span>平均处理耗时</span
          ><strong class="duration">{{
            formatDuration(state.data.summary?.avg_duration_ms)
          }}</strong
          ><small>按请求数加权计算</small></article
        >
      </div>
      <section class="quality-table-panel">
        <header
          ><h2>页面请求质量 <span>Top 20</span></h2
          ><p
            >按请求次数排序 · 最大处理耗时
            {{ formatDuration(state.data.summary?.max_duration_ms) }}</p
          ></header
        >
        <el-empty
          v-if="!numeric(state.data.summary?.requests)"
          description="当前范围暂无页面请求记录"
          :image-size="72"
        />
        <div v-else class="table-scroll">
          <el-table
            :data="state.data.rows"
            class="quality-table"
            max-height="520"
          >
            <el-table-column
              label="页面路径"
              min-width="220"
              show-overflow-tooltip
              ><template #default="{ row }"
                ><span :title="row.path">{{
                  requestPathLabel(row.path)
                }}</span></template
              ></el-table-column
            >
            <el-table-column label="请求数" min-width="110" align="right"
              ><template #default="{ row }">{{
                formatCount(row.requests)
              }}</template></el-table-column
            >
            <el-table-column label="404" min-width="90" align="right"
              ><template #default="{ row }"
                ><span
                  :class="{ 'warning-count': numeric(row.not_found) > 0 }"
                  >{{ formatCount(row.not_found) }}</span
                ></template
              ></el-table-column
            >
            <el-table-column label="5xx" min-width="90" align="right"
              ><template #default="{ row }"
                ><span
                  :class="{ 'error-count': numeric(row.server_errors) > 0 }"
                  >{{ formatCount(row.server_errors) }}</span
                ></template
              ></el-table-column
            >
            <el-table-column label="平均处理耗时" min-width="140" align="right"
              ><template #default="{ row }">{{
                formatDuration(row.avg_duration_ms)
              }}</template></el-table-column
            >
            <el-table-column label="最大处理耗时" min-width="140" align="right"
              ><template #default="{ row }">{{
                formatDuration(row.max_duration_ms)
              }}</template></el-table-column
            >
          </el-table>
        </div>
      </section>
    </template>
  </section>
</template>

<script setup lang="ts">
import type { AnalyticsQuality } from "@/api/biz/siteAnalytics";
import type { AnalyticsResource } from "../composables/useSiteAnalytics";
import {
  formatCount,
  formatDuration,
  numeric,
  requestPathLabel,
} from "../format";
defineProps<{ state: AnalyticsResource<AnalyticsQuality> }>();
const emit = defineEmits<{ (event: "retry"): void }>();
</script>

<style scoped lang="scss">
.quality-workspace {
  display: flex;
  flex-direction: column;
  gap: 12px;
  min-width: 0;
}
.quality-note {
  color: var(--el-text-color-secondary);
}
.quality-metrics {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 24px;
  padding: 20px;
  border-radius: 14px;
  background: var(--el-bg-color);
}
.quality-metrics article {
  display: flex;
  flex-direction: column;
  gap: 10px;
  min-width: 0;
}
.quality-metrics span,
.quality-metrics small {
  color: var(--el-text-color-secondary);
  font-size: 12px;
}
.quality-metrics strong {
  color: var(--el-text-color-primary);
  font-size: 30px;
  font-weight: 650;
  font-variant-numeric: tabular-nums;
  overflow-wrap: anywhere;
}
.quality-metrics .duration {
  font-size: 26px;
}
.quality-table-panel,
.quality-skeleton {
  min-width: 0;
  padding: 16px 20px;
  border-radius: 14px;
  background: var(--el-bg-color);
}
.quality-table-panel header {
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
.table-scroll {
  max-width: 100%;
  overflow-x: auto;
}
.quality-table {
  --el-table-header-bg-color: transparent;
  --el-table-border-color: transparent;
}
.quality-error {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 220px;
  gap: 14px;
  color: var(--el-color-danger);
  overflow-wrap: anywhere;
}
.warning-count {
  color: var(--el-color-warning);
}
.error-count {
  color: var(--el-color-danger);
}
@media (max-width: 1050px) {
  .quality-metrics {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
@media (max-width: 480px) {
  .quality-metrics {
    gap: 24px 16px;
  }
  .quality-metrics strong,
  .quality-metrics .duration {
    font-size: 24px;
  }
}
</style>
