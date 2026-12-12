<template>
  <div class="records-page">
    <form
      class="records-filters"
      aria-label="专项诊断报告筛选"
      @submit.prevent="applyFilters()"
    >
      <div class="record-filter record-filter-search">
        <el-input
          v-model="filterSearch"
          clearable
          size="small"
          :maxlength="255"
          placeholder="搜索关键词或品牌"
          aria-label="搜索关键词或品牌"
        />
      </div>
      <div class="record-filter">
        <el-select
          v-model="filterStatus"
          clearable
          size="small"
          placeholder="全部状态"
          aria-label="任务状态"
        >
          <el-option
            v-for="option in statusFilters"
            :key="option.value"
            :label="option.label"
            :value="option.value"
          />
        </el-select>
      </div>
      <div class="record-filter">
        <el-select
          v-model="filterPlatform"
          clearable
          size="small"
          placeholder="全部平台"
          aria-label="AI 平台"
        >
          <template #label="{ value, label }">
            <span class="record-platform">
              <img
                v-if="platformIcons[String(value)]"
                :src="platformIcons[String(value)]"
                alt=""
              />{{ label }}
            </span>
          </template>
          <el-option
            v-for="(label, platform) in platformNames"
            :key="platform"
            :label="label"
            :value="platform"
          >
            <span class="record-platform">
              <img
                v-if="platformIcons[platform]"
                :src="platformIcons[platform]"
                alt=""
              />{{ label }}
            </span>
          </el-option>
        </el-select>
      </div>
      <div class="record-filter record-filter-dates">
        <el-date-picker
          v-model="filterDates"
          type="daterange"
          size="small"
          start-placeholder="发起开始日期"
          end-placeholder="结束日期"
          range-separator="至"
          value-format="YYYY-MM-DD"
          aria-label="发起日期"
        />
      </div>
      <div
        v-if="canViewTenantReports"
        class="report-scope"
        role="group"
        aria-label="报告查看范围"
      >
        <button
          type="button"
          :aria-pressed="!activeFilters.own_only"
          :disabled="loadingTasks"
          @click="setReportScope(false)"
          >全部诊断</button
        >
        <button
          type="button"
          :aria-pressed="!!activeFilters.own_only"
          :disabled="loadingTasks"
          @click="setReportScope(true)"
          >只看自己</button
        >
      </div>
      <div class="record-filter-actions">
        <el-button
          type="primary"
          size="small"
          native-type="submit"
          :loading="loadingTasks"
          >查询</el-button
        >
        <el-button size="small" :disabled="loadingTasks" @click="resetFilters"
          >重置</el-button
        >
      </div>
    </form>

    <section class="special-records" aria-labelledby="records-title">
      <div class="section-heading records-toolbar">
        <h2 id="records-title">诊断记录</h2>
        <div class="record-actions">
          <el-button
            text
            size="small"
            :loading="loadingTasks"
            :icon="RefreshCw"
            @click="loadTasks()"
            >刷新</el-button
          >
          <el-button
            v-if="canLaunch"
            type="primary"
            size="small"
            :icon="Plus"
            @click="router.push(launchPath)"
            >发起专项诊断</el-button
          >
        </div>
      </div>
      <el-alert
        v-if="taskError"
        role="alert"
        :title="taskError"
        type="warning"
        :closable="false"
        show-icon
      />
      <div class="records-table">
        <el-table
          v-loading="loadingTasks"
          :data="tasks"
          height="100%"
          row-key="id"
          size="small"
        >
          <el-table-column label="诊断对象" min-width="245">
            <template #default="{ row }">
              <div class="record-cell">
                <div class="record-object-meta">
                  <strong>{{ row.total }} 个关键词</strong>
                  <small
                    v-if="row.brand_preview"
                    class="record-truncate"
                    :title="row.brand_preview"
                  >
                    {{ row.brand_preview
                    }}{{
                      row.brand_count > 1 ? ` 等 ${row.brand_count} 个品牌` : ""
                    }}
                  </small>
                </div>
                <ul
                  v-if="row.keyword_samples?.length || row.keyword_preview"
                  class="record-keyword-list"
                >
                  <li
                    v-for="(keyword, index) in row.keyword_samples || [
                      row.keyword_preview,
                    ]"
                    :key="index"
                    class="record-truncate"
                    :title="keyword"
                    >{{ keyword }}</li
                  >
                </ul>
                <small
                  v-if="
                    row.keyword_samples?.length &&
                    row.total > row.keyword_samples.length
                  "
                >
                  另有 {{ row.total - row.keyword_samples.length }} 个关键词
                </small>
              </div>
            </template>
          </el-table-column>
          <el-table-column
            v-if="canViewTenantReports"
            label="发起人"
            width="116"
            show-overflow-tooltip
          >
            <template #default="{ row }">
              <small v-if="row.is_own" class="record-initiator-self">我</small>
              <span v-else>{{
                row.initiator_name ||
                (row.user_id ? `用户 ${row.user_id}` : "—")
              }}</span>
            </template>
          </el-table-column>
          <el-table-column label="AI 平台" min-width="200">
            <template #default="{ row }">
              <div v-if="row.platforms" class="record-platforms">
                <span
                  v-for="platform in row.platforms.split(',')"
                  :key="platform"
                  class="record-platform"
                >
                  <img
                    v-if="platformIcons[platform]"
                    :src="platformIcons[platform]"
                    alt=""
                  />
                  <span
                    v-else
                    class="record-platform-fallback"
                    aria-hidden="true"
                    >{{ platform.charAt(0).toUpperCase() }}</span
                  >
                  {{ platformLabel(platform) }}
                </span>
              </div>
              <span v-else>—</span>
            </template>
          </el-table-column>
          <el-table-column label="任务状态" width="166">
            <template #default="{ row }">
              <div class="record-cell">
                <span
                  class="record-status"
                  :class="'record-status--' + taskStatus(row).tone"
                  >{{ taskStatus(row).label }}</span
                >
                <small v-if="failedWithoutDevices(row)" class="error-text"
                  >无在线设备</small
                >
                <small
                  v-if="
                    row.funding_status === 'active' &&
                    row.finished === row.total &&
                    row.failed
                  "
                  class="record-report-count"
                  >{{ terminalReportSummary(row) }}</small
                >
                <small v-if="canResolveReports(row)" class="error-text"
                  >{{ row.recovery_words }} 份报告可重试</small
                >
                <small
                  v-if="row.completed_at"
                  class="record-duration"
                  :class="{
                    'record-duration--long': exceedsOneHour(
                      row.created_at,
                      row.completed_at,
                    ),
                  }"
                  >总耗时
                  {{ formatDuration(row.created_at, row.completed_at) }}</small
                >
              </div>
            </template>
          </el-table-column>
          <el-table-column label="执行进度" width="174">
            <template #default="{ row }">
              <div class="record-cell">
                <span
                  >报告 {{ row.finished - row.failed }} / {{ row.total }}</span
                >
                <div
                  v-if="
                    row.funding_status === 'active' && row.finished < row.total
                  "
                  class="record-progress"
                >
                  <el-progress
                    :percentage="taskProgress(row)"
                    :stroke-width="4"
                    :show-text="false"
                    aria-label="执行进度"
                  />
                  <small aria-hidden="true">{{ taskProgress(row) }}%</small>
                </div>
                <small v-if="row.estimated_completion" class="record-estimate"
                  >预计完成
                  {{
                    formatCompletionEstimate(row.estimated_completion)
                  }}</small
                >
                <small v-if="row.captures_successful != null"
                  >采集成功 {{ row.captures_successful }} /
                  {{ row.captures_total }}</small
                >
                <div
                  v-if="row.incomplete_platforms?.length"
                  class="incomplete-platforms"
                >
                  <small class="error-text">未采集完整</small>
                  <ul>
                    <li
                      v-for="item in row.incomplete_platforms"
                      :key="item.platform"
                    >
                      {{ platformLabel(item.platform) }}
                      <span
                        :class="{
                          'capture-count--none': Number(item.successful) === 0,
                        }"
                        >{{ item.successful }}/{{ item.total }}</span
                      >
                    </li>
                  </ul>
                </div>
                <small
                  v-if="row.captures_unavailable && !failedWithoutDevices(row)"
                  class="error-text"
                  >{{ row.captures_unavailable }} 次因设备离线未采集</small
                >
                <small v-if="row.failed" class="error-text"
                  >{{ row.failed }} 个关键词未生成报告</small
                >
              </div>
            </template>
          </el-table-column>
          <el-table-column label="算力" width="116">
            <template #default="{ row }">
              <div class="record-cell">
                <span v-if="row.unit_price === 0">免费</span>
                <span v-else-if="row.charged != null"
                  >已结算 {{ formatPower(row.charged) }}</span
                >
                <span v-else>—</span>
                <small v-if="row.held_power"
                  >保留预扣 {{ formatPower(row.held_power) }}</small
                >
                <small v-if="(row.pending ?? 0) > (row.held_power ?? 0)"
                  >待结算
                  {{
                    formatPower(
                      Math.max(0, row.pending - (row.held_power ?? 0)),
                    )
                  }}</small
                >
                <small v-if="row.refunded"
                  >退回 {{ formatPower(row.refunded) }}</small
                >
              </div>
            </template>
          </el-table-column>
          <el-table-column
            v-if="canViewTokenUsage"
            label="Token 用量"
            width="122"
          >
            <template #default="{ row }">
              <div class="record-token-usage">
                <el-tooltip
                  v-if="row.usage_reported_calls > 0"
                  placement="top"
                  :content="`总计 ${tokenValue(row.total_tokens, row.usage_reported_calls)} · 输入 ${tokenValue(row.input_tokens, row.usage_reported_calls)} · 输出 ${tokenValue(row.output_tokens, row.usage_reported_calls)}`"
                >
                  <span tabindex="0">{{
                    formatTokens(row.total_tokens, row.usage_reported_calls)
                  }}</span>
                </el-tooltip>
                <span v-else>—</span>
                <el-tooltip
                  v-if="row.model_calls > 0"
                  content="查看 Token 调用明细"
                  placement="top"
                >
                  <button
                    type="button"
                    class="record-token-button"
                    aria-label="查看 Token 调用明细"
                    @click="tokenUsageTask = row"
                  >
                    <History :size="15" aria-hidden="true" />
                  </button>
                </el-tooltip>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="任务时间" width="179">
            <template #default="{ row }">
              <div class="record-cell record-times">
                <span
                  ><small>发起</small>
                  {{ formatTaskTime(row.created_at) }}</span
                >
                <span
                  ><small>结束</small>
                  {{ formatTaskTime(row.completed_at) }}</span
                >
              </div>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="122" fixed="right">
            <template #default="{ row }">
              <div class="record-actions">
                <el-button
                  link
                  size="small"
                  type="primary"
                  @click="openTask(row.id)"
                  >详情</el-button
                >
                <el-dropdown
                  v-if="canLaunch || canResolveReports(row)"
                  trigger="click"
                  @command="handleRecordAction(row, $event)"
                >
                  <el-button link size="small" type="primary"
                    >更多<ChevronDown :size="12" aria-hidden="true"
                  /></el-button>
                  <template #dropdown>
                    <el-dropdown-menu>
                      <el-dropdown-item
                        v-if="canResolveReports(row)"
                        command="retry"
                        >重试生成报告</el-dropdown-item
                      >
                      <el-dropdown-item
                        v-if="canResolveReports(row)"
                        command="refund"
                        >{{
                          row.held_power ? "退款并结束" : "结束报告"
                        }}</el-dropdown-item
                      >
                      <el-dropdown-item v-if="canLaunch" command="prefill"
                        >重新诊断</el-dropdown-item
                      >
                    </el-dropdown-menu>
                  </template>
                </el-dropdown>
              </div>
            </template>
          </el-table-column>
          <template #empty>
            <div class="records-empty">
              <FileSearch :size="28" :stroke-width="1.5" />
              <span>{{
                taskError
                  ? "记录加载失败"
                  : hasFilters
                    ? "没有符合筛选条件的记录"
                    : "暂无专项诊断记录"
              }}</span>
              <el-button
                v-if="!taskError && !hasFilters && canLaunch"
                link
                type="primary"
                @click="router.push(launchPath)"
                >发起首次诊断</el-button
              >
            </div>
          </template>
        </el-table>
      </div>
      <footer class="records-footer">
        <span>第 {{ pageCursors.length }} 页 · {{ tasks.length }} 条记录</span>
        <div class="record-actions">
          <el-button
            size="small"
            :disabled="pageCursors.length === 1 || loadingTasks"
            @click="navigatePage(false)"
            >上一页</el-button
          >
          <el-button
            size="small"
            :disabled="!nextTask || loadingTasks"
            @click="navigatePage(true)"
            >下一页</el-button
          >
        </div>
      </footer>
    </section>
    <TokenUsageDialog
      v-if="canViewTokenUsage"
      :task="tokenUsageTask"
      @close="tokenUsageTask = null"
    />
    <el-dialog
      v-model="recoveryOpen"
      :title="recoveryTitle"
      width="min(500px, 92vw)"
      :close-on-click-modal="false"
      :close-on-press-escape="!resolving"
      :show-close="!resolving"
    >
      <div v-if="recovery" class="retry-fields">
        <p v-if="recovery.action === 'retry'"
          >将复用已采集的回答，为
          {{ recovery.task.recovery_words }}
          个关键词重新生成报告。无需重新采集或预扣算力。</p
        >
        <p v-else
          >将结束 {{ recovery.task.recovery_words }} 个失败的关键词报告<span
            v-if="recovery.task.held_power"
            >，并原路退回 {{ formatPower(recovery.task.held_power) }}</span
          >。结束后不能用这笔任务的预扣继续重试。</p
        >
        <el-alert
          v-if="recoveryError"
          :title="recoveryError"
          type="warning"
          :closable="false"
          show-icon
        />
      </div>
      <template #footer>
        <el-button :disabled="resolving" @click="recoveryOpen = false"
          >取消</el-button
        >
        <el-button
          :type="recovery?.action === 'refund' ? 'danger' : 'primary'"
          :loading="resolving"
          @click="submitRecovery"
          >确认{{ recoveryTitle }}</el-button
        >
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import dayjs from "dayjs";
import {
  exceedsOneHour,
  formatCompletionEstimate,
  formatDuration,
} from "./reportTime";
import { formatTokens, tokenValue } from "./tokenUsage";
import TokenUsageDialog from "./TokenUsageDialog.vue";
import {
  ChevronDown,
  FileSearch,
  History,
  Plus,
  RefreshCw,
} from "lucide-vue-next";
import { useRouter } from "vue-router";
import {
  listSpecialTasks,
  resolveSpecialReports,
  type SpecialTask,
  type SpecialTaskFilters,
} from "@/api/biz/specialDiagnosis";

import {
  platformIcons,
  platformNames,
} from "../aiDiagnosisReportDetail/components/reportData";

defineOptions({ name: "specialDiagnosisReport" });

const router = useRouter();
const tokenUsageTask = ref<SpecialTask | null>(null);
const launchPath = "/biz/diagnosis/specialDiagnosis";
const canLaunch = computed(() =>
  router.getRoutes().some((route) => route.path === launchPath),
);

const formatPower = (value: number) => `${Number(value.toFixed(2))} 算力`;
const platformLabel = (value: string) => platformNames[value] ?? value;
const tasks = ref<SpecialTask[]>([]);
const canViewTokenUsage = ref(false);
const canViewTenantReports = ref(false);
const nextTask = ref(0);
const pageCursors = ref([0]);
const filterSearch = ref("");
const filterStatus = ref("");
const filterPlatform = ref("");
const filterDates = ref<[string, string] | null>(null);
const activeFilters = ref<SpecialTaskFilters>({});
const hasFilters = computed(() =>
  Object.values(activeFilters.value).some(Boolean),
);
const statusFilters = [
  { value: "success", label: "成功" },
  { value: "failed", label: "失败" },
  { value: "running", label: "进行中" },
];

function applyFilters(ownOnly = !!activeFilters.value.own_only) {
  if (loadingTasks.value) return;
  const dates = filterDates.value;
  void loadTasks([0], false, {
    own_only: ownOnly || undefined,
    search: filterSearch.value.trim() || undefined,
    status: filterStatus.value || undefined,
    platform: filterPlatform.value || undefined,
    created_from: dates
      ? dayjs(dates[0]).startOf("day").toISOString()
      : undefined,
    created_before: dates
      ? dayjs(dates[1]).add(1, "day").startOf("day").toISOString()
      : undefined,
  });
}

function resetFilters() {
  filterSearch.value = "";
  filterStatus.value = "";
  filterPlatform.value = "";
  filterDates.value = null;
  applyFilters(false);
}

function setReportScope(ownOnly: boolean) {
  if (ownOnly !== !!activeFilters.value.own_only) applyFilters(ownOnly);
}

function taskProgress(task: SpecialTask) {
  const total = task.total + (task.captures_total ?? 0);
  const processed = task.finished + (task.captures_finished ?? 0);
  return total > 0 ? Math.min(100, Math.floor((processed * 100) / total)) : 0;
}

function failedWithoutDevices(task: SpecialTask) {
  return (
    task.funding_status === "active" &&
    task.total > 0 &&
    task.failed === task.total &&
    (task.captures_total ?? 0) > 0 &&
    task.captures_unavailable === task.captures_total
  );
}

function taskStatus(task: SpecialTask) {
  if (task.funding_status === "rejected")
    return { label: "预扣失败", tone: "danger" };
  if (task.funding_status === "funding")
    return { label: "预扣中", tone: "warning" };
  if (task.total > 0 && task.finished >= task.total) {
    if ((task.closed_words ?? 0) > 0 && !task.recovery_words) {
      return {
        label: task.finished > task.failed ? "已结束（部分成功）" : "已结束",
        tone: "danger",
      };
    }
    if (task.failed >= task.total) return { label: "失败", tone: "danger" };
    if (task.failed) return { label: "部分成功", tone: "warning" };
    return { label: "已完成", tone: "success" };
  }
  if (task.analyzing) return { label: "生成报告中", tone: "primary" };
  if (task.collecting) return { label: "采集中", tone: "primary" };
  return { label: "进行中", tone: "primary" };
}

function terminalReportSummary(task: SpecialTask) {
  return `${task.finished - task.failed} 份成功 · ${task.failed} 份失败`;
}

function formatTaskTime(value?: string | null) {
  return value ? dayjs(value).format("YYYY-MM-DD HH:mm") : "—";
}

const taskError = ref("");
const loadingTasks = ref(false);
let taskRequest = 0;
let stopped = false;
let timer: ReturnType<typeof setTimeout> | undefined;

function navigatePage(forward: boolean) {
  const cursors = forward
    ? [...pageCursors.value, nextTask.value]
    : pageCursors.value.slice(0, -1);
  if (loadingTasks.value || !cursors.length || (forward && !nextTask.value))
    return;
  void loadTasks(cursors);
}

async function loadTasks(
  cursors = pageCursors.value,
  quiet = false,
  filters = activeFilters.value,
) {
  const request = ++taskRequest;
  if (!quiet) loadingTasks.value = true;
  try {
    const { data } = await listSpecialTasks(
      cursors[cursors.length - 1],
      filters,
    );
    if (data.code !== 0) throw data;
    if (request !== taskRequest || stopped) return;
    canViewTokenUsage.value = data.result.can_view_token_usage === true;
    canViewTenantReports.value = data.result.can_view_tenant_reports === true;
    tasks.value = data.result.rows;
    pageCursors.value = cursors;
    activeFilters.value = filters;
    nextTask.value = data.result.next;
    taskError.value = "";
  } catch (error: any) {
    if (!quiet && request === taskRequest && !stopped)
      taskError.value = error?.err_msg || "专项记录加载失败";
  } finally {
    if (request === taskRequest) loadingTasks.value = false;
  }
}

const recoveryOpen = ref(false);
const resolving = ref(false);
const recoveryError = ref("");
const recovery = ref<{ task: SpecialTask; action: "retry" | "refund" } | null>(
  null,
);
const recoveryTitle = computed(() =>
  recovery.value?.action === "retry"
    ? "重试生成报告"
    : recovery.value?.task.held_power
      ? "退款并结束"
      : "结束报告",
);

function canResolveReports(row: SpecialTask) {
  return (
    row.is_own !== false &&
    row.funding_status === "active" &&
    row.finished === row.total &&
    (row.recovery_words ?? 0) > 0
  );
}

function handleRecordAction(row: SpecialTask, command: string) {
  if (command === "prefill" && canLaunch.value) {
    void router.push({
      path: launchPath,
      query: { prefill_task_id: String(row.id) },
    });
  } else if (
    (command === "retry" || command === "refund") &&
    canResolveReports(row)
  ) {
    recovery.value = { task: row, action: command };
    recoveryError.value = "";
    recoveryOpen.value = true;
  }
}

async function submitRecovery() {
  const decision = recovery.value;
  if (!decision || !recoveryOpen.value || resolving.value) return;
  resolving.value = true;
  recoveryError.value = "";
  try {
    const { data } = await resolveSpecialReports(
      decision.task.id,
      decision.action,
    );
    if (data.code !== 0) throw data;
    if (stopped) return;
    recoveryOpen.value = false;
    showToastOk(
      decision.action === "retry"
        ? "报告已重新排队"
        : decision.task.held_power
          ? "报告已结束，退款处理中"
          : "报告已结束",
    );
    void loadTasks();
  } catch (error: any) {
    if (!stopped) recoveryError.value = error?.err_msg || "处理失败报告失败";
  } finally {
    resolving.value = false;
  }
}

function openTask(id: number) {
  void router.push({
    path: "/biz/diagnosis/specialDiagnosisReportDetail",
    query: { id: String(id) },
  });
}

async function refresh() {
  if (stopped) return;
  if (
    !loadingTasks.value &&
    tasks.value.some(
      (task) =>
        task.funding_status === "funding" ||
        (task.funding_status === "active" && task.finished < task.total) ||
        (task.pending ?? 0) > (task.held_power ?? 0),
    )
  )
    await loadTasks(pageCursors.value, true);
  if (!stopped) timer = setTimeout(refresh, 5000);
}

onMounted(() => {
  void loadTasks();
  timer = setTimeout(refresh, 5000);
});
onBeforeUnmount(() => {
  stopped = true;
  clearTimeout(timer);
});
</script>

<style scoped>
.records-page {
  display: flex;
  flex-direction: column;
  gap: 12px;
  box-sizing: border-box;
  height: 100%;
  min-height: 0;
  min-width: 0;
  padding: 12px;
  overflow: hidden;
}
.section-heading,
.records-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}
.records-filters {
  display: flex;
  flex: none;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px 12px;
  padding: 12px 16px;
  border-radius: 12px;
  background: var(--el-bg-color-overlay);
}
.record-filter {
  width: 128px;
  min-width: 0;
}
.record-filter-search {
  width: min(100%, 220px);
}
.record-filter-dates {
  width: min(100%, 246px);
}
.record-filter-dates :deep(.el-date-editor) {
  width: 100%;
}
.report-scope {
  display: inline-flex;
  gap: 2px;
  padding: 2px;
  border-radius: 6px;
  background: var(--el-fill-color-light);
}
.report-scope button {
  min-height: 22px;
  padding: 2px 8px;
  border: 0;
  border-radius: 4px;
  background: transparent;
  color: var(--el-text-color-secondary);
  font: inherit;
  font-size: 12px;
  cursor: pointer;
}
.report-scope button[aria-pressed="true"] {
  background: var(--el-bg-color-overlay);
  color: var(--el-color-primary);
  font-weight: 600;
}
.report-scope button:disabled {
  cursor: default;
}
.record-initiator-self {
  color: var(--el-color-primary);
  font-size: 11px;
}
.record-filter-actions {
  display: flex;
  align-items: center;
}
.special-records {
  display: flex;
  flex: 1;
  min-height: 0;
  min-width: 0;
  flex-direction: column;
  padding: 12px 14px 0;
  background: var(--el-bg-color-overlay);
  border-radius: 12px;
}
.records-toolbar {
  flex: none;
  padding: 0 2px 8px;
}
.records-toolbar h2 {
  margin: 0;
  font-size: 14px;
  font-weight: 600;
}
.record-actions {
  display: flex;
  align-items: center;
}
.records-table .record-actions {
  gap: 8px;
}
.retry-fields {
  min-height: 64px;
}
.records-table {
  flex: 1;
  min-height: 0;
}
.records-table :deep(.el-table__cell) {
  padding-block: 6px;
}
.records-table :deep(.cell) {
  line-height: 1.45;
}
.records-footer {
  flex: none;
  min-height: 42px;
  color: var(--el-text-color-secondary);
  font-size: 12px;
}
.record-cell {
  display: grid;
  gap: 2px;
  min-width: 0;
  font-variant-numeric: tabular-nums;
}
.incomplete-platforms ul {
  display: flex;
  flex-wrap: wrap;
  gap: 0 8px;
  margin: 0;
  padding: 0;
  list-style: none;
  font-size: 10px;
}
.incomplete-platforms li {
  white-space: nowrap;
}
.incomplete-platforms li span {
  color: var(--el-color-warning);
  font-variant-numeric: tabular-nums;
}
.incomplete-platforms li .capture-count--none {
  color: var(--el-color-danger);
}
.record-token-usage {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  white-space: nowrap;
}
.record-token-button {
  display: inline-grid;
  place-items: center;
  width: 26px;
  height: 26px;
  padding: 0;
  border: 0;
  border-radius: 4px;
  background: transparent;
  color: var(--el-color-primary);
  cursor: pointer;
}
.record-token-button:hover {
  background: var(--el-color-primary-light-9);
}
.record-token-button:focus-visible {
  outline: 2px solid var(--el-color-primary);
  outline-offset: 1px;
}
.record-progress {
  display: flex;
  align-items: center;
  gap: 6px;
}
.record-progress :deep(.el-progress) {
  flex: 1;
  min-width: 0;
}
.record-cell small {
  color: var(--el-text-color-secondary);
  font-size: 11px;
}
.record-cell small.record-estimate {
  color: var(--el-color-primary);
  white-space: nowrap;
}
.record-cell small.error-text {
  color: var(--el-color-danger);
}
.record-object-meta {
  display: flex;
  align-items: baseline;
  gap: 8px;
  min-width: 0;
}
.record-object-meta strong {
  flex: none;
  color: var(--el-text-color-primary);
}
.record-keyword-list {
  display: grid;
  gap: 2px;
  min-width: 0;
  margin: 0;
  padding: 0;
  list-style: none;
}
.record-keyword-list li {
  color: var(--el-text-color-regular);
  font-size: 11px;
  line-height: 1.5;
}
.record-truncate {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.record-platforms {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px 12px;
  padding-block: 2px;
}
.record-platform {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  min-height: 18px;
  font-size: 11px;
  white-space: nowrap;
}
.record-platform img,
.record-platform-fallback {
  flex: none;
  width: 16px;
  height: 16px;
  border-radius: 50%;
}
.record-platform img {
  object-fit: contain;
}
.record-platform-fallback {
  display: grid;
  place-items: center;
  background: var(--el-fill-color-light);
  color: var(--el-text-color-secondary);
  font-size: 10px;
}
.record-status {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-weight: 600;
}
.record-status::before {
  width: 6px;
  height: 6px;
  background: currentColor;
  border-radius: 50%;
  content: "";
}
.record-status--success {
  color: var(--el-color-success);
}
.record-status--warning {
  color: var(--el-color-warning);
}
.record-status--danger {
  color: var(--el-color-danger);
}
.record-status--primary {
  color: var(--el-color-primary);
}
.record-report-count {
  color: var(--el-text-color-secondary);
}
.record-cell .record-duration--long {
  color: var(--el-color-danger);
}
.record-duration,
.record-times span {
  white-space: nowrap;
}
.record-times small {
  margin-inline-end: 3px;
}
.records-empty {
  display: grid;
  justify-items: center;
  gap: 8px;
  padding: 24px 0;
  color: var(--el-text-color-secondary);
}
.error-text {
  color: var(--el-color-danger);
}
</style>
