<template>
  <section v-if="items.length" id="direct-question" class="card report-section">
    <div class="section-heading">
      <div>
        <h2
          title="点名品牌后的回答单独查看，不计入自然推荐。先核对是否答对品牌，再看态度和描述。"
        >
          <ReportSectionIcon kind="direct" />品牌直问
        </h2>
      </div>
      <span class="tag">{{ items.length }} 个有回答的平台</span>
    </div>
    <p class="direct-identity-note">
      <ScanSearch :size="15" aria-hidden="true" />
      <span
        >先核对是否在说你的企业和产品，再看评价态度。当前未进行品牌主体核验，正面评价也可能来自同名主体。</span
      >
    </p>
    <div v-if="items[0]?.question" class="direct-question-block">
      <span class="direct-question-icon" aria-hidden="true">问</span>
      <div class="direct-question-copy">
        <span class="direct-label">本次品牌直问 · 以下平台回答同一道问题</span>
        <h3>{{ items[0].question }}</h3>
      </div>
    </div>
    <div class="direct-grid">
      <article v-for="item in items" :key="item.platform" class="direct-item">
        <div class="direct-head">
          <span class="platform"
            ><img
              v-if="platformIcons[item.platform]"
              :src="platformIcons[item.platform]"
              alt=""
            />{{ platformNames[item.platform] || item.platform }}</span
          ><span
            :class="[
              'tag',
              item.attitude === 'positive'
                ? 'tag--success'
                : item.attitude === 'negative'
                  ? 'tag--danger'
                  : item.attitude === 'neutral'
                    ? 'tag--warning'
                    : '',
            ]"
            ><CircleCheck
              v-if="item.attitude === 'positive'"
              :size="13"
              :stroke-width="2.3"
              aria-hidden="true"
            /><CircleX
              v-else-if="item.attitude === 'negative'"
              :size="13"
              :stroke-width="2.3"
              aria-hidden="true"
            />{{ attitudes[item.attitude || ""] || "未判定" }}</span
          >
        </div>
        <div class="direct-identity">
          <div
            ><span>品牌主体</span
            ><span class="tag tag--warning">待核对</span></div
          >
          <p
            >请对照原文核对企业名称、官网与产品定位；上方标签仅表示回答态度。</p
          >
        </div>
        <section v-if="item.evaluation" class="direct-summary">
          <h4>评价摘要</h4>
          <p class="direct-evaluation">{{ item.evaluation }}</p>
        </section>
        <section v-if="item.quote" class="direct-evidence">
          <h4>原文关键句</h4>
          <blockquote>{{ item.quote }}</blockquote>
        </section>
        <section
          v-if="item.competitor_brands?.length"
          class="direct-comparison"
        >
          <h4>回答中的对比品牌</h4>
          <div class="tags">
            <span
              v-for="brand in item.competitor_brands"
              :key="brand"
              class="tag direct-competitor"
              >{{ brand }}</span
            >
          </div>
        </section>
        <div class="direct-actions">
          <details v-if="item.content">
            <summary>查看完整原始回答</summary>
            <ReportAnswerMarkdown :content="item.content" />
          </details>
          <details v-if="item.sources.length">
            <summary>
              查看搜索结果 ·
              <strong class="direct-source-count">{{
                item.sources.length
              }}</strong>
              篇
            </summary>
            <p class="report-note"
              >来源可能包含同名主体或无关内容，请核对原文与品牌归属。</p
            >
            <div
              class="source-list direct-source-list"
              tabindex="0"
              role="region"
              aria-label="搜索结果列表，可滚动查看"
            >
              <a
                v-for="(source, sourceIndex) in item.sources"
                :key="source.url"
                :href="source.url"
                class="source-link direct-source-item"
                target="_blank"
                rel="noopener noreferrer"
                ><span class="direct-source-index">{{
                  String(sourceIndex + 1).padStart(2, "0")
                }}</span>
                <span class="direct-source-body"
                  ><strong>{{ source.title || sourceHost(source.url) }}</strong
                  ><small>{{
                    source.sitename || sourceHost(source.url)
                  }}</small></span
                >
                <span class="direct-source-open" aria-hidden="true">↗</span></a
              >
            </div>
          </details>
        </div>
      </article>
    </div>
  </section>
</template>
<script setup lang="ts">
import ReportSectionIcon from "./ReportSectionIcon.vue";
import ReportAnswerMarkdown from "./ReportAnswerMarkdown.vue";
import { computed } from "vue";
import { CircleCheck, CircleX, ScanSearch } from "lucide-vue-next";
import {
  directQuestionEvidence,
  platformIcons,
  platformNames,
  sourceHost,
} from "./reportData";
import type { DiagnosisReport, ReferenceMaterial } from "./reportTypes";
const props = defineProps<{
  report: DiagnosisReport;
  materials: ReferenceMaterial[];
}>();
const attitudes: Record<string, string> = {
  positive: "评价偏正面",
  neutral: "评价中性",
  negative: "评价偏负面",
};
const items = computed(() =>
  directQuestionEvidence(props.report, props.materials),
);
</script>
<style scoped lang="scss">
.direct-identity-note {
  display: flex;
  align-items: flex-start;
  gap: 7px;
  margin: 0 0 16px;
  color: var(--report-muted);
  font-size: 12px;
  line-height: 1.8;
  > svg {
    flex: none;
    margin-top: 3px;
    color: var(--report-purple-ink);
  }
}
.direct-identity {
  margin-bottom: 16px;
  padding: 10px 12px;
  background: var(--report-surface-subtle);
  border-radius: 7px;
  > div {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    color: var(--report-body);
    font-size: 12px;
    font-weight: 500;
  }
  .tag {
    padding: 2px 7px;
    font-size: 11px;
  }
  p {
    margin: 6px 0 0;
    color: var(--report-muted);
    font-size: 11px;
    line-height: 1.8;
  }
}
.direct-item .direct-source-list {
  gap: 0;
  max-height: 360px;
  overflow-y: auto;
  scrollbar-width: thin;
  overscroll-behavior: contain;
}
.direct-source-list .direct-source-item {
  display: grid;
  grid-template-columns: 22px minmax(0, 1fr) 14px;
  align-items: start;
  gap: 6px;
  padding: 6px 4px;
  background: #fff;
  border-radius: 5px;
  + .direct-source-item {
    border-top: 1px solid #f1f3f6;
  }
  &:hover {
    background: #f8f9fb;
  }
}
.direct-source-index {
  color: #8000ff;
  font-size: 11px;
  font-weight: 600;
  line-height: 19px;
  font-variant-numeric: tabular-nums;
}
.direct-source-body {
  min-width: 0;
  strong {
    color: var(--report-text);
    font-size: 12px;
    font-weight: 500;
    line-height: 1.55;
    white-space: normal;
    overflow-wrap: anywhere;
  }
  small {
    margin-top: 2px;
    color: var(--report-muted);
    font-size: 11px;
    line-height: 1.4;
  }
}
.direct-source-open {
  color: #ff8000;
  font-size: 15px;
  line-height: 19px;
}

.direct-source-count {
  color: #ff8000;
  font-weight: 600;
}

.direct-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 340px), 1fr));
  gap: 16px;
}
.direct-item {
  display: flex;
  flex-direction: column;
  min-width: 0;
  padding: 18px;
  background: #fff;
  box-shadow: 0 3px 14px rgba(25, 36, 56, 0.045);
  border-radius: 10px;
  h4 {
    margin: 0 0 8px;
    font-size: 11px;
    font-weight: 600;
    color: var(--report-muted);
  }
  section {
    margin-bottom: 18px;
  }
  .source-list {
    margin-top: 10px;
  }
}
.direct-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 16px;
  .tag {
    font-size: 11px;
    padding: 2px 7px;
    font-weight: 700;
    svg {
      flex: none;
    }
  }
  .tag--success {
    background: #21ba45;
    color: #fff;
  }
  .tag--danger {
    background: #ff0000;
    color: #fff;
  }
}
.direct-question-block {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  padding: 14px 16px;
  margin-bottom: 20px;
  background: #fff7ed;
  border-radius: 8px;
  h3 {
    margin: 6px 0 0;
    font-size: 17px;
    line-height: 1.6;
    font-weight: 600;
    color: var(--report-text);
    overflow-wrap: anywhere;
  }
}
.direct-question-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: 0 0 30px;
  height: 30px;
  border-radius: 7px;
  background: #ff8000;
  color: #fff;
  font-size: 14px;
  font-weight: 600;
}
.direct-question-copy {
  min-width: 0;
}
.direct-label {
  font-size: 11px;
  color: #a65000;
  line-height: 1.6;
}
.direct-summary {
  padding: 12px;
  background: #fffaf2;
  border-radius: 7px;
  h4 {
    color: #bd5b00;
  }
}
.direct-evaluation {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
  line-height: 1.7;
  color: var(--report-text);
  overflow-wrap: anywhere;
}
.direct-evidence {
  h4 {
    color: #8000ff;
  }
  blockquote {
    margin: 0;
    padding: 0 0 0 10px;
    border-left: 2px solid #8000ff;
    font-size: 13px;
    line-height: 1.85;
    color: var(--report-body);
    overflow-wrap: anywhere;
  }
}
.direct-comparison .direct-competitor {
  color: #ff2442;
  background: #fff0f3;
  padding: 2px 7px;
  font-size: 11px;
}
.direct-actions {
  margin-top: auto;
  padding-top: 10px;
  border-top: 1px solid rgba(36, 42, 56, 0.04);
  details + details {
    margin-top: 10px;
  }
  summary {
    font-size: 12px;
  }
}
@media (max-width: 760px) {
  .direct-grid {
    grid-template-columns: 1fr;
  }
}
@media print {
  .direct-item .direct-source-list {
    max-height: none;
    overflow: visible;
  }
}
</style>
