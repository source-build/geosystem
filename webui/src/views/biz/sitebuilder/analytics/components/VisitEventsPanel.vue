<template>
  <section class="events-panel" :aria-busy="state.loading">
    <header class="events-header">
      <div class="events-heading">
        <h2>访问明细</h2>
        <span>北京时间 · 每条记录对应一次有效浏览上报</span>
      </div>
      <form
        class="events-search"
        aria-label="来源 IP 筛选"
        @submit.prevent="emit('search', ipDraft)"
      >
        <el-input
          v-model="ipDraft"
          clearable
          :maxlength="45"
          placeholder="精确查询 IPv4 / IPv6"
          aria-label="来源 IP"
          @clear="emit('search', '')"
        />
        <el-button native-type="submit" type="primary" plain>查询</el-button>
      </form>
    </header>

    <el-skeleton
      v-if="state.loading"
      class="events-skeleton"
      :rows="7"
      animated
    />
    <div v-else-if="state.error" class="events-error" role="alert">
      <span>{{ state.error }}</span>
      <el-button link type="primary" @click="emit('retry')">重新加载</el-button>
    </div>
    <template v-else-if="state.data">
      <el-empty
        v-if="!state.data.rows.length"
        :description="
          clientIp
            ? '当前日期范围内没有该 IP 的访问记录'
            : '当前日期范围暂无访问明细'
        "
        :image-size="72"
      />
      <div v-else class="table-scroll">
        <el-table
          :data="state.data.rows"
          row-key="id"
          class="events-table"
          max-height="560"
        >
          <el-table-column label="访问时间" width="190"
            ><template #default="{ row }"
              ><span class="event-time">{{
                formatTime(row.created_at)
              }}</span></template
            ></el-table-column
          >
          <el-table-column label="来源 IP" min-width="200" show-overflow-tooltip
            ><template #default="{ row }"
              ><span class="event-ip">{{
                row.client_ip || "未记录"
              }}</span></template
            ></el-table-column
          >
          <el-table-column
            label="页面路径"
            min-width="240"
            show-overflow-tooltip
            ><template #default="{ row }">{{
              row.path || "未记录"
            }}</template></el-table-column
          >
          <el-table-column
            label="访问域名"
            min-width="200"
            show-overflow-tooltip
            ><template #default="{ row }">{{
              row.host || "未记录"
            }}</template></el-table-column
          >
        </el-table>
      </div>
      <div v-if="numeric(state.data.total) > 0" class="events-pagination">
        <el-pagination
          :current-page="page"
          :page-size="pageSize"
          :page-sizes="[20, 50, 100]"
          :total="numeric(state.data.total)"
          :pager-count="5"
          layout="total, sizes, prev, pager, next"
          @update:current-page="emit('page', $event)"
          @update:page-size="emit('page-size', $event)"
        />
      </div>
    </template>
    <p class="events-note"
      >仅展示采集到的浏览访问事件，不等于全部 HTTP 请求。旧事件曾只保留 7
      天，部分历史明细及 IP、页面信息无法补全，记录总数可能与区间 PV 不同。</p
    >
  </section>
</template>

<script setup lang="ts">
import { ref, watch } from "vue";
import type { AnalyticsEvents } from "@/api/biz/siteAnalytics";
import type { AnalyticsResource } from "../composables/useSiteAnalytics";
import { numeric } from "../format";

const props = defineProps<{
  state: AnalyticsResource<AnalyticsEvents>;
  page: number;
  pageSize: number;
  clientIp: string;
}>();
const emit = defineEmits<{
  (event: "retry"): void;
  (event: "search", clientIP: string): void;
  (event: "page", page: number): void;
  (event: "page-size", pageSize: number): void;
}>();
const ipDraft = ref(props.clientIp);
watch(
  () => props.clientIp,
  (value) => {
    ipDraft.value = value;
  },
);

const timeFormatter = new Intl.DateTimeFormat("zh-CN", {
  timeZone: "Asia/Shanghai",
  year: "numeric",
  month: "2-digit",
  day: "2-digit",
  hour: "2-digit",
  minute: "2-digit",
  second: "2-digit",
  hourCycle: "h23",
});

function formatTime(value: string) {
  if (!value) return "未记录";
  const date = new Date(value);
  return Number.isFinite(date.getTime())
    ? timeFormatter.format(date).replace(/\//g, "-")
    : "未记录";
}
</script>

<style scoped lang="scss">
.events-panel {
  min-width: 0;
  padding: 16px 20px;
  border-radius: 14px;
  background: var(--el-bg-color);
}
.events-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 12px;
  margin-bottom: 18px;
}
.events-heading {
  display: flex;
  min-width: 0;
  flex-direction: column;
  gap: 6px;
}
h2 {
  margin: 0;
  color: var(--el-text-color-primary);
  font-size: 14px;
  font-weight: 600;
}
.events-heading > span,
.events-note {
  color: var(--el-text-color-secondary);
  font-size: 12px;
  line-height: 1.7;
}
.events-search {
  display: flex;
  align-items: center;
  gap: 8px;
  max-width: 100%;
}
.events-search :deep(.el-input) {
  width: 280px;
  min-width: 0;
}
.events-search > .el-button {
  flex: none;
  margin: 0;
}
.events-skeleton {
  padding: 12px 0;
}
.events-error {
  display: flex;
  min-height: 240px;
  align-items: center;
  justify-content: center;
  flex-direction: column;
  gap: 14px;
  color: var(--el-color-danger);
  font-size: 13px;
  overflow-wrap: anywhere;
}
.table-scroll {
  max-width: 100%;
  overflow-x: auto;
}
.events-table {
  --el-table-header-bg-color: transparent;
  --el-table-border-color: transparent;
}
.event-time,
.event-ip {
  font-variant-numeric: tabular-nums;
}
.events-pagination {
  display: flex;
  justify-content: flex-end;
  max-width: 100%;
  margin-top: 18px;
  padding-bottom: 4px;
  overflow-x: auto;
}
.events-note {
  margin: 18px 0 0;
}
@media (max-width: 680px) {
  .events-panel {
    padding: 16px;
  }
  .events-search {
    width: 100%;
  }
  .events-search :deep(.el-input) {
    width: auto;
    flex: 1;
  }
  .events-pagination {
    justify-content: flex-start;
  }
}
</style>
