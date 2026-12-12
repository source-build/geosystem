<template>
  <div
    :class="['research-grid', { 'research-grid--stacked': brands.length < 6 }]"
  >
    <section class="brand-section" aria-label="回答中的品牌">
      <header class="research-heading">
        <h3>
          回答中的品牌
          <small v-if="brands.length">共 {{ brands.length }} 个</small>
        </h3>
        <el-tooltip
          content="按回答中提取的名称统计，可能包含别名或案例客户。频次不代表推荐排名，请以原文为准。"
          trigger="click"
          placement="top"
        >
          <button
            type="button"
            class="help-button"
            aria-label="查看品牌统计口径"
            data-pdf-exclude
          >
            <CircleHelp :size="15" />
          </button>
        </el-tooltip>
      </header>
      <div
        v-if="brands.length"
        class="brand-scroll"
        tabindex="0"
        role="region"
        aria-label="全部品牌，可滚动查看"
      >
        <table class="brand-table">
          <caption class="sr-only"> 本题全部其他品牌的回答覆盖条数 </caption>
          <thead>
            <tr>
              <th scope="col">品牌名称</th>
              <th scope="col">回答覆盖</th>
              <th scope="col" class="count-column">条数</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="(brand, index) in brands" :key="brand.brand">
              <th scope="row">
                <span class="brand-ordinal">{{
                  String(index + 1).padStart(2, "0")
                }}</span><span class="brand-name">{{ brand.brand }}</span>
              </th>
              <td>
                <span class="frequency-track" aria-hidden="true"
                  ><span
                    :data-report-growth="
                      total ? Math.min(1, brand.count / total) : 0
                    "
                    :style="{
                      width: '100%',
                      transform: `scaleX(${coverage(brand)})`,
                    }"
                /></span>
              </td>
              <td class="count-column">
                <strong
                  :data-report-final="brand.count"
                  :aria-label="`${brand.count} 条回答`"
                  >{{
                    Math.round(
                      animatedValues
                        ? (animatedValues[`count:${brand.brand}`] ?? 0)
                        : brand.count,
                    )
                  }}</strong><span> / {{ total }}</span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <p v-else class="empty-message">暂无品牌提取结果，请核对原始回答。</p>
    </section>
    <aside
      class="check-section"
      aria-label="本题分析线索，可滚动查看"
      tabindex="0"
    >
      <header class="research-heading">
        <h3><Files :size="17" />本题分析线索</h3>
      </header>
      <h4 class="clue-title clue-title--sources">
        研究内容来源 <small>{{ clues.length }} 篇线索</small>
      </h4>
      <div class="clue-list">
        <a
          v-for="source in clues"
          :key="sourceKey(source.url)"
          class="clue-source"
          :href="source.url"
          target="_blank"
          rel="noopener noreferrer"
        >
          <strong>{{ source.title || sourceHost(source.url) }}</strong>
          <span
            >{{ source.sitename || sourceHost(source.url) }} ·
            <em
              :class="
                source.kind === '回答关联来源'
                  ? 'source-kind--linked'
                  : 'source-kind--search'
              "
              >{{ source.kind }}</em
            >
            <ArrowUpRight :size="13"
          /></span>
        </a>
      </div>
      <p v-if="!clues.length" class="report-note"
        >本题未保留来源链接，可先查看平台原文。</p
      >
      <p v-else class="report-note"
        >来源可作为内容与渠道线索，发布前需打开核验。</p
      >
      <details class="platform-clues" open>
        <summary>
          核对平台原文 <span>{{ answers.length }} 个平台</span>
        </summary>
        <div class="clue-list">
          <button
            v-for="item in answers"
            :key="item.answer.platform"
            type="button"
            class="clue-answer"
            @click="$emit('open-answer', item.answer.platform)"
          >
            <strong class="clue-platform">{{
              platformNames[item.answer.platform] || item.answer.platform
            }}</strong>
            <span class="clue-meta">
              <b class="brand-total">{{
                new Set(
                  item.answer.competitor_brands ||
                    item.answer.mentioned_brands ||
                    [],
                ).size
              }}</b>
              个提取品牌
              <span class="meta-dot">·</span>
              <b class="source-total">{{
                uniqueSources([...item.sources, ...item.searchSources]).length
              }}</b>
              篇来源
              <ArrowUpRight :size="14" />
            </span>
          </button>
        </div>
        <p v-if="!answers.length" class="report-note">本题暂无可核对的回答。</p>
      </details>
    </aside>
  </div>
</template>
<script setup lang="ts">
import { computed } from "vue";
import { CircleHelp, Files, ArrowUpRight } from "lucide-vue-next";
import {
  platformNames,
  uniqueSources,
  sourceKey,
  sourceHost,
} from "./reportData";
import type { AnswerEvidence } from "./reportTypes";
defineEmits<{ (event: "open-answer", platform: string): void }>();
const props = defineProps<{
  brands: { brand: string; count: number }[];
  total: number;
  answers: AnswerEvidence[];
  animatedValues?: Record<string, number>;
}>();
function coverage(brand: { brand: string; count: number }) {
  return props.animatedValues
    ? (props.animatedValues[`coverage:${brand.brand}`] ?? 0)
    : props.total
      ? Math.min(1, brand.count / props.total)
      : 0;
}
const clues = computed(() => {
  const linked = uniqueSources(props.answers.flatMap((item) => item.sources));
  const searched = uniqueSources(
    props.answers.flatMap((item) => item.searchSources),
  );
  const linkedKeys = new Set(linked.map((item) => sourceKey(item.url)));
  return [
    ...linked.map((item) => ({ ...item, kind: "回答关联来源" })),
    ...searched
      .filter((item) => !linkedKeys.has(sourceKey(item.url)))
      .map((item) => ({ ...item, kind: "搜索返回来源" })),
  ].slice(0, 3);
});
</script>
<style scoped lang="scss">
.research-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.35fr) minmax(280px, 1fr);
  gap: 28px;
  margin-bottom: 24px;
  align-items: stretch;
}
.brand-scroll {
  max-height: 360px;
  overflow: auto;
  scrollbar-width: thin;
  overscroll-behavior: contain;
  .brand-table thead th {
    position: sticky;
    top: 0;
    z-index: 1;
    background: #f3f5f8;
  }
}
.brand-section,
.check-section {
  min-width: 0;
}
.research-heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  min-height: 28px;
  margin-bottom: 10px;
  h3 {
    display: flex;
    align-items: center;
    gap: 8px;
    margin: 0;
    color: var(--report-text);
    font-size: 14px;
    font-weight: 600;
    line-height: 1.5;
  }
  h3 > svg {
    color: var(--report-amber-ink);
  }
  small {
    font-size: 10px;
    font-weight: 500;
    color: var(--report-muted);
    background: #f2f4f7;
    padding: 2px 6px;
    border-radius: 4px;
  }
}
.help-button {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  padding: 0;
  border: 0;
  border-radius: 6px;
  background: transparent;
  color: var(--report-muted);
  cursor: pointer;
  &:hover {
    background: #f2f4f7;
    color: var(--report-text);
  }
}
.brand-table {
  width: 100%;
  border-collapse: collapse;
  table-layout: fixed;
  font-size: 12px;
  th,
  td {
    padding: 8px 10px;
    border: 0;
  }
  thead {
    background: #f3f5f8;
    color: var(--report-muted);
    font-size: 11px;
    text-align: left;
  }
  thead th {
    font-weight: 500;
    &:first-child {
      width: 56%;
      border-radius: 6px 0 0 6px;
    }
    &:last-child {
      border-radius: 0 6px 6px 0;
    }
  }
  tbody tr:nth-child(even) {
    background: #f9fafc;
  }
  tbody th {
    text-align: left;
    font-weight: 500;
    line-height: 1.5;
  }
  .count-column {
    width: 68px;
    text-align: right;
    white-space: nowrap;
    strong {
      font-weight: 600;
      color: var(--report-blue);
    }
    > span {
      color: var(--report-muted);
      font-size: 11px;
    }
  }
}
.brand-ordinal {
  display: inline-block;
  width: 26px;
  font-size: 10px;
  color: #8993a4;
  font-weight: 400;
  vertical-align: top;
  line-height: 18px;
}
.brand-name {
  display: inline-block;
  max-width: calc(100% - 26px);
  color: var(--report-text);
  overflow-wrap: anywhere;
}
.frequency-track {
  display: block;
  height: 5px;
  width: 100%;
  border-radius: 3px;
  background: #edf0f5;
  overflow: hidden;
  > span {
    display: block;
    height: 100%;
    border-radius: inherit;
    background: var(--report-blue);
    transform-origin: left center;
  }
}
.check-section {
  contain: size;
  min-height: 0;
  overflow-y: auto;
  scrollbar-width: thin;
  padding: 14px 16px;
  background: var(--report-surface);
  border-radius: 10px;
}
.research-grid--stacked {
  grid-template-columns: 1fr;
  .check-section {
    contain: none;
    overflow: visible;
  }
  .clue-list {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
.check-section > .research-heading {
  position: sticky;
  top: -14px;
  z-index: 1;
  margin: -14px -16px 10px;
  padding: 14px 16px 10px;
  background: var(--report-surface);
  &::after {
    content: "";
    position: absolute;
    left: 16px;
    right: 16px;
    bottom: 0;
    height: 1px;
    background: #e9edf2;
  }
}
.clue-title {
  display: flex;
  align-items: center;
  gap: 7px;
  &::before {
    content: "";
    width: 4px;
    height: 12px;
    border-radius: 2px;
    flex: none;
  }
  margin: 0 0 8px;
  font-size: 12px;
  font-weight: 600;
  color: var(--report-text);
}
.clue-title--sources {
  margin-top: 0;
  small {
    margin-left: auto;
    color: var(--report-muted);
    font-size: 11px;
    font-weight: 400;
  }
}
.platform-clues {
  margin-top: 10px;
  padding-top: 8px;
  border-top: 1px solid #e9edf2;
  summary {
    padding: 4px 0;
    font-size: 12px;
    font-weight: 600;
    color: var(--report-text);
    cursor: pointer;
    span {
      margin-left: 8px;
      color: var(--report-muted);
      font-size: 11px;
      font-weight: 400;
    }
  }
  &[open] summary {
    margin-bottom: 8px;
  }
}

.clue-list {
  display: grid;
  gap: 2px;
}
.clue-answer,
.clue-source {
  display: flex;
  flex-direction: column;
  gap: 2px;
  width: 100%;
  box-sizing: border-box;
  padding: 5px 8px;
  border: 0;
  border-radius: 6px;
  background: #fff;
  text-align: left;
  text-decoration: none;
  cursor: pointer;
  strong {
    font-size: 12px;
    font-weight: 500;
    line-height: 1.6;
    color: var(--report-text);
    overflow-wrap: anywhere;
  }
  span {
    display: flex;
    align-items: center;
    gap: 4px;
    font-size: 11px;
    line-height: 1.6;
    color: var(--report-muted);
  }
  &:hover {
    background: #f8f9fb;
  }
}
.brand-table tbody tr:nth-child(-n + 3) .brand-name {
  color: #005eec;
  font-weight: 600;
}
.brand-table tbody tr:nth-child(-n + 3) .brand-ordinal {
  color: #ff7900;
  font-weight: 600;
}
.clue-title--answers::before {
  background: #005eec;
}
.clue-title--sources::before {
  background: #ff9100;
}
.clue-answer .clue-platform {
  color: var(--report-text);
}
.clue-answer .clue-meta {
  flex-wrap: wrap;
  gap: 4px;
}
.clue-meta b {
  font-size: 12px;
  font-weight: 650;
}
.clue-meta .brand-total {
  color: #ff2442;
}
.clue-meta .source-total {
  color: #ed6a00;
}
.clue-meta .meta-dot {
  color: #98a2b3;
  margin: 0 2px;
}
.clue-source em {
  font-style: normal;
  font-size: 10px;
  padding: 1px 5px;
  border-radius: 4px;
  white-space: nowrap;
}
.source-kind--linked {
  color: #ff2442;
  background: transparent;
}
.source-kind--search {
  color: #bd5b00;
  background: transparent;
}
.clue-source:hover strong {
  color: #005eec;
}
.clue-answer + .clue-answer {
  position: relative;
  &::before {
    content: "";
    position: absolute;
    left: 10px;
    right: 10px;
    top: -2px;
    height: 1px;
    background: #edf0f4;
  }
}

.clue-title {
  margin-bottom: 6px;
}
.clue-source {
  gap: 2px;
}
.sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  padding: 0;
  overflow: hidden;
  clip-path: inset(50%);
  white-space: nowrap;
}
@media (max-width: 1000px) {
  .research-grid {
    grid-template-columns: 1fr;
    gap: 20px;
  }
  .check-section {
    contain: none;
    overflow: visible;
  }
  .clue-list {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
@media (max-width: 640px) {
  .research-grid .clue-list {
    grid-template-columns: 1fr;
  }
  .brand-table {
    th,
    td {
      padding: 8px;
    }
    thead th:first-child {
      width: 52%;
    }
    .count-column {
      width: 56px;
    }
  }
  .check-section {
    padding: 12px;
    > .research-heading {
      top: -12px;
      margin: -12px -12px 10px;
      padding: 12px 12px 10px;
    }
  }
}
@media print {
  .brand-scroll {
    max-height: none;
    overflow: visible;
  }
  .brand-scroll .brand-table thead th {
    position: static;
  }
  .check-section > .research-heading {
    position: static;
  }
  .research-grid {
    grid-template-columns: 1fr;
    break-inside: avoid;
  }
  .check-section {
    contain: none;
    overflow: visible;
  }
}
</style>
