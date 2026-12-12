<template>
  <el-dialog
    :model-value="!!task"
    :title="word ? '关键词 Token 调用明细' : 'Token 调用明细'"
    width="min(760px, 94vw)"
    @update:model-value="close"
  >
    <div v-if="task" class="usage-dialog" v-loading="loading">
      <p v-if="word" class="usage-word">
        <strong>{{ word.keyword }}</strong>
        <span>顶部为该关键词分摊用量，时间线显示每次调用的完整用量。</span>
      </p>
      <dl v-if="totals" class="usage-totals">
        <div
          ><dt>{{ word ? "分摊总 Token" : "总 Token" }}</dt
          ><dd>{{
            formatUsageAmount(totals.total_tokens, reportedCalls)
          }}</dd></div
        >
        <div class="usage-input"
          ><dt>输入</dt
          ><dd>{{
            formatUsageAmount(totals.input_tokens, reportedCalls)
          }}</dd></div
        >
        <div class="usage-output"
          ><dt>输出</dt
          ><dd>{{
            formatUsageAmount(totals.output_tokens, reportedCalls)
          }}</dd></div
        >
        <div v-if="!word"
          ><dt>模型调用</dt
          ><dd>{{ tokenValue(totals.model_calls, 1) }} 次</dd></div
        >
      </dl>

      <div v-if="error" class="usage-message">
        <el-alert :title="error" type="error" :closable="false" show-icon />
        <el-button size="small" @click="load(page)">重试</el-button>
      </div>
      <el-empty
        v-else-if="!rows.length && !loading"
        description="暂无逐次调用明细"
        :image-size="56"
      />

      <ol
        v-else
        class="usage-timeline"
        aria-label="模型调用时间线，最近调用在前"
      >
        <li
          v-for="entry in rows"
          :key="entry.id"
          class="usage-event"
          :data-stage="entry.stage"
          :class="{ 'usage-event--issue': entry.outcome !== 'ok' }"
        >
          <div
            class="usage-event-title"
            :class="{ 'usage-event-title--no-platform': !entry.platform }"
          >
            <span
              v-if="entry.platform"
              class="usage-platform"
              :title="platformNames[entry.platform] || entry.platform"
            >
              <img
                v-if="platformIcons[entry.platform]"
                :src="platformIcons[entry.platform]"
                alt=""
              />
              <span>{{ platformNames[entry.platform] || entry.platform }}</span>
            </span>
            <div class="usage-stage-group">
              <strong class="usage-stage">{{
                stageLabels[entry.stage] || "模型调用"
              }}</strong>
              <span v-if="entry.retry" class="usage-retry">重试</span>
            </div>
            <time :datetime="entry.started_at">{{
              formatDate(entry.started_at)
            }}</time>
          </div>
          <p v-if="entry.model" class="usage-model"
            >{{ entry.provider ? entry.provider + " · " : ""
            }}{{ entry.model }}</p
          >
          <p v-if="entry.keywords?.length" class="usage-keywords">{{
            entry.keywords.join(" · ")
          }}</p>
          <dl class="usage-event-metrics">
            <div class="usage-input"
              ><dt>输入</dt
              ><dd>{{ formatUsageAmount(entry.input_tokens, 1) }}</dd></div
            >
            <div class="usage-output"
              ><dt>输出</dt
              ><dd>{{ formatUsageAmount(entry.output_tokens, 1) }}</dd></div
            >
            <div class="usage-total"
              ><dt>总计</dt
              ><dd>{{ formatUsageAmount(entry.total_tokens, 1) }}</dd></div
            >
            <div class="usage-duration"
              ><dt>耗时</dt
              ><dd>{{ formatCallDuration(entry.duration_ms) }}</dd></div
            >
            <div
              ><dt>结果</dt
              ><dd class="usage-outcome" :title="entry.finish_reason">{{
                outcomeLabels[entry.outcome] || "未记录"
              }}</dd></div
            >
          </dl>
          <p v-if="entry.error_reason" class="usage-error-reason"
            ><strong>失败原因</strong> {{ entry.error_reason }}</p
          >
        </li>
      </ol>
    </div>
    <template #footer>
      <div class="usage-footer">
        <span v-if="rows.length">第 {{ page }} 页</span>
        <el-button
          size="small"
          :disabled="loading || page <= 1"
          @click="load(page - 1)"
          >较新</el-button
        >
        <el-button
          size="small"
          :disabled="loading || !hasMore"
          @click="load(page + 1)"
          >较早</el-button
        >
      </div>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from "vue";
import dayjs from "dayjs";
import {
  getSpecialTokenUsage,
  type SpecialTask,
  type SpecialTokenUsageEntry,
  type SpecialWord,
} from "@/api/biz/specialDiagnosis";
import {
  platformIcons,
  platformNames,
} from "../aiDiagnosisReportDetail/components/reportData";
import { formatTokens, tokenValue } from "./tokenUsage";

const props = defineProps<{
  task: SpecialTask | null;
  word?: SpecialWord | null;
}>();
const emit = defineEmits<{ close: [] }>();

const totals = computed(() => props.word ?? props.task);
const reportedCalls = computed(() => {
  const usage = totals.value;
  if (props.word && Number(usage?.total_tokens) > 0) return 1;
  return usage?.usage_reported_calls;
});

const rows = ref<SpecialTokenUsageEntry[]>([]);
const loading = ref(false);
const error = ref("");
const page = ref(1);
const hasMore = ref(false);
let request = 0;

const stageLabels: Record<string, string> = {
  platform_single: "平台单条分析",
  platform_batch: "平台批量分析",
  platform_json_repair: "平台分析 JSON 修复",
  platform_continuation: "平台分析续写",
  platform_core: "核心判断补跑",
  platform_supplement: "附加分析",
  keyword_summary: "关键词汇总",
  summary_json_repair: "汇总 JSON 修复",
  summary_continuation: "关键词汇总续写",
};
const outcomeLabels: Record<string, string> = {
  ok: "成功",
  timeout: "超时",
  canceled: "已取消",
  model_error: "调用失败",
  empty_response: "返回为空",
  truncated: "输出截断",
  invalid_json: "格式无效",
  validation_failed: "校验失败",
  partial_result: "部分通过",
};

function formatUsageAmount(
  value: number | string | null | undefined,
  reported?: number,
) {
  const exact = tokenValue(value, reported);
  return exact !== "—" && Number(value) > 1000
    ? `${exact}（${formatTokens(value, reported)}）`
    : exact;
}

function formatDate(value: string) {
  return dayjs(value).format("MM-DD HH:mm:ss");
}

function formatCallDuration(ms: number) {
  if (!Number.isFinite(Number(ms)) || ms < 0) return "—";
  const seconds = Math.round(ms / 1000);
  return seconds < 60
    ? `${seconds} 秒`
    : `${Math.floor(seconds / 60)} 分 ${seconds % 60} 秒`;
}

function close(visible: boolean) {
  if (!visible) emit("close");
}

async function load(nextPage: number) {
  if (!props.task) return;
  const current = ++request;
  page.value = nextPage;
  loading.value = true;
  error.value = "";
  try {
    const { data } = await getSpecialTokenUsage(
      props.task.id,
      nextPage,
      props.word?.id,
    );
    if (current !== request) return;
    if (data.code !== 0) throw data;
    rows.value = data.result.rows ?? [];
    hasMore.value = data.result.has_more === true;
  } catch (cause) {
    if (current !== request) return;
    rows.value = [];
    hasMore.value = false;
    error.value =
      (cause as { err_msg?: string })?.err_msg || "加载 Token 调用明细失败";
  } finally {
    if (current === request) loading.value = false;
  }
}

watch(
  [() => props.task?.id, () => props.word?.id],
  ([id]) => {
    request++;
    rows.value = [];
    hasMore.value = false;
    error.value = "";
    loading.value = false;
    page.value = 1;
    if (id) void load(1);
  },
  { immediate: true },
);
</script>

<style scoped>
.usage-dialog {
  min-height: 140px;
}
.usage-word {
  display: grid;
  gap: 4px;
  margin: 0 0 12px;
}
.usage-word span {
  color: var(--el-text-color-secondary);
  font-size: 12px;
}
.usage-totals {
  display: flex;
  flex-wrap: wrap;
  gap: 10px 28px;
  margin: 0 0 16px;
}
.usage-totals dt,
.usage-event-metrics dt,
.usage-event p {
  color: var(--el-text-color-secondary);
  font-size: 12px;
}
.usage-totals dd {
  margin: 3px 0 0;
  font-weight: 650;
  font-variant-numeric: tabular-nums;
}
.usage-totals > div:first-child dd {
  color: var(--el-color-primary);
}
.usage-timeline {
  max-height: min(54vh, 550px);
  overflow: auto;
  list-style: none;
  margin: 0;
  padding: 0 12px 0 6px;
}
.usage-event {
  --usage-stage-color: var(--el-color-primary);
  position: relative;
  border-inline-start: 2px solid var(--el-color-primary-light-5);
  padding: 0 0 20px 16px;
}
.usage-event:last-child {
  padding-bottom: 4px;
}
.usage-event::before {
  position: absolute;
  top: 5px;
  inset-inline-start: -5px;
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--usage-stage-color);
  box-shadow: 0 0 0 2px var(--el-bg-color-overlay);
  content: "";
}
.usage-event[data-stage="keyword_summary"] {
  --usage-stage-color: var(--el-color-success-dark-2);
}
.usage-event[data-stage$="_json_repair"] {
  --usage-stage-color: var(--el-color-warning-dark-2);
}
.usage-event--issue::before {
  background: var(--el-color-danger);
}
.usage-stage {
  color: var(--usage-stage-color);
  font-weight: 700;
}
.usage-platform {
  display: inline-flex;
  justify-self: start;
  align-items: center;
  gap: 4px;
  box-sizing: border-box;
  min-width: 0;
  max-width: 100%;
  padding: 2px 6px;
  border-radius: 50px;
  background: var(--el-fill-color-light);
  color: var(--el-text-color-primary);
  font-size: 12px;
  line-height: 16px;
  font-weight: 600;
}
.usage-platform > span {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.usage-platform img {
  width: 15px;
  height: 15px;
  flex: none;
  object-fit: contain;
}
.usage-event .usage-model {
  color: var(--el-text-color-secondary);
  font-family: ui-monospace, monospace;
}
.usage-event-title {
  display: grid;
  grid-template-columns: 84px minmax(0, 1fr) 105px;
  align-items: center;
  gap: 4px 10px;
}
.usage-stage-group {
  grid-column: 2;
  display: flex;
  align-items: baseline;
  flex-wrap: wrap;
  gap: 4px 8px;
}
.usage-event-title--no-platform .usage-stage-group {
  grid-column: 1 / 3;
}
.usage-event-title time {
  grid-column: 3;
  text-align: end;
  color: var(--el-text-color-secondary);
  font-size: 12px;
  white-space: nowrap;
}
.usage-retry {
  color: var(--el-color-warning);
  font-size: 12px;
}
.usage-event p {
  margin: 4px 0;
  overflow-wrap: anywhere;
}
.usage-event .usage-keywords {
  color: var(--el-text-color-regular);
}
.usage-event-metrics {
  display: grid;
  grid-template-columns:
    repeat(3, minmax(0, 1.4fr)) minmax(105px, 0.9fr)
    minmax(0, 0.8fr);
  gap: 4px 10px;
  margin: 7px 0 0;
  font-variant-numeric: tabular-nums;
}
.usage-event-metrics > div {
  display: flex;
  gap: 5px;
  align-items: baseline;
}
.usage-event-metrics dt {
  white-space: nowrap;
}
.usage-event-metrics dd {
  min-width: 0;
  margin: 0;
  overflow-wrap: anywhere;
}
.usage-event-metrics .usage-duration dd {
  font-size: 12px;
  white-space: nowrap;
  overflow-wrap: normal;
}
.usage-event-metrics .usage-input dd,
.usage-event-metrics .usage-output dd {
  font-size: 12px;
}
.usage-input dd {
  color: var(--el-color-primary);
}
.usage-output dd {
  color: var(--el-color-success-dark-2);
}
.usage-total dd {
  color: #7d23cd;
  font-size: 12px;
  font-weight: 600;
}
:global(html.dark) .usage-total dd {
  color: #c69aff;
}
.usage-outcome {
  color: var(--el-color-success-dark-2);
  font-size: 12px;
  font-weight: 600;
}
.usage-event--issue .usage-outcome {
  color: var(--el-color-danger);
}
.usage-event .usage-error-reason {
  color: var(--el-color-danger);
}
.usage-error-reason strong {
  margin-inline-end: 4px;
}
.usage-message {
  display: grid;
  justify-items: start;
  gap: 8px;
}
.usage-footer {
  display: flex;
  align-items: center;
  justify-content: flex-end;
}
.usage-footer span {
  color: var(--el-text-color-secondary);
  font-size: 12px;
  margin-inline-end: 12px;
}
@media (max-width: 640px) {
  .usage-event-metrics {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}
@media (max-width: 420px) {
  .usage-event-title {
    grid-template-columns: 78px minmax(0, 1fr);
  }
  .usage-event-title time {
    grid-column: 2;
    text-align: start;
  }
  .usage-event-title--no-platform time {
    grid-column: 1 / 3;
  }
  .usage-event-metrics {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>
