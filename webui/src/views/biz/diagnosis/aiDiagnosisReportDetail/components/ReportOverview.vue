<template>
  <section id="report-overview" class="card report-section overview">
    <div class="overview-top">
      <button type="button" class="back" data-pdf-exclude @click="goBack">
        <ArrowLeft :size="15" />返回
      </button>
      <span
        data-pdf-exclude
        :class="[
          'status-label',
          { 'status-label--success': task.status === 7 },
        ]"
        :title="
          task.finish_time
            ? '报告生成于 ' + formatTime(task.finish_time)
            : undefined
        "
        ><i></i>{{ statusNames[task.status] || "诊断报告" }}</span
      >
      <el-button
        class="export-button"
        text
        :loading="exporting"
        data-pdf-exclude
        @click="$emit('export')"
        ><FileDown v-if="!exporting" :size="15" />{{
          exporting ? "正在打开打印设置" : "导出 PDF"
        }}</el-button
      >
    </div>
    <div class="hero-heading">
      <div class="hero-info">
        <div class="overview-title">
          <h1>{{ report.brand_name }}</h1>
          <span class="report-kind">AI 品牌诊断</span
          ><span v-if="task.city_name" class="tag">{{ task.city_name }}</span>
        </div>
        <div class="tags">
          <span
            v-for="keyword in report.industry_keywords"
            :key="keyword"
            class="keyword"
            >{{ keyword }}</span
          >
        </div>
      </div>
      <div class="hero-context">
        <div class="hero-platforms">
          <span class="platforms-label">本次分析平台</span
          ><span
            v-for="platform in stats.platforms"
            :key="platform"
            class="platform-logo"
            :title="platformNames[platform] || platform"
            ><img
              v-if="platformIcons[platform]"
              :src="platformIcons[platform]"
              :alt="platformNames[platform] || platform"
          /></span>
        </div>
        <div class="overview-meta">
          <span>{{ formatTime(task.submit_time) }}</span><span
            v-if="report.ai_duration_sec"
            >耗时 {{ Math.floor(report.ai_duration_sec / 60) }}分{{
              report.ai_duration_sec % 60
            }}秒</span
          ><span v-if="task.consumption_amount" data-pdf-exclude
            >消耗 {{ task.consumption_amount }} 算力</span
          >
        </div>
      </div>
    </div>
    <div class="overview-conclusion">
      <div class="conclusion-copy">
        <span class="conclusion-label">{{
          core ? "AI 综合研判" : "本次结论 · 基于有效样本"
        }}</span>
        <h2>{{ conclusion.title }}</h2>
        <p v-if="!core">{{ conclusion.description }}</p>
        <template v-if="core">
          <details v-if="core.evidence?.length" class="conclusion-evidence">
            <summary>查看研判依据 · {{ core.evidence.length }} 条原文</summary>
            <article
              v-for="(item, index) in core.evidence"
              :key="index"
              class="conclusion-evidence-item"
            >
              <div class="evidence-heading">
                <span class="platform"
                  ><img
                    v-if="platformIcons[item.platform]"
                    :src="platformIcons[item.platform]"
                    alt=""
                  />{{ platformNames[item.platform] || item.platform }}</span
                >
                <span class="muted"
                  >依据 {{ index + 1 }} ·
                  {{ item.kind === "direct" ? "品牌直问" : "自然推荐" }}</span
                >
              </div>
              <p class="evidence-question">{{ item.question }}</p>
              <blockquote>{{ item.quote }}</blockquote>
              <button
                type="button"
                class="evidence-link"
                data-pdf-exclude
                @click="
                  $emit(
                    'navigate',
                    item.kind === 'direct'
                      ? 'direct-question'
                      : 'question-analysis',
                    item.question,
                  )
                "
              >
                查看对应回答<ArrowUpRight :size="13" aria-hidden="true" />
              </button>
            </article>
          </details>
          <div v-if="core.limitations?.length" class="conclusion-limitations">
            <span>判断边界</span>
            <p v-for="limitation in core.limitations" :key="limitation">{{
              limitation
            }}</p>
          </div>
        </template>
        <p
          v-else-if="report.core_diagnosis_status === 'pending'"
          class="conclusion-priority"
          >AI 正在结合回答原文生成综合研判，当前先展示有效样本结论。</p
        >
      </div>
      <div class="conclusion-actions" data-pdf-exclude>
        <button type="button" @click="$emit('navigate', 'next-steps')">
          查看下一步<ArrowUpRight :size="14" aria-hidden="true" />
        </button>
        <button
          v-if="hasDirectAnswers"
          type="button"
          @click="$emit('navigate', 'direct-question')"
        >
          核对品牌主体<ArrowUpRight :size="14" aria-hidden="true" />
        </button>
      </div>
    </div>
    <div class="coverage-summary">
      <p>
        <span v-if="coverage.planned.length"
          >本次配置 {{ coverage.planned.length }} 个平台，</span
        >
        <span v-else>本次未记录计划平台数，</span>
        {{ stats.platforms.length }} 个平台取得可分析的推荐回答，共
        {{ stats.total }} 条。
        <span v-if="coverage.unavailable.length" class="coverage-warning">
          {{ coverage.unavailable.length }} 个平台暂无有效推荐回答，未参与统计。
        </span>
        <span v-if="coverage.incomplete.length" class="coverage-warning">
          {{ coverage.incomplete.length }} 个平台仅部分问题有有效回答。
        </span>
      </p>
      <details v-if="coverage.platforms.length" class="coverage-details">
        <summary>查看检测范围与统计口径</summary>
        <div class="coverage-platforms">
          <span
            v-for="item in coverage.platforms"
            :key="item.platform"
            class="coverage-platform"
          >
            <span class="platform">
              <img
                v-if="platformIcons[item.platform]"
                :src="platformIcons[item.platform]"
                alt=""
              />
              {{ platformNames[item.platform] || item.platform }}
            </span>
            <span
              :class="{ 'coverage-warning': !item.count || item.incomplete }"
            >
              {{ item.count ? `${item.count} 条有效回答` : "暂无有效回答" }}
              <template v-if="item.incomplete"> · 部分问题缺失</template>
            </span>
          </span>
        </div>
        <p class="report-note">
          仅统计本次可分析的自然推荐回答，品牌直问不参与计算。空回答与明确的未完成提示不计入；
          暂无有效回答表示结果未知，不等于未提及品牌，也不据此判断平台故障。
          <template v-if="coverage.questionCount"
            >本次自然推荐问题共 {{ coverage.questionCount }} 道。</template
          >
        </p>
      </details>
    </div>
    <div class="metrics">
      <div class="metric metric--blue">
        <span class="metric-label">本次推荐提及率</span
        ><Target class="metric-icon" :size="21" /><strong
          >{{ stats.total ? stats.rate : "—"
          }}<small v-if="stats.total">%</small></strong
        ><span class="metric-caption">品牌在推荐回答中的出现比例</span>
      </div>
      <div class="metric metric--teal">
        <span class="metric-label">提及回答数</span
        ><MessageSquare class="metric-icon" :size="21" /><strong
          >{{ stats.mentioned }}<small> / {{ stats.total }}</small></strong
        ><span class="metric-caption">按本次可分析回答统计</span>
      </div>
      <div class="metric metric--orange">
        <span class="metric-label">平均排位</span
        ><ChartNoAxesCombined class="metric-icon" :size="21" /><strong>{{
          stats.avgPosition
        }}</strong
        ><span class="metric-caption">仅统计被提及且有排位的回答</span>
      </div>
      <div class="metric metric--purple">
        <span class="metric-label">分析平台数</span
        ><Layers class="metric-icon" :size="21" /><strong
          >{{ stats.platforms.length }}<small> 个</small></strong
        ><span class="metric-caption">有实际推荐回答的平台</span>
      </div>
    </div>

    <details v-if="report.previous_comparison" class="history">
      <summary>查看服务端历史对比</summary>
      <p class="report-note">
        提及率变化
        {{ report.previous_comparison.mention_rate_change ?? "—" }}
        个百分点；平均排位变化
        {{ report.previous_comparison.avg_position_change ?? "—" }}
        位。对比前请核对两次问题与统计口径是否一致。
      </p>
    </details>
  </section>
</template>

<script setup lang="ts">
import { computed } from "vue";
import dayjs from "dayjs";
import {
  ArrowLeft,
  ArrowUpRight,
  FileDown,
  Target,
  MessageSquare,
  ChartNoAxesCombined,
  Layers,
} from "lucide-vue-next";
import { goBack } from "@/utils/route";
import {
  platformIcons,
  platformNames,
  evidenceStats,
  detectionCoverage,
  diagnosisConclusion,
  directQuestionEvidence,
} from "./reportData";
import type {
  DiagnosisReport,
  DiagnosisTask,
  QuestionEvidence,
} from "./reportTypes";
const props = defineProps<{
  report: DiagnosisReport;
  task: DiagnosisTask;
  groups: QuestionEvidence[];
  exporting: boolean;
}>();
defineEmits<{
  (event: "export"): void;
  (event: "navigate", id: string, question?: string): void;
}>();
const stats = computed(() => evidenceStats(props.groups));
const coverage = computed(() => detectionCoverage(props.report, props.groups));
const conclusion = computed(() =>
  diagnosisConclusion(props.report, props.groups),
);
const core = computed(() => {
  const value = props.report.core_diagnosis;
  return value?.core_issue?.trim() && value.summary?.trim() ? value : undefined;
});
const hasDirectAnswers = computed(
  () => directQuestionEvidence(props.report).length > 0,
);
const statusNames: Record<number, string> = {
  1: "已提交",
  2: "服务端排队中",
  3: "客户端排队中",
  4: "处理中",
  5: "已取消",
  6: "服务异常",
  7: "报告已生成",
  9: "报告生成中",
};
const formatTime = (value?: string) =>
  value ? dayjs(value).format("YYYY-MM-DD HH:mm") : "时间未记录";
</script>

<style scoped lang="scss">
.overview-top {
  display: flex;
  align-items: center;
  gap: 14px;
  padding-bottom: 14px;
  border-bottom: 1px solid var(--report-line);
}
.back {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 0;
  border: 0;
  background: none;
  color: var(--report-body);
  cursor: pointer;
  font-size: 12px;
  &:hover {
    color: var(--report-blue);
  }
}
.status-label {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  color: var(--report-muted);
  font-size: 12px;
  i {
    width: 5px;
    height: 5px;
    border-radius: 50%;
    background: currentColor;
  }
  &--success {
    color: var(--report-teal-ink);
  }
}
.export-button {
  margin-left: auto;
  border: 0;
  box-shadow: none;
  background: transparent;
  color: var(--report-blue);
  height: 32px;
  padding: 0 4px;
  &:hover,
  &:focus {
    background: transparent;
    color: var(--report-blue);
  }
  :deep(span) {
    gap: 6px;
  }
}
.hero-heading {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 20px;
  padding: 22px 0 14px;
}
.hero-info {
  min-width: 0;
}
.overview-title {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 12px;
  margin-bottom: 12px;
  h1 {
    margin: 0;
    color: var(--report-text);
    font-size: 30px;
    font-weight: 650;
    line-height: 1.3;
    letter-spacing: -0.5px;
    overflow-wrap: anywhere;
  }
}
.report-kind {
  padding-left: 12px;
  border-left: 0;
  color: var(--report-muted);
  font-size: 12px;
}
.keyword {
  color: var(--report-body);
  font-size: 12px;
  line-height: 1.7;
  &:not(:last-child)::after {
    content: "/";
    color: #b7c9df;
    margin: 0 8px;
  }
}
.hero-context {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 12px;
}
.hero-platforms {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 7px;
}
.platforms-label {
  color: var(--report-body);
  font-size: 12px;
  margin-right: 4px;
}
.platform-logo {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 25px;
  height: 25px;
  background: #fff;
  border: 0;
  border-radius: 6px;
  img {
    width: 17px;
    height: 17px;
    object-fit: contain;
  }
}
.overview-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 8px 16px;
  color: var(--report-muted);
  font-size: 12px;
}
.overview-conclusion {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px 20px;
  margin-top: 4px;
  padding: 16px 0;
  border-top: 1px solid var(--report-line);
  border-bottom: 1px solid var(--report-line);
}
.conclusion-copy {
  flex: 1 1 320px;
  min-width: 0;
  h2 {
    margin: 8px 0;
    color: var(--report-blue);
    font-size: 17px;
    font-weight: 600;
    line-height: 1.6;
  }
  p {
    margin: 0;
    color: var(--report-muted);
    font-size: 12px;
    line-height: 1.85;
    overflow-wrap: anywhere;
  }
}
.conclusion-copy .conclusion-priority {
  margin-top: 10px;
}
.conclusion-findings {
  margin: 10px 0 0;
  padding-left: 17px;
  color: var(--report-body);
  font-size: 12px;
  line-height: 1.85;
  overflow-wrap: anywhere;
}
.conclusion-evidence {
  margin-top: 12px;
  font-size: 12px;
  summary {
    color: var(--report-blue);
    cursor: pointer;
  }
}
.conclusion-evidence-item {
  padding: 12px 0;
  border-bottom: 1px solid var(--report-line);
  .evidence-heading {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px 14px;
  }
  .evidence-question {
    margin-top: 8px;
    color: var(--report-body);
  }
  blockquote {
    margin: 8px 0;
    padding-left: 10px;
    border-left: 2px solid var(--report-purple);
    color: var(--report-body);
    line-height: 1.85;
    white-space: pre-wrap;
    overflow-wrap: anywhere;
  }
}
.evidence-link {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  border: 0;
  padding: 3px 0;
  background: transparent;
  color: var(--report-blue);
  font-size: 12px;
  cursor: pointer;
  &:focus-visible {
    outline: 2px solid var(--report-blue);
    outline-offset: 3px;
  }
}
.conclusion-limitations {
  margin-top: 12px;
  font-size: 11px;
  color: var(--report-muted);
  > span {
    color: var(--report-purple-ink);
    font-weight: 500;
  }
  p {
    font-size: 11px;
    margin-top: 3px;
  }
}
.conclusion-label {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  color: var(--report-purple-ink);
  font-size: 11px;
  font-weight: 500;
  &::before {
    content: "";
    width: 5px;
    height: 5px;
    flex: none;
    border-radius: 50%;
    background: var(--report-purple);
  }
}
.conclusion-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px 14px;
  padding-top: 3px;
  button {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    padding: 4px 0;
    border: 0;
    background: transparent;
    color: var(--report-blue);
    cursor: pointer;
    font-size: 12px;
    line-height: 1.6;
    transition: color 0.16s;
    &:hover {
      color: var(--report-purple-ink);
    }
    &:focus-visible {
      outline: 2px solid var(--report-blue);
      outline-offset: 3px;
    }
  }
}
.coverage-summary {
  margin: 12px 0 18px;
  color: var(--report-muted);
  font-size: 12px;
  line-height: 1.85;
  > p {
    margin: 0;
  }
}
.coverage-warning {
  color: var(--report-amber-ink);
}
.coverage-details {
  margin-top: 5px;
  summary {
    width: fit-content;
    color: var(--report-blue);
    cursor: pointer;
    &:focus-visible {
      outline: 2px solid var(--report-blue);
      outline-offset: 3px;
    }
  }
}
.coverage-platforms {
  display: flex;
  flex-wrap: wrap;
  gap: 8px 20px;
  margin-top: 10px;
}
.coverage-platform {
  display: inline-flex;
  flex-wrap: wrap;
  gap: 4px 8px;
}
.metrics {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 16px;
}
.metric {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 14px;
  min-width: 0;
  padding: 16px 20px;
  border-radius: 10px;
  background: #fff;
  strong {
    color: var(--metric-accent);
    font-size: 32px;
    line-height: 1.1;
    font-weight: 650;
    letter-spacing: -0.5px;
  }
  small {
    color: var(--report-muted);
    font-size: 14px;
    font-weight: 400;
    letter-spacing: 0;
  }
  &:not(:first-child) {
    border-left: 0;
    border-radius: 10px;
  }
}
.metric-label {
  color: var(--report-body);
  font-size: 12px;
  font-weight: 500;
}
.metric-icon {
  position: absolute;
  top: 14px;
  right: 16px;
  color: var(--metric-accent);
}
.metric-caption {
  position: absolute;
  width: 1px;
  height: 1px;
  padding: 0;
  overflow: hidden;
  clip-path: inset(50%);
  white-space: nowrap;
}
.metric--blue {
  --metric-accent: #fff;
  background: var(--report-blue);
  .metric-label,
  strong,
  small {
    color: #fff;
  }
  .metric-icon {
    opacity: 0.7;
  }
}
.metric--teal {
  --metric-accent: var(--report-teal);
  background: var(--report-teal-soft);
  .metric-label {
    color: var(--report-teal-ink);
  }
}
.metric--orange {
  --metric-accent: var(--report-amber);
  background: var(--report-amber-soft);
  .metric-label {
    color: var(--report-amber-ink);
  }
}
.metric--purple {
  --metric-accent: var(--report-purple);
  background: var(--report-purple-soft);
  .metric-label {
    color: var(--report-purple-ink);
  }
}
.history {
  margin-top: 12px;
}
@media (max-width: 900px) {
  .hero-context {
    align-items: flex-start;
  }
  .metrics {
    gap: 10px;
  }
  .metric {
    padding: 14px;
  }
}
@media (max-width: 650px) {
  .hero-heading {
    flex-direction: column;
    align-items: flex-start;
    gap: 16px;
  }
  .overview-title h1 {
    font-size: 26px;
  }
  .metrics {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .metric strong {
    font-size: 28px;
  }
  .metric:nth-child(3) {
    border-left: 0;
  }
}
@media print {
  .metrics {
    grid-template-columns: repeat(4, minmax(0, 1fr));
  }
}
</style>
