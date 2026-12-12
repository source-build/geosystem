<template>
  <section
    v-if="hasContent"
    :id="mode === 'summary' ? 'ai-summary' : 'deep-insights'"
    class="card report-section"
  >
    <div class="section-heading">
      <h2>
        <ReportSectionIcon kind="insights" />{{
          mode === "summary" ? "AI 分析与建议" : "差距假设与平台线索"
        }}
      </h2>
      <span class="tag tag--warning">AI 归纳，待核验</span>
    </div>
    <template v-if="mode === 'summary'">
      <div
        v-if="report.executive_summary?.overall_position"
        class="insight-overview"
      >
        <Lightbulb :size="20" aria-hidden="true" />
        <div>
          <span class="insight-eyebrow">总体判断</span>
          <p>{{ report.executive_summary.overall_position }}</p>
        </div>
      </div>
      <div v-if="findings.length || priorities.length" class="insight-columns">
        <section
          v-if="findings.length"
          class="insight-panel insight-panel--findings"
        >
          <header>
            <h3><ScanSearch :size="17" aria-hidden="true" />关键发现</h3>
            <span>{{ findings.length }} 项</span>
          </header>
          <ol>
            <li v-for="(text, index) in findings" :key="text">
              <span class="insight-number">{{
                String(index + 1).padStart(2, "0")
              }}</span>
              <p>{{ text }}</p>
            </li>
          </ol>
        </section>
        <section
          v-if="priorities.length"
          class="insight-panel insight-panel--actions"
        >
          <header>
            <h3><Target :size="17" aria-hidden="true" />建议方向</h3>
            <span>{{ priorities.length }} 项</span>
          </header>
          <ol>
            <li v-for="(text, index) in priorities" :key="text">
              <span class="insight-number">{{
                String(index + 1).padStart(2, "0")
              }}</span>
              <p>{{ text }}</p>
            </li>
          </ol>
        </section>
      </div>
    </template>
    <template v-else>
      <details v-if="gapSections.length" class="insight-details" open>
        <summary
          >内容、场景与定位差距
          <span class="hypothesis-label">待验证假设</span></summary
        >
        <div class="gap-grid">
          <section
            v-for="item in gapSections"
            :key="item.title"
            class="gap-item"
          >
            <h4>{{ item.title }}</h4>
            <ul>
              <li v-for="text in item.texts" :key="text">{{ text }}</li>
            </ul>
          </section>
        </div>
      </details>
      <details
        v-if="report.platform_insights?.length"
        class="insight-details"
        open
      >
        <summary>
          平台差异线索
          <span class="insight-count"
            >{{ report.platform_insights.length }} 个平台</span
          >
        </summary>
        <div class="platform-insights">
          <article
            v-for="item in report.platform_insights"
            :key="item.platform"
            class="platform-insight"
          >
            <h4>
              <img
                v-if="platformIcons[item.platform]"
                :src="platformIcons[item.platform]"
                alt=""
              />{{ platformNames[item.platform] || item.platform }}
            </h4>
            <p v-if="item.possible_reason">{{ item.possible_reason }}</p>
            <div
              v-if="item.brand_diversity || item.response_style"
              class="insight-traits"
            >
              <span v-if="item.brand_diversity" class="trait-diversity"
                ><b>品牌多样性</b>{{ item.brand_diversity }}</span
              ><span v-if="item.response_style" class="trait-style"
                ><b>回答风格</b>{{ item.response_style }}</span
              >
            </div>
          </article>
        </div>
      </details>
    </template>
    <p class="insight-note">
      以上为报告中的 AI
      归纳；原因、内容缺口及平台差异需结合原始回答和品牌资料核验。
    </p>
  </section>
</template>
<script setup lang="ts">
import { computed } from "vue";
import { Lightbulb, ScanSearch, Target } from "lucide-vue-next";
import ReportSectionIcon from "./ReportSectionIcon.vue";
import { platformNames, platformIcons } from "./reportData";
import type { DiagnosisReport } from "./reportTypes";
const props = withDefaults(
  defineProps<{ report: DiagnosisReport; mode?: "summary" | "details" }>(),
  { mode: "details" },
);
const findings = computed(
  () => props.report.executive_summary?.key_findings || [],
);
const priorities = computed(
  () => props.report.executive_summary?.priority_focus || [],
);
const gapSections = computed(() => {
  const gap = props.report.brand_gap_analysis;
  if (!gap) return [];
  return [
    { title: "内容检查线索", texts: gap.content_gap || [] },
    { title: "场景表现归纳", texts: gap.context_gap || [] },
    {
      title: "定位差距假设",
      texts: gap.positioning_gap ? [gap.positioning_gap] : [],
    },
    {
      title: "可能原因",
      texts: gap.root_cause_if_not_mentioned
        ? [gap.root_cause_if_not_mentioned]
        : [],
    },
  ].filter((item) => item.texts.length);
});
const hasContent = computed(() =>
  props.mode === "summary"
    ? Boolean(
        props.report.executive_summary?.overall_position ||
        findings.value.length ||
        priorities.value.length,
      )
    : Boolean(
        gapSections.value.length || props.report.platform_insights?.length,
      ),
);
</script>
<style scoped lang="scss">
.insight-overview {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  padding: 14px 16px;
  margin-bottom: 20px;
  border-radius: 8px;
  background: #f7f2ff;
  > svg {
    flex: none;
    margin-top: 2px;
    color: #8000ff;
  }
  p {
    margin: 5px 0 0;
    font-size: 15px;
    font-weight: 600;
    line-height: 1.8;
    color: var(--report-text);
  }
}
.insight-eyebrow {
  font-size: 11px;
  color: #8000ff;
  font-weight: 600;
}
.insight-columns {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 20px;
  margin-bottom: 20px;
}
.insight-panel {
  --insight-accent: #8000ff;
  --insight-soft: #f5efff;
  min-width: 0;
  padding: 16px;
  border-radius: 9px;
  background: #fff;
  box-shadow: 0 3px 14px rgba(25, 36, 56, 0.045);
  header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    margin-bottom: 12px;
    > span {
      font-size: 11px;
      color: var(--report-muted);
    }
  }
  h3 {
    display: flex;
    align-items: center;
    gap: 7px;
    margin: 0;
    font-size: 14px;
    svg {
      color: var(--insight-accent);
    }
  }
  ol {
    margin: 0;
    padding: 0;
    list-style: none;
    display: grid;
    gap: 12px;
  }
  li {
    display: flex;
    align-items: baseline;
    gap: 10px;
  }
  p {
    margin: 0;
    font-size: 13px;
    line-height: 1.85;
    color: var(--report-body);
    overflow-wrap: anywhere;
  }
}
.insight-panel--actions {
  --insight-accent: #bd5b00;
  --insight-soft: #fff2df;
}
.insight-number {
  flex: none;
  font-size: 10px;
  line-height: 20px;
  color: var(--insight-accent);
  background: var(--insight-soft);
  border-radius: 4px;
  padding: 0 5px;
  font-weight: 600;
}
.insight-details {
  padding: 14px 0;
  border-top: 1px solid #f0f2f5;
  summary {
    color: var(--report-text);
    font-size: 13px;
    font-weight: 600;
  }
}
.hypothesis-label {
  margin-left: 8px;
  padding: 2px 6px;
  border-radius: 4px;
  color: #bd5b00;
  background: #fff2df;
  font-size: 10px;
  font-weight: 400;
}
.insight-count {
  margin-left: 8px;
  font-size: 11px;
  color: var(--report-muted);
  font-weight: 400;
}
.gap-grid,
.platform-insights {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px 24px;
  margin-top: 16px;
}
.gap-item {
  padding: 12px 0;
  border-top: 1px solid #f0f2f5;
  border-radius: 7px;
  background: #fff;
  h4 {
    margin: 0 0 8px;
    color: var(--report-text);
    font-size: 14px;
  }
  ul {
    margin: 0;
    padding-left: 16px;
  }
  li {
    color: var(--report-body);
    font-size: 14px;
    line-height: 1.85;
    + li {
      margin-top: 6px;
    }
  }
}
.gap-item {
  --gap-accent: #ff2442;
  &:nth-child(2) {
    --gap-accent: #21ba45;
  }
  &:nth-child(3) {
    --gap-accent: #ff8000;
  }
  &:nth-child(4) {
    --gap-accent: #8000ff;
  }
  h4 {
    display: flex;
    align-items: center;
    gap: 7px;
    color: var(--gap-accent);
    &::before {
      content: "";
      flex: none;
      width: 3px;
      height: 12px;
      border-radius: 2px;
      background: var(--gap-accent);
    }
  }
  li::marker {
    color: var(--gap-accent);
  }
}
.platform-insight {
  min-width: 0;
  padding: 16px;
  background: #fff;
  border-radius: 9px;
  box-shadow: 0 3px 14px rgba(25, 36, 56, 0.045);
  h4 {
    display: flex;
    align-items: center;
    gap: 7px;
    margin: 0 0 12px;
    padding-bottom: 10px;
    border-bottom: 1px solid rgba(36, 42, 56, 0.04);
    color: var(--report-text);
    font-size: 15px;
    img {
      width: 22px;
      height: 22px;
      object-fit: contain;
    }
  }
  p {
    margin: 0;
    color: var(--report-body);
    font-size: 14px;
    line-height: 1.85;
  }
}
.insight-traits {
  display: grid;
  gap: 10px;
  margin-top: 14px;
  font-size: 13px;
  line-height: 1.7;
  color: var(--report-body);
  > span {
    display: grid;
    grid-template-columns: 72px minmax(0, 1fr);
    gap: 8px;
    align-items: baseline;
  }
  b {
    box-sizing: border-box;
    width: 72px;
    text-align: center;
    padding: 1px 6px;
    border-radius: 4px;
    font-size: 11px;
    line-height: 1.7;
    font-weight: 500;
    white-space: nowrap;
  }
  .trait-diversity b {
    color: #21ba45;
    background: #edfaef;
  }
  .trait-style b {
    color: #8000ff;
    background: #f5efff;
  }
}
.insight-note {
  margin: 8px 0 0;
  font-size: 11px;
  line-height: 1.8;
  color: var(--report-muted);
}
@media (max-width: 760px) {
  .insight-columns,
  .gap-grid,
  .platform-insights {
    grid-template-columns: 1fr;
  }
}
</style>
