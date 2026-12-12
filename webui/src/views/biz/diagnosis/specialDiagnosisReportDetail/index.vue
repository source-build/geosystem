<template>
  <main class="detail-page special-report-detail">
    <header class="detail-header">
      <div class="detail-title">
        <el-button link size="small" :icon="ArrowLeft" @click="goBack"
          >返回记录</el-button
        >
        <h1>关键词诊断报告</h1>
        <el-tooltip
          v-if="task"
          :content="`发起于 ${formatDate(task.created_at)}`"
          placement="bottom"
        >
          <span class="task-number" tabindex="0">#{{ task.id }}</span>
        </el-tooltip>
        <span
          v-if="task?.funding_status === 'funding'"
          class="funding-note"
          data-ink="amber"
          >算力预扣中</span
        >
        <span
          v-else-if="task?.funding_status === 'rejected'"
          class="funding-note"
          data-ink="red"
          >算力预扣失败</span
        >
        <span
          v-if="task?.estimated_completion"
          class="detail-estimate"
          data-ink="blue"
          >预计完成
          {{ formatCompletionEstimate(task.estimated_completion) }}</span
        >
      </div>
      <dl v-if="task" class="task-overview" aria-label="任务概览">
        <div
          ><dt>已生成</dt
          ><dd
            ><b data-ink="green">{{ overview.completed }}</b
            ><span> / {{ words.length }}</span></dd
          ></div
        >
        <div v-if="overview.processing"
          ><dt>处理中</dt
          ><dd data-ink="amber">{{ overview.processing }}</dd></div
        >
        <div v-if="overview.failed"
          ><dt>未生成</dt><dd data-ink="red">{{ overview.failed }}</dd></div
        >
        <div v-if="overview.captures"
          ><dt>采集成功</dt
          ><dd
            ><b data-ink="teal">{{ overview.successful }}</b
            ><span> / {{ overview.captures }}</span></dd
          ></div
        >
      </dl>
      <el-button
        class="detail-refresh"
        text
        size="small"
        :icon="RefreshCw"
        :loading="loading"
        @click="loadDetail()"
        >刷新</el-button
      >
    </header>

    <section class="detail-panel" aria-label="关键词诊断结果">
      <div class="detail-toolbar">
        <el-input
          v-model="query"
          clearable
          size="small"
          placeholder="搜索关键词或品牌"
          aria-label="搜索关键词或品牌"
          :prefix-icon="Search"
        />
        <el-select
          v-model="statusFilter"
          size="small"
          aria-label="按报告状态筛选"
        >
          <el-option label="全部报告状态" value="all" />
          <el-option
            v-for="(label, status) in wordStatuses"
            :key="status"
            :label="label"
            :value="status"
          />
        </el-select>
        <el-select
          v-model="mentionFilter"
          size="small"
          aria-label="按品牌提及筛选"
        >
          <el-option label="全部提及结果" value="all" />
          <el-option label="有平台提及" value="mentioned" />
          <el-option label="无平台提及" value="not_mentioned" />
        </el-select>
        <el-select v-model="sortBy" size="small" aria-label="结果排序">
          <el-option label="原始顺序" value="original" />
          <el-option label="提及率从高到低" value="mention_desc" />
          <el-option label="提及率从低到高" value="mention_asc" />
        </el-select>
        <el-button
          v-if="hasFilters"
          link
          size="small"
          type="primary"
          @click="resetFilters"
          >清除筛选</el-button
        >
        <span class="match-count" aria-live="polite"
          >显示 {{ visibleWords.length }} / {{ words.length }} 个关键词</span
        >
      </div>
      <el-alert
        v-if="detailError"
        role="alert"
        :title="detailError"
        type="warning"
        :closable="false"
        show-icon
      />
      <div class="detail-table">
        <el-table
          v-loading="loading"
          :data="pagedWords"
          row-key="id"
          size="small"
          height="100%"
          :scrollbar-tabindex="0"
          style="width: 100%"
          :empty-text="
            loading
              ? '正在加载关键词报告'
              : words.length
                ? '没有符合筛选条件的关键词'
                : detailError
                  ? '报告加载失败，可点击刷新重试'
                  : '暂无关键词记录'
          "
        >
          <el-table-column type="expand" label="洞察" width="54">
            <template #default="{ row }">
              <div class="insight-panel">
                <template v-if="row.insight">
                  <div v-if="row.insight.conclusion" class="insight-section">
                    <strong data-ink="violet">诊断结论</strong
                    ><p>{{ row.insight.conclusion }}</p>
                  </div>
                  <div
                    v-if="row.insight.key_findings?.length"
                    class="insight-section"
                  >
                    <strong data-ink="blue">关键发现</strong>
                    <ul
                      ><li
                        v-for="(item, index) in row.insight.key_findings"
                        :key="index"
                        ><b v-if="item.subject">{{ item.subject }}：</b
                        >{{ item.finding }}</li
                      ></ul
                    >
                  </div>
                  <div
                    v-if="row.insight.platform_gaps?.length"
                    class="insight-section"
                  >
                    <strong data-ink="blue">平台差异</strong>
                    <ul
                      ><li
                        v-for="(gap, index) in row.insight.platform_gaps"
                        :key="index"
                        >{{ gap }}</li
                      ></ul
                    >
                  </div>
                  <div
                    v-if="row.insight.conflicts?.length"
                    class="insight-section"
                  >
                    <strong data-ink="danger"
                      >平台说法不一致（{{
                        row.insight.conflict_count
                      }}
                      处）</strong
                    >
                    <p class="detail-caption"
                      >多个平台对同一事项给出了不同说法，实际情况待核实。</p
                    >
                    <ul class="conflict-list">
                      <li
                        v-for="(item, index) in row.insight.conflicts"
                        :key="index"
                      >
                        <p
                          ><b v-if="item.subject" data-ink="amber"
                            >{{ item.subject }}：</b
                          >{{ item.finding }}</p
                        >
                        <ul v-if="item.evidence?.length" class="detail-caption">
                          <li
                            v-for="(
                              evidence, sourceIndex
                            ) in item.evidence.slice(0, 2)"
                            :key="sourceIndex"
                          >
                            <b class="insight-source"
                              >{{ platformLabel(evidence.platform) }}：</b
                            >{{ evidence.excerpt }}
                          </li>
                        </ul>
                      </li>
                    </ul>
                  </div>
                  <div
                    v-if="row.insight.research_points?.length"
                    class="insight-section"
                  >
                    <strong data-ink="danger"
                      >待核查问题（{{ row.insight.research_count }} 条）</strong
                    >
                    <ul class="research-list">
                      <li
                        v-for="(item, index) in row.insight.research_points"
                        :key="index"
                      >
                        <strong class="insight-question">{{
                          item.issue
                        }}</strong>
                        <p v-if="item.direction"
                          ><b data-ink="blue">核查方向：</b
                          >{{ item.direction }}</p
                        >
                        <p v-if="item.evidence" class="detail-caption"
                          ><b class="insight-source"
                            >{{
                              item.platform
                                ? platformLabel(item.platform) + "原文"
                                : "原文"
                            }}：</b
                          >{{ item.evidence }}</p
                        >
                      </li>
                    </ul>
                  </div>
                  <div
                    v-if="row.insight.competitors?.length"
                    class="insight-section"
                  >
                    <strong data-ink="violet">竞品速览</strong
                    ><p>{{ row.insight.competitors.join("、") }}</p>
                  </div>
                  <div v-if="row.insight.comparison" class="insight-section">
                    <strong data-ink="blue">同词复测</strong>
                    <p
                      >对比任务 #{{ row.insight.comparison.task_id }}：提及率
                      {{
                        formatMetricDelta(
                          row.insight.comparison.mention_rate_change,
                          1,
                        )
                      }}
                      个百分点，明确推荐
                      {{
                        formatMetricDelta(
                          row.insight.comparison.recommended_change,
                        )
                      }}
                      个平台。</p
                    >
                  </div>
                  <p
                    v-if="
                      (row.insight.research_count &&
                        !row.insight.research_points?.length) ||
                      (row.insight.conflict_count &&
                        !row.insight.conflicts?.length)
                    "
                    class="detail-caption"
                  >
                    <span
                      v-if="
                        row.insight.research_count &&
                        !row.insight.research_points?.length
                      "
                      data-ink="danger"
                      >待核查问题 {{ row.insight.research_count }} 条</span
                    >
                    <span
                      v-if="
                        row.insight.conflict_count &&
                        !row.insight.conflicts?.length
                      "
                      data-ink="danger"
                    >
                      · 平台说法不一致 {{ row.insight.conflict_count }} 处</span
                    >
                  </p>
                </template>
                <p v-else class="detail-caption">{{
                  row.status === "done"
                    ? "此报告无结构化洞察，可打开详情查看。"
                    : "当前没有可展开的报告洞察。"
                }}</p>
                <el-button
                  link
                  size="small"
                  type="primary"
                  @click="openWord(row.id)"
                  >查看完整明细</el-button
                >
              </div>
            </template>
          </el-table-column>
          <el-table-column label="关键词与品牌" min-width="205">
            <template #default="{ row }">
              <div class="keyword-cell">
                <button
                  class="keyword-link"
                  data-ink="blue"
                  type="button"
                  @click="openWord(row.id)"
                  >{{ row.keyword }}</button
                >
                <span class="detail-caption"
                  >目标品牌：<strong v-if="row.brand" data-ink="violet">{{
                    row.brand
                  }}</strong
                  ><template v-else>未指定</template></span
                >
                <div v-if="row.capture_progress?.total" class="report-progress">
                  <div class="progress-heading">
                    <strong>采集进度</strong>
                    <span class="detail-caption"
                      >{{ row.capture_progress.finished }}/{{
                        row.capture_progress.total
                      }}
                      项已处理 · 成功
                      <strong class="capture-success-count">{{
                        row.capture_progress.successful
                      }}</strong>
                      项</span
                    >
                  </div>
                  <el-progress
                    :percentage="captureProgressPercent(row.capture_progress)"
                    :stroke-width="5"
                    aria-label="平台采集进度"
                  />
                </div>
                <div class="report-progress">
                  <div class="progress-heading">
                    <strong>报告进度</strong>
                    <span
                      class="report-status"
                      :data-ink="wordStatusInk(row)"
                      >{{
                        row.report_progress?.platform
                          ? "平台分析中"
                          : wordStatus(row.status)
                      }}</span
                    >
                  </div>
                  <span
                    v-if="row.status === 'failed'"
                    class="detail-caption"
                    data-ink="red"
                    >{{ row.failure_reason || "暂无失败原因记录" }}</span
                  >
                  <span
                    v-if="row.report_progress"
                    class="detail-caption"
                    data-ink="blue"
                    role="status"
                    >{{ reportProgressLabel(row.report_progress) }}</span
                  >
                  <el-progress
                    v-if="row.report_progress || row.status === 'done'"
                    :percentage="
                      row.status === 'done'
                        ? 100
                        : reportProgressPercent(row.report_progress)
                    "
                    :status="row.status === 'done' ? 'success' : undefined"
                    :stroke-width="5"
                    aria-label="报告生成进度"
                  />
                </div>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="诊断结果" min-width="288">
            <template #default="{ row }">
              <template
                v-if="row.metrics && row.metrics.analyzed_platforms > 0"
              >
                <div class="mention-result">
                  <strong :data-ink="mentionTone(row.metrics.mention_rate)">{{
                    formatMetric(row.metrics.mention_rate, "%")
                  }}</strong>
                  <span
                    >{{ row.metrics.analyzed_platforms }} 个平台已分析 ·
                    {{ row.metrics.mentioned }} 个提及品牌</span
                  >
                </div>
                <dl class="result-metrics">
                  <div
                    ><dt>平均排位</dt
                    ><dd
                      :data-ink="
                        metricNumber(row.metrics.average_position) !== undefined
                          ? 'amber'
                          : undefined
                      "
                      >{{
                        metricNumber(row.metrics.average_position) === undefined
                          ? "无可核验排位"
                          : formatMetric(row.metrics.average_position)
                      }}</dd
                    ></div
                  >
                  <div
                    ><dt>首位平台</dt
                    ><dd
                      :data-ink="
                        row.metrics.first_position > 0 ? 'amber' : undefined
                      "
                      >{{ row.metrics.first_position }}</dd
                    ></div
                  >
                  <div v-if="row.report_version >= 2"
                    ><dt>前三平台</dt
                    ><dd
                      :data-ink="
                        (row.metrics.top_three ?? 0) > 0 ? 'amber' : undefined
                      "
                      >{{ row.metrics.top_three ?? "—" }}</dd
                    ></div
                  >
                  <div v-if="row.report_version >= 2"
                    ><dt>明确推荐</dt
                    ><dd
                      :data-ink="
                        (row.metrics.recommended ?? 0) > 0 ? 'green' : undefined
                      "
                      >{{ row.metrics.recommended ?? "—" }}</dd
                    ></div
                  >
                  <div
                    ><dt>引用</dt
                    ><dd
                      :data-ink="row.metrics.citations > 0 ? 'teal' : undefined"
                      >{{ row.metrics.citations }}</dd
                    ></div
                  >
                  <div v-if="row.competitor_count != null"
                    ><dt>竞品</dt
                    ><dd
                      :data-ink="
                        row.competitor_count > 0 ? 'violet' : undefined
                      "
                      >{{ row.competitor_count }}</dd
                    ></div
                  >
                </dl>
              </template>
              <span v-else class="detail-caption">{{
                noResultLabel(row)
              }}</span>
            </template>
          </el-table-column>
          <el-table-column label="各平台表现" min-width="300">
            <template #default="{ row }">
              <ul v-if="row.platform_summaries?.length" class="platform-list">
                <li
                  v-for="item in platformSummaries(row)"
                  :key="item.platform"
                  class="platform-row"
                >
                  <span class="platform-name">
                    <img
                      v-if="platformIcons[item.platform]"
                      :src="platformIcons[item.platform]"
                      alt=""
                    />
                    {{ platformLabel(item.platform) }}
                  </span>
                  <div class="platform-body" v-if="item.result">
                    <strong
                      :data-ink="
                        item.result.mentioned == null
                          ? undefined
                          : item.result.mentioned
                            ? 'green'
                            : 'red'
                      "
                      >{{
                        item.result.mentioned == null
                          ? "提及未知"
                          : item.result.mentioned
                            ? "已提及"
                            : "未提及"
                      }}</strong
                    >
                    <span v-if="item.result.position != null" data-ink="amber"
                      >第 {{ item.result.position }} 位</span
                    >
                    <span v-else-if="item.result.recommended" data-ink="green"
                      >明确推荐</span
                    >
                    <span
                      v-if="
                        item.result.sentiment &&
                        item.result.sentiment !== 'unknown' &&
                        sentiments[item.result.sentiment]
                      "
                      :data-ink="
                        item.result.sentiment === 'positive'
                          ? 'green'
                          : item.result.sentiment === 'negative'
                            ? 'red'
                            : undefined
                      "
                      >{{ sentiments[item.result.sentiment] }}</span
                    >
                    <span v-if="item.result.citations"
                      >引用 {{ item.result.citations }}</span
                    >
                  </div>
                  <span
                    v-else
                    class="detail-caption platform-capture-status"
                    :data-ink="captureTone(item.status)"
                  >
                    {{ captureStatuses[item.status] ?? "状态未知" }}
                  </span>
                  <small
                    v-if="item.status === 'failed'"
                    class="platform-capture-reason detail-caption"
                    >{{
                      item.capture_failure_reason || "暂无失败原因记录"
                    }}</small
                  >
                  <small
                    v-if="item.result?.competitors?.length"
                    class="platform-competitors"
                    >竞品：{{ item.result.competitors.join("、") }}</small
                  >
                </li>
              </ul>
              <span v-else class="detail-caption">{{
                row.capture_progress?.total
                  ? "平台明细请在详情查看"
                  : "暂无采集记录"
              }}</span>
            </template>
          </el-table-column>
          <el-table-column
            label="AI 总评"
            min-width="235"
            class-name="summary-cell"
          >
            <template #default="{ row }">
              <div v-if="row.insight?.conclusion" class="summary-block">
                <strong data-ink="violet">诊断结论</strong>
                <p class="summary-text">{{ row.insight.conclusion }}</p>
              </div>
              <span v-else class="detail-caption">{{
                row.status === "done" ? "暂无总评摘要" : noResultLabel(row)
              }}</span>
              <div v-if="row.insight" class="summary-meta">
                <span
                  v-if="row.insight.comparison"
                  :data-ink="
                    comparisonTone(row.insight.comparison.mention_rate_change)
                  "
                  >复测
                  {{
                    formatMetricDelta(
                      row.insight.comparison.mention_rate_change,
                      1,
                    )
                  }}
                  个百分点</span
                >
                <span v-if="row.insight.conflict_count" data-ink="amber"
                  >平台说法不一致 {{ row.insight.conflict_count }} 处</span
                >
                <span v-if="row.insight.research_count" data-ink="blue"
                  >待核查问题 {{ row.insight.research_count }} 条</span
                >
              </div>
            </template>
          </el-table-column>
          <el-table-column label="时间" width="194">
            <template #default="{ row }">
              <dl class="word-time">
                <div
                  ><dt>提交</dt><dd>{{ formatDate(row.created_at) }}</dd></div
                >
                <div
                  ><dt>结束</dt
                  ><dd>{{
                    wordFinished(row) ? formatDate(row.updated_at) : "尚未结束"
                  }}</dd></div
                >
                <div v-if="wordFinished(row)"
                  ><dt>总耗时</dt
                  ><dd class="word-time-duration" data-ink="blue">{{
                    formatDuration(row.created_at, row.updated_at)
                  }}</dd></div
                >
              </dl>
            </template>
          </el-table-column>
          <el-table-column
            v-if="canViewTokenUsage"
            label="Token 用量"
            width="120"
            align="center"
          >
            <template #default="{ row }">
              <div class="token-cell">
                <div class="token-cell-heading">
                  <strong
                    :title="
                      tokenValue(row.total_tokens, wordUsageReported(row))
                    "
                    >{{
                      formatTokens(row.total_tokens, wordUsageReported(row))
                    }}</strong
                  >
                  <el-tooltip
                    content="查看关键词 Token 调用明细"
                    placement="top"
                  >
                    <button
                      type="button"
                      class="token-detail-button"
                      aria-label="查看关键词 Token 调用明细"
                      @click="tokenUsageWord = row"
                    >
                      <History :size="14" aria-hidden="true" />
                    </button>
                  </el-tooltip>
                </div>
                <small
                  v-if="(row.model_calls ?? 0) > 0"
                  title="批量调用的次数只计入一个关键词，完整参与记录见明细"
                  >计入 {{ row.model_calls }} 次调用</small
                >
              </div>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="85" fixed="right" align="center">
            <template #default="{ row }"
              ><el-button
                link
                size="small"
                type="primary"
                @click="openWord(row.id)"
                >{{
                  row.status === "done" ? "查看报告" : "查看明细"
                }}</el-button
              ></template
            >
          </el-table-column>
        </el-table>
      </div>
      <footer class="detail-pagination">
        <el-pagination
          v-model:current-page="page"
          v-model:page-size="pageSize"
          :page-sizes="[10, 20, 50]"
          :total="visibleWords.length"
          layout="total, sizes, prev, pager, next"
          :pager-count="5"
          small
          background
        />
      </footer>
    </section>
    <TokenUsageDialog
      v-if="canViewTokenUsage"
      :task="tokenUsageWord ? task : null"
      :word="tokenUsageWord"
      @close="tokenUsageWord = null"
    />
  </main>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, shallowRef, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { goBack } from "@/utils/route";
import dayjs from "dayjs";
import {
  formatCompletionEstimate,
  formatDuration,
} from "../specialDiagnosisReport/reportTime";
import { formatTokens, tokenValue } from "../specialDiagnosisReport/tokenUsage";
import TokenUsageDialog from "../specialDiagnosisReport/TokenUsageDialog.vue";
import { ArrowLeft, History, RefreshCw, Search } from "lucide-vue-next";
import { formatMetric, formatMetricDelta, metricNumber } from "./reportMetrics";
import {
  getSpecialTask,
  type SpecialAnswer,
  type SpecialTask,
  type SpecialWord,
} from "@/api/biz/specialDiagnosis";
import { reportProgressLabel, reportProgressPercent } from "./reportProgress";
import {
  platformIcons,
  platformNames,
} from "../aiDiagnosisReportDetail/components/reportData";

defineOptions({ name: "specialDiagnosisReportDetail" });

const route = useRoute();
const router = useRouter();
const taskId = computed(() => {
  const value = Number(route.query.id);
  return Number.isSafeInteger(value) && value > 0 ? value : null;
});
const task = ref<SpecialTask | null>(null);
const tokenUsageWord = ref<SpecialWord | null>(null);
const wordUsageReported = (word: SpecialWord) =>
  Number(word.total_tokens) > 0 ? 1 : word.usage_reported_calls;
const words = shallowRef<SpecialWord[]>([]);
const query = ref("");
const statusFilter = ref("all");
const mentionFilter = ref("all");
const sortBy = ref("original");
const page = ref(1);
const pageSize = ref(10);
const loading = ref(false);
const detailError = ref("");
const canViewTokenUsage = ref(false);

const overview = computed(() => {
  const summary = {
    completed: 0,
    failed: 0,
    processing: 0,
    captures: 0,
    successful: 0,
  };
  for (const word of words.value) {
    if (word.status === "done") summary.completed++;
    else if (word.status === "failed" || word.status === "closed")
      summary.failed++;
    else summary.processing++;
    summary.captures += word.capture_progress?.total ?? 0;
    summary.successful += word.capture_progress?.successful ?? 0;
  }
  return summary;
});
const hasFilters = computed(
  () =>
    !!query.value ||
    statusFilter.value !== "all" ||
    mentionFilter.value !== "all" ||
    sortBy.value !== "original",
);
const analyzedMetrics = (word: SpecialWord) =>
  word.metrics && word.metrics.analyzed_platforms > 0
    ? word.metrics
    : undefined;
const visibleWords = computed(() => {
  const value = query.value.trim().toLowerCase();
  const rows = words.value.filter((word) => {
    if (
      !word.keyword.toLowerCase().includes(value) &&
      !(word.brand || "").toLowerCase().includes(value)
    )
      return false;
    if (statusFilter.value !== "all" && word.status !== statusFilter.value)
      return false;
    if (mentionFilter.value === "all") return true;
    const metrics = analyzedMetrics(word);
    return (
      !!metrics &&
      (mentionFilter.value === "mentioned"
        ? Number(metrics.mentioned) > 0
        : metricNumber(metrics.mentioned) === 0)
    );
  });
  if (sortBy.value === "original") return rows;
  const direction = sortBy.value === "mention_asc" ? 1 : -1;
  return rows.sort((a, b) => {
    const aRate = metricNumber(analyzedMetrics(a)?.mention_rate);
    const bRate = metricNumber(analyzedMetrics(b)?.mention_rate);
    if (aRate == null) return bRate == null ? 0 : 1;
    if (bRate == null) return -1;
    return (aRate - bRate) * direction;
  });
});
const pagedWords = computed(() =>
  visibleWords.value.slice(
    (page.value - 1) * pageSize.value,
    page.value * pageSize.value,
  ),
);
watch([query, statusFilter, mentionFilter, sortBy, pageSize], () => {
  page.value = 1;
});
watch(
  () => visibleWords.value.length,
  (count) => {
    page.value = Math.min(
      page.value,
      Math.max(1, Math.ceil(count / pageSize.value)),
    );
  },
);
function resetFilters() {
  query.value = "";
  statusFilter.value = "all";
  mentionFilter.value = "all";
  sortBy.value = "original";
  page.value = 1;
}
const formatDate = (date?: string | null) =>
  date && dayjs(date).isValid() ? dayjs(date).format("YYYY-MM-DD HH:mm") : "—";
function captureProgressPercent(
  progress: NonNullable<SpecialWord["capture_progress"]>,
) {
  return progress.total > 0
    ? Math.min(100, Math.round((100 * progress.finished) / progress.total))
    : 0;
}
const wordFinished = (word: SpecialWord) =>
  word.status === "done" ||
  word.status === "failed" ||
  word.status === "closed";
const wordStatuses: Record<SpecialWord["status"], string> = {
  collecting: "采集中",
  pending: "报告待处理",
  running: "生成报告中",
  done: "报告已生成",
  failed: "失败 · 未生成报告",
  closed: "已结束",
};
const wordStatus = (status: SpecialWord["status"]) =>
  wordStatuses[status] ?? "未知";
function wordStatusInk(word: SpecialWord) {
  if (word.status === "done") return "green";
  if (word.status === "failed") return "red";
  if (
    word.report_progress?.platform ||
    word.status === "collecting" ||
    word.status === "running"
  )
    return "amber";
  return undefined;
}
const noResultLabel = (word: SpecialWord) => {
  if (word.status === "done") return "暂无结构化指标";
  if (word.status === "failed" || word.status === "closed")
    return wordStatus(word.status);
  return "报告生成后可查看";
};
const platformSummaries = (word: SpecialWord) => word.platform_summaries ?? [];
const mentionTone = (value: number | string) => {
  const rate = metricNumber(value);
  if (rate === undefined) return undefined;
  return rate >= 50 ? "green" : rate >= 10 ? "blue" : "red";
};
const comparisonTone = (change: number) => {
  const rounded = Number(metricNumber(change)?.toFixed(1) ?? 0);
  return rounded > 0 ? "green" : rounded < 0 ? "red" : undefined;
};
const captureTone = (status: SpecialAnswer["status"]) => {
  if (status === "done") return "green";
  if (status === "running") return "blue";
  if (status === "queued" || status === "timeout") return "amber";
  if (status === "failed" || status === "unavailable") return "red";
  return undefined;
};
const captureStatuses: Record<SpecialAnswer["status"], string> = {
  waiting: "待安排",
  queued: "排队中",
  running: "采集中",
  done: "已采集",
  failed: "采集失败",
  timeout: "排队超时",
  unavailable: "无在线设备",
};

const sentiments: Record<string, string> = {
  positive: "正面",
  neutral: "中性",
  negative: "负面",
  unknown: "未知",
};
const platformLabel = (value: string) => platformNames[value] ?? value;

let detailRequest = 0;
let stopped = false;
let timer: ReturnType<typeof setTimeout> | undefined;

async function loadDetail(quiet = false) {
  const id = taskId.value;
  if (id === null) {
    detailError.value = "任务 ID 无效";
    return;
  }
  const request = ++detailRequest;
  if (!quiet) loading.value = true;
  try {
    const { data } = await getSpecialTask(id, false, true);
    if (data.code !== 0) throw data;
    if (request !== detailRequest || stopped) return;
    task.value = data.result.task;
    words.value = data.result.words;
    canViewTokenUsage.value = data.result.can_view_token_usage === true;
    detailError.value = "";
  } catch (error: any) {
    if (!quiet && request === detailRequest && !stopped)
      detailError.value = error?.err_msg || "关键词报告加载失败";
  } finally {
    if (request === detailRequest) loading.value = false;
  }
}

function openWord(id: number) {
  if (taskId.value === null) return;
  void router.push({
    path: "/biz/diagnosis/specialDiagnosisReportWord",
    query: { task: String(taskId.value), word: String(id) },
  });
}

async function refresh() {
  if (stopped) return;
  if (
    !loading.value &&
    words.value.some(
      (word) => !["done", "failed", "closed"].includes(word.status),
    )
  )
    await loadDetail(true);
  if (!stopped) timer = setTimeout(refresh, 5000);
}

watch(
  taskId,
  () => {
    ++detailRequest;
    task.value = null;
    words.value = [];
    resetFilters();
    loading.value = false;
    detailError.value = "";
    canViewTokenUsage.value = false;
    void loadDetail();
  },
  { immediate: true },
);
timer = setTimeout(refresh, 5000);
onBeforeUnmount(() => {
  stopped = true;
  clearTimeout(timer);
});
</script>

<style scoped>
.detail-page {
  --report-ink-blue: #0057df;
  --report-ink-green: var(--el-color-success, #21ba45);
  --report-ink-red: #d01846;
  --report-ink-amber: #b34f00;
  --report-ink-teal: #007782;
  --report-ink-violet: #7d23cd;
  display: flex;
  flex-direction: column;
  gap: 8px;
  height: 100%;
  min-height: 0;
  min-width: 0;
  box-sizing: border-box;
  padding: 8px;
  overflow: hidden;
}
:global(html.dark .special-report-detail) {
  --report-ink-blue: #6da7ff;
  --report-ink-red: #ff7399;
  --report-ink-amber: #ffb352;
  --report-ink-teal: #32dddd;
  --report-ink-violet: #c69aff;
}
.detail-title,
.detail-toolbar {
  display: flex;
  align-items: center;
  gap: 8px;
}
.detail-header {
  display: grid;
  grid-template-columns: auto minmax(0, 1fr) auto;
  align-items: center;
  gap: 4px 12px;
  flex: none;
  min-height: 36px;
  box-sizing: border-box;
  padding: 4px 10px;
  border-radius: 8px;
  background: var(--el-bg-color-overlay);
}
.detail-title,
.detail-toolbar {
  flex-wrap: wrap;
}
.detail-title h1 {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
}
.detail-estimate {
  font-size: 12px;
  white-space: nowrap;
}
.task-number,
.match-count,
.detail-caption {
  color: var(--el-text-color-secondary);
}
.task-number,
.funding-note,
.match-count {
  font-size: 12px;
}
.funding-note {
  font-weight: 600;
}
.detail-refresh {
  grid-column: 3;
  grid-row: 1;
}
.task-overview {
  display: flex;
  flex-wrap: wrap;
  justify-content: end;
  align-items: baseline;
  gap: 2px 14px;
  margin: 0;
}
.task-overview > div {
  display: flex;
  align-items: baseline;
  gap: 4px;
  white-space: nowrap;
}
.task-overview dt,
.task-overview dd > span {
  color: var(--el-text-color-secondary);
  font-size: 12px;
  font-weight: 400;
}
.task-overview dd {
  margin: 0;
  font-size: 13px;
  font-weight: 650;
  font-variant-numeric: tabular-nums;
}
.detail-panel {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;
  min-width: 0;
  padding: 8px 10px;
  border-radius: 8px;
  background: var(--el-bg-color-overlay);
}
.detail-toolbar {
  padding-bottom: 6px;
}
.detail-toolbar .el-input {
  width: min(100%, 230px);
}
.detail-toolbar .el-select {
  width: 136px;
  max-width: 100%;
}
.match-count {
  margin-inline-start: auto;
}
.detail-table {
  flex: 1;
  min-height: 0;
  min-width: 0;
}
.detail-table
  :deep(.el-table__body-wrapper > .el-scrollbar > .el-scrollbar__bar) {
  display: none;
}
.detail-table
  :deep(.el-table__body-wrapper > .el-scrollbar > .el-scrollbar__wrap) {
  scrollbar-width: none;
  overscroll-behavior: contain;
}
.detail-table
  :deep(
    .el-table__body-wrapper
      > .el-scrollbar
      > .el-scrollbar__wrap::-webkit-scrollbar
  ) {
  display: none;
}
.detail-table :deep(.el-table) {
  --el-table-row-hover-bg-color: transparent;
}
.detail-table :deep(.el-table__body tr:hover > td.el-table__cell) {
  background-color: transparent;
}
.detail-table :deep(.el-table__cell) {
  vertical-align: middle;
}
.detail-table :deep(th.el-table__cell) {
  padding-block: 6px;
  background: var(--el-fill-color-light);
}
.detail-table :deep(.cell) {
  font-size: 12px;
  line-height: 1.4;
  font-variant-numeric: tabular-nums;
}
.detail-caption {
  display: block;
  margin: 0;
  font-size: 12px;
  overflow-wrap: anywhere;
}
.report-progress {
  display: grid;
  gap: 4px;
  width: min(100%, 240px);
  margin-top: 4px;
}
.progress-heading {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 2px 8px;
  font-size: 11px;
}
.keyword-cell {
  display: grid;
  justify-items: start;
  gap: 3px;
}
.keyword-cell .detail-caption {
  font-size: 11px;
}
.report-status {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  min-height: 18px;
  font-size: 11px;
  font-weight: 600;
  white-space: nowrap;
}
.report-status:not([data-ink]) {
  color: var(--el-text-color-secondary);
}
.report-status::before {
  content: "";
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: currentColor;
}
.keyword-link {
  border: 0;
  padding: 0;
  background: none;
  cursor: pointer;
  font: inherit;
  font-weight: 600;
  text-align: start;
  overflow-wrap: anywhere;
}
.keyword-link:hover {
  text-decoration: underline;
}
.keyword-link:focus-visible {
  outline: 2px solid var(--el-color-primary);
  outline-offset: 2px;
  border-radius: 2px;
}
.mention-result {
  display: flex;
  align-items: baseline;
  flex-wrap: wrap;
  gap: 2px 8px;
}
.mention-result strong {
  font-size: 24px;
  font-weight: 700;
  line-height: 1.2;
  font-variant-numeric: tabular-nums;
}
.mention-result span {
  color: var(--el-text-color-secondary);
  font-size: 11px;
}
.result-metrics {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 4px 8px;
  margin: 6px 0 0;
  font-size: 11px;
}
.result-metrics > div {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 4px;
  box-sizing: border-box;
  min-height: 26px;
  padding: 4px 9px;
  border-radius: 4px;
  background: var(--el-fill-color-light);
}
.result-metrics dt {
  color: var(--el-text-color-secondary);
}
.result-metrics dd {
  margin: 0;
  font-weight: 600;
  white-space: nowrap;
}
.capture-success-count {
  color: var(--el-color-success);
}
.platform-list {
  display: grid;
  gap: 0;
  margin: 0;
  padding: 0;
  list-style: none;
}
.platform-row {
  display: grid;
  grid-template-columns: 88px minmax(0, 1fr);
  gap: 2px 8px;
  align-items: start;
  padding-block: 4px;
  border-bottom: 1px solid var(--el-border-color-extra-light);
}
.platform-row:first-child {
  padding-top: 0;
}
.platform-row:last-child {
  padding-bottom: 0;
  border-bottom: 0;
}
.platform-name {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-weight: 600;
}
.platform-name img {
  width: 15px;
  height: 15px;
  flex: none;
  border-radius: 4px;
  object-fit: contain;
}
.platform-body {
  display: flex;
  flex-wrap: wrap;
  gap: 2px 7px;
  font-size: 11px;
  color: var(--el-text-color-secondary);
}
.platform-row .platform-capture-status {
  font-size: 11px;
}
.platform-body strong {
  font-weight: 600;
}
.platform-capture-reason {
  grid-column: 1 / -1;
  padding-inline-start: 20px;
  font-size: 11px;
}
.platform-competitors {
  grid-column: 1 / -1;
  padding-inline-start: 20px;
  font-size: 11px;
  color: var(--el-text-color-secondary);
  overflow-wrap: anywhere;
}
.word-time {
  display: grid;
  gap: 4px;
  margin: 0;
  font-size: 11px;
  line-height: 1.45;
  font-variant-numeric: tabular-nums;
}
.word-time > div {
  display: grid;
  grid-template-columns: 3em minmax(0, 1fr);
  column-gap: 8px;
  align-items: baseline;
}
.word-time dt {
  color: var(--el-text-color-secondary);
}
.word-time dd {
  margin: 0;
  white-space: nowrap;
}
.word-time-duration {
  font-weight: 600;
}
.token-cell {
  display: grid;
  justify-items: center;
  gap: 2px;
}
.token-cell-heading {
  display: flex;
  align-items: center;
  gap: 4px;
}
.token-detail-button {
  display: inline-grid;
  place-items: center;
  padding: 0;
  width: 16px;
  height: 16px;
  border: 0;
  border-radius: 4px;
  color: var(--el-color-primary);
  background: transparent;
  cursor: pointer;
}
.token-detail-button svg {
  transform: translateY(-1px);
}
.token-detail-button:hover {
  background: var(--el-color-primary-light-9);
}
.token-detail-button:focus-visible {
  outline: 2px solid var(--el-color-primary);
  outline-offset: 1px;
}
.token-cell strong {
  font-weight: 650;
  font-variant-numeric: tabular-nums;
}
.token-cell small {
  color: var(--el-text-color-secondary);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
}
.summary-block {
  display: grid;
  gap: 4px;
}
.summary-block > strong {
  font-size: 11px;
  font-weight: 600;
}
.summary-text {
  display: -webkit-box;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 4;
  overflow: hidden;
  overflow-wrap: anywhere;
  margin: 0;
}
.summary-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 12px;
  margin-top: 8px;
  color: var(--el-text-color-secondary);
  font-size: 12px;
  font-weight: 600;
}
.insight-panel {
  display: grid;
  gap: 8px;
  min-width: 0;
  padding: 6px 16px;
  overflow-wrap: anywhere;
}
.insight-panel .el-button {
  justify-self: start;
}
.insight-section {
  display: grid;
  gap: 4px;
  color: var(--el-text-color-primary);
}
.insight-section > strong {
  font-size: 13px;
  font-weight: 700;
}
.insight-question,
.insight-section b:not([data-ink]) {
  font-weight: 650;
}
.insight-section .detail-caption {
  color: var(--el-text-color-secondary);
}
.insight-section .insight-source {
  color: var(--el-text-color-primary);
}
.insight-section p,
.insight-section ul {
  margin: 0;
}
.insight-section ul {
  padding-inline-start: 18px;
}
.conflict-list,
.research-list {
  display: grid;
  gap: 6px;
}
.detail-pagination {
  display: flex;
  flex: none;
  justify-content: end;
  padding-top: 10px;
  overflow: auto;
}
@media (max-width: 900px) {
  .detail-header {
    grid-template-columns: minmax(0, 1fr) auto;
  }
  .detail-refresh {
    grid-column: 2;
  }
  .task-overview {
    grid-column: 1 / -1;
    grid-row: 2;
    justify-content: start;
  }
}
@media (max-width: 600px) {
  .detail-toolbar .el-input {
    flex: 1 1 150px;
  }
  .detail-toolbar .el-select {
    flex: 1 1 122px;
  }
  .detail-pagination {
    justify-content: start;
  }
}
[data-ink="blue"] {
  --report-text-ink: var(--report-ink-blue);
}
[data-ink="green"] {
  --report-text-ink: var(--report-ink-green);
}
[data-ink="danger"] {
  --report-text-ink: var(--el-color-danger);
}
[data-ink="red"] {
  --report-text-ink: var(--report-ink-red);
}
[data-ink="amber"] {
  --report-text-ink: var(--report-ink-amber);
}
[data-ink="teal"] {
  --report-text-ink: var(--report-ink-teal);
}
[data-ink="violet"] {
  --report-text-ink: var(--report-ink-violet);
}
.detail-page [data-ink] {
  color: var(--report-text-ink, var(--el-text-color-primary));
}
</style>
