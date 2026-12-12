<template>
  <section id="next-steps" class="card report-section">
    <div class="section-heading">
      <div>
        <h2><ReportSectionIcon kind="next" />接下来先做什么</h2>
      </div>
      <span class="muted">根据本次有效回答整理，点击查看对应证据</span>
    </div>
    <div class="steps">
      <article
        v-for="step in steps"
        :key="step.number"
        class="step"
        :style="{ '--step-accent': step.color, '--step-tint': step.tint }"
      >
        <header class="step-heading">
          <span class="step-icon" aria-hidden="true"
            ><component :is="step.icon" :size="16" :stroke-width="1.8"
          /></span>
          <h3>{{ step.title }}</h3>
          <span class="step-number" aria-hidden="true">{{ step.number }}</span>
        </header>
        <p>{{ step.description }}</p>
        <button
          type="button"
          @click="$emit('navigate', step.target, step.question)"
        >
          <span>{{ step.action }}</span><ArrowUpRight
            :size="15"
            aria-hidden="true"
          />
        </button>
      </article>
    </div>
  </section>
</template>
<script setup lang="ts">
import { computed } from "vue";
import ReportSectionIcon from "./ReportSectionIcon.vue";
import {
  ScanSearch,
  ChartNoAxesCombined,
  Send,
  ArrowUpRight,
} from "lucide-vue-next";
import { directQuestionEvidence, evidenceStats } from "./reportData";
import type { DiagnosisReport, QuestionEvidence } from "./reportTypes";
const props = defineProps<{
  report: DiagnosisReport;
  groups: QuestionEvidence[];
}>();
defineEmits<{ (event: "navigate", id: string, question?: string): void }>();
const stepAccents = [
  {
    icon: ScanSearch,
    color: "var(--report-blue)",
    tint: "var(--report-blue-soft)",
  },
  {
    icon: ChartNoAxesCombined,
    color: "var(--report-teal)",
    tint: "var(--report-teal-soft)",
  },
  {
    icon: Send,
    color: "var(--report-amber)",
    tint: "var(--report-amber-soft)",
  },
];
const steps = computed(() => {
  const core = props.report.core_diagnosis;
  const aiSteps = (core?.next_steps || []).flatMap((step) => {
    if (
      !step.title?.trim() ||
      !step.description?.trim() ||
      !Number.isInteger(step.evidence_index) ||
      step.evidence_index < 1
    )
      return [];
    const evidence = core?.evidence?.[step.evidence_index - 1];
    if (
      !evidence?.question ||
      !["direct", "recommendation"].includes(evidence.kind)
    )
      return [];
    const exists =
      evidence.kind === "direct"
        ? directQuestionEvidence(props.report).some(
            (item) =>
              item.platform === evidence.platform &&
              item.question === evidence.question,
          )
        : props.groups.some(
            (group) =>
              group.question === evidence.question &&
              group.answers.some(
                (item) => item.answer.platform === evidence.platform,
              ),
          );
    if (!exists) return [];
    return [
      {
        title: step.title,
        description: step.description,
        action: `查看依据 ${step.evidence_index} · ${evidence.kind === "direct" ? "品牌直问" : "问题原文"}`,
        target:
          evidence.kind === "direct" ? "direct-question" : "question-analysis",
        question: evidence.question,
      },
    ];
  });
  if (aiSteps.length) {
    return aiSteps.map((step, index) => ({
      ...step,
      ...stepAccents[index % stepAccents.length],
      number: String(index + 1).padStart(2, "0"),
    }));
  }
  const stats = evidenceStats(props.groups);
  const directCount = directQuestionEvidence(props.report).length;
  const focus = props.groups
    .filter((group) => group.answers.length)
    .map((group) => ({
      ...group,
      mentions: group.answers.filter((item) => item.answer.mentioned).length,
    }))
    .sort(
      (a, b) => a.mentions / a.answers.length - b.mentions / b.answers.length,
    )[0];
  const hasSources = props.groups.some((group) =>
    group.answers.some(
      (item) => item.sources.length || item.searchSources.length,
    ),
  );
  const content = !stats.total
    ? [
        {
          title: "先检查推荐回答是否完整",
          description:
            "本次暂无可分析的自然推荐回答，不能据此判定品牌表现差。先核对各问题的采集结果。",
          action: "检查问题与回答",
          target: "question-analysis",
        },
        {
          title: directCount ? "单独核对品牌主体" : "确认主推业务与提问场景",
          description: directCount
            ? `已有 ${directCount} 个平台的品牌直问回答。先核对企业、产品和官网是否一致，直问结果不替代自然推荐结果。`
            : "核对问题是否对应自己的产品、目标客户和购买场景，避免用不相关的问题判断品牌表现。",
          action: directCount ? "核对品牌直问" : "查看诊断问题",
          target: directCount ? "direct-question" : "generated-questions",
        },
        {
          title: "保留原问题，补采后再判断",
          description:
            "记录本次问题、平台与地域条件，取得有效回答后再建立基线，不把空回答当成零提及。",
          action: "查看复测问题",
          target: "generated-questions",
        },
      ]
    : [
        {
          title: directCount
            ? "先核对品牌主体与产品信息"
            : "先确认本次业务场景",
          description: directCount
            ? `对照 ${directCount} 个平台的品牌直问原文，核对企业名称、官网和产品定位。评价正面也不代表认对了品牌，发现错误后先统一官方信息。`
            : "本次没有可分析的品牌直问结果。先确认推荐问题与主推产品、目标客户匹配，再据此制定内容方向。",
          action: directCount ? "核对品牌直问" : "核对业务问题",
          target: directCount ? "direct-question" : "question-analysis",
        },
        {
          title: !stats.mentioned
            ? "围绕核心问题补齐内容证据"
            : focus?.mentions === 0
              ? "优先检查尚未提及的业务场景"
              : "核对提及语境，补强内容证据",
          description: focus
            ? `从“${focus.question}”开始：${focus.answers.length} 条有效回答中 ${focus.mentions} 条提及品牌。对照原文，核对产品说明、功能与真实案例是否充分，不将单次提及当作能力证明。`
            : "对照平台原文与品牌资料，补充可核验的产品介绍、功能说明和真实案例。",
          action: "查看问题与原文证据",
          target: "question-analysis",
        },
        {
          title: hasSources
            ? "筛选来源，执行后同题复测"
            : "补充内容后，用原问题复测",
          description: hasSources
            ? "从本次来源中筛选相关页面与可测试渠道，核验后再使用。补充内容后，保持问题、平台与地域条件一致，分开观察自然提及和品牌识别。"
            : "本次暂无可用的关联网页，先整理官方产品与案例内容。执行后保持问题、平台与地域条件一致，分开观察自然提及和品牌识别。",
          action: hasSources ? "研究本次内容来源" : "查看复测问题",
          target: hasSources ? "reference-materials" : "generated-questions",
        },
      ];
  return content.map((step, index) => ({
    ...step,
    ...stepAccents[index],
    number: `0${index + 1}`,
    question:
      step.target === "question-analysis" && stats.total
        ? focus?.question
        : undefined,
  }));
});
</script>
<style scoped lang="scss">
.steps {
  display: flex;
  flex-wrap: wrap;
  align-items: stretch;
  gap: 12px;
}
.step {
  flex: 1 1 260px;
  min-width: 0;
  box-sizing: border-box;
  display: flex;
  flex-direction: column;
  padding: 14px;
  border-radius: 9px;
  background: var(--report-surface-subtle);
  h3 {
    flex: 1;
    min-width: 0;
    margin: 0;
    color: var(--report-text);
    font-size: 13px;
    font-weight: 600;
    line-height: 1.6;
  }
  p {
    font-size: 12px;
    line-height: 1.75;
    color: var(--report-body);
    margin: 10px 0 12px;
  }
  button {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    width: 100%;
    min-height: 32px;
    margin-top: auto;
    border: 0;
    border-radius: 6px;
    background: var(--report-surface);
    color: var(--report-body);
    font-size: 12px;
    font-weight: 500;
    cursor: pointer;
    padding: 7px 10px;
    transition: background 0.16s;
    &:focus-visible {
      outline: 2px solid var(--step-accent);
      outline-offset: 3px;
    }
    > svg {
      flex: none;
      color: var(--step-accent);
    }
    &:hover {
      background: var(--step-tint);
      color: var(--report-text);
    }
  }
}
.step-heading {
  display: flex;
  align-items: center;
  gap: 8px;
}
.step-icon {
  display: inline-flex;
  flex: 0 0 28px;
  align-items: center;
  justify-content: center;
  height: 28px;
  background: var(--step-tint);
  border-radius: 7px;
  color: var(--step-accent);
}
.step-number {
  color: var(--report-muted);
  font-size: 11px;
  font-weight: 500;
  margin-left: 4px;
}
@media (max-width: 760px) {
  .steps {
    gap: 10px;
  }
}
</style>
