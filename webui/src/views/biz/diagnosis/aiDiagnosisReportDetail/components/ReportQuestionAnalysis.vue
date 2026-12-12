<template>
  <section id="question-analysis" class="card report-section">
    <div class="section-heading">
      <div>
        <h2><ReportSectionIcon kind="question" />按业务问题看诊断</h2>
      </div>
      <span class="tag">{{ groups.length }} 个推荐问题</span>
    </div>
    <div
      class="question-tabs"
      role="tablist"
      aria-label="诊断问题"
      data-pdf-exclude
    >
      <button
        v-for="(group, index) in questionViews"
        :key="group.question"
        type="button"
        role="tab"
        :aria-selected="activeIndex === index"
        :id="`question-tab-${index}`"
        :tabindex="activeIndex === index ? 0 : -1"
        :aria-controls="`question-panel-${index}`"
        :class="{ active: activeIndex === index }"
        :style="{
          '--choice-accent':
            questionStyles[index % questionStyles.length].color,
        }"
        :title="`${group.angle}：${group.mentionCount}/${group.answers.length} 条回答提及目标品牌`"
        @click="activeIndex = index"
        @keydown="onTabKeydown($event, index)"
      >
        <span class="tab-icon" aria-hidden="true"
          ><component
            :is="questionStyles[index % questionStyles.length].icon"
            :size="16"
            :stroke-width="1.8"
        /></span>
        <span class="tab-title">{{ group.angle }}</span>
        <span class="tab-count"
          ><strong>{{ group.mentionCount }}</strong
          ><span>/{{ group.answers.length }}</span
          ><span class="tab-count-label">提及</span></span
        >
        <ChevronRight
          class="tab-switch"
          :size="15"
          :stroke-width="2"
          aria-hidden="true"
        />
      </button>
    </div>
    <p v-if="!groups.length" class="empty-message">暂无推荐问题记录。</p>
    <article
      v-for="(group, index) in questionViews"
      :id="`question-panel-${index}`"
      :key="group.question"
      class="question-panel"
      :class="{ 'question-panel--inactive': activeIndex !== index }"
      role="tabpanel"
      :aria-labelledby="`question-tab-${index}`"
      :aria-label="group.angle"
    >
      <div class="question-summary">
        <div class="question-intro">
          <div class="question-kicker">
            <span>当前问题</span
            ><span class="question-angle">{{ group.angle }}</span>
          </div>
          <h3>{{ group.question }}</h3>
          <dl v-if="group.user_scenario" class="question-scenario">
            <dt>提问场景</dt>
            <dd>{{ group.user_scenario }}</dd>
          </dl>
        </div>
        <aside class="question-result" aria-label="本题品牌提及情况">
          <span class="result-label">品牌提及</span>
          <div class="result-count">
            <strong
              :data-report-final="
                group.answers.length ? group.mentionCount : '—'
              "
              :aria-label="
                group.answers.length
                  ? `${group.mentionCount} 条回答提及`
                  : '暂无可分析回答'
              "
              >{{
                group.answers.length
                  ? Math.round(
                      activeIndex === index
                        ? (metricValues.mention ?? 0)
                        : group.mentionCount,
                    )
                  : "—"
              }}</strong><span v-if="group.answers.length"
              >/ {{ group.answers.length }} 条回答</span
            >
          </div>
          <p
            :class="[
              'result-state',
              group.mentionCount
                ? 'result-state--positive'
                : group.answers.length
                  ? 'result-state--absent'
                  : '',
            ]"
          >
            {{
              group.mentionCount
                ? "已被提及"
                : group.answers.length
                  ? "暂未被提及"
                  : "暂无可分析回答"
            }}
          </p>
        </aside>
      </div>
      <ReportQuestionResearch
        :brands="group.brands"
        :total="group.answers.length"
        :answers="group.answers"
        @open-answer="openAnswer(index, $event)"
        :animated-values="activeIndex === index ? metricValues : undefined"
      />
      <div class="answers-heading">
        <h3>各平台如何回答</h3>
        <nav
          v-if="group.answers.length"
          class="answer-platform-nav"
          aria-label="快速定位平台回答"
          data-pdf-exclude
        >
          <a
            v-for="item in group.answers"
            :key="item.answer.platform"
            :href="`#answer-${index}-${item.answer.platform}`"
            :aria-label="`跳转到${platformNames[item.answer.platform] || item.answer.platform}的回答`"
            @click.prevent="openAnswer(index, item.answer.platform)"
          >
            <img
              v-if="platformIcons[item.answer.platform]"
              :src="platformIcons[item.answer.platform]"
              alt=""
            />
            {{ platformNames[item.answer.platform] || item.answer.platform }}
          </a>
        </nav>
      </div>
      <p v-if="!group.answers.length" class="empty-message">
        该问题暂无可分析的回答，可在后续复测时补充。
      </p>
      <div
        v-for="item in group.answers"
        :key="item.answer.platform"
        class="answer-item"
        :id="`answer-${index}-${item.answer.platform}`"
        tabindex="-1"
      >
        <div class="answer-head">
          <span class="platform"
            ><img
              v-if="platformIcons[item.answer.platform]"
              :src="platformIcons[item.answer.platform]"
              alt=""
            />{{
              platformNames[item.answer.platform] || item.answer.platform
            }}</span
          ><span
            :class="[
              'tag',
              item.answer.mentioned ? 'tag--success' : 'tag--danger',
            ]"
            >{{
              item.answer.mentioned
                ? contextNames[item.answer.mention_context_type || ""] ||
                  "已提及"
                : "未提及"
            }}</span
          ><span v-if="item.answer.mention_position" class="tag"
            >排位 {{ item.answer.mention_position }}</span
          ><span v-if="item.answer.ai_has_search" class="muted">联网搜索</span>
        </div>
        <blockquote v-if="item.answer.mention_context_quote">
          {{ item.answer.mention_context_quote }}
        </blockquote>
        <p v-if="item.answer.mention_description" class="check-copy">
          {{ item.answer.mention_description }}
        </p>
        <div
          v-if="item.answer.mentioned_brands?.length"
          class="tags answer-brands"
        >
          <span class="muted">提取品牌</span
          ><span
            v-for="brand in item.answer.mentioned_brands"
            :key="brand"
            :class="[
              'tag',
              brand === report.brand_name
                ? 'tag--primary'
                : (group.brandPlatforms.get(brand)?.size || 0) > 1
                  ? 'tag--shared-competitor'
                  : '',
            ]"
            :title="
              brand === report.brand_name
                ? '目标品牌'
                : `本题有 ${group.brandPlatforms.get(brand)?.size || 1} 个平台提及该名称（按原名称统计）`
            "
            >{{ brand
            }}<small
              v-if="
                brand !== report.brand_name &&
                (group.brandPlatforms.get(brand)?.size || 0) > 1
              "
              class="shared-platform-count"
              >{{ group.brandPlatforms.get(brand)?.size }} 平台</small
            ></span
          >
        </div>
        <details v-if="item.content" class="answer-details">
          <summary>查看完整原始回答</summary>
          <ReportAnswerMarkdown :content="item.content" />
        </details>
        <p v-else class="report-note"
          >该记录未保留可展示的原文，以上为分析结果。</p
        >
        <details
          v-if="item.sources.length || item.searchSources.length"
          class="answer-details"
        >
          <summary>
            查看来源 ·
            {{ uniqueSources([...item.sources, ...item.searchSources]).length }}
            篇
          </summary>
          <p class="report-note">
            回答关联来源由系统整理；搜索返回来源可能未被最终答案引用，发布前需打开核验。
          </p>
          <div class="source-list answer-source-list">
            <a
              v-for="(source, sourceIndex) in uniqueSources([
                ...item.sources,
                ...item.searchSources,
              ])"
              :key="sourceKey(source.url)"
              :href="source.url"
              class="source-link answer-source"
              target="_blank"
              rel="noopener noreferrer"
            >
              <span class="source-number" aria-hidden="true">{{
                String(sourceIndex + 1).padStart(2, "0")
              }}</span>
              <div class="source-meta">
                <span
                  :class="[
                    'source-kind',
                    item.sources.some(
                      (link) => sourceKey(link.url) === sourceKey(source.url),
                    )
                      ? 'source-kind--linked'
                      : 'source-kind--search',
                  ]"
                  >{{
                    item.sources.some(
                      (link) => sourceKey(link.url) === sourceKey(source.url),
                    )
                      ? "回答关联来源"
                      : "搜索返回来源"
                  }}</span
                >
                <span class="source-site">{{
                  source.sitename || sourceHost(source.url)
                }}</span>
              </div>
              <div class="source-title-row">
                <strong>{{
                  source.title || sourceHost(source.url)
                }}</strong><span class="source-open" aria-hidden="true"
                  >打开 ↗</span
                >
              </div>
              <div
                v-if="source.linked_brands?.length"
                class="source-brand-list"
              >
                <span>关联品牌</span
                ><span
                  v-for="brand in source.linked_brands"
                  :key="brand"
                  class="source-brand"
                  >{{ brand }}</span
                >
              </div>
            </a>
          </div>
        </details>
      </div>
    </article>
  </section>
</template>
<script setup lang="ts">
import ReportSectionIcon from "./ReportSectionIcon.vue";
import ReportQuestionResearch from "./ReportQuestionResearch.vue";
import ReportAnswerMarkdown from "./ReportAnswerMarkdown.vue";
import { computed, nextTick, ref } from "vue";
import { useQuestionGrowth } from "./useQuestionGrowth";
import {
  Compass,
  Users,
  Wallet,
  SlidersHorizontal,
  ArrowLeftRight,
  ChevronRight,
} from "lucide-vue-next";
import {
  competitorCounts,
  contextNames,
  platformIcons,
  platformNames,
  sourceHost,
  sourceKey,
  uniqueSources,
} from "./reportData";
import type { DiagnosisReport, QuestionEvidence } from "./reportTypes";
const questionStyles = [
  { icon: Compass, color: "#005eec" },
  { icon: Users, color: "#00c49a" },
  { icon: Wallet, color: "#ff9100" },
  { icon: SlidersHorizontal, color: "#783cff" },
  { icon: ArrowLeftRight, color: "#ff3568" },
];

const props = defineProps<{
  report: DiagnosisReport;
  groups: QuestionEvidence[];
}>();
function collectBrandPlatforms(group: QuestionEvidence) {
  const platforms = new Map<string, Set<string>>();
  group.answers.forEach(({ answer }) => {
    const brands = new Set([
      ...(answer.mentioned_brands || []),
      ...(answer.competitor_brands || []),
    ]);
    brands.forEach((brand) => {
      if (!brand || brand === props.report.brand_name) return;
      if (!platforms.has(brand)) platforms.set(brand, new Set());
      platforms.get(brand)!.add(answer.platform);
    });
  });
  return platforms;
}
const questionViews = computed(() =>
  props.groups.map((group) => ({
    ...group,
    mentionCount: group.answers.filter((item) => item.answer.mentioned).length,
    brands: competitorCounts(group.answers, props.report.brand_name),
    brandPlatforms: collectBrandPlatforms(group),
  })),
);
const activeIndex = ref(0);
function selectQuestion(question: string) {
  const index = questionViews.value.findIndex(
    (item) => item.question === question,
  );
  if (index >= 0) activeIndex.value = index;
}
defineExpose({ selectQuestion });
const metricValues = useQuestionGrowth(() => {
  const group = questionViews.value[activeIndex.value];
  const metrics: Record<string, number> = { mention: group?.mentionCount ?? 0 };
  group?.brands.forEach((brand) => {
    metrics[`count:${brand.brand}`] = brand.count;
    metrics[`coverage:${brand.brand}`] = group.answers.length
      ? Math.min(1, brand.count / group.answers.length)
      : 0;
  });
  return metrics;
});
function openAnswer(index: number, platform: string) {
  const element = document.getElementById(`answer-${index}-${platform}`);
  element
    ?.querySelector<HTMLDetailsElement>("details")
    ?.setAttribute("open", "");
  element?.scrollIntoView({
    behavior: window.matchMedia("(prefers-reduced-motion: reduce)").matches
      ? "auto"
      : "smooth",
    block: "start",
  });
  element?.focus({ preventScroll: true });
}
async function onTabKeydown(event: KeyboardEvent, index: number) {
  const count = props.groups.length;
  if (!count || !["ArrowLeft", "ArrowRight", "Home", "End"].includes(event.key))
    return;
  event.preventDefault();
  activeIndex.value =
    event.key === "Home"
      ? 0
      : event.key === "End"
        ? count - 1
        : (index + (event.key === "ArrowRight" ? 1 : -1) + count) % count;
  const container = (event.currentTarget as HTMLElement).parentElement;
  await nextTick();
  container
    ?.querySelector<HTMLElement>(`#question-tab-${activeIndex.value}`)
    ?.focus();
}
</script>
<style scoped lang="scss">
#question-analysis {
  overflow: visible;
}

.question-tabs {
  display: flex;
  gap: 12px;
  max-width: 100%;
  overflow-x: auto;
  margin-bottom: 18px;
  button {
    position: relative;
    display: inline-flex;
    flex: 1 0 auto;
    align-items: center;
    gap: 9px;
    min-height: 52px;
    padding: 10px 12px;
    background: var(--report-surface-subtle);
    border: 0;
    border-radius: 8px;
    box-shadow: none;
    transition: background 0.16s;
    cursor: pointer;
    color: var(--report-text);
    white-space: nowrap;
    text-align: left;
    &::after {
      content: "";
      position: absolute;
      left: 12px;
      bottom: 0;
      width: 28px;
      height: 3px;
      border-radius: 2px;
      background: var(--choice-accent);
      opacity: 0;
      transform: scaleX(0);
      transform-origin: left center;
      transition:
        transform 0.24s cubic-bezier(0.22, 1, 0.36, 1),
        opacity 0.18s ease;
    }
    &:hover {
      background: #edf0f5;
    }
    &:focus-visible {
      outline-offset: -2px;
    }
  }
  button.active {
    background: color-mix(in srgb, var(--choice-accent) 8%, white);
    .tab-switch {
      color: var(--choice-accent);
      transform: rotate(90deg);
    }
    .tab-title {
      font-weight: 700;
    }
    &::after {
      opacity: 1;
      transform: scaleX(1);
    }
  }
}
.tab-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: 0 0 28px;
  height: 28px;
  border-radius: 7px;
  background: var(--choice-accent);
  color: #fff;
}
.tab-switch {
  flex: none;
  color: var(--report-body);
  transition: transform 0.16s;
}

.tab-title {
  font-size: 13px;
  font-weight: 600;
}
.tab-count {
  display: inline-flex;
  align-items: baseline;
  gap: 2px;
  margin-left: auto;
  padding: 4px 6px;
  border-radius: 5px;
  background: var(--report-surface);
  line-height: 1.4;
  font-variant-numeric: tabular-nums;
  strong {
    color: var(--report-text);
    font-size: 12px;
    font-weight: 600;
  }
  > span {
    color: var(--report-body);
    font-size: 11px;
  }
  .tab-count-label {
    margin-left: 3px;
    font-size: 10px;
  }
}
.question-panel--inactive {
  display: none;
}
.question-summary {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(220px, 0.24fr);
  gap: 28px;
  align-items: start;
  margin: 0 0 24px;
}
.question-kicker {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 6px;
  color: var(--report-muted);
  font-size: 12px;
}
.question-angle {
  color: var(--report-body);
  font-weight: 600;
}
.question-intro {
  min-width: 0;
  h3 {
    margin: 0;
    color: var(--report-text);
    font-size: 17px;
    line-height: 1.6;
    font-weight: 600;
  }
}
.question-scenario {
  display: grid;
  grid-template-columns: auto minmax(0, 1fr);
  gap: 12px;
  margin: 10px 0 0;
  font-size: 13px;
  line-height: 1.9;
  dt {
    color: var(--report-muted);
  }
  dd {
    margin: 0;
    color: var(--report-body);
  }
}
.question-result {
  display: grid;
  grid-template-columns: auto minmax(0, 1fr);
  align-items: center;
  gap: 8px 12px;
  padding: 14px 16px;
  background: #f7f8fa;
  border-radius: 10px;
}
.result-label {
  color: var(--report-muted);
  font-size: 12px;
}
.result-count {
  display: flex;
  justify-self: end;
  align-items: baseline;
  gap: 6px;
  white-space: nowrap;
  strong {
    font-size: 26px;
    line-height: 1;
    color: #005eec;
    font-weight: 650;
  }
  span {
    font-size: 12px;
    color: var(--report-muted);
  }
}
.result-state {
  grid-column: 1 / -1;
  display: flex;
  align-items: center;
  gap: 6px;
  margin: 0;
  color: var(--report-muted);
  font-size: 12px;
  line-height: 1.5;
  &::before {
    content: "";
    width: 5px;
    height: 5px;
    border-radius: 50%;
    background: currentColor;
  }
  &--positive {
    color: #21ba45;
    font-weight: 600;
  }
  &--absent {
    color: var(--report-amber-ink);
  }
}
.check-copy {
  font-size: 14px;
  line-height: 2;
  color: var(--report-body);
  margin: 0;
}
.answers-heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin: 0 0 18px;
  h3 {
    margin: 0;
    font-size: 15px;
  }
}
.answer-platform-nav {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  justify-content: flex-end;
  gap: 4px;
  a {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    padding: 5px 8px;
    border-radius: 5px;
    font-size: 12px;
    line-height: 1.5;
    text-decoration: none;
    color: var(--report-body);
    transition:
      color 0.16s,
      background 0.16s;
    &:hover,
    &:focus-visible {
      color: var(--report-blue);
      background: var(--report-blue-soft);
    }
  }
  img {
    width: 16px;
    height: 16px;
    object-fit: contain;
  }
}
.answer-item {
  scroll-margin-top: 16px;
  margin-top: 14px;
  padding: 16px;
  background: #fff;
  border-radius: 10px;
  box-shadow: 0 3px 14px rgba(25, 36, 56, 0.045);
  blockquote {
    margin: 12px 0;
    padding-left: 12px;
    border-left: 2px solid var(--report-blue);
    color: var(--report-body);
    font-size: 13px;
    line-height: 1.9;
  }
}
.answer-head {
  position: sticky;
  top: 0;
  z-index: 3;
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  margin: -16px -16px 14px;
  padding: 12px 16px;
  border-radius: 10px 10px 0 0;
  background: #fff;
  border-bottom: 1px solid #f0f2f5;
}
.answer-brands {
  margin-top: 12px;
  gap: 5px;
  > .muted {
    flex-basis: 100%;
    margin-bottom: 2px;
  }
}
.answer-head .tag,
.answer-brands .tag {
  padding: 2px 6px;
  gap: 3px;
  border-radius: 4px;
  font-size: 11px;
  line-height: 1.5;
}
.answer-head .tag--danger,
.answer-head .tag--success {
  padding: 2px 5px;
  font-size: 10px;
  line-height: 1.4;
  border-radius: 3px;
}
.answer-head .tag--danger {
  background: #ff0000;
  color: #fff;
}
.answer-head .tag--success {
  background: #21ba45;
  color: #fff;
}
.answer-brands .tag--shared-competitor {
  background: var(--el-color-success-light-9);
  color: var(--el-color-success);
  font-weight: 500;
}
.shared-platform-count {
  margin-left: 1px;
  padding-left: 4px;
  border-left: 1px solid var(--el-color-success-light-5);
  font-size: 10px;
  font-weight: 400;
  white-space: nowrap;
}
.answer-source-list {
  gap: 4px;
  .answer-source {
    position: relative;
    padding: 12px 10px 12px 42px;
    background: #fff;
    border-radius: 6px;
    &:hover {
      background: #f8f9fb;
    }
    + .answer-source {
      border-top: 1px solid #f0f2f5;
    }
  }
}
.source-number {
  position: absolute;
  top: 12px;
  left: 10px;
  color: var(--report-text);
  font-size: 12px;
  line-height: 19px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}
.source-meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 6px;
}
.source-kind {
  padding: 2px 6px;
  border-radius: 4px;
  font-size: 10px;
  line-height: 1.5;
  font-weight: 500;
}
.source-kind--linked {
  color: var(--el-color-success);
  background: var(--el-color-success-light-9);
}
.source-kind--search {
  color: #c45c00;
  background: #fff2df;
}
.source-site {
  color: var(--report-muted);
  font-size: 11px;
  overflow-wrap: anywhere;
}
.source-title-row {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 16px;
  strong {
    flex: 1;
    min-width: 0;
    display: block;
    white-space: normal;
    overflow: visible;
    text-overflow: clip;
    -webkit-line-clamp: unset;
    max-height: none;
    overflow-wrap: anywhere;
    color: var(--report-text);
    font-size: 13px;
    line-height: 1.7;
    font-weight: 600;
  }
}
.source-open {
  flex: none;
  font-size: 11px;
  color: var(--report-text);
  white-space: nowrap;
}
.source-brand-list {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 5px;
  margin-top: 8px;
  font-size: 11px;
  color: var(--report-muted);
}
.source-brand {
  color: #b73565;
  background: #fff1f5;
  padding: 1px 5px;
  border-radius: 3px;
}
@media (max-width: 480px) {
  .source-open {
    font-size: 0;
    &::after {
      content: "↗";
      font-size: 14px;
    }
  }
}
.answer-details {
  margin-top: 14px;
  .source-list {
    margin-top: 12px;
  }
}
@media (max-width: 800px) {
  .question-tabs {
    gap: 10px;
    button {
      flex: 0 0 auto;
    }
  }
  .question-summary {
    grid-template-columns: 1fr;
    gap: 20px;
    margin-bottom: 28px;
  }
  .answer-platform-nav {
    justify-content: flex-start;
    a {
      min-height: 44px;
      box-sizing: border-box;
    }
  }
  .answers-heading {
    align-items: flex-start;
    flex-direction: column;
    gap: 8px;
  }
}
@media (max-width: 480px) {
  .question-scenario {
    grid-template-columns: 1fr;
    gap: 4px;
  }
  .question-intro h3 {
    font-size: 17px;
  }
}
@media print {
  .answer-head {
    position: static;
  }
  .question-panel--inactive {
    display: block;
  }
  .question-panel {
    margin-bottom: 24px;
  }
}
</style>
