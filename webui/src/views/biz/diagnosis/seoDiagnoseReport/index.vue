<template>
  <div class="seo-reports-page">
    <div class="seo-reports-inner">
      <header class="seo-reports-header">
        <h1>SEO 检测报告</h1>
        <div class="seo-header-actions"
          ><button
            type="button"
            class="seo-back-action"
            @click="handleGoCreate(false)"
            ><ArrowLeft :size="16" :stroke-width="1.5" />检测首页</button
          ><button
            type="button"
            class="seo-create-action"
            @click="handleGoCreate(true)"
            >新建检测 <ArrowUpRight :size="16" :stroke-width="1.5" /></button
        ></div>
      </header>
      <el-alert
        v-if="listError"
        class="seo-request-error"
        :title="listError"
        type="warning"
        :closable="false"
        show-icon
      />
      <section class="seo-panel" aria-labelledby="seo-history-title">
        <div class="seo-panel-heading">
          <div class="seo-panel-title"
            ><h2 id="seo-history-title">检测记录</h2
            ><span>共 {{ total }} 条</span></div
          >
          <div class="seo-history-actions">
            <div
              v-if="canViewInitiators"
              class="seo-report-scope"
              role="group"
              aria-label="检测记录查看范围"
            >
              <button
                type="button"
                :aria-pressed="!ownOnly"
                @click="setReportScope(false)"
              >
                {{ reportScope === "platform" ? "全部租户" : "本租户全部" }}
              </button>
              <button
                type="button"
                :aria-pressed="ownOnly"
                @click="setReportScope(true)"
                >只看自己发起的</button
              >
            </div>
            <el-button text :loading="loading" @click="loadTasks"
              ><RefreshCw v-if="!loading" :size="16" :stroke-width="1.5" /><span
                >刷新</span
              ></el-button
            >
          </div>
        </div>
        <div class="seo-records-table">
          <el-table
            v-loading="loading"
            :data="taskList"
            height="100%"
            row-key="id"
            size="small"
          >
            <el-table-column label="检测对象" min-width="220"
              ><template #default="{ row }"
                ><div class="seo-task-site"
                  ><strong>{{ row.brand_name }}</strong
                  ><span :title="row.website">{{ row.website }}</span></div
                ></template
              ></el-table-column
            >
            <el-table-column
              v-if="canViewInitiators"
              label="发起人"
              min-width="150"
            >
              <template #default="{ row }">
                <div class="seo-cell-stack">
                  <span
                    :class="{ 'seo-initiator-self': isOwnTask(row) }"
                    :title="initiatorLabel(row)"
                    >{{ initiatorLabel(row) }}</span
                  >
                  <small
                    v-if="reportScope === 'platform' && row.tenant_id"
                    :title="row.tenant_id"
                    >租户 {{ row.tenant_id }}</small
                  >
                </div>
              </template>
            </el-table-column>
            <el-table-column label="关键词" min-width="200">
              <template #default="{ row }">
                <span class="seo-task-keywords">{{
                  row.keywords.join("、") || "—"
                }}</span>
              </template>
            </el-table-column>
            <el-table-column label="查询范围" width="130"
              ><template #default="{ row }"
                ><div class="seo-cell-stack"
                  ><span
                    class="seo-list-engine"
                    :class="'seo-list-engine--' + row.engine"
                    ><SeoEngineName
                      :engine="row.engine"
                      :label="engineLabel(row.engine)" /></span
                  ><small>前 {{ row.result_limit }} 条结果</small></div
                ></template
              ></el-table-column
            >
            <el-table-column label="任务状态" width="120">
              <template #default="{ row }">
                <div class="seo-cell-stack">
                  <span
                    class="seo-task-status"
                    :class="`seo-task-status--${row.status}`"
                  >
                    <LoaderCircle
                      v-if="row.status === 1"
                      class="seo-running-icon"
                      :size="14"
                      :stroke-width="1.5"
                    />
                    <CircleCheck
                      v-else-if="row.status === 2"
                      :size="14"
                      :stroke-width="1.5"
                    />
                    <CircleAlert
                      v-else-if="row.status > 2"
                      :size="14"
                      :stroke-width="1.5"
                    />
                    <Clock3 v-else :size="14" :stroke-width="1.5" />
                    {{ statusLabel(row.status, row.failed_queries) }}
                  </span>
                  <small
                    v-if="
                      row.status === 2 && row.started_at && row.completed_at
                    "
                  >
                    耗时
                    {{ formatTaskDuration(row.started_at, row.completed_at) }}
                  </small>
                </div>
              </template>
            </el-table-column>
            <el-table-column label="查询进度" width="160"
              ><template #default="{ row }"
                ><div class="seo-cell-stack"
                  ><span
                    >{{ row.completed_queries + row.failed_queries }} /
                    {{ row.total_queries }} 已处理</span
                  ><small v-if="row.failed_queries" class="seo-query-failed"
                    >{{ row.failed_queries }} 条查询失败</small
                  ><small v-else>{{
                    row.status < 2 ? "后台执行中，自动更新" : "查询已结束"
                  }}</small></div
                ></template
              ></el-table-column
            >
            <el-table-column label="任务时间" width="300">
              <template #default="{ row }">
                <dl class="seo-task-times">
                  <dt>提交</dt
                  ><dd
                    ><time>{{ formatTime(row.created_at) }}</time
                    ><small class="seo-relative-time">{{
                      formatRelativeTime(row.created_at)
                    }}</small></dd
                  >
                  <dt>开始</dt
                  ><dd
                    ><time>{{ formatTime(row.started_at) }}</time
                    ><small class="seo-relative-time">{{
                      formatRelativeTime(row.started_at)
                    }}</small></dd
                  >
                  <dt>结束</dt
                  ><dd
                    ><time>{{ formatTime(row.completed_at) }}</time
                    ><small class="seo-relative-time">{{
                      formatRelativeTime(row.completed_at)
                    }}</small></dd
                  >
                </dl>
              </template>
            </el-table-column>
            <el-table-column label="操作" width="136" fixed="right">
              <template #default="{ row }">
                <div class="seo-row-actions">
                  <el-button
                    type="primary"
                    link
                    @click="handleSelectTask(row.id)"
                    >{{ row.status < 2 ? "查看进度" : "查看报告" }}</el-button
                  >
                  <el-button
                    v-if="row.status >= 3"
                    type="warning"
                    link
                    :loading="String(retryingId) === String(row.id)"
                    :disabled="retryingId !== null"
                    @click="handleRetryTask(row)"
                    >重试</el-button
                  >
                </div>
              </template>
            </el-table-column>
            <template #empty
              ><div class="seo-history-empty"
                ><FileSearch :size="32" :stroke-width="1.25" /><h3>{{
                  listError ? "检测记录加载失败" : "还没有检测记录"
                }}</h3
                ><p>{{
                  listError
                    ? "请点击刷新重新加载"
                    : "创建一次检测后，在这里查看执行进度与搜索结果"
                }}</p
                ><el-button
                  v-if="!listError"
                  class="seo-empty-action"
                  @click="handleGoCreate(true)"
                  >创建首次检测</el-button
                ></div
              ></template
            >
          </el-table>
        </div>
        <div v-if="total > pageSize" class="seo-pagination"
          ><el-pagination
            v-model:current-page="page"
            :page-size="pageSize"
            :total="total"
            layout="prev, pager, next"
            small
            @current-change="loadTasks"
        /></div>
      </section>
      <el-dialog
        v-model="retryShow"
        class="seo-retry-dialog"
        title="确认重试检测"
        width="min(640px, calc(100% - 32px))"
        :append-to-body="false"
        :close-on-click-modal="false"
        :close-on-press-escape="retryingId === null"
        :show-close="retryingId === null"
      >
        <template v-if="retryTask">
          <p class="seo-retry-description"
            >每选一个搜索引擎，就用以下配置创建一条新任务。原报告会保留。</p
          >
          <el-descriptions :column="1" border class="seo-retry-fields">
            <el-descriptions-item label="原任务"
              >#{{ retryTask.id }}</el-descriptions-item
            >
            <el-descriptions-item label="官网地址"
              ><span class="seo-retry-url">{{
                retryTask.website
              }}</span></el-descriptions-item
            >
            <el-descriptions-item label="品牌名称">{{
              retryTask.brand_name
            }}</el-descriptions-item>
            <el-descriptions-item label="搜索引擎">
              <el-select
                v-model="selectedRetryEngines"
                multiple
                aria-label="搜索引擎"
                :loading="retryOptionsLoading"
                :disabled="retryOptionsLoading || retryingId !== null"
                style="width: min(100%, 280px)"
              >
                <template #label="{ value, label }"
                  ><SeoEngineName
                    :engine="String(value)"
                    :label="label || String(value)"
                /></template>
                <el-option
                  v-for="engine in retryEngines"
                  :key="engine.value"
                  :label="engine.label"
                  :value="engine.value"
                  :disabled="!engine.enabled"
                >
                  <SeoEngineName :engine="engine.value" :label="engine.label" />
                </el-option>
              </el-select>
              <small v-if="retryOptionsError" class="seo-retry-count">{{
                retryOptionsError
              }}</small>
            </el-descriptions-item>
            <el-descriptions-item label="查询深度"
              >前 {{ retryTask.result_limit }} 条搜索结果</el-descriptions-item
            >
            <el-descriptions-item label="检测关键词"
              ><div class="seo-retry-values"
                ><span v-for="keyword in retryTask.keywords" :key="keyword">{{
                  keyword
                }}</span></div
              ><small class="seo-retry-count"
                >共
                {{ retryTask.keywords.length }}
                个关键词，品牌词额外独立查询</small
              ></el-descriptions-item
            >
            <el-descriptions-item label="跟踪 URL"
              ><div v-if="retryTask.tracked_urls.length" class="seo-retry-urls"
                ><span v-for="url in retryTask.tracked_urls" :key="url">{{
                  url
                }}</span></div
              ><span v-else class="seo-retry-muted"
                >未设置</span
              ></el-descriptions-item
            >
          </el-descriptions>
          <p class="seo-retry-note"
            >确认后在后台重新执行全部查询。
            <template v-if="retryPrice === 0"
              >本次重试<strong class="seo-price-emphasis">免费</strong
              >。</template
            >
            <template v-else-if="retryPrice != null"
              >预计预扣
              <strong class="seo-price-emphasis">{{ retryPower }}</strong>
              算力，检测未完整完成退回算力。</template
            >
            <template v-else>正在核对定价。</template>
            <span
              v-if="(retryPrice ?? 0) > 0"
              class="seo-retry-balance"
              :class="{ 'seo-retry-balance--short': retryBalanceInsufficient }"
            >
              可用算力 {{ retryBalance ?? "—"
              }}{{ retryBalanceInsufficient ? " · 余额不足" : "" }}
            </span>
          </p>
        </template>
        <template #footer
          ><el-button :disabled="retryingId !== null" @click="retryShow = false"
            >取消</el-button
          ><el-button
            type="primary"
            class="seo-confirm-retry"
            :disabled="!canRetryWithEngine"
            :loading="retryingId !== null"
            @click="handleConfirmRetry"
            >确认重试</el-button
          ></template
        >
      </el-dialog>
      <el-drawer
        v-model="reportOpen"
        class="seo-report-drawer"
        title="检测报告"
        size="min(1280px, 100%)"
        :append-to-body="false"
        destroy-on-close
      >
        <template #header>
          <div class="seo-drawer-heading">
            <span
              >检测报告
              <small v-if="selectedId !== null">#{{ selectedId }}</small></span
            >
            <div class="seo-drawer-actions">
              <span class="seo-drawer-hint">{{
                selectedTask && selectedTask.status < 2
                  ? "检测进行中 · 结果自动更新"
                  : "本次检测的搜索结果与分析"
              }}</span>
              <el-button
                v-if="
                  selectedTask &&
                  selectedTask.status >= 2 &&
                  selectedTask.report
                "
                text
                type="primary"
                size="small"
                :icon="Download"
                @click="handleExportPdf"
                >导出 PDF</el-button
              >
            </div>
          </div>
        </template>
        <el-alert
          v-if="detailError"
          class="seo-detail-error"
          :title="detailError"
          type="warning"
          :closable="false"
          show-icon
        />
        <div v-if="selectedTask" class="seo-report-content"
          ><SeoReport :task="selectedTask"
        /></div>
        <el-skeleton
          v-else-if="detailLoading"
          class="seo-detail-skeleton"
          :rows="8"
          animated
        />
        <div v-else-if="detailError" class="seo-detail-retry"
          ><el-button @click="loadTasks">重新加载报告</el-button></div
        >
      </el-drawer>
    </div>
  </div>
</template>

<script setup lang="ts">
import {
  computed,
  onActivated,
  onDeactivated,
  onMounted,
  onUnmounted,
  ref,
  watch,
} from "vue";
import { useRoute, useRouter } from "vue-router";
import { dayjs, ElMessage } from "element-plus";
import {
  ArrowLeft,
  ArrowUpRight,
  CircleAlert,
  CircleCheck,
  Clock3,
  Download,
  FileSearch,
  LoaderCircle,
  RefreshCw,
} from "lucide-vue-next";
import {
  createSeoTask,
  getSeoOptions,
  getSeoTaskDetail,
  getSeoTaskList,
} from "@/api/biz/seoDiagnose";
import type {
  SeoOptions,
  SeoReportScope,
  SeoTask,
  SeoTaskId,
  SeoTaskStatus,
} from "@/api/biz/seoDiagnose";
import { getLocalStoreUserInfo } from "@/utils/auth";
import SeoReport from "../seoDiagnose/components/SeoReport.vue";
import { openSeoReportPrintPreview } from "../seoDiagnose/components/SeoReportPrint";
import SeoEngineName from "../seoDiagnose/components/SeoEngineName.vue";

defineOptions({ name: "seoDiagnoseReport" });

const route = useRoute();
const router = useRouter();
const entryPath = "/biz/diagnosis/seoDiagnose";
let reportPath = "";
const taskList = ref<SeoTask[]>([]);
const total = ref(0);
const page = ref(1);
const pageSize = 10;
const currentUserID = getLocalStoreUserInfo()?.id;
const reportScope = ref<SeoReportScope>("user");
const ownOnly = ref(false);
const canViewInitiators = computed(
  () => reportScope.value === "platform" || reportScope.value === "tenant",
);

function isOwnTask(task: SeoTask): boolean {
  return task.user_id != null && String(task.user_id) === String(currentUserID);
}

function initiatorLabel(task: SeoTask): string {
  if (task.user_id == null) return "—";
  if (isOwnTask(task)) return "我";
  return task.initiator_name || `用户 ${task.user_id}`;
}

function setReportScope(onlyMine: boolean) {
  if (ownOnly.value === onlyMine) return;
  ownOnly.value = onlyMine;
  page.value = 1;
  void loadTasks();
}

function engineLabel(engine: string): string {
  return engine === "baidu" ? "百度" : engine === "bing" ? "Bing" : engine;
}
const loading = ref(false);
const detailLoading = ref(false);
const selectedId = ref<SeoTaskId | null>(null);
const selectedTask = ref<SeoTask | null>(null);
const listError = ref("");
const detailError = ref("");
const retryingId = ref<SeoTaskId | null>(null);
const retryShow = ref(false);
const retryTask = ref<SeoTask | null>(null);
const selectedRetryEngines = ref<string[]>([]);
const retryEngines = ref<SeoOptions["engines"]>([]);
const retryOptionsLoading = ref(false);
const retryOptionsError = ref("");
const retryPrice = ref<number | null>(null);
const retryBalance = ref<number | null>(null);
const retryPower = computed(
  () =>
    Math.round(
      (retryPrice.value ?? 0) * selectedRetryEngines.value.length * 100,
    ) / 100,
);
const retryBalanceInsufficient = computed(
  () => retryBalance.value != null && retryPower.value > retryBalance.value,
);
const canRetryWithEngine = computed(
  () =>
    !retryOptionsLoading.value &&
    selectedRetryEngines.value.length > 0 &&
    (retryPrice.value === 0 ||
      (retryPrice.value != null &&
        retryPrice.value > 0 &&
        retryBalance.value != null &&
        !retryBalanceInsufficient.value)) &&
    selectedRetryEngines.value.every((value) =>
      retryEngines.value.some(
        (engine) => engine.value === value && engine.enabled,
      ),
    ),
);
const pageActive = ref(false);
let disposed = false;
let refreshVersion = 0;
let pollTimer: ReturnType<typeof setTimeout> | undefined;
let requestController: AbortController | undefined;
const reportOpen = computed({
  get: () => pageActive.value && selectedId.value !== null,
  set: (value: boolean) => {
    if (value) return;
    const query = { ...route.query };
    delete query.taskId;
    void router
      .replace({ path: route.path, query })
      .catch((error) => ElMessage.error(getErrorMessage(error)));
  },
});
function statusLabel(status: SeoTaskStatus, failedQueries: number): string {
  if (status === 3 && failedQueries === 0) return "结果待核验";
  return (
    ["排队中", "执行中", "已完成", "部分成功", "失败"][status] || "未知状态"
  );
}
const formatTime = (value: string | number | null) =>
  value && dayjs(value).isValid()
    ? dayjs(value).format("YYYY-MM-DD HH:mm:ss")
    : "—";

function formatRelativeTime(value: string | number | null): string {
  if (value == null || value === "") return "";
  const time = dayjs(value);
  return time.isValid() ? ` (${time.fromNow()})` : "";
}

function formatTaskDuration(
  start: string | number,
  end: string | number,
): string {
  const seconds = dayjs(end).diff(dayjs(start), "second");
  if (!Number.isFinite(seconds) || seconds < 0) return "—";
  if (seconds < 1) return "不足 1 秒";

  const hours = Math.floor(seconds / 3600);
  const minutes = Math.floor(seconds / 60) % 60;
  const parts = [];
  if (hours) parts.push(`${hours} 小时`);
  if (minutes) parts.push(`${minutes} 分`);
  if (seconds % 60) parts.push(`${seconds % 60} 秒`);
  return parts.join(" ");
}

async function handleGoCreate(create: boolean) {
  if (!router.getRoutes().some((item) => item.path === entryPath)) {
    ElMessage.warning("请先配置 SEO 检测菜单并授权");
    return;
  }
  try {
    await router.push({
      path: entryPath,
      query: create ? { create: "1" } : {},
    });
  } catch (error) {
    ElMessage.error(getErrorMessage(error));
  }
}
function handleExportPdf() {
  const task = selectedTask.value;
  if (!task || task.status < 2 || !task.report) return;
  try {
    openSeoReportPrintPreview(task);
    ElMessage.info("请在打印设置中选择“另存为 PDF”");
  } catch (error) {
    ElMessage.error(`PDF 导出失败：${getErrorMessage(error)}`);
  }
}
async function handleSelectTask(id: SeoTaskId) {
  try {
    await router.replace({
      path: route.path,
      query: { ...route.query, taskId: String(id) },
    });
  } catch (error) {
    ElMessage.error(getErrorMessage(error));
  }
}
async function handleRetryTask(task: SeoTask) {
  if (
    task.status < 3 ||
    retryingId.value !== null ||
    !pageActive.value ||
    disposed
  )
    return;
  retryTask.value = {
    ...task,
    keywords: [...task.keywords],
    tracked_urls: [...task.tracked_urls],
  };
  selectedRetryEngines.value = [task.engine];
  retryEngines.value = [
    { label: engineLabel(task.engine), value: task.engine, enabled: true },
  ];
  retryShow.value = true;
  await loadRetryOptions();
}

async function loadRetryOptions() {
  const snapshot = retryTask.value;
  if (!snapshot || !retryShow.value) return;
  retryOptionsError.value = "";
  retryPrice.value = null;
  retryBalance.value = null;
  retryOptionsLoading.value = true;

  try {
    const { data } = await getSeoOptions();
    if (retryTask.value !== snapshot || !retryShow.value) return;
    if (data.code !== 0) throw data;
    retryEngines.value = data.result.engines;
    retryPrice.value = data.result.power_per_engine ?? null;
    retryBalance.value = data.result.available_power ?? null;
    selectedRetryEngines.value = selectedRetryEngines.value.filter((value) =>
      retryEngines.value.some(
        (engine) => engine.value === value && engine.enabled,
      ),
    );
  } catch {
    if (retryTask.value === snapshot && retryShow.value) {
      retryEngines.value = [];
      retryOptionsError.value = "平台或定价加载失败，请重新打开重试。";
    }
  } finally {
    if (retryTask.value === snapshot) retryOptionsLoading.value = false;
  }
}
async function handleConfirmRetry() {
  const task = retryTask.value;
  if (
    !retryShow.value ||
    !canRetryWithEngine.value ||
    !task ||
    task.status < 3 ||
    retryingId.value !== null ||
    !pageActive.value ||
    disposed
  )
    return;
  const engines = [...selectedRetryEngines.value];
  const createdIds: SeoTaskId[] = [];
  const failures: { engine: string; reason: string }[] = [];
  retryingId.value = task.id;

  try {
    for (const engine of engines) {
      try {
        const { data } = await createSeoTask({
          website: task.website,
          brand_name: task.brand_name,
          keywords: [...task.keywords],
          tracked_urls: [...task.tracked_urls],
          engine,
          result_limit: task.result_limit,
        });
        if (data.code !== 0) throw data;
        createdIds.push(data.result.id);
      } catch (error) {
        failures.push({ engine, reason: getErrorMessage(error) });
      }
    }

    if (disposed || !pageActive.value || route.path !== reportPath) return;
    if (failures.length > 0) {
      selectedRetryEngines.value = failures.map(({ engine }) => engine);
      const details = failures
        .map(({ engine, reason }) => `${engineLabel(engine)}（${reason}）`)
        .join("、");
      if (createdIds.length > 0) {
        ElMessage.warning(
          `已发起 ${createdIds.length} 条检测，以下平台提交失败：${details}`,
        );
        page.value = 1;
        await loadTasks();
      } else {
        ElMessage.error(`检测提交失败：${details}`);
      }
      if ((retryPrice.value ?? 0) > 0) await loadRetryOptions();
      return;
    }

    retryShow.value = false;
    retryTask.value = null;
    ElMessage.success(`已重新发起 ${createdIds.length} 条检测`);
    page.value = 1;
    await handleSelectTask(createdIds[0]!);
  } finally {
    retryingId.value = null;
  }
}
function syncRouteTask() {
  const value = route.query.taskId;
  const id = typeof value === "string" && /^\d+$/.test(value) ? value : null;
  if (String(selectedId.value) !== String(id)) {
    selectedId.value = id;
    selectedTask.value = null;
    detailError.value = "";
  }
}
function getErrorMessage(error: unknown): string {
  const value = error as { err_msg?: string; message?: string };
  return value?.err_msg || value?.message || "请求失败，请稍后刷新重试";
}
function stopRefresh() {
  refreshVersion++;
  if (pollTimer) clearTimeout(pollTimer);
  pollTimer = undefined;
  requestController?.abort();
  requestController = undefined;
  loading.value = false;
  detailLoading.value = false;
}
async function loadTasks() {
  stopRefresh();
  if (!pageActive.value || document.hidden || disposed) return;
  const version = refreshVersion;
  const controller = new AbortController();
  requestController = controller;
  loading.value = true;
  detailLoading.value = selectedId.value !== null;
  try {
    try {
      const { data } = await getSeoTaskList(
        { page: page.value, page_size: pageSize, own_only: ownOnly.value },
        controller.signal,
      );
      if (version !== refreshVersion) return;
      if (data.code !== 0) throw data;
      reportScope.value = data.result.report_scope ?? "user";
      taskList.value = data.result.rows || [];
      total.value = data.result.total || 0;
      listError.value = "";
    } catch (error) {
      if (version !== refreshVersion) return;
      listError.value = getErrorMessage(error);
    }
    const taskId = selectedId.value;
    if (taskId !== null) {
      detailLoading.value = true;
      try {
        const { data } = await getSeoTaskDetail(taskId, controller.signal);
        if (version !== refreshVersion || taskId !== selectedId.value) return;
        if (data.code !== 0) throw data;
        selectedTask.value = data.result;
        detailError.value = "";
      } catch (error) {
        if (version !== refreshVersion || taskId !== selectedId.value) return;
        detailError.value = `报告加载失败：${getErrorMessage(error)}`;
      }
    }
  } finally {
    if (version === refreshVersion) {
      loading.value = false;
      detailLoading.value = false;
      requestController = undefined;
      const pending =
        taskList.value.some((task) => task.status < 2) ||
        (selectedTask.value && selectedTask.value.status < 2);
      const hasError = listError.value || detailError.value;
      if (pageActive.value && !document.hidden && (pending || hasError)) {
        pollTimer = setTimeout(
          () => {
            void loadTasks();
          },
          hasError ? 15000 : 5000,
        );
      }
    }
  }
}
function handleVisibility() {
  if (document.hidden) stopRefresh();
  else if (pageActive.value) void loadTasks();
}
function activatePage() {
  if (pageActive.value || disposed) return;
  pageActive.value = true;
  reportPath = route.path;
  syncRouteTask();
  void loadTasks();
}
watch(
  () => route.query.taskId,
  () => {
    if (!pageActive.value || route.path !== reportPath) return;
    syncRouteTask();
    if (selectedId.value !== null) void loadTasks();
  },
);
onMounted(() => {
  document.addEventListener("visibilitychange", handleVisibility);
  activatePage();
});
onActivated(activatePage);
onDeactivated(() => {
  pageActive.value = false;
  retryShow.value = false;
  retryTask.value = null;
  stopRefresh();
});
onUnmounted(() => {
  disposed = true;
  pageActive.value = false;
  stopRefresh();
  document.removeEventListener("visibilitychange", handleVisibility);
});
</script>

<style scoped lang="scss">
.seo-reports-page {
  width: 100%;
  height: 100%;
  min-height: 0;
  min-width: 0;
  overflow: hidden;
  box-sizing: border-box;
  color: var(--el-text-color-primary);
}
.seo-reports-inner {
  display: flex;
  flex-direction: column;
  width: 100%;
  height: 100%;
  min-height: 0;
  padding: 12px;
  box-sizing: border-box;
}
.seo-reports-header {
  flex: none;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px 16px;
  background: var(--el-bg-color-overlay);
  border-radius: 12px;
  padding: 12px 16px;
  margin-bottom: 12px;
  h1 {
    margin: 0;
    font-size: 16px;
    line-height: 1.5;
    font-weight: 500;
  }
  .seo-header-actions {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    min-width: 0;
  }
  button {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    padding: 8px 12px;
    min-height: 36px;
    border: 0;
    border-radius: 8px;
    font: inherit;
    font-size: 12px;
    cursor: pointer;
    transition:
      background-color 180ms ease,
      color 180ms ease;
    &:focus-visible {
      outline: 2px solid #829d52;
      outline-offset: 3px;
    }
  }
  .seo-back-action {
    background: transparent;
    color: var(--el-text-color-secondary);
    &:hover {
      color: var(--el-text-color-primary);
      background: var(--el-fill-color-lighter);
    }
  }
  .seo-create-action {
    background: #d6eea5;
    color: #28321f;
    &:hover {
      background: #c3df89;
    }
  }
}
.seo-request-error {
  flex: none;
  margin-bottom: 12px;
}
.seo-panel {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;
  min-width: 0;
  padding: 20px;
  border-radius: 16px;
  background: var(--el-bg-color-overlay);
  .seo-panel-heading {
    flex: none;
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    margin-bottom: 16px;
    .seo-panel-title {
      display: flex;
      align-items: center;
      gap: 12px;
      h2 {
        font-size: 14px;
        font-weight: 500;
        margin: 0;
      }
      > span {
        font-size: 12px;
        color: var(--el-text-color-secondary);
      }
    }
    .seo-history-actions {
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      gap: 16px;
      > span {
        font-size: 12px;
        color: var(--el-text-color-secondary);
      }
      .el-button {
        color: var(--el-text-color-secondary);
        :deep(> span) {
          gap: 8px;
        }
      }
    }
  }
  .seo-report-scope {
    display: inline-flex;
    flex-wrap: wrap;
    gap: 4px;
    padding: 4px;
    border-radius: 8px;
    background: var(--el-fill-color-lighter);

    button {
      padding: 6px 10px;
      border: 0;
      border-radius: 5px;
      background: transparent;
      color: var(--el-text-color-regular);
      font: inherit;
      font-size: 12px;
      cursor: pointer;
    }
    button[aria-pressed="true"] {
      background: var(--el-color-primary-light-9);
      color: var(--el-color-primary);
      font-weight: 600;
    }
    button:focus-visible {
      outline: 2px solid var(--el-color-primary);
      outline-offset: 1px;
    }
  }
  .seo-records-table {
    flex: 1;
    width: 100%;
    min-width: 0;
    min-height: 0;
  }
  :deep(.el-table) {
    font-size: 12px;
    --el-table-header-bg-color: var(--el-fill-color-lighter);
    --el-table-header-text-color: var(--el-text-color-secondary);
    --el-table-border-color: var(--el-border-color-extra-light);
    th.el-table__cell {
      font-size: 11px;
      font-weight: 400;
      padding: 12px 0;
    }
    td.el-table__cell {
      padding: 16px 0;
    }
  }
  .seo-task-site,
  .seo-cell-stack {
    display: flex;
    flex-direction: column;
    gap: 6px;
    min-width: 0;
    line-height: 1.5;
  }
  .seo-task-site {
    strong {
      font-size: 13px;
      font-weight: 500;
    }
    > span {
      font-size: 11px;
      color: var(--el-text-color-secondary);
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
  }
  .seo-task-keywords {
    white-space: normal;
    overflow-wrap: anywhere;
  }
  .seo-cell-stack small {
    font-size: 11px;
    color: var(--el-text-color-secondary);
  }
  .seo-initiator-self {
    font-size: 11px;
  }
  .seo-cell-stack,
  time {
    font-variant-numeric: tabular-nums;
  }
  .seo-task-times {
    display: grid;
    grid-template-columns: max-content 1fr;
    align-items: baseline;
    gap: 3px 8px;
    margin: 0;
    font-size: 12px;
    line-height: 1.5;
    dt {
      color: var(--el-text-color-secondary);
    }
    dd {
      margin: 0;
      white-space: nowrap;
    }
    .seo-relative-time {
      margin-inline-start: 4px;
      font-size: 11px;
      color: var(--el-text-color-secondary);
    }
  }
  .seo-cell-stack .seo-query-failed {
    color: var(--el-color-danger);
  }
  .seo-task-status {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    white-space: nowrap;
    &.seo-task-status--1 {
      color: var(--el-color-primary);
    }
    &.seo-task-status--2 {
      color: var(--el-color-success);
    }
    &.seo-task-status--3 {
      color: var(--el-color-warning);
    }
    &.seo-task-status--4 {
      color: var(--el-color-danger);
    }
  }
  .seo-row-actions {
    display: flex;
    align-items: center;
    gap: 10px;
    white-space: nowrap;
    .el-button {
      font-size: 13px;
    }
    .el-button + .el-button {
      margin-left: 0;
    }
    .el-button:focus-visible {
      outline: 2px solid currentColor;
      outline-offset: 2px;
    }
  }
  .seo-history-empty {
    display: flex;
    flex-direction: column;
    align-items: center;
    padding: 32px 16px;
    color: var(--el-text-color-secondary);
    text-align: center;
    line-height: 1.8;
    > svg {
      margin-bottom: 8px;
    }
    h3 {
      margin: 0 0 8px;
      color: var(--el-text-color-primary);
      font-size: 15px;
      font-weight: 500;
    }
    p {
      margin: 0 0 16px;
      font-size: 12px;
    }
  }
  .seo-empty-action {
    --el-button-bg-color: #d6eea5;
    --el-button-text-color: #28321f;
    --el-button-border-color: #d6eea5;
    --el-button-hover-bg-color: #c3df89;
    --el-button-hover-text-color: #28321f;
    --el-button-hover-border-color: #c3df89;
  }
  .seo-pagination {
    flex: none;
    display: flex;
    justify-content: flex-end;
    overflow-x: auto;
    margin-top: 16px;
  }
}
:deep(.seo-retry-dialog) {
  border-radius: 16px;
  .el-dialog__title {
    font-size: 16px;
    font-weight: 500;
  }
  .el-dialog__body {
    max-height: 65dvh;
    overflow-y: auto;
  }
  .el-descriptions__label {
    width: 104px;
    font-size: 12px;
    font-weight: 400;
    color: var(--el-text-color-secondary);
  }
  .el-descriptions__content {
    font-size: 12px;
    line-height: 1.8;
    overflow-wrap: anywhere;
  }
}
.seo-list-engine {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  align-self: flex-start;
  width: fit-content;
  padding: 5px 7px;
  border-radius: 50px;
  background: #515b6b;
  color: #fff;
  font-weight: 600;
}
.seo-list-engine--baidu {
  background: #234bd6;
}
.seo-list-engine--bing {
  background: #7139a2;
}

.seo-retry-description {
  margin: 0 0 16px;
  font-size: 12px;
  line-height: 1.8;
  color: var(--el-text-color-secondary);
}
.seo-retry-values {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  > span {
    padding: 2px 8px;
    border-radius: 4px;
    background: var(--el-fill-color);
    overflow-wrap: anywhere;
    min-width: 0;
  }
}
.seo-retry-count {
  display: block;
  margin-top: 8px;
  font-size: 11px;
  color: var(--el-text-color-secondary);
}
.seo-retry-urls {
  display: flex;
  flex-direction: column;
  gap: 8px;
  overflow-wrap: anywhere;
}
.seo-retry-url {
  overflow-wrap: anywhere;
}
.seo-retry-muted {
  color: var(--el-text-color-placeholder);
}
.seo-price-emphasis {
  color: var(--el-color-danger);
  font-weight: 700;
}
.seo-retry-note {
  margin: 16px 0 0;
  padding: 12px;
  border-radius: 8px;
  background: var(--el-fill-color-lighter);
  font-size: 11px;
  line-height: 1.8;
  color: var(--el-text-color-secondary);
}
.seo-retry-balance {
  display: block;
  margin-top: 4px;
}
.seo-retry-balance--short {
  color: var(--el-color-danger);
}
.seo-confirm-retry {
  --el-button-bg-color: #d6eea5;
  --el-button-border-color: #d6eea5;
  --el-button-text-color: #28321f;
  --el-button-hover-bg-color: #c3df89;
  --el-button-hover-border-color: #c3df89;
  --el-button-hover-text-color: #28321f;
}
:deep(.seo-report-drawer) {
  .el-drawer__header {
    padding: 16px 20px;
    margin-bottom: 0;
    border-bottom: 1px solid var(--el-border-color-extra-light);
  }
  .el-drawer__body {
    padding: 0;
    background: var(--el-fill-color-lighter);
    overflow-y: auto;
  }
}
.seo-drawer-heading {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px 16px;
  color: var(--el-text-color-primary);
  font-size: 14px;
  small {
    margin-left: 8px;
    color: var(--el-text-color-secondary);
    font-size: 11px;
  }
  .seo-drawer-hint {
    color: var(--el-text-color-secondary);
    font-size: 11px;
  }
}
.seo-drawer-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: flex-end;
  gap: 6px 12px;
  margin-left: auto;
}
.seo-report-content {
  background: var(--el-bg-color-overlay);
}
.seo-detail-error {
  margin: 16px;
  width: auto;
}
.seo-detail-skeleton,
.seo-detail-retry {
  padding: 24px;
  box-sizing: border-box;
}
.seo-running-icon {
  animation: seo-task-spin 1200ms linear infinite;
}
@keyframes seo-task-spin {
  to {
    transform: rotate(360deg);
  }
}
@media (max-width: 640px) {
  .seo-reports-inner {
    padding: 8px;
  }
  .seo-reports-header {
    padding: 12px;
  }
  .seo-panel {
    padding: 16px 12px;
    .seo-panel-heading .seo-history-actions > span {
      display: none;
    }
  }
}
@media (prefers-reduced-motion: reduce) {
  .seo-running-icon {
    animation: none;
  }
}
</style>
