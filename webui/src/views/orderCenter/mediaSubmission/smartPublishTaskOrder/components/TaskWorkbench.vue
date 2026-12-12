<template>
  <div class="task-workbench">
    <div class="workbench-header">
      <div class="workbench-heading">
        <el-button text icon="ArrowLeft" @click="() => emit('back')"
          >返回任务列表</el-button
        >
        <div>
          <h2>{{ currentTask.name || "任务工作台" }}</h2>
          <p>{{ formatTaskCycle(currentTask) }}</p>
        </div>
      </div>
      <div class="workbench-actions">
        <span
          class="task-status-text"
          :class="`is-${currentTask.status || 0}`"
          >{{ taskStatusLabel }}</span
        >
        <el-button
          v-if="currentTask.status !== 3"
          :loading="poolLoading"
          @click="() => loadPool()"
        >
          刷新工作台
        </el-button>
        <el-button
          v-if="currentTask.status === 2"
          type="danger"
          plain
          :loading="releasing"
          @click="() => emit('release', currentTask)"
        >
          释放任务
        </el-button>
      </div>
    </div>

    <div class="workbench-content">
      <div class="metric-grid">
        <div class="metric-card">
          <span>今日已发</span>
          <strong
            >{{ toNumber(taskPool?.today_published) }} /
            {{ toNumber(currentTask.daily_count) }}</strong
          >
          <small>今日还需 {{ toNumber(taskPool?.today_todo) }} 篇</small>
        </div>
        <div class="metric-card remaining-budget-card">
          <span>剩余预算</span>
          <strong>{{ formatPower(taskPool?.remaining_budget) }}</strong>
          <small class="budget-description">
            <span>总预算 {{ formatPower(currentTask.total_budget) }} 算力</span>
            <span
              v-if="[3, 4].includes(currentTask.status || 0)"
              class="refunded-badge"
              >已退回</span
            >
          </small>
        </div>
        <div class="metric-card">
          <span>待发文章</span>
          <strong>{{ taskPool?.articles.length || 0 }}</strong>
          <small>任务分类内未发布文章</small>
        </div>
        <div class="metric-card">
          <span>累计发布</span>
          <strong>{{ toNumber(currentTask.published_count) }}</strong>
          <small>当前任务已发布篇数</small>
        </div>
      </div>

      <el-alert
        v-if="taskStatusTip"
        :title="taskStatusTip"
        type="warning"
        show-icon
        :closable="false"
      />

      <div
        v-if="currentTask.status !== 3"
        v-loading="poolLoading"
        class="pool-area"
      >
        <TaskPoolSelector
          v-if="taskPool"
          v-model:article-id="articleId"
          v-model:media-id="mediaId"
          :articles="taskPool.articles"
          :media="taskPool.media"
          @preview="(id: number | string) => openArticlePreview(id)"
        />
        <el-empty
          v-else-if="!poolLoading"
          description="任务池加载失败，请刷新重试"
        />
      </div>

      <TaskPublishForm
        v-if="currentTask.status !== 3"
        ref="publishFormRef"
        :selected-article="selectedArticle"
        :selected-media="selectedMedia"
        :blocked-reason="publishBlockedReason"
        :submitting="publishSubmitting"
        @submit="(data: PublishFormData) => submitPublish(data)"
      />

      <TaskPublishHistory
        ref="historyRef"
        :task-id="currentTask.id"
        @preview="(id: number | string) => openArticlePreview(id)"
      />
    </div>

    <ArticlePreviewDialog
      v-model="articlePreviewShow"
      :article-id="currentArticleId"
      member
    />
  </div>
</template>

<script setup lang="ts">
import { dayjs } from "element-plus";
import {
  getSmartPublishTaskPool,
  publishSmartPublishTaskItem,
} from "@/api/biz/smartPublishTask";
import ArticlePreviewDialog from "@/components/ArticlePreviewDialog/index.vue";
import TaskPoolSelector from "./TaskPoolSelector.vue";
import TaskPublishForm from "./TaskPublishForm.vue";
import TaskPublishHistory from "./TaskPublishHistory.vue";
import type { PublishFormData, SmartPublishTask, TaskPoolData } from "../types";
import { formatPower, formatTaskCycle, toNumber } from "../utils";

interface PublishFormExpose {
  reset: () => void;
}

interface PublishHistoryExpose {
  refresh: () => Promise<void>;
}

const props = defineProps<{ task: SmartPublishTask; releasing: boolean }>();
const emit = defineEmits<{
  (event: "back"): void;
  (event: "release", value: SmartPublishTask): void;
  (event: "published", value: number | string): void;
}>();
const poolLoading = ref(false);
const taskPool = ref<TaskPoolData>();
let poolRequestId = 0;
const articleId = ref<number>();
const mediaId = ref<number>();
const publishSubmitting = ref(false);
const publishFormRef = ref<PublishFormExpose>();
const historyRef = ref<PublishHistoryExpose>();
const articlePreviewShow = ref(false);
const currentArticleId = ref<number | string>("");
const currentTask = computed(() => taskPool.value?.task || props.task);
const taskStatusLabel = computed(() => {
  const labels = {
    1: "进行中",
    2: "处理中",
    3: "已完成",
    4: "已终止",
  } as const;
  return currentTask.value.status
    ? labels[currentTask.value.status]
    : "未知状态";
});
const selectedArticle = computed(() =>
  taskPool.value?.articles.find(
    (article) => Number(article.id) === articleId.value,
  ),
);
const selectedMedia = computed(() =>
  taskPool.value?.media.find((media) => Number(media.id) === mediaId.value),
);
const publishBlockedReason = computed(() => {
  if (!taskPool.value) return "任务数据加载中";
  if (currentTask.value.status === 3) return "任务已完成，不可继续发布";
  if (
    currentTask.value.start_time &&
    dayjs().isBefore(dayjs(currentTask.value.start_time))
  )
    return "任务尚未开始";
  if (
    currentTask.value.end_time &&
    dayjs().isAfter(dayjs(currentTask.value.end_time))
  )
    return "任务周期已结束";
  if (toNumber(taskPool.value.today_todo) <= 0) return "今日发布已达到任务上限";
  if (taskPool.value.articles.length === 0) return "文章池暂无可发布文章";
  if (taskPool.value.media.length === 0) return "媒体池暂无可用媒体";
  if (
    selectedMedia.value &&
    toNumber(selectedMedia.value.power) >
      toNumber(taskPool.value.remaining_budget)
  ) {
    return "所选媒体算力超过任务剩余预算";
  }
  return "";
});
const taskStatusTip = computed(() => {
  if (![1, 2].includes(currentTask.value.status)) return "";
  if (publishBlockedReason.value) return publishBlockedReason.value;
  if (currentTask.value.status === 1)
    return "任务等待认领，认领后可进入工作台发稿";
  return "任务处理中，请在任务周期内完成今日发稿目标";
});

async function loadPool(showError = true) {
  const requestId = ++poolRequestId;
  poolLoading.value = true;
  try {
    const { data: response } = await getSmartPublishTaskPool(props.task.id);
    if (requestId !== poolRequestId) return;
    const result = response?.result || {};
    taskPool.value = {
      task: result.task,
      remaining_budget: result.remaining_budget,
      today_published: result.today_published,
      today_todo: result.today_todo,
      articles: Array.isArray(result.articles) ? result.articles : [],
      media: Array.isArray(result.media) ? result.media : [],
    };
  } catch (error: any) {
    if (requestId === poolRequestId && showError)
      showToastError(error.err_msg || "获取任务工作台失败");
  } finally {
    if (requestId === poolRequestId) poolLoading.value = false;
  }
}

async function submitPublish(formData: PublishFormData) {
  if (currentTask.value.status !== 2) {
    showToastError("只有处理中的任务可以提交发稿结果");
    return;
  }
  if (!articleId.value || !mediaId.value) return;

  publishSubmitting.value = true;
  try {
    await publishSmartPublishTaskItem(currentTask.value.id, {
      article_id: articleId.value,
      media_id: mediaId.value,
      ...formData,
    });
    showToastOk("发稿成功");
    articleId.value = undefined;
    mediaId.value = undefined;
    publishFormRef.value?.reset();
    await Promise.all([loadPool(false), historyRef.value?.refresh()]);
    emit("published", currentTask.value.id);
  } catch (error: any) {
    showToastError(error.err_msg || "发稿失败");
  } finally {
    publishSubmitting.value = false;
  }
}

function openArticlePreview(articleIdValue: number | string) {
  currentArticleId.value = articleIdValue;
  articlePreviewShow.value = true;
}

watch(
  () => props.task.id,
  () => {
    taskPool.value = undefined;
    articleId.value = undefined;
    mediaId.value = undefined;
    loadPool();
  },
);

onMounted(() => {
  loadPool();
});

onBeforeUnmount(() => {
  poolRequestId += 1;
});
</script>

<style lang="scss" scoped>
.task-workbench {
  display: flex;
  flex-direction: column;
  gap: 12px;

  .workbench-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    padding: 16px 20px;
    background-color: var(--el-bg-color);
    border: 1px solid var(--el-border-color-lighter);
    border-radius: 8px;

    .workbench-heading,
    .workbench-actions {
      display: flex;
      align-items: center;
      gap: 12px;
    }

    .task-status-text {
      display: inline-flex;
      align-items: center;
      gap: 5px;
      font-size: 13px;
      font-weight: 500;
      color: var(--el-text-color-secondary);

      &::before {
        content: "";
        width: 6px;
        height: 6px;
        background-color: currentColor;
        border-radius: 50%;
        flex-shrink: 0;
      }

      &.is-1 {
        color: var(--el-color-primary);
      }

      &.is-2 {
        color: var(--el-color-warning);
      }

      &.is-3 {
        color: var(--el-color-success);
      }
    }

    h2 {
      margin: 0;
      font-size: 18px;
      font-weight: 600;
      line-height: 1.4;
      color: var(--el-text-color-primary);
    }

    p {
      margin: 4px 0 0;
      font-size: 12px;
      color: var(--el-text-color-secondary);
    }
  }

  .workbench-content {
    display: flex;
    flex-direction: column;
    gap: 12px;

    .metric-grid {
      display: grid;
      grid-template-columns: repeat(4, minmax(0, 1fr));
      gap: 12px;

      .metric-card {
        display: flex;
        flex-direction: column;
        gap: 5px;
        padding: 16px 18px;
        background-color: var(--el-bg-color);
        border: 1px solid var(--el-border-color-lighter);
        border-radius: 8px;

        span {
          font-size: 13px;
          color: var(--el-text-color-regular);
        }

        strong {
          font-size: 24px;
          line-height: 1.2;
          color: var(--el-color-primary);
        }

        &.remaining-budget-card strong {
          color: var(--el-color-warning);
        }

        small {
          color: var(--el-text-color-secondary);
        }

        .budget-description {
          display: flex;
          align-items: center;
          gap: 6px;

          .refunded-badge {
            padding: 1px 6px;
            font-size: 11px;
            line-height: 16px;
            color: #fff;
            background-color: var(--el-color-success);
            border-radius: 4px;
          }
        }
      }
    }

    .pool-area {
      min-height: 326px;
    }
  }

  @media (max-width: 1200px) {
    .workbench-content .metric-grid {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }
  }

  @media (max-width: 760px) {
    .workbench-header {
      align-items: stretch;
      flex-direction: column;

      .workbench-actions {
        justify-content: flex-end;
      }
    }

    .workbench-content .metric-grid {
      grid-template-columns: 1fr;
    }
  }
}
</style>
