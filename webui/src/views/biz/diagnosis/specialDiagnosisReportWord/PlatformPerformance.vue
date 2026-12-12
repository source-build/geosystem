<template>
  <div class="performance">
    <div
      class="platform-picker"
      role="group"
      aria-label="选择平台，查看对应诊断依据"
    >
      <button
        v-for="row in rows"
        :key="row.platform"
        type="button"
        class="platform-button"
        :aria-pressed="current?.platform === row.platform"
        :aria-controls="`platform-evidence-${row.platform}`"
        @click="select(row.platform)"
      >
        <span class="platform-card-top">
          <span class="platform-identity">
            <img
              v-if="platformIcons[row.platform]"
              :src="platformIcons[row.platform]"
              alt=""
            />
            <strong>{{ name(row.platform) }}</strong>
          </span>
          <span
            v-if="current?.platform === row.platform"
            class="card-selection"
            aria-hidden="true"
          >
            <Check :size="14" />当前平台
          </span>
          <ChevronRight
            v-else
            :size="15"
            class="card-indicator"
            aria-hidden="true"
          />
        </span>
        <span class="platform-card-status" :data-tone="mentionTone(row)">{{
          mentionLabel(row)
        }}</span>
        <span v-if="row.analysis" class="platform-metrics">
          <span>
            <small>推荐表现</small>
            <strong :data-tone="recommendationTone(row.analysis)">{{
              recommendationLabel(row.analysis)
            }}</strong>
            <small v-if="row.analysis.position != null" class="position"
              >第 {{ row.analysis.position }} 位</small
            >
          </span>
          <span>
            <small>回答倾向</small>
            <strong :data-tone="sentimentTone(row.analysis.sentiment)">{{
              sentimentLabel(row.analysis.sentiment)
            }}</strong>
          </span>
          <span>
            <small>匹配引用</small>
            <strong :data-tone="citationTone(row.analysis)">{{
              citationLabel(row.analysis)
            }}</strong>
          </span>
        </span>
        <span v-else class="platform-card-note">{{
          row.capture?.answer ? "可查看原始回答" : "查看采集状态"
        }}</span>
      </button>
    </div>

    <section
      v-for="panel in evidencePanels"
      v-show="current?.platform === panel.platform"
      :key="panel.platform"
      :id="`platform-evidence-${panel.platform}`"
      class="evidence-panel"
      :aria-label="`${name(panel.platform)}的诊断依据`"
    >
      <header class="evidence-header">
        <h3>
          <img
            v-if="platformIcons[panel.platform]"
            :src="platformIcons[panel.platform]"
            alt=""
          />
          <span class="evidence-platform">{{
            name(panel.platform)
          }}</span><small>诊断依据</small>
        </h3>
        <button
          v-if="panel.capture?.answer"
          type="button"
          class="answer-link"
          data-pdf-exclude
          @click="emit('open-answer', panel.capture.id)"
        >
          查看原始回答 <ArrowUpRight :size="15" aria-hidden="true" />
        </button>
      </header>

      <p v-if="panel.analysis?.core_only" class="evidence-empty"
        >已核验品牌提及和推荐，竞品、附加发现及引用分析未完成。</p
      >
      <p v-if="panel.analysis?.answer_truncated" class="evidence-empty"
        >原始回答超过分析预算，本次按部分正文生成结论。</p
      >
      <p v-if="!panel.analysis" class="evidence-empty">{{
        unavailableMessage(panel)
      }}</p>
      <template v-else>
        <div class="evidence-grid">
          <div class="evidence-main">
            <h4
              ><SearchCheck
                class="h4-icon h4-icon--blue"
                :size="14"
                aria-hidden="true"
              />关键发现 <small>{{ panel.findings.length }}</small></h4
            >
            <ul v-if="panel.findings.length" class="evidence-findings">
              <li
                v-for="(finding, index) in panel.findings"
                v-show="
                  (current?.platform === panel.platform && showAllFindings) ||
                  index < 3
                "
                :key="index"
              >
                <div class="finding-head">
                  <span class="finding-kind" :data-kind="finding.kind"
                    ><component
                      :is="findingIcons[finding.kind] ?? Tag"
                      :size="11"
                      aria-hidden="true"
                    />{{ findingLabels[finding.kind] || finding.kind }}</span
                  >
                  <strong>{{ finding.subject }}</strong>
                  <small
                    v-if="findingDescriptions[finding.kind]"
                    class="finding-guide"
                    >（{{ findingLabels[finding.kind] || finding.kind }}：{{
                      findingDescriptions[finding.kind].replace(/。$/, "")
                    }}）</small
                  >
                </div>
                <p>{{ finding.detail }}</p>
                <details v-if="finding.evidence" class="evidence-disclosure">
                  <summary class="evidence-summary">查看 1 条原文依据</summary>
                  <blockquote
                    ><span
                      class="excerpt-inline"
                      v-html="
                        formatExcerpt(cleanAiAnswerMarkup(finding.evidence))
                      "
                    ></span
                  ></blockquote>
                </details>
              </li>
            </ul>
            <p v-else class="evidence-empty"
              >本次分析未提取到可展示的关键发现。</p
            >
          </div>
          <div class="evidence-reference">
            <section
              class="reference-block reference-quotes"
              :data-state="panel.quotes.length ? 'has' : 'empty'"
            >
              <h4
                ><Quote
                  class="h4-icon h4-icon--cyan"
                  :size="14"
                  aria-hidden="true"
                />品牌提及原文
                <small v-if="panel.quotes.length"
                  >{{ panel.quotes.length }} 段</small
                ></h4
              >
              <template v-if="panel.quotes.length">
                <blockquote>{{ panel.quotes[0] }}</blockquote>
                <details
                  v-if="panel.quotes.length > 1"
                  class="evidence-disclosure quotes-disclosure"
                  open
                >
                  <summary>其余 {{ panel.quotes.length - 1 }} 段原文</summary>
                  <div class="quotes-scroll">
                    <blockquote
                      v-for="quote in panel.quotes.slice(1)"
                      :key="quote"
                      >{{ quote }}</blockquote
                    >
                  </div>
                </details>
              </template>
              <p v-else class="evidence-empty">{{
                panel.analysis.mentioned === false
                  ? "本次回答未提及目标品牌。"
                  : "本次分析没有可展示的提及引文。"
              }}</p>
            </section>

            <section
              v-if="panel.analysis.competitors?.length"
              class="reference-block reference-competitors"
            >
              <h4
                ><Swords
                  class="h4-icon h4-icon--rose"
                  :size="14"
                  aria-hidden="true"
                />同一回答中的其他品牌
                <small>{{ panel.analysis.competitors.length }} 个</small></h4
              >
              <div class="competitor-tags">
                <span
                  v-for="competitor in panel.analysis.competitors"
                  :key="competitor"
                  >{{ competitor }}</span
                >
              </div>
            </section>
          </div>
        </div>
      </template>
      <div
        v-if="panel.findings.length > 3 || sourceSummaries.has(panel.platform)"
        class="evidence-actions"
        data-pdf-exclude
      >
        <button
          v-if="panel.findings.length > 3"
          type="button"
          class="answer-link findings-link"
          :aria-expanded="showAllFindings"
          @click="showAllFindings = !showAllFindings"
        >
          <ListChecks :size="13" aria-hidden="true" />
          {{
            showAllFindings
              ? "收起更多发现"
              : `查看全部 ${panel.findings.length} 条发现`
          }}
        </button>
        <button
          v-if="sourceSummaries.has(panel.platform)"
          type="button"
          class="answer-link"
          :class="{
            'source-link--missing': sourceSummaries.get(panel.platform)
              ?.missingLinks,
          }"
          @click="emit('open-sources', panel.platform)"
        >
          <Link2 :size="13" aria-hidden="true" />查看来源（{{
            sourceSummaries.get(panel.platform)?.text
          }}）
        </button>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from "vue";
import type { FunctionalComponent } from "vue";
import {
  ArrowUpRight,
  Banknote,
  Check,
  ChevronRight,
  CircleSlash,
  ClipboardList,
  FileSearch,
  Link2,
  ListChecks,
  Quote,
  Repeat,
  Ruler,
  Scale,
  SearchCheck,
  ShieldCheck,
  Swords,
  Tag,
  ThumbsUp,
  Trophy,
} from "lucide-vue-next";
import type { SpecialAnswer, SpecialReport } from "@/api/biz/specialDiagnosis";
import {
  cleanAiAnswerMarkup,
  platformIcons,
  platformNames,
} from "../aiDiagnosisReportDetail/components/reportData";

type Analysis = SpecialReport["platforms"][number];
type PlatformRow = {
  platform: string;
  analysis?: Analysis;
  capture?: SpecialAnswer;
};

const props = defineProps<{
  analyses: Analysis[];
  answers: SpecialAnswer[];
  findingLabels: Record<string, string>;
  sourceSummaries: Map<string, { text: string; missingLinks: boolean }>;
  captureStatuses: Record<string, string>;
}>();
const emit = defineEmits<{
  "open-answer": [number];
  "open-sources": [string];
}>();
const selectedPlatform = ref("");
const showAllFindings = ref(false);
const name = (platform: string) => platformNames[platform] || platform;

const rows = computed(() => {
  const entries = new Map<string, PlatformRow>();
  for (const analysis of props.analyses)
    entries.set(analysis.platform, { platform: analysis.platform, analysis });
  for (const capture of props.answers) {
    entries.set(capture.platform, {
      ...entries.get(capture.platform),
      platform: capture.platform,
      capture,
    });
  }
  return [...entries.values()];
});
const current = computed(
  () =>
    rows.value.find((row) => row.platform === selectedPlatform.value) ??
    rows.value.find((row) => row.analysis?.mentioned === true) ??
    rows.value.find((row) => row.analysis) ??
    rows.value[0],
);
const evidencePanels = computed(() =>
  rows.value.map((row) => ({
    ...row,
    findings: row.analysis?.findings ?? [],
    quotes: [...new Set(row.analysis?.evidence ?? [])],
  })),
);
const sentiments: Record<string, string> = {
  positive: "正面",
  neutral: "中性",
  negative: "负面",
  unknown: "倾向不明",
};
const findingDescriptions: Record<string, string> = {
  strength: "AI 给出了哪些推荐这个品牌的理由。",
  limitation: "AI 提到了哪些使用限制或潜在风险。",
  comparison: "AI 从哪些方面比较了不同品牌。",
  specification: "AI 对功能、规格或效果给出的具体说法，可对照官方资料核实。",
  price: "AI 回答中给出的价格或预算信息。",
  decision_factor: "AI 提到了哪些会影响选择的条件，比如预算、行业或使用场景。",
  verification: "可以用来核实这条说法的资料或线索。",
  inclusion: "AI 为什么把这个品牌列入候选名单。",
  exclusion: "AI 说明了为什么没有把这个品牌列入候选名单。",
  alternative: "AI 在什么条件下把其他品牌列为替代选项。",
  decision_gap: "做选择前还有哪些关键信息需要确认。",
};
const findingIcons: Record<string, FunctionalComponent> = {
  strength: ThumbsUp,
  limitation: ShieldCheck,
  comparison: Scale,
  specification: Ruler,
  price: Banknote,
  decision_factor: ListChecks,
  verification: FileSearch,
  inclusion: Trophy,
  exclusion: CircleSlash,
  alternative: Repeat,
  decision_gap: ClipboardList,
};

function select(platform: string) {
  if (platform === selectedPlatform.value) return;
  selectedPlatform.value = platform;
  showAllFindings.value = false;
}

function mentionLabel(row: PlatformRow) {
  if (row.analysis?.mentioned === true) return "已提及";
  if (row.analysis?.mentioned === false) return "未提及";
  if (row.capture && row.capture.status !== "done")
    return props.captureStatuses[row.capture.status] || "未分析";
  return row.analysis ? "无法判断" : "暂无分析";
}

function mentionTone(row: PlatformRow) {
  if (row.analysis?.mentioned === true) return "good";
  if (
    row.analysis?.mentioned === false ||
    row.capture?.status === "failed" ||
    row.capture?.status === "timeout" ||
    row.capture?.status === "unavailable"
  )
    return "bad";
  if (row.analysis) return "warn";
  if (
    row.capture &&
    ["running", "queued", "waiting"].includes(row.capture.status)
  )
    return "source";
  return "quiet";
}

function recommendationLabel(analysis: Analysis) {
  if (analysis.recommended === true) return "明确推荐";
  if (analysis.recommended === false) return "未明确推荐";
  return analysis.position != null ? "已记录位置" : "无法判断";
}

function recommendationTone(analysis: Analysis) {
  if (analysis.recommended === true) return "good";
  return "quiet";
}

function sentimentLabel(sentiment?: string) {
  return sentiment ? sentiments[sentiment] || "倾向不明" : "—";
}

function sentimentTone(sentiment?: string) {
  if (sentiment === "positive") return "good";
  if (sentiment === "negative") return "bad";
  if (sentiment === "neutral") return "neutral";
  return sentiment ? "warn" : "quiet";
}

function citationLabel(analysis: Analysis) {
  if (analysis.citations?.length) return `${analysis.citations.length} 条`;
  return "暂无";
}

function citationTone(analysis: Analysis) {
  if (analysis.citations?.length) return "source";
  return "quiet";
}

function formatExcerpt(text: string) {
  const escaped = text
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;");
  return escaped
    .replace(/\*\*([^*]+)\*\*/g, "<strong>$1</strong>")
    .replace(/`([^`]+)`/g, "<code>$1</code>");
}

function unavailableMessage(row: PlatformRow) {
  if (row.capture?.status === "failed")
    return row.capture.capture_failure_reason || "采集失败，暂无失败原因记录。";
  if (row.capture?.status === "done")
    return "已采集原始回答，暂无该平台的分析结果。";
  return row.capture
    ? `${mentionLabel(row)}，暂无可分析的回答。`
    : "暂无该平台的采集结果。";
}
</script>

<style scoped>
.performance {
  display: grid;
  min-width: 0;
  gap: 14px;
}
.platform-picker {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(min(100%, 212px), 1fr));
  gap: 12px;
}
.platform-button {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: stretch;
  gap: 8px;
  min-width: 0;
  padding: 12px;
  border: 1px solid var(--report-line);
  border-radius: 9px;
  background: var(--report-surface);
  color: var(--report-text);
  font: inherit;
  text-align: start;
  cursor: pointer;
  transition:
    background-color 0.18s ease,
    box-shadow 0.18s ease;
}
.platform-button[aria-pressed="true"] {
  transform: translateY(-2px);
  box-shadow: 0 6px 16px rgba(23, 59, 103, 0.14);
}
.platform-button {
  transition:
    background-color 0.18s ease,
    box-shadow 0.18s ease,
    transform 0.18s ease;
}
.platform-button[aria-pressed="true"] .card-selection {
  padding: 3px 10px;
  border-radius: 999px;
  background: var(--report-blue);
  color: #fff;
}
@media screen and (hover: hover) {
  .platform-button:hover .platform-identity strong {
    text-decoration: underline;
    text-underline-offset: 3px;
  }
}
.platform-card-top,
.platform-identity {
  display: flex;
  min-width: 0;
  align-items: center;
  gap: 8px;
}
.platform-card-top {
  justify-content: space-between;
}
.platform-identity strong {
  color: var(--report-blue);
  font-size: 14px;
  font-weight: 600;
  overflow-wrap: anywhere;
}
.platform-identity img,
.evidence-header img {
  flex: none;
  width: 22px;
  height: 22px;
  border-radius: 5px;
  object-fit: contain;
}
.card-indicator {
  flex: none;
  color: var(--report-muted);
}
.card-selection {
  display: inline-flex;
  flex: none;
  align-items: center;
  gap: 3px;
  color: var(--report-blue);
  font-size: 11px;
  font-weight: 600;
  white-space: nowrap;
  animation: selection-in 0.18s ease-out both;
}
@keyframes selection-in {
  from {
    opacity: 0;
    transform: translateY(2px);
  }
  to {
    opacity: 1;
    transform: none;
  }
}
.platform-card-status {
  display: inline-flex;
  align-items: center;
  align-self: flex-start;
  gap: 5px;
  color: var(--report-muted);
  font-size: 12px;
  font-weight: 600;
}
.platform-card-status::before {
  content: "";
  flex: none;
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: currentColor;
}
.platform-metrics {
  display: grid;
  grid-template-columns: minmax(0, 1.3fr) repeat(2, minmax(0, 1fr));
  gap: 4px 8px;
  padding-top: 8px;
  border-top: 1px solid var(--report-line);
}
.platform-metrics > span {
  display: grid;
  align-content: start;
  min-width: 0;
  gap: 2px;
}
.platform-metrics small,
.platform-card-note {
  color: var(--report-muted);
  font-size: 11px;
}
.platform-metrics strong {
  color: var(--report-text);
  font-size: 12px;
  font-weight: 600;
  overflow-wrap: anywhere;
}
.platform-metrics .position {
  color: var(--report-amber-ink);
}
.platform-button [data-tone="good"] {
  color: var(--el-color-success, #21ba45);
}
.platform-button [data-tone="bad"] {
  color: var(--report-rose-ink);
}
.platform-button [data-tone="rank"],
.platform-button [data-tone="warn"] {
  color: var(--el-color-warning, #e6a23c);
}
.platform-button [data-tone="neutral"] {
  color: var(--report-purple-ink);
}
.platform-button [data-tone="source"] {
  color: var(--report-blue);
}
.platform-button [data-tone="quiet"] {
  color: var(--report-muted);
}
.answer-link {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 0;
  border: 0;
  background: transparent;
  color: var(--report-blue);
  cursor: pointer;
}
.evidence-panel {
  min-width: 0;
  padding: 16px;
  border: 1px solid var(--report-line);
  border-radius: 12px;
  background: var(--report-surface);
  animation: evidence-in 0.2s ease-out both;
}
@keyframes evidence-in {
  from {
    opacity: 0;
    transform: translateY(6px);
  }
  to {
    opacity: 1;
    transform: none;
  }
}
.evidence-header {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px 12px;
  margin-bottom: 12px;
}
.evidence-header h3 {
  display: flex;
  align-items: center;
  gap: 6px;
  margin: 0;
  color: var(--report-text);
  font-size: 15px;
}
.evidence-header h3 .evidence-platform {
  color: var(--report-blue);
  font-weight: 650;
}
.evidence-header h3 small {
  color: var(--report-muted);
  font-size: 12px;
  font-weight: 500;
}
.evidence-grid {
  display: grid;
  grid-template-columns: minmax(0, 3fr) minmax(0, 2fr);
  gap: 0;
}
.evidence-main {
  min-width: 0;
  padding-inline-end: 20px;
  border-inline-end: 1px solid var(--report-line);
}
.evidence-reference {
  padding-inline-start: 20px;
}
.evidence-grid h4 {
  display: flex;
  align-items: center;
  gap: 6px;
  margin: 0 0 10px;
  color: var(--report-text);
  font-size: 13px;
}
.h4-icon {
  flex: none;
}
.h4-icon--blue {
  color: var(--report-blue);
}
.h4-icon--cyan {
  color: var(--report-cyan);
}
.h4-icon--rose {
  color: var(--report-rose-ink);
}
.evidence-grid h4 small {
  color: var(--report-muted);
  font-weight: 500;
}
.evidence-findings {
  display: grid;
  gap: 0;
  padding: 0;
  margin: 0 0 8px;
  list-style: none;
}
.evidence-findings li {
  padding: 10px 2px;
  border-bottom: 1px solid var(--report-line);
  overflow-wrap: anywhere;
}
.evidence-findings li:first-child {
  padding-top: 2px;
}
.evidence-findings li:last-child {
  border-bottom: 0;
}
.evidence-findings strong {
  font-size: 13px;
}
.finding-head {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px 8px;
}
.finding-kind {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  flex: none;
  padding: 2px 9px;
  border-radius: 5px;
  background: var(--report-blue-soft);
  color: var(--report-blue);
  font-size: 11px;
  font-weight: 600;
  line-height: 1.7;
  white-space: nowrap;
}
.finding-kind[data-kind="strength"],
.finding-kind[data-kind="inclusion"] {
  background: #e9f9ee;
  color: var(--el-color-success, #21ba45);
}
.finding-kind[data-kind="limitation"],
.finding-kind[data-kind="exclusion"],
.finding-kind[data-kind="alternative"] {
  background: var(--report-rose-soft);
  color: var(--report-rose-ink);
}
.finding-kind[data-kind="price"],
.finding-kind[data-kind="verification"] {
  background: var(--report-amber-soft);
  color: var(--report-amber-ink);
}
.finding-kind[data-kind="comparison"],
.finding-kind[data-kind="decision_factor"] {
  background: var(--report-purple-soft);
  color: var(--report-purple-ink);
}
.finding-kind[data-kind="decision_gap"] {
  background: var(--report-rose-soft);
  color: var(--report-rose-ink);
}
.evidence-findings p,
.evidence-empty {
  margin: 4px 0 0;
  color: var(--report-body);
  font-size: 13px;
  line-height: 1.65;
}
.evidence-reference {
  min-width: 0;
}
.evidence-reference blockquote,
.evidence-findings blockquote {
  margin: 2px 0;
  padding: 2px 12px 2px 13px;
  border-radius: 6px;
  background: linear-gradient(
    90deg,
    rgba(242, 104, 129, 0.12) 0%,
    rgba(242, 104, 129, 0.04) 32px,
    transparent 80px
  );
  color: var(--report-body);
  font-size: 13px;
  line-height: 1.65;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}
.evidence-findings blockquote {
  background: linear-gradient(
    90deg,
    rgba(71, 85, 105, 0.12) 0%,
    rgba(71, 85, 105, 0.04) 32px,
    transparent 80px
  );
}
.excerpt-inline code {
  padding: 0 4px;
  border-radius: 3px;
  background: var(--report-surface-subtle);
  font-size: 12px;
}
.evidence-disclosure {
  margin-top: 6px;
  font-size: 12px;
}
.quotes-disclosure summary {
  color: var(--report-blue);
  cursor: pointer;
  list-style: none;
}
.quotes-disclosure summary::-webkit-details-marker {
  display: none;
}
.quotes-disclosure summary::before {
  content: "";
  display: inline-block;
  width: 0;
  height: 0;
  margin-inline-end: 6px;
  border-left: 5px solid var(--report-blue);
  border-top: 4px solid transparent;
  border-bottom: 4px solid transparent;
  transform: rotate(0deg);
  transition: transform 0.18s ease;
  vertical-align: middle;
}
.quotes-disclosure[open] > summary::before {
  transform: rotate(90deg);
}
.quotes-scroll {
  display: grid;
  gap: 1px;
  max-height: 300px;
  margin-top: 4px;
  padding-right: 6px;
  overflow-y: auto;
  overscroll-behavior: contain;
  scrollbar-width: none;
}
.quotes-scroll::-webkit-scrollbar {
  display: none;
}
.reference-block {
  display: grid;
  gap: 8px;
  align-content: start;
  min-width: 0;
  padding: 12px;
  border: 1px solid var(--report-line);
  border-radius: 9px;
  background: var(--report-surface);
}
.reference-block + .reference-block {
  margin-top: 10px;
}
.reference-quotes[data-state="empty"] {
  border-style: dashed;
  background: transparent;
}
.reference-block h4 {
  margin: 0;
}
.competitor-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.competitor-tags span {
  display: inline-flex;
  align-items: center;
  padding: 2px 10px;
  border-radius: 5px;
  background: var(--report-rose-soft);
  color: var(--report-rose-ink);
  font-size: 12px;
  font-weight: 600;
  overflow-wrap: anywhere;
}
.evidence-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px 14px;
}
.answer-link {
  min-height: 24px;
  font-size: 12px;
  font-weight: 600;
}
.answer-link:hover {
  text-decoration: underline;
}
.answer-link.findings-link,
.answer-link.findings-link:hover {
  color: var(--report-purple);
}
.platform-button:focus-visible,
.answer-link:focus-visible,
summary:focus-visible {
  outline: 2px solid var(--report-blue);
  outline-offset: 2px;
}
@media (max-width: 760px) {
  .evidence-grid {
    grid-template-columns: minmax(0, 1fr);
  }
  .evidence-main {
    padding-inline-end: 0;
    padding-block-end: 14px;
    border-inline-end: 0;
    border-block-end: 1px solid var(--report-line);
  }
  .evidence-reference {
    padding-inline-start: 0;
    padding-block-start: 14px;
  }
}
@media (prefers-reduced-motion: reduce) {
  .platform-button,
  .card-selection,
  .evidence-panel {
    animation: none;
    transition: none;
  }
}
@media print {
  .performance {
    display: block;
  }
  .platform-button,
  .platform-button[aria-pressed="true"],
  .evidence-panel {
    animation: none;
    transition: none;
    transform: none;
    box-shadow: none;
  }
  .platform-button {
    break-inside: avoid;
  }
  .evidence-panel {
    display: block !important;
    margin-block-start: 12px;
    break-inside: auto;
  }
  .card-selection,
  .card-indicator,
  [data-pdf-exclude] {
    display: none !important;
  }
  .evidence-grid,
  .evidence-findings,
  .quotes-scroll {
    display: block;
  }
  .evidence-main {
    padding: 0 0 12px;
    border-inline-end: 0;
  }
  .evidence-reference {
    padding: 0;
  }
  .evidence-findings > li {
    display: list-item !important;
  }
  .quotes-scroll {
    max-height: none;
    overflow: visible;
  }
}
.answer-link.source-link--missing,
.answer-link.source-link--missing:hover {
  color: var(--el-color-danger);
}
.finding-guide {
  color: var(--report-muted);
  font-size: 11px;
  line-height: 1.6;
}
</style>

<style scoped src="./evidenceSummary.css"></style>
