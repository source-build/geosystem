<template>
  <section class="task-publish-history">
    <div class="panel-header">
      <div>
        <h3>发稿记录</h3>
        <p>仅展示该任务已经成功提交的发稿明细。</p>
      </div>
      <el-button
        link
        size="small"
        icon="Refresh"
        :loading="loading"
        @click="() => loadItems()"
        >刷新记录</el-button
      >
    </div>
    <el-table
      v-loading="loading"
      :data="items"
      row-key="id"
      size="small"
      empty-text="暂无发稿记录"
      :cell-style="{ padding: '7px 0' }"
    >
      <el-table-column
        class-name="publish-article-column"
        label="文章"
        min-width="220"
        show-overflow-tooltip
      >
        <template #default="{ row }">
          <el-button
            link
            type="primary"
            @click="() => emit('preview', row.article_id)"
          >
            {{ row.article_title || `文章 #${row.article_id}` }}
          </el-button>
        </template>
      </el-table-column>
      <el-table-column label="媒体" min-width="150" show-overflow-tooltip>
        <template #default="{ row }">{{
          row.media_name || `媒体 #${row.media_id}`
        }}</template>
      </el-table-column>
      <el-table-column label="消耗算力" width="100" align="center">
        <template #default="{ row }">{{ formatPower(row.power) }}</template>
      </el-table-column>
      <el-table-column
        class-name="publish-url-column"
        label="发稿地址"
        min-width="160"
        show-overflow-tooltip
      >
        <template #default="{ row }">
          <el-link
            v-if="row.publish_url"
            :href="row.publish_url"
            target="_blank"
            type="primary"
            >查看稿件</el-link
          >
          <span v-else>-</span>
        </template>
      </el-table-column>
      <el-table-column label="发稿人" min-width="120" align="center">
        <template #default="{ row }">
          <div
            v-if="row.publish_user"
            class="flex items-center justify-center gap-[6px]"
          >
            <f-image
              :src="row.publish_user.avatar"
              adminAvatar
              class="w-[20px] h-[20px] rounded-full flex-shrink-0"
            />
            <span>{{ row.publish_user.nick_name || "-" }}</span>
          </div>
          <span v-else>-</span>
        </template>
      </el-table-column>
      <el-table-column label="发布时间" width="160" align="center">
        <template #default="{ row }">{{
          formatDateTime(row.publish_time)
        }}</template>
      </el-table-column>
      <el-table-column label="状态" width="80" align="center" fixed="right">
        <template #default
          ><span class="published-status">已发布</span></template
        >
      </el-table-column>
    </el-table>
    <div v-if="total > query.page_size" class="pagination-row">
      <el-pagination
        v-model:current-page="query.page"
        v-model:page-size="query.page_size"
        :page-sizes="[10, 20, 30]"
        size="small"
        layout="total, sizes, prev, pager, next"
        :total="total"
        @size-change="(size: number) => handlePageSizeChange(size)"
        @current-change="() => loadItems()"
      />
    </div>
  </section>
</template>

<script setup lang="ts">
import { querySmartPublishTaskItemList } from "@/api/biz/smartPublishTask";
import type { TaskPublishItem } from "../types";
import { formatDateTime, formatPower, toNumber } from "../utils";

const props = defineProps<{ taskId: number | string }>();
const emit = defineEmits<{
  (event: "preview", value: number | string): void;
}>();
defineExpose({ refresh: loadItems });
const loading = ref(false);
const items = ref<TaskPublishItem[]>([]);
let itemRequestId = 0;
const total = ref(0);
const query = reactive({ page: 1, page_size: 10 });

async function loadItems() {
  const requestId = ++itemRequestId;
  loading.value = true;
  try {
    const { data: response } = await querySmartPublishTaskItemList(
      props.taskId,
      query,
    );
    if (requestId !== itemRequestId) return;
    const result = response?.result || {};
    items.value = Array.isArray(result.rows) ? result.rows : [];
    total.value = toNumber(result.total);
  } catch (error: any) {
    if (requestId === itemRequestId)
      showToastError(error.err_msg || "获取发稿记录失败");
  } finally {
    if (requestId === itemRequestId) loading.value = false;
  }
}

function handlePageSizeChange(size: number) {
  query.page_size = size;
  query.page = 1;
  loadItems();
}

watch(
  () => props.taskId,
  () => {
    query.page = 1;
    items.value = [];
    total.value = 0;
    loadItems();
  },
);

onMounted(() => {
  loadItems();
});

onBeforeUnmount(() => {
  itemRequestId += 1;
});
</script>

<style lang="scss" scoped>
.task-publish-history {
  padding: 16px;
  background-color: var(--el-bg-color);
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 8px;

  .panel-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    margin-bottom: 14px;

    h3 {
      margin: 0;
      font-size: 15px;
      font-weight: 600;
      color: var(--el-text-color-primary);
    }

    p {
      margin: 3px 0 0;
      font-size: 12px;
      color: var(--el-text-color-secondary);
    }
  }

  .published-status {
    color: var(--el-color-success);
  }

  :deep(.publish-article-column .el-button),
  :deep(.publish-url-column .el-link),
  :deep(.publish-url-column > .cell > span) {
    font-size: 12px;
  }

  .pagination-row {
    display: flex;
    justify-content: flex-end;
    margin-top: 12px;
  }

  @media (max-width: 760px) {
    .panel-header {
      align-items: stretch;
      flex-direction: column;
    }
  }
}
</style>
