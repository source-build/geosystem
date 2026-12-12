<template>
  <div ref="pageRef" class="optimize-report-page" v-loading="loading">
    <template v-if="detail">
      <header class="topbar">
        <button class="back-btn" type="button" @click="returnToDiagnosis">
          <svg
            viewBox="0 0 24 24"
            width="15"
            height="15"
            fill="none"
            stroke="currentColor"
            stroke-width="2.2"
            stroke-linecap="round"
            stroke-linejoin="round"
          >
            <path d="m15 18-6-6 6-6" />
          </svg>
          返回诊断报告
        </button>
        <div class="topbar-title">
          <h1>AI 引用增长方案</h1>
          <span
            >方案 #{{ detail.id }} · 诊断任务 #{{
              detail.diagnose_task_id || "--"
            }}</span
          >
        </div>
        <div class="topbar-side">
          <span
            :class="['status-pill', `status-pill--${Number(detail.status)}`]"
            ><i></i>{{ statusMeta.label }}</span
          >
          <span class="topbar-meta"
            >{{ detail.power ?? "--" }} 算力 ·
            {{ powerStatusLabel(detail.power_status) }}</span
          >
        </div>
      </header>

      <section v-if="isGenerating" class="notice notice--generating">
        <el-icon class="is-loading"><Loading /></el-icon>
        <div class="notice-copy">
          <strong>{{ statusMeta.label }} · {{ progress }}%</strong>
          <p>正在依次生成内容资产、权威建设与执行计划，完成后本页自动更新。</p>
        </div>
        <el-progress
          class="notice-progress"
          :percentage="progress"
          :show-text="false"
          :stroke-width="6"
        />
      </section>
      <section v-if="isFailed" class="notice notice--failed">
        <el-icon><CircleCloseFilled /></el-icon>
        <div class="notice-copy">
          <strong>方案生成未完成 · 停留在 {{ progress }}%</strong>
          <p>{{
            detail.failure_reason ||
            "生成过程中出现异常，算力状态请以当前记录为准。"
          }}</p>
        </div>
      </section>

      <template v-if="hasReportContent">
        <nav class="chip-nav">
          <button
            v-for="section in visibleSections"
            :key="section.id"
            type="button"
            :class="{ 'is-active': activeSection === section.id }"
            @click="scrollToSection(section.id)"
          >
            {{ section.label
            }}<small v-if="section.count">{{ section.count }}</small>
          </button>
        </nav>

        <section v-if="hasSummary" id="report-summary" class="bento">
          <div class="bento-gauge">
            <div class="gauge">
              <svg viewBox="0 0 132 132">
                <defs>
                  <linearGradient
                    id="gaugeGrad"
                    x1="0%"
                    y1="0%"
                    x2="100%"
                    y2="100%"
                  >
                    <stop offset="0%" stop-color="#5EC8F8" />
                    <stop offset="100%" stop-color="#3B82F6" />
                  </linearGradient>
                </defs>
                <circle cx="66" cy="66" r="57" class="gauge-track" />
                <circle
                  cx="66"
                  cy="66"
                  r="57"
                  class="gauge-value"
                  :style="ringStyle"
                />
              </svg>
              <div class="gauge-copy">
                <strong>{{ summary.citation_readiness_score ?? "--" }}</strong>
                <span>引用准备度</span>
              </div>
            </div>
            <span
              v-if="readinessVerdict"
              :class="['verdict', `verdict--${readinessVerdict.tone}`]"
              >{{ readinessVerdict.text }}</span
            >
            <p class="gauge-desc">{{
              summary.current_assessment ||
              "基于本次 AI 诊断结果生成的可执行增长建议。"
            }}</p>
            <span class="gauge-foot"
              >生成于
              {{
                formatDate(
                  detail.generated_at || detail.created_at,
                  "MM-DD HH:mm",
                )
              }}</span
            >
          </div>

          <div class="bento-main">
            <article class="bento-strategy">
              <span>核心策略</span>
              <p>{{
                summary.core_strategy ||
                "先补齐品牌事实资产，再建设场景内容与第三方权威信号。"
              }}</p>
            </article>
            <div class="bento-points">
              <article v-if="summary.primary_blocker"
                ><i></i
                ><div
                  ><span>当前阻塞点</span
                  ><p>{{ summary.primary_blocker }}</p></div
                ></article
              >
              <article v-if="summary.top_opportunity"
                ><i></i
                ><div
                  ><span>优先突破机会</span
                  ><p>{{ summary.top_opportunity }}</p></div
                ></article
              >
              <article v-if="summary.expected_outcome"
                ><i></i
                ><div
                  ><span>预期变化</span
                  ><p>{{ summary.expected_outcome }}</p></div
                ></article
              >
            </div>
          </div>
        </section>

        <div class="report-flow">
          <section v-if="topActions.length" id="report-actions" class="quick">
            <header class="flow-head">
              <div>
                <h2>建议先做这三件事</h2>
                <p>从各章节挑选的最短行动路径，完整清单在下方按步骤展开</p>
              </div>
            </header>
            <div class="quick-grid">
              <article
                v-for="(item, index) in topActions"
                :key="index"
                :class="['quick-card', `quick-card--${item.kind}`]"
              >
                <span class="quick-no">{{ index + 1 }}</span>
                <div class="quick-main">
                  <span class="quick-source">{{ item.source }}</span>
                  <h3>{{ item.title }}</h3>
                  <p>{{ item.desc }}</p>
                  <span v-if="item.cycle" class="cycle">
                    <svg
                      viewBox="0 0 24 24"
                      width="11"
                      height="11"
                      fill="none"
                      stroke="currentColor"
                      stroke-width="2"
                      stroke-linecap="round"
                    >
                      <circle cx="12" cy="12" r="10" />
                      <polyline points="12 6 12 12 16 14" />
                    </svg>
                    {{ item.cycle }}
                  </span>
                </div>
              </article>
            </div>
          </section>

          <section
            v-if="sortedGaps.length"
            id="report-gaps"
            class="mod mod--gap"
          >
            <header class="mod-head">
              <span class="mod-step">第 1 步</span>
              <div class="mod-copy">
                <h2>消除引用缺口</h2>
                <p
                  >补齐阻碍 AI 识别、验证与复述品牌的关键问题，建议优先处理
                  P0</p
                >
              </div>
              <span class="mod-count">{{ sortedGaps.length }} 项</span>
            </header>
            <div class="mod-body">
              <article
                v-for="(item, index) in sortedGaps"
                :key="index"
                class="row"
              >
                <span class="row-no">{{
                  String(index + 1).padStart(2, "0")
                }}</span>
                <div class="row-main">
                  <div class="row-line">
                    <span
                      :class="['pri', `pri--${priorityKey(item.priority)}`]"
                      >{{ item.priority || "建议" }}</span
                    >
                    <h3>{{ item.gap_type || "引用缺口" }}</h3>
                  </div>
                  <div v-if="item.estimated_cycle" class="row-meta">
                    <span class="cycle" :title="item.estimated_cycle">
                      <svg
                        viewBox="0 0 24 24"
                        width="11"
                        height="11"
                        fill="none"
                        stroke="currentColor"
                        stroke-width="2"
                        stroke-linecap="round"
                      >
                        <circle cx="12" cy="12" r="10" />
                        <polyline points="12 6 12 12 16 14" />
                      </svg>
                      {{ item.estimated_cycle }}
                    </span>
                  </div>
                  <p class="row-desc">{{
                    item.recommended_action || item.why_it_blocks_citation
                  }}</p>
                  <button
                    class="toggle-btn"
                    type="button"
                    @click="toggleExpand(`gap-${index}`)"
                  >
                    {{
                      isExpanded(`gap-${index}`)
                        ? "收起依据"
                        : "查看依据与预期信号"
                    }}
                    <svg
                      viewBox="0 0 24 24"
                      width="12"
                      height="12"
                      fill="none"
                      stroke="currentColor"
                      stroke-width="2.2"
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      :class="{ open: isExpanded(`gap-${index}`) }"
                    >
                      <path d="m6 9 6 6 6-6" />
                    </svg>
                  </button>
                  <div v-if="isExpanded(`gap-${index}`)" class="detail-box">
                    <p v-if="item.diagnosis_evidence"
                      ><b>诊断证据</b>{{ item.diagnosis_evidence }}</p
                    >
                    <p v-if="item.why_it_blocks_citation"
                      ><b>阻碍原因</b>{{ item.why_it_blocks_citation }}</p
                    >
                    <p v-if="item.expected_signal"
                      ><b>预期信号</b>{{ item.expected_signal }}</p
                    >
                  </div>
                </div>
              </article>
            </div>
          </section>

          <section
            v-if="sortedAssets.length"
            id="report-assets"
            class="mod mod--asset"
          >
            <header class="mod-head">
              <span class="mod-step">第 2 步</span>
              <div class="mod-copy">
                <h2>建设内容资产</h2>
                <p>把诊断结论落成可被 AI 识别、复述与引用的页面与内容</p>
              </div>
              <span class="mod-count">{{ sortedAssets.length }} 项</span>
            </header>
            <div class="mod-body">
              <article
                v-for="(item, index) in sortedAssets"
                :key="index"
                class="row"
              >
                <span class="row-no">{{
                  String(index + 1).padStart(2, "0")
                }}</span>
                <div class="row-main">
                  <div class="row-line">
                    <span
                      :class="['pri', `pri--${priorityKey(item.priority)}`]"
                      >{{ item.priority || "建议" }}</span
                    >
                    <h3>{{ item.title || "待建设内容" }}</h3>
                  </div>
                  <div
                    v-if="item.asset_type || item.estimated_cycle"
                    class="row-meta"
                  >
                    <span
                      v-if="item.asset_type"
                      class="row-type"
                      :title="item.asset_type"
                      >{{ item.asset_type }}</span
                    >
                    <span
                      v-if="item.estimated_cycle"
                      class="cycle"
                      :title="item.estimated_cycle"
                    >
                      <svg
                        viewBox="0 0 24 24"
                        width="11"
                        height="11"
                        fill="none"
                        stroke="currentColor"
                        stroke-width="2"
                        stroke-linecap="round"
                      >
                        <circle cx="12" cy="12" r="10" />
                        <polyline points="12 6 12 12 16 14" />
                      </svg>
                      {{ item.estimated_cycle }}
                    </span>
                  </div>
                  <p class="row-desc">{{
                    item.why_it_helps ||
                    item.diagnosis_evidence ||
                    "建设可验证的品牌内容资产。"
                  }}</p>
                  <button
                    class="toggle-btn"
                    type="button"
                    @click="toggleExpand(`asset-${index}`)"
                  >
                    {{
                      isExpanded(`asset-${index}`)
                        ? "收起要求"
                        : "建设要求与验收标准"
                    }}
                    <svg
                      viewBox="0 0 24 24"
                      width="12"
                      height="12"
                      fill="none"
                      stroke="currentColor"
                      stroke-width="2.2"
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      :class="{ open: isExpanded(`asset-${index}`) }"
                    >
                      <path d="m6 9 6 6 6-6" />
                    </svg>
                  </button>
                  <div v-if="isExpanded(`asset-${index}`)" class="detail-box">
                    <div
                      v-if="toList(item.target_questions).length"
                      class="detail-tags"
                      ><b>覆盖问题</b
                      ><div
                        ><span
                          v-for="(value, i) in toList(item.target_questions)"
                          :key="i"
                          >{{ value }}</span
                        ></div
                      ></div
                    >
                    <div
                      v-if="toList(item.content_outline).length"
                      class="detail-tags"
                      ><b>内容大纲</b
                      ><div
                        ><span
                          v-for="(value, i) in toList(item.content_outline)"
                          :key="i"
                          >{{ value }}</span
                        ></div
                      ></div
                    >
                    <div
                      v-if="toList(item.citation_elements).length"
                      class="detail-tags"
                      ><b>引用要素</b
                      ><div
                        ><span
                          v-for="(value, i) in toList(item.citation_elements)"
                          :key="i"
                          >{{ value }}</span
                        ></div
                      ></div
                    >
                    <p v-if="item.acceptance_criteria"
                      ><b>验收标准</b>{{ item.acceptance_criteria }}</p
                    >
                  </div>
                </div>
              </article>
            </div>
          </section>

          <section
            v-if="sortedAuthority.length"
            id="report-authority"
            class="mod mod--authority"
          >
            <header class="mod-head">
              <span class="mod-step">第 3 步</span>
              <div class="mod-copy">
                <h2>建立权威信号</h2>
                <p>用第三方可检索来源，为品牌事实提供交叉验证</p>
              </div>
              <span class="mod-count">{{ sortedAuthority.length }} 项</span>
            </header>
            <div class="mod-body">
              <article
                v-for="(item, index) in sortedAuthority"
                :key="index"
                class="row"
              >
                <span class="row-no">{{
                  String(index + 1).padStart(2, "0")
                }}</span>
                <div class="row-main">
                  <div class="row-line">
                    <span
                      :class="['pri', `pri--${priorityKey(item.priority)}`]"
                      >{{ item.priority || "建议" }}</span
                    >
                    <h3>{{ item.target_direction || "权威建设方向" }}</h3>
                  </div>
                  <div
                    v-if="item.channel_type || item.estimated_cycle"
                    class="row-meta"
                  >
                    <span
                      v-if="item.channel_type"
                      class="row-type"
                      :title="item.channel_type"
                      >{{ item.channel_type }}</span
                    >
                    <span
                      v-if="item.estimated_cycle"
                      class="cycle"
                      :title="item.estimated_cycle"
                    >
                      <svg
                        viewBox="0 0 24 24"
                        width="11"
                        height="11"
                        fill="none"
                        stroke="currentColor"
                        stroke-width="2"
                        stroke-linecap="round"
                      >
                        <circle cx="12" cy="12" r="10" />
                        <polyline points="12 6 12 12 16 14" />
                      </svg>
                      {{ item.estimated_cycle }}
                    </span>
                  </div>
                  <p class="row-desc">{{
                    item.action || "持续建设可检索、可验证的第三方品牌内容。"
                  }}</p>
                  <button
                    class="toggle-btn"
                    type="button"
                    @click="toggleExpand(`authority-${index}`)"
                  >
                    {{
                      isExpanded(`authority-${index}`)
                        ? "收起依据"
                        : "建设依据与成功指标"
                    }}
                    <svg
                      viewBox="0 0 24 24"
                      width="12"
                      height="12"
                      fill="none"
                      stroke="currentColor"
                      stroke-width="2.2"
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      :class="{ open: isExpanded(`authority-${index}`) }"
                    >
                      <path d="m6 9 6 6 6-6" />
                    </svg>
                  </button>
                  <div
                    v-if="isExpanded(`authority-${index}`)"
                    class="detail-box"
                  >
                    <p v-if="item.success_metric"
                      ><b>成功指标</b>{{ item.success_metric }}</p
                    >
                    <p v-if="item.diagnosis_evidence"
                      ><b>诊断证据</b>{{ item.diagnosis_evidence }}</p
                    >
                    <p v-if="item.why_it_helps"
                      ><b>建设价值</b>{{ item.why_it_helps }}</p
                    >
                    <div
                      v-if="toList(item.evidence_to_build).length"
                      class="detail-tags"
                      ><b>需建设证据</b
                      ><div
                        ><span
                          v-for="(value, i) in toList(item.evidence_to_build)"
                          :key="i"
                          >{{ value }}</span
                        ></div
                      ></div
                    >
                  </div>
                </div>
              </article>
            </div>
          </section>

          <section
            v-if="hasExecutionPlan"
            id="report-execution"
            class="mod mod--execution"
          >
            <header class="mod-head">
              <span class="mod-step">第 4 步</span>
              <div class="mod-copy">
                <h2>按路线图执行</h2>
                <p>{{
                  executionPlan.overall_goal ||
                  "分阶段推进增长动作，并在复诊时验证效果。"
                }}</p>
              </div>
            </header>
            <div class="mod-body timeline">
              <div
                v-for="(phase, phaseIndex) in executionPlan.phases || []"
                :key="phaseIndex"
                class="tl-phase"
              >
                <div class="tl-node">
                  <i>{{ phaseIndex + 1 }}</i>
                  <em></em>
                </div>
                <div class="tl-content">
                  <header class="tl-head">
                    <span class="tl-period">{{
                      phase.period || `阶段 ${phaseIndex + 1}`
                    }}</span>
                    <h3>{{ phase.goal || "执行阶段" }}</h3>
                    <span class="tl-count"
                      >{{ (phase.actions || []).length }} 项动作</span
                    >
                  </header>
                  <div class="tl-actions">
                    <article
                      v-for="(item, index) in phase.actions || []"
                      :key="index"
                      class="action"
                    >
                      <span
                        :class="['pri', `pri--${priorityKey(item.priority)}`]"
                        >{{ item.priority || "建议" }}</span
                      >
                      <div class="action-copy">
                        <strong>{{ item.action || "执行动作" }}</strong>
                        <p>{{
                          item.success_metric ||
                          item.owner_type ||
                          "按阶段目标执行"
                        }}</p>
                      </div>
                      <span
                        v-if="item.estimated_cycle"
                        class="cycle"
                        :title="item.estimated_cycle"
                      >
                        <svg
                          viewBox="0 0 24 24"
                          width="11"
                          height="11"
                          fill="none"
                          stroke="currentColor"
                          stroke-width="2"
                          stroke-linecap="round"
                        >
                          <circle cx="12" cy="12" r="10" />
                          <polyline points="12 6 12 12 16 14" />
                        </svg>
                        {{ item.estimated_cycle }}
                      </span>
                    </article>
                  </div>
                </div>
              </div>
              <div
                v-if="
                  executionPlan.rediagnosis_plan?.recommended_after ||
                  executionPlan.rediagnosis_plan?.focus
                "
                class="tl-phase"
              >
                <div class="tl-node tl-node--final">
                  <i>
                    <svg
                      viewBox="0 0 24 24"
                      width="14"
                      height="14"
                      fill="none"
                      stroke="currentColor"
                      stroke-width="2.2"
                      stroke-linecap="round"
                      stroke-linejoin="round"
                    >
                      <path d="M3 12a9 9 0 1 0-1-4" />
                      <path d="M3 4v5h5" />
                    </svg>
                  </i>
                </div>
                <div class="tl-content">
                  <div class="rediagnosis">
                    <div>
                      <span
                        >下一次复诊 ·
                        {{
                          executionPlan.rediagnosis_plan?.recommended_after ||
                          "按执行进度"
                        }}</span
                      >
                      <p>{{ executionPlan.rediagnosis_plan?.focus }}</p>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </section>

          <footer class="report-foot">
            <button type="button" @click="showMeta = !showMeta">
              {{ showMeta ? "收起报告生成记录" : "查看报告生成记录" }}
              <svg
                viewBox="0 0 24 24"
                width="12"
                height="12"
                fill="none"
                stroke="currentColor"
                stroke-width="2.2"
                stroke-linecap="round"
                stroke-linejoin="round"
                :class="{ open: showMeta }"
              >
                <path d="m6 9 6 6 6-6" />
              </svg>
            </button>
            <div v-if="showMeta" class="foot-meta">
              <span>诊断任务 #{{ detail.diagnose_task_id || "--" }}</span>
              <span>来源报告 {{ detail.source_report_id || "--" }}</span>
              <span>进入队列 {{ formatDate(detail.queued_at) }}</span>
              <span>开始生成 {{ formatDate(detail.started_at) }}</span>
              <span>生成完成 {{ formatDate(detail.generated_at) }}</span>
              <span>最后更新 {{ formatDate(detail.updated_at) }}</span>
            </div>
          </footer>
        </div>
      </template>

      <el-empty
        v-else-if="!isGenerating"
        description="当前报告暂未生成可展示的方案内容"
        :image-size="72"
      />
    </template>

    <el-result
      v-else-if="loadError"
      icon="error"
      :title="loadError"
      sub-title="请确认方案链接是否有效后重试加载。"
    >
      <template #extra>
        <el-button type="primary" @click="loadDetail">重新加载</el-button>
        <el-button @click="returnToDiagnosis">返回诊断报告</el-button>
      </template>
    </el-result>

    <el-result
      v-else-if="!loading"
      icon="warning"
      title="缺少方案编号"
      sub-title="无法定位需要查看的优化报告。"
    >
      <template #extra>
        <el-button type="primary" @click="returnToDiagnosis"
          >返回诊断报告</el-button
        >
      </template>
    </el-result>
  </div>
</template>

<script setup lang="ts" name="aiDiagnosisOptimizeReportDetail">
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import dayjs from "dayjs";
import { ElMessage } from "element-plus";
import { getDiagnoseOptimizeReportDetail } from "@/api/biz/diagnosis";
import { goBack } from "@/utils/route";

const route = useRoute();
const pageRef = ref<HTMLElement>();
const loading = ref(false);
const loadError = ref("");
const detail = ref<any>(null);
const showMeta = ref(false);
const activeSection = ref("");
const expandedKeys = ref<string[]>([]);
let pollTimer: ReturnType<typeof setInterval> | undefined;

const PRIORITY_ORDER: Record<string, number> = { P0: 0, P1: 1, P2: 2 };

function isRecord(value: unknown): value is Record<string, any> {
  return !!value && typeof value === "object" && !Array.isArray(value);
}

function parseJson(value: unknown, fallback: any) {
  if (value === undefined || value === null || value === "") return fallback;
  if (typeof value === "object") return value;
  try {
    return JSON.parse(String(value));
  } catch {
    return fallback;
  }
}

function parseObject(value: unknown) {
  const parsed = parseJson(value, {});
  return isRecord(parsed) ? parsed : {};
}

function parseArray(value: unknown) {
  const parsed = parseJson(value, []);
  return Array.isArray(parsed) ? parsed : [];
}

const summary = computed(() => parseObject(detail.value?.summary));
const citationGaps = computed(() => parseArray(detail.value?.citation_gaps));
const contentAssets = computed(() => parseArray(detail.value?.content_assets));
const authorityPlan = computed(() => parseArray(detail.value?.authority_plan));
const executionPlan = computed(() => parseObject(detail.value?.execution_plan));
const progress = computed(() =>
  Math.max(0, Math.min(100, Number(detail.value?.generation_progress) || 0)),
);
const isGenerating = computed(() =>
  [1, 2].includes(Number(detail.value?.status)),
);
const isFailed = computed(() => Number(detail.value?.status) === 4);
const hasSummary = computed(() => Object.keys(summary.value).length > 0);
const hasExecutionPlan = computed(() =>
  Boolean(
    executionPlan.value.overall_goal ||
    executionPlan.value.phases?.length ||
    executionPlan.value.rediagnosis_plan,
  ),
);
const hasReportContent = computed(
  () =>
    hasSummary.value ||
    citationGaps.value.length ||
    contentAssets.value.length ||
    authorityPlan.value.length ||
    hasExecutionPlan.value,
);
const statusMeta = computed(
  () =>
    (
      ({
        1: { label: "待生成", type: "info" },
        2: { label: "生成中", type: "primary" },
        3: { label: "已完成", type: "success" },
        4: { label: "生成失败", type: "danger" },
      }) as Record<number, { label: string; type: string }>
    )[Number(detail.value?.status)] || { label: "未知状态", type: "info" },
);

function sortByPriority(list: any[]) {
  return [...list].sort(
    (a, b) =>
      (PRIORITY_ORDER[priorityKey(a?.priority)] ?? 9) -
      (PRIORITY_ORDER[priorityKey(b?.priority)] ?? 9),
  );
}

const sortedGaps = computed(() => sortByPriority(citationGaps.value));
const sortedAssets = computed(() => sortByPriority(contentAssets.value));
const sortedAuthority = computed(() => sortByPriority(authorityPlan.value));

const readinessVerdict = computed(() => {
  const score = Number(summary.value.citation_readiness_score);
  if (!Number.isFinite(score)) return null;
  if (score < 40)
    return { text: "基础薄弱 · 优先补齐品牌事实", tone: "danger" };
  if (score < 70)
    return { text: "具备基础 · 重点建设场景与权威", tone: "warning" };
  return { text: "表现较好 · 持续优化长尾场景", tone: "success" };
});

const topActions = computed(() => {
  const candidates: Array<{
    kind: string;
    source: string;
    title: string;
    desc: string;
    cycle?: string;
    pri?: string;
  }> = [];

  const gap = sortedGaps.value[0];
  if (gap)
    candidates.push({
      kind: "gap",
      source: "引用缺口",
      pri: gap.priority,
      cycle: gap.estimated_cycle,
      title: gap.gap_type || "补齐引用缺口",
      desc:
        gap.recommended_action ||
        gap.why_it_blocks_citation ||
        "补齐阻碍 AI 引用的关键缺口。",
    });

  const asset = sortedAssets.value[0];
  if (asset)
    candidates.push({
      kind: "asset",
      source: "内容资产",
      pri: asset.priority,
      cycle: asset.estimated_cycle,
      title: asset.title || asset.asset_type || "建设内容资产",
      desc:
        asset.why_it_helps ||
        asset.diagnosis_evidence ||
        "建设可被 AI 引用的品牌内容。",
    });

  const authority = sortedAuthority.value[0];
  if (authority)
    candidates.push({
      kind: "authority",
      source: "权威信号",
      pri: authority.priority,
      cycle: authority.estimated_cycle,
      title:
        authority.target_direction || authority.channel_type || "建设权威信号",
      desc: authority.action || "建设第三方可验证的品牌信号。",
    });

  const execAction = (executionPlan.value.phases?.[0]?.actions || [])[0];
  if (execAction)
    candidates.push({
      kind: "execution",
      source: "执行路线",
      pri: execAction.priority,
      cycle: execAction.estimated_cycle,
      title: execAction.action || "启动执行",
      desc: execAction.success_metric || "按路线图启动首轮动作。",
    });

  return candidates
    .sort(
      (a, b) =>
        (PRIORITY_ORDER[priorityKey(a.pri)] ?? 9) -
        (PRIORITY_ORDER[priorityKey(b.pri)] ?? 9),
    )
    .slice(0, 3);
});

const ringStyle = computed(() => {
  const score = Math.max(
    0,
    Math.min(100, Number(summary.value.citation_readiness_score) || 0),
  );
  const circumference = 2 * Math.PI * 57;
  return {
    strokeDasharray: `${circumference}`,
    strokeDashoffset: `${circumference * (1 - score / 100)}`,
  };
});

const visibleSections = computed(
  () =>
    [
      hasSummary.value && { id: "report-summary", label: "结论" },
      topActions.value.length && { id: "report-actions", label: "优先行动" },
      sortedGaps.value.length && {
        id: "report-gaps",
        label: "① 引用缺口",
        count: sortedGaps.value.length,
      },
      sortedAssets.value.length && {
        id: "report-assets",
        label: "② 内容资产",
        count: sortedAssets.value.length,
      },
      sortedAuthority.value.length && {
        id: "report-authority",
        label: "③ 权威信号",
        count: sortedAuthority.value.length,
      },
      hasExecutionPlan.value && { id: "report-execution", label: "④ 执行路线" },
    ].filter(Boolean) as Array<{ id: string; label: string; count?: number }>,
);

function stopPolling() {
  if (pollTimer) {
    clearInterval(pollTimer);
    pollTimer = undefined;
  }
}

function syncPolling() {
  stopPolling();
  if (isGenerating.value) pollTimer = setInterval(loadDetail, 5000);
}

async function loadDetail() {
  const id = route.query.id as string;
  if (!id) return;

  loading.value = !detail.value;
  loadError.value = "";
  try {
    const { data: response } = await getDiagnoseOptimizeReportDetail(id);
    detail.value = response.result || null;
    if (!detail.value) loadError.value = "方案详情暂无数据";
  } catch (error: any) {
    loadError.value = error?.err_msg || "方案详情加载失败";
    if (!detail.value) ElMessage.error(loadError.value);
  } finally {
    loading.value = false;
    syncPolling();
    updateActiveSection();
  }
}

function formatDate(value?: string, format = "YYYY-MM-DD HH:mm:ss") {
  return value ? dayjs(value).format(format) : "--";
}

function powerStatusLabel(status?: number) {
  return (
    (
      {
        1: "算力冻结中",
        3: "算力已冻结",
        4: "算力扣除中",
        5: "算力已扣除",
        6: "算力退回中",
        7: "算力已退回",
        8: "算力状态异常",
      } as Record<number, string>
    )[Number(status)] || "算力状态未知"
  );
}

function priorityKey(priority?: string) {
  const key = String(priority || "").toUpperCase();
  return ["P0", "P1", "P2"].includes(key) ? key : "P2";
}

function toList(value: unknown) {
  return Array.isArray(value) ? value.filter(Boolean) : [];
}

function isExpanded(key: string) {
  return expandedKeys.value.includes(key);
}

function toggleExpand(key: string) {
  expandedKeys.value = isExpanded(key)
    ? expandedKeys.value.filter((item) => item !== key)
    : [...expandedKeys.value, key];
}

function scrollToSection(id: string) {
  activeSection.value = id;
  pageRef.value
    ?.querySelector(`#${id}`)
    ?.scrollIntoView({ behavior: "smooth", block: "start" });
}

function updateActiveSection() {
  const container = pageRef.value;
  if (!container) return;
  let current = "";
  for (const section of visibleSections.value) {
    const element = container.querySelector(
      `#${section.id}`,
    ) as HTMLElement | null;
    if (element && element.offsetTop - container.scrollTop <= 150)
      current = section.id;
  }
  if (current) activeSection.value = current;
}

function handleScroll() {
  updateActiveSection();
}

function returnToDiagnosis() {
  goBack();
}

onMounted(() => {
  loadDetail();
  pageRef.value?.addEventListener("scroll", handleScroll, { passive: true });
});

onBeforeUnmount(() => {
  stopPolling();
  pageRef.value?.removeEventListener("scroll", handleScroll);
});
</script>

<style lang="scss" scoped>
.optimize-report-page {
  --ink: #1c2b4a;
  --body: #3d4e6b;
  --muted: #64748f;
  --faint: #8d9ab0;
  --card: #fff;
  --canvas: #f0f5fc;
  --line: #e9eff8;
  --blue: #3b82f6;
  --shadow: 0 2px 10px rgba(48, 98, 178, 0.06);

  box-sizing: border-box;
  height: 100%;
  padding: 20px 24px 32px;
  overflow-y: auto;
  background: var(--canvas);
  color: var(--body);
  font-size: 13px;

  > * {
    width: 100%;
    max-width: 1640px;
    margin: 0 auto;
  }

  .topbar {
    display: flex;
    align-items: center;
    gap: 18px;
    padding: 14px 20px;
    border-radius: 16px;
    background: var(--card);
    box-shadow: var(--shadow);

    .back-btn {
      display: inline-flex;
      align-items: center;
      gap: 5px;
      padding: 7px 13px;
      border: 0;
      border-radius: 9px;
      background: #eff4fc;
      color: var(--muted);
      font-size: 12px;
      white-space: nowrap;
      cursor: pointer;
      transition:
        background-color 0.2s,
        color 0.2s;

      &:hover {
        background: #e2ecfa;
        color: var(--blue);
      }
    }

    .topbar-title {
      flex: 1;
      min-width: 0;

      h1 {
        margin: 0;
        color: var(--ink);
        font-size: 17px;
        font-weight: 600;
        letter-spacing: 0.3px;
      }

      span {
        color: var(--faint);
        font-size: 11px;
        letter-spacing: 0.6px;
      }
    }

    .topbar-side {
      display: flex;
      flex-shrink: 0;
      align-items: center;
      gap: 12px;

      .status-pill {
        display: inline-flex;
        align-items: center;
        gap: 6px;
        padding: 4px 11px;
        border-radius: 999px;
        font-size: 11.5px;

        i {
          width: 6px;
          height: 6px;
          border-radius: 50%;
          background: currentColor;
        }

        &--1,
        &--2 {
          background: #e8f1fe;
          color: #2f76e4;
        }

        &--3 {
          background: #e5f8ee;
          color: #13a05f;
        }

        &--4 {
          background: #ffeef0;
          color: #e6455a;
        }
      }

      .topbar-meta {
        color: var(--faint);
        font-size: 11.5px;
        white-space: nowrap;
      }
    }
  }

  .notice {
    display: flex;
    align-items: center;
    gap: 12px;
    margin-top: 14px;
    padding: 14px 18px;
    border-radius: 14px;
    background: #eaf2fd;

    .el-icon {
      flex-shrink: 0;
      font-size: 20px;
      color: var(--blue);
    }

    .notice-copy {
      flex: 1;

      strong {
        display: block;
        color: #2a5494;
        font-size: 13px;
        font-weight: 600;
      }

      p {
        margin: 3px 0 0;
        color: var(--muted);
        font-size: 12px;
      }
    }

    .notice-progress {
      flex: 0 0 200px;
    }

    &--failed {
      background: #ffeef0;

      .el-icon {
        color: #e6455a;
      }
      .notice-copy strong {
        color: #c93a4d;
      }
    }
  }

  .chip-nav {
    position: sticky;
    top: -20px;
    z-index: 5;
    display: flex;
    gap: 6px;
    margin: 16px 0 18px;
    padding: 6px;
    border-radius: 14px;
    background: rgba(255, 255, 255, 0.94);
    box-shadow: var(--shadow);
    backdrop-filter: blur(8px);

    button {
      display: inline-flex;
      align-items: center;
      gap: 5px;
      padding: 7px 14px;
      border: 0;
      border-radius: 9px;
      background: transparent;
      color: var(--muted);
      font-size: 12.5px;
      cursor: pointer;
      transition:
        background-color 0.2s,
        color 0.2s;

      small {
        padding: 0 5px;
        border-radius: 999px;
        background: #eef2f8;
        color: var(--faint);
        font-size: 10.5px;
        line-height: 1.6;
      }

      &:hover {
        background: #edf3fc;
        color: var(--blue);
      }

      &.is-active {
        background: var(--blue);
        color: #fff;

        small {
          background: rgba(255, 255, 255, 0.24);
          color: #fff;
        }
      }
    }
  }

  .bento {
    display: grid;
    grid-template-columns: 330px minmax(0, 1fr);
    gap: 16px;
    scroll-margin-top: 64px;

    .bento-gauge {
      display: flex;
      flex-direction: column;
      align-items: center;
      padding: 26px 24px 20px;
      border-radius: 18px;
      background: linear-gradient(170deg, #ffffff 0%, #eef5fe 100%);
      box-shadow: var(--shadow);

      .gauge {
        position: relative;
        width: 146px;

        svg {
          width: 100%;

          circle {
            fill: none;
            stroke-width: 10;
          }

          .gauge-track {
            stroke: #e3edfa;
          }

          .gauge-value {
            stroke: url(#gaugeGrad);
            stroke-linecap: round;
            transform: rotate(-90deg);
            transform-origin: center;
            transition: stroke-dashoffset 0.7s cubic-bezier(0.4, 0, 0.2, 1);
          }
        }

        .gauge-copy {
          position: absolute;
          inset: 0;
          display: flex;
          flex-direction: column;
          align-items: center;
          justify-content: center;
          gap: 2px;

          strong {
            color: var(--ink);
            font-size: 31px;
            font-weight: 700;
            line-height: 1;
          }

          span {
            color: var(--muted);
            font-size: 11px;
          }
        }
      }

      .verdict {
        margin-top: 14px;
        padding: 4px 13px;
        border-radius: 999px;
        font-size: 12px;
        font-weight: 600;

        &--danger {
          background: #ffe9ec;
          color: #e6455a;
        }

        &--warning {
          background: #fff4e0;
          color: #d7820c;
        }

        &--success {
          background: #e5f8ee;
          color: #13a05f;
        }
      }

      .gauge-desc {
        margin: 13px 0 0;
        color: var(--body);
        font-size: 12.5px;
        line-height: 1.7;
        text-align: center;
      }

      .gauge-foot {
        margin-top: 12px;
        color: var(--faint);
        font-size: 11px;
      }
    }

    .bento-main {
      display: flex;
      flex-direction: column;
      gap: 16px;
      min-width: 0;

      .bento-strategy {
        padding: 20px 22px;
        border-radius: 18px;
        background: linear-gradient(135deg, #3b82f6 0%, #5ea1f8 100%);
        box-shadow: 0 8px 20px rgba(59, 130, 246, 0.25);

        span {
          color: rgba(255, 255, 255, 0.82);
          font-size: 11px;
          letter-spacing: 1.4px;
        }

        p {
          margin: 8px 0 0;
          color: #fff;
          font-size: 15.5px;
          font-weight: 500;
          line-height: 1.7;
        }
      }

      .bento-points {
        display: grid;
        grid-template-columns: repeat(3, minmax(0, 1fr));
        gap: 14px;
        flex: 1;

        article {
          display: flex;
          align-items: flex-start;
          gap: 10px;
          padding: 15px 16px;
          border-radius: 16px;
          background: var(--card);
          box-shadow: var(--shadow);

          i {
            flex-shrink: 0;
            width: 8px;
            height: 8px;
            margin-top: 5px;
            border-radius: 50%;
            background: var(--blue);
          }

          &:nth-child(2) i {
            background: #f59e0b;
          }
          &:nth-child(3) i {
            background: #10b981;
          }

          div {
            min-width: 0;
          }

          span {
            color: var(--faint);
            font-size: 11px;
          }

          p {
            margin: 4px 0 0;
            color: var(--body);
            font-size: 12.5px;
            line-height: 1.6;
          }
        }
      }
    }
  }

  .report-flow {
    display: flex;
    flex-direction: column;
    gap: 18px;
    margin-top: 18px;
  }

  .flow-head {
    margin-bottom: 14px;

    h2 {
      margin: 0;
      color: var(--ink);
      font-size: 17px;
      font-weight: 600;
    }

    p {
      margin: 5px 0 0;
      color: var(--muted);
      font-size: 12px;
    }
  }

  .quick {
    padding: 22px 24px 20px;
    border-radius: 18px;
    background: var(--card);
    box-shadow: var(--shadow);
    scroll-margin-top: 64px;

    .quick-grid {
      display: grid;
      grid-template-columns: repeat(3, minmax(0, 1fr));
      gap: 14px;
    }

    .quick-card {
      display: flex;
      gap: 14px;
      padding: 17px 18px;
      border-radius: 14px;

      .quick-no {
        display: flex;
        align-items: center;
        justify-content: center;
        flex-shrink: 0;
        width: 30px;
        height: 30px;
        border-radius: 10px;
        color: #fff;
        font-size: 14px;
        font-weight: 700;
      }

      .quick-main {
        flex: 1;
        min-width: 0;

        .quick-source {
          display: inline-block;
          padding: 1px 8px;
          border-radius: 5px;
          font-size: 11px;
          font-weight: 600;
        }

        h3 {
          margin: 8px 0 0;
          color: var(--ink);
          font-size: 14px;
          font-weight: 600;
          line-height: 1.5;
        }

        p {
          margin: 6px 0 0;
          color: var(--muted);
          font-size: 12px;
          line-height: 1.65;
        }

        .cycle {
          display: inline-flex;
          align-items: center;
          gap: 4px;
          margin-top: 9px;
          color: var(--faint);
          font-size: 11px;
        }
      }

      &--gap {
        background: #fff3f4;

        .quick-no {
          background: #f2717f;
        }
        .quick-source {
          background: #ffe1e4;
          color: #e6455a;
        }
      }

      &--asset {
        background: #f5f3ff;

        .quick-no {
          background: #8b5cf6;
        }
        .quick-source {
          background: #ebe7ff;
          color: #7443e0;
        }
      }

      &--authority {
        background: #effcf9;

        .quick-no {
          background: #14b8a6;
        }
        .quick-source {
          background: #d8f5ef;
          color: #0e9484;
        }
      }

      &--execution {
        background: #ecfdf5;

        .quick-no {
          background: #10b981;
        }
        .quick-source {
          background: #d6f5e6;
          color: #0d9463;
        }
      }
    }
  }

  .mod {
    border-radius: 18px;
    background: var(--card);
    box-shadow: var(--shadow);
    scroll-margin-top: 64px;
    overflow: hidden;

    .mod-head {
      display: flex;
      align-items: flex-start;
      gap: 13px;
      padding: 18px 24px;
      background: linear-gradient(180deg, #f8fafe 0%, #fff 100%);

      .mod-step {
        flex-shrink: 0;
        margin-top: 2px;
        padding: 3px 10px;
        border-radius: 7px;
        font-size: 11.5px;
        font-weight: 600;
      }

      .mod-copy {
        flex: 1;
        min-width: 0;

        h2 {
          margin: 0;
          color: var(--ink);
          font-size: 16.5px;
          font-weight: 600;
        }

        p {
          margin: 4px 0 0;
          color: var(--muted);
          font-size: 12px;
        }
      }

      .mod-count {
        flex-shrink: 0;
        padding: 3px 10px;
        border-radius: 999px;
        font-size: 11.5px;
        font-weight: 600;
      }
    }

    .mod-body {
      padding: 8px 24px 22px;
    }

    &--gap {
      .mod-step {
        background: #ffe9ec;
        color: #e6455a;
      }
      .mod-count {
        background: #fff3f4;
        color: #e6455a;
      }
    }

    &--asset {
      .mod-step {
        background: #efe9ff;
        color: #7443e0;
      }
      .mod-count {
        background: #f5f3ff;
        color: #7443e0;
      }
    }

    &--authority {
      .mod-step {
        background: #d8f5ef;
        color: #0e9484;
      }
      .mod-count {
        background: #effcf9;
        color: #0e9484;
      }
    }

    &--execution {
      .mod-step {
        background: #d6f5e6;
        color: #0d9463;
      }
    }
  }

  .row {
    display: grid;
    grid-template-columns: 34px minmax(0, 1fr);
    gap: 0 13px;
    padding: 16px 8px;
    border-bottom: 1px solid var(--line);
    transition: background-color 0.2s;

    &:last-child {
      border-bottom: 0;
    }

    &:hover {
      background: #f7fafe;
    }

    .row-no {
      display: flex;
      align-items: center;
      justify-content: center;
      width: 30px;
      height: 26px;
      margin-top: 1px;
      border-radius: 8px;
      background: #eaf1fb;
      color: #5b83c9;
      font-size: 12px;
      font-weight: 700;
      font-variant-numeric: tabular-nums;
    }

    .row-main {
      min-width: 0;
    }

    .row-line {
      display: flex;
      align-items: flex-start;
      gap: 9px;

      .pri {
        margin-top: 1px;
      }

      h3 {
        display: -webkit-box;
        flex: 1;
        min-width: 0;
        margin: 0;
        overflow: hidden;
        color: var(--ink);
        font-size: 14px;
        font-weight: 600;
        line-height: 1.55;
        -webkit-box-orient: vertical;
        -webkit-line-clamp: 2;
      }
    }

    .row-meta {
      display: flex;
      align-items: center;
      flex-wrap: wrap;
      gap: 8px;
      margin-top: 8px;

      .row-type {
        max-width: 100%;
        padding: 2px 9px;
        overflow: hidden;
        border-radius: 5px;
        background: #eff3fa;
        color: var(--muted);
        font-size: 11px;
        line-height: 1.6;
        text-overflow: ellipsis;
        white-space: nowrap;
      }

      .cycle {
        display: inline-flex;
        align-items: center;
        gap: 4px;
        max-width: 100%;
        overflow: hidden;
        color: var(--faint);
        font-size: 11px;
        line-height: 1.6;
        white-space: nowrap;
        text-overflow: ellipsis;

        svg {
          flex-shrink: 0;
        }
      }
    }

    .row-desc {
      margin: 7px 0 0;
      color: var(--body);
      font-size: 12.5px;
      line-height: 1.7;
    }

    .toggle-btn {
      margin: 9px 0 0;
    }

    .detail-box {
      margin: 10px 0 0;
    }
  }

  .pri {
    display: inline-flex;
    align-items: center;
    flex-shrink: 0;
    padding: 1px 8px;
    border-radius: 5px;
    font-size: 11px;
    font-weight: 700;
    line-height: 1.7;

    &--P0 {
      background: #ffe1e4;
      color: #e6455a;
    }

    &--P1 {
      background: #ffedd2;
      color: #d7820c;
    }

    &--P2 {
      background: #e8edf5;
      color: #64748f;
    }
  }

  .mod-body.timeline {
    position: relative;
    padding: 20px 24px 24px 66px;

    &::before {
      position: absolute;
      top: 36px;
      bottom: 40px;
      left: 39px;
      width: 2px;
      border-radius: 1px;
      background: linear-gradient(
        to bottom,
        #cde9dc 0%,
        #cde9dc 92%,
        transparent 100%
      );
      content: "";
    }

    .tl-phase {
      position: relative;

      & + .tl-phase {
        margin-top: 22px;
      }
    }

    .tl-node {
      position: absolute;
      top: 0;
      left: -42px;

      i {
        display: flex;
        align-items: center;
        justify-content: center;
        width: 32px;
        height: 32px;
        border-radius: 50%;
        background: #10b981;
        color: #fff;
        font-size: 13px;
        font-style: normal;
        font-weight: 700;
        box-shadow: 0 0 0 5px #e5f7ee;
      }
    }

    .tl-node--final {
      i {
        background: #f5a623;
        box-shadow: 0 0 0 5px #fdf3e0;
      }
    }

    .tl-content {
      min-width: 0;
    }

    .tl-head {
      display: flex;
      align-items: baseline;
      flex-wrap: wrap;
      gap: 6px 10px;
      padding: 4px 0 12px;

      .tl-period {
        display: inline-flex;
        align-items: center;
        padding: 2px 10px;
        border-radius: 999px;
        background: #e5f7ee;
        color: #0d9463;
        font-size: 11.5px;
        font-weight: 600;
      }

      h3 {
        flex: 1;
        min-width: 200px;
        margin: 0;
        color: var(--ink);
        font-size: 14.5px;
        font-weight: 600;
        line-height: 1.5;
      }

      .tl-count {
        color: var(--faint);
        font-size: 11px;
        white-space: nowrap;
      }
    }

    .tl-actions {
      display: grid;
      grid-template-columns: repeat(auto-fill, minmax(430px, 1fr));
      gap: 8px;
    }

    .action {
      display: flex;
      align-items: flex-start;
      gap: 11px;
      padding: 12px 15px;
      border-radius: 12px;
      background: #f4faf7;

      .pri {
        margin-top: 1px;
      }

      .action-copy {
        flex: 1;
        min-width: 0;

        strong {
          display: block;
          color: var(--ink);
          font-size: 12.5px;
          font-weight: 600;
          line-height: 1.55;
        }

        p {
          margin: 3px 0 0;
          color: var(--muted);
          font-size: 11.5px;
        }
      }

      .cycle {
        display: inline-flex;
        align-items: center;
        gap: 4px;
        max-width: 260px;
        overflow: hidden;
        color: #7fb99d;
        font-size: 11px;
        line-height: 1.6;
        white-space: nowrap;
        text-overflow: ellipsis;

        svg {
          flex-shrink: 0;
        }
      }
    }
  }

  .rediagnosis {
    display: flex;
    align-items: flex-start;
    gap: 11px;
    padding: 15px 17px;
    border-radius: 13px;
    background: #fff6e5;

    span {
      color: #b06f06;
      font-size: 11.5px;
      font-weight: 600;
    }

    p {
      margin: 4px 0 0;
      color: #94743a;
      font-size: 12px;
      line-height: 1.65;
    }
  }

  .toggle-btn {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    margin-top: 9px;
    padding: 0;
    border: 0;
    background: none;
    color: var(--blue);
    font-size: 11.5px;
    cursor: pointer;
    transition: color 0.2s;

    &:hover {
      color: #1d5fd0;
    }

    svg {
      transition: transform 0.25s;

      &.open {
        transform: rotate(180deg);
      }
    }
  }

  .detail-box {
    margin-top: 10px;
    padding: 13px 15px;
    border-radius: 11px;
    background: #f4f7fc;
    animation: detail-in 0.25s ease both;

    p {
      display: flex;
      gap: 10px;
      margin: 0 0 8px;
      color: var(--body);
      font-size: 12px;
      line-height: 1.65;

      &:last-child {
        margin-bottom: 0;
      }

      b {
        flex: 0 0 auto;
        color: var(--muted);
        font-size: 11px;
        font-weight: 500;
      }
    }

    .detail-tags {
      display: flex;
      gap: 10px;
      margin-bottom: 8px;

      &:last-child {
        margin-bottom: 0;
      }

      b {
        flex: 0 0 auto;
        padding-top: 3px;
        color: var(--muted);
        font-size: 11px;
        font-weight: 500;
      }

      > div {
        display: flex;
        flex: 1;
        flex-wrap: wrap;
        gap: 5px;
      }

      span {
        padding: 2px 8px;
        border-radius: 5px;
        background: #fff;
        color: #4a5c78;
        font-size: 11px;
        line-height: 1.6;
      }
    }
  }

  @keyframes detail-in {
    from {
      opacity: 0;
      transform: translateY(-4px);
    }
    to {
      opacity: 1;
      transform: none;
    }
  }

  .report-foot {
    padding: 0 4px;

    > button {
      display: inline-flex;
      align-items: center;
      gap: 4px;
      padding: 6px 0;
      border: 0;
      background: none;
      color: var(--faint);
      font-size: 11.5px;
      cursor: pointer;
      transition: color 0.2s;

      &:hover {
        color: var(--blue);
      }

      svg {
        transition: transform 0.25s;

        &.open {
          transform: rotate(180deg);
        }
      }
    }

    .foot-meta {
      display: grid;
      grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
      gap: 8px;
      margin-top: 10px;
      padding: 14px 16px;
      border-radius: 11px;
      background: #e8edf6;

      span {
        color: var(--muted);
        font-size: 11px;
      }
    }
  }

  @media (min-width: 1440px) {
    .bento {
      grid-template-columns: 370px minmax(0, 1fr);
    }

    .mod .mod-head {
      padding: 20px 28px;
    }

    .mod .mod-body {
      padding: 8px 28px 26px;
    }

    .mod--execution .mod-body {
      padding-left: 66px;
    }

    .quick {
      padding: 24px 28px 22px;
    }
  }

  @media (max-width: 1100px) {
    .quick .quick-grid {
      grid-template-columns: 1fr;
    }
  }

  @media (max-width: 900px) {
    .bento {
      grid-template-columns: 1fr;

      .bento-main .bento-points {
        grid-template-columns: 1fr;
      }
    }

    .chip-nav {
      overflow-x: auto;
    }
  }

  @media (max-width: 640px) {
    padding: 12px 12px 24px;

    .topbar {
      flex-wrap: wrap;
      gap: 10px;

      .topbar-title {
        order: 3;
        flex-basis: 100%;
      }
    }

    .notice {
      flex-wrap: wrap;

      .notice-progress {
        flex-basis: 100%;
      }
    }

    .mod .mod-head {
      padding: 15px 17px;

      .mod-copy p {
        display: none;
      }
    }

    .mod .mod-body {
      padding: 6px 17px 18px;
    }

    .row {
      grid-template-columns: minmax(0, 1fr);

      .row-no {
        justify-content: flex-start;
        width: auto;
        padding: 0 6px;
      }
    }

    .mod-body.timeline {
      padding: 14px 17px 18px;

      &::before {
        display: none;
      }

      .tl-phase {
        padding-left: 44px;
      }

      .tl-node {
        top: 2px;
        left: 0;
      }

      .tl-actions {
        grid-template-columns: 1fr;
      }
    }

    .report-foot .foot-meta {
      grid-template-columns: 1fr;
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .detail-box {
      animation: none;
    }
  }
}
</style>
