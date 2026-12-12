<template>
  <el-dialog
    :model-value="modelValue"
    @update:model-value="emit('update:modelValue', $event)"
    title="AI蒸馏拓展"
    width="640px"
    append-to-body
    align-center
    destroy-on-close
    :close-on-click-modal="!loading"
    :close-on-press-escape="!loading"
    :before-close="handleBeforeClose"
  >
    <div class="ai-intro">
      <el-icon class="ai-intro-icon"><InfoFilled /></el-icon>
      <span
        >基于当前主关键词，AI 将生成
        <b>50</b>
        个口语化拓展问题，生成完成后可勾选需要的<b>填入选题</b>。异步处理，单次收费，失败自动退款。</span
      >
    </div>

    <template v-if="taskStatus !== 'done'">
      <div class="ai-keyword">
        <span class="ai-keyword-label">关键词：</span>
        <span class="ai-keyword-value">{{ keyword || "-" }}</span>
        <span class="ai-price">{{ priceText }}</span>
        <el-button type="primary" :loading="loading" @click="handleGenerate"
          >生成</el-button
        >
      </div>

      <div class="ai-body">
        <div v-if="taskStatus === 'idle'" class="ai-placeholder">
          <el-icon><MagicStick /></el-icon>
          <span>点击「生成」开始蒸馏拓展</span>
        </div>

        <div v-else-if="taskStatus === 'processing'" class="ai-processing">
          <el-icon class="is-loading"><Loading /></el-icon>
          <span>AI 正在蒸馏中，请稍候…</span>
        </div>

        <div v-else class="ai-failed">
          <el-icon><WarningFilled /></el-icon>
          <span>{{ failedText }}</span>
          <el-button type="primary" size="small" @click="handleGenerate"
            >重新生成</el-button
          >
        </div>
      </div>
    </template>

    <div v-else class="ai-result">
      <div class="ai-result-toolbar">
        <span class="ai-result-count"
          >已选 {{ selectedQuestions.length }} / {{ questions.length }}</span
        >
        <div class="ai-result-ops">
          <el-button text size="small" @click="toggleAll">{{
            isAllSelected ? "取消全选" : "全选"
          }}</el-button>
          <el-button text size="small" @click="invertSelection">反选</el-button>
        </div>
      </div>
      <el-checkbox-group v-model="selectedQuestions" class="ai-question-list">
        <div v-for="(q, i) in questions" :key="i" class="ai-question">
          <el-checkbox :value="q">{{ q }}</el-checkbox>
        </div>
      </el-checkbox-group>
    </div>

    <template #footer>
      <template v-if="taskStatus === 'done'">
        <el-button @click="handleGenerate">重新生成</el-button>
        <el-button
          type="primary"
          :disabled="selectedQuestions.length === 0"
          @click="handleConfirmFill"
        >
          填入选题（{{ selectedQuestions.length }}）
        </el-button>
      </template>
      <el-button v-else @click="close">关闭</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts" name="AiDistillation">
import { ElMessageBox } from "element-plus";
import { showToastOk, showToastFail } from "@/components/f-toast";
import {
  submitAiDistillation,
  queryAiDistillationResult,
} from "@/api/biz/aiDistillation";
import { queryPricingInfo } from "@/api/biz/diagnosis";
import bus from "@/utils/bus";

type TaskStatus = "idle" | "processing" | "done" | "failed" | "expired";

const props = defineProps<{
  modelValue: boolean;
  keyword: string;
  brandName: string;
}>();

const emit = defineEmits<{
  (e: "update:modelValue", value: boolean): void;
  (e: "fill", questions: string[]): void;
}>();

const POLL_INTERVAL = 2500;
const POLL_MAX_DURATION = 1000 * 60 * 30;

const loading = ref(false);
const taskStatus = ref<TaskStatus>("idle");
const failedText = ref("");
const questions = ref<string[]>([]);
const selectedQuestions = ref<string[]>([]);
const price = ref<number | undefined>(undefined);
let pollTimer: ReturnType<typeof setInterval> | null = null;
let pollTimeout: ReturnType<typeof setTimeout> | null = null;

const isAllSelected = computed(
  () =>
    questions.value.length > 0 &&
    selectedQuestions.value.length === questions.value.length,
);
const priceText = computed(() => {
  if (price.value === undefined) return "价格加载中…";
  return price.value > 0 ? `${price.value} 算力/次` : "免费";
});

watch(
  () => props.modelValue,
  (v) => {
    if (v) {
      taskStatus.value = "idle";
      failedText.value = "";
      questions.value = [];
      selectedQuestions.value = [];
      loading.value = false;
      fetchPrice();
    } else {
      clearTimers();
    }
  },
);

const fetchPrice = async () => {
  try {
    const { data: res } = await queryPricingInfo();
    price.value = res?.result?.ai_distillation_extension_price;
  } catch {
    price.value = undefined;
  }
};
const handleGenerate = async () => {
  const keyword = props.keyword.trim();
  if (!keyword) {
    showToastFail("请先填写主关键词");
    return;
  }
  if (loading.value) return;
  const costText =
    typeof price.value === "number"
      ? price.value > 0
        ? `本次将消耗 ${price.value} 算力，`
        : "本次免费，"
      : "";
  try {
    await ElMessageBox.confirm(
      `${costText}确定生成 50 条 AI 蒸馏问题吗？`,
      "费用确认",
      {
        confirmButtonText: "确定生成",
        cancelButtonText: "取消",
        type: "warning",
      },
    );
  } catch {
    return;
  }
  loading.value = true;
  taskStatus.value = "processing";
  failedText.value = "";
  questions.value = [];
  selectedQuestions.value = [];
  try {
    const { data: res } = await submitAiDistillation({
      keyword,
      brand_name: props.brandName.trim(),
    });
    const taskId = res?.result?.task_id;
    if (!taskId) {
      stopWithFail("提交失败，未获取到任务ID");
      return;
    }
    startPolling(taskId);
  } catch (error: any) {
    stopWithFail(error?.err_msg || error?.msg || "提交失败，请稍后重试");
  }
};

const startPolling = (taskId: string) => {
  clearTimers();
  pollTimer = setInterval(async () => {
    if (taskStatus.value !== "processing") return;
    try {
      const { data: res } = await queryAiDistillationResult(taskId);
      const result = res?.result;
      if (!result || !result.status) {
        stopWithFail("任务已过期，请重新生成", "expired");
        return;
      }
      if (result.status === "done") {
        const list: string[] = result.questions || [];
        questions.value = list;
        selectedQuestions.value = [...list];
        taskStatus.value = "done";
        clearTimers();
        loading.value = false;
        bus.emit("refresh-account-balance");
        showToastOk(`生成完成，共 ${list.length} 条`);
        return;
      }
      if (result.status === "failed") {
        bus.emit("refresh-account-balance");
        stopWithFail("生成失败，费用已自动退回");
        return;
      }
    } catch (error: any) {
      stopWithFail(error?.err_msg || error?.msg || "查询结果失败");
    }
  }, POLL_INTERVAL);
  pollTimeout = setTimeout(() => {
    stopWithFail("生成超时，请稍后重试");
  }, POLL_MAX_DURATION);
};

const stopWithFail = (msg: string, status: TaskStatus = "failed") => {
  clearTimers();
  loading.value = false;
  taskStatus.value = status;
  failedText.value = msg;
  showToastFail(msg);
};

const toggleAll = () => {
  selectedQuestions.value = isAllSelected.value ? [] : [...questions.value];
};
const invertSelection = () => {
  selectedQuestions.value = questions.value.filter(
    (q) => !selectedQuestions.value.includes(q),
  );
};
const handleConfirmFill = () => {
  if (selectedQuestions.value.length === 0) {
    showToastFail("请至少勾选一条问题");
    return;
  }
  emit("fill", selectedQuestions.value);
  showToastOk(`已填入 ${selectedQuestions.value.length} 条选题`);
  emit("update:modelValue", false);
};

const clearTimers = () => {
  if (pollTimer) {
    clearInterval(pollTimer);
    pollTimer = null;
  }
  if (pollTimeout) {
    clearTimeout(pollTimeout);
    pollTimeout = null;
  }
};

const confirmCloseDuringTask = (onConfirm: () => void) => {
  ElMessageBox.confirm(
    "AI 任务正在进行中，关闭后将停止查询且本次费用不予退款，确定要关闭吗？",
    "任务进行中",
    {
      confirmButtonText: "仍要关闭",
      cancelButtonText: "继续等待",
      confirmButtonType: "danger",
      type: "warning",
    },
  )
    .then(() => {
      clearTimers();
      loading.value = false;
      onConfirm();
    })
    .catch(() => {});
};
const handleBeforeClose = (done: () => void) => {
  if (!loading.value) {
    done();
    return;
  }
  confirmCloseDuringTask(done);
};
const close = () => {
  if (loading.value) {
    confirmCloseDuringTask(() => emit("update:modelValue", false));
    return;
  }
  emit("update:modelValue", false);
};

onUnmounted(() => {
  clearTimers();
});
</script>

<style lang="scss" scoped>
.ai-intro {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 12px;
  margin-bottom: 14px;
  border-radius: 6px;
  background-color: var(--el-color-primary-light-9);
  color: var(--el-text-color-regular);
  font-size: 12px;
  line-height: 1.5;

  .ai-intro-icon {
    color: var(--el-color-primary);
    font-size: 16px;
    flex-shrink: 0;
  }

  b {
    color: var(--el-color-primary);
  }
}

.ai-keyword {
  display: flex;
  align-items: center;
  gap: 8px;

  .ai-keyword-label {
    font-size: 13px;
    color: var(--el-text-color-secondary);
    flex-shrink: 0;
  }

  .ai-keyword-value {
    flex: 1;
    font-size: 14px;
    font-weight: 600;
    color: var(--el-text-color-primary);
    word-break: break-all;
  }

  .ai-price {
    font-size: 13px;
    font-weight: 600;
    color: var(--el-color-warning);
    flex-shrink: 0;
  }
}

.ai-body {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 140px;
  margin-top: 16px;

  .ai-placeholder,
  .ai-processing,
  .ai-failed {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 10px;
    color: var(--el-text-color-secondary);
    font-size: 13px;
    text-align: center;

    .el-icon {
      font-size: 28px;
    }
  }

  .ai-placeholder .el-icon,
  .ai-processing .el-icon {
    color: var(--el-color-primary);
  }

  .ai-failed {
    color: var(--el-color-danger);

    .el-icon {
      color: var(--el-color-danger);
    }
  }
}

.ai-result {
  .ai-result-toolbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 10px;

    .ai-result-count {
      font-size: 13px;
      color: var(--el-text-color-regular);
    }

    .ai-result-ops {
      display: flex;
      gap: 4px;

      :deep(.el-button) {
        margin-left: 0;
      }
    }
  }

  .ai-question-list {
    display: flex;
    flex-direction: column;
    max-height: 360px;
    overflow-y: auto;

    .ai-question {
      padding: 0 8px;
      border-radius: 4px;

      &:hover {
        background-color: var(--el-fill-color-light);
      }

      :deep(.el-checkbox) {
        margin-right: 0;
      }

      :deep(.el-checkbox__label) {
        white-space: normal;
        word-break: break-all;
      }
    }
  }
}
</style>
