<template>
  <div class="seo-report">
    <div class="seo-report-heading">
      <div>
        <div class="seo-report-title">
          <h2>{{ task.brand_name || "网站" }}的 SEO 检测结果</h2>
          <span
            class="seo-engine-label"
            :class="'seo-engine-label--' + task.engine"
            ><SeoEngineName :engine="task.engine" :label="engineLabel"
          /></span>
        </div>
        <p>{{ task.website }} · 最多 {{ task.result_limit }} 条结果／词</p>
      </div>
      <span class="seo-report-id"
        >任务 #{{ task.id
        }}<small>{{ formatTime(task.created_at) }}</small></span
      >
    </div>
    <template v-if="report">
      <div
        class="seo-summary"
        :class="{ 'seo-summary--with-brand': brandQuery }"
      >
        <section class="seo-overview" aria-label="检测结论">
          <div aria-live="polite">
            <h3>{{ conclusion }}</h3>
            <p>{{ assessment }}</p>
          </div>
          <div class="seo-metrics">
            <div
              v-for="metric in metrics"
              :key="metric.label"
              class="seo-metric"
              :class="'seo-tone--' + metric.tone"
            >
              <span>{{ metric.label }}</span><strong>{{ metric.value }}</strong
              ><small>{{ metric.note }}</small>
            </div>
          </div>
        </section>
        <section
          v-if="brandQuery"
          class="seo-brand-overview"
          aria-labelledby="seo-brand-heading"
        >
          <div class="seo-brand-header">
            <h3 id="seo-brand-heading">品牌搜索</h3>
            <el-button
              type="primary"
              plain
              class="seo-brand-action"
              @click="showBrandResults"
              >查看品牌搜索结果</el-button
            >
          </div>
          <div class="seo-brand-search">
            <Search :size="16" aria-hidden="true" />
            <span class="seo-brand-search-label">实际搜索词</span>
            <strong>{{ brandQuery.keyword || task.brand_name }}</strong>
          </div>
          <p class="seo-brand-conclusion">{{ brandConclusion }}</p>
          <dl
            v-if="
              brandQuery.status === 'success' || brandQuery.results_count > 0
            "
            class="seo-brand-metrics"
          >
            <div
              v-for="metric in brandMetrics"
              :key="metric.label"
              :class="'seo-tone--' + metric.tone"
            >
              <dt>{{ metric.label }}</dt><dd>{{ metric.value }}</dd>
            </div>
          </dl>
        </section>
      </div>
      <p v-if="nextStep" class="seo-next-step">{{ nextStep }}</p>
      <div ref="reportDetails" class="seo-report-details" tabindex="-1">
        <el-tabs v-model="activeTab">
          <el-tab-pane label="关键词结论" name="keywords">
            <p class="seo-report-note"
              >官网位置来自本次{{
                engineLabel
              }}结果，受查询时间和地区影响。展开关键词可查看返回的网页。</p
            >
            <div class="seo-keywords">
              <details
                v-for="row in keywordRows"
                :key="row.keyword"
                class="seo-keyword"
              >
                <summary>
                  <strong>{{ row.keyword }}</strong>
                  <el-tag :type="row.tone" effect="plain">{{
                    row.label
                  }}</el-tag>
                  <span>{{ row.note }}</span>
                </summary>
                <div v-if="row.query" class="seo-query-expand"
                  ><QueryResults :query="row.query"
                /></div>
                <p v-else class="seo-query-expand">{{ row.note }}</p>
              </details>
            </div>
          </el-tab-pane>
          <el-tab-pane label="历史变化" name="comparison">
            <p class="seo-report-note"
              >{{
                report.comparison.previous_task_id
                  ? `对比任务 #${report.comparison.previous_task_id}，仅比较同网站、引擎、深度与关键词集合的检测。`
                  : "尚无同口径历史任务，当前无法计算排名变化。"
              }}
              查询失败不记作排名下降。</p
            >
            <el-table
              :data="report.comparison.items"
              size="small"
              empty-text="暂无可比记录"
            >
              <el-table-column prop="keyword" label="关键词" min-width="170" />
              <el-table-column label="上次位置" min-width="110"
                ><template #default="{ row }">{{
                  row.previous_rank ?? "—"
                }}</template></el-table-column
              >
              <el-table-column label="本次位置" min-width="110"
                ><template #default="{ row }">{{
                  row.current_rank ?? "—"
                }}</template></el-table-column
              >
              <el-table-column label="变化" min-width="150"
                ><template #default="{ row }"
                  >{{ changeLabel(row.change)
                  }}<span v-if="row.delta != null && row.delta !== 0">
                    · {{ Math.abs(row.delta) }} 位</span
                  ></template
                ></el-table-column
              >
            </el-table>
          </el-tab-pane>
          <el-tab-pane label="竞争域名" name="competitors">
            <p class="seo-report-note"
              >按已核验的非官网自然结果汇总，可用来查看同一关键词下经常出现的站点。</p
            >
            <el-table
              :data="report.competitors"
              size="small"
              empty-text="暂无竞争域名"
            >
              <el-table-column prop="domain" label="域名" min-width="200" />
              <el-table-column
                prop="keyword_count"
                label="出现关键词数"
                min-width="120"
              />
              <el-table-column
                prop="result_count"
                label="结果条数"
                min-width="100"
              />
              <el-table-column
                prop="best_rank"
                label="最佳来源位置"
                min-width="120"
              />
            </el-table>
          </el-tab-pane>
          <el-tab-pane label="跟踪 URL" name="tracked">
            <p class="seo-report-note"
              >仅检查指定 URL 是否出现在本次关键词查询的 organic
              结果中；未发现不代表未收录。</p
            >
            <el-table
              :data="report.tracked_urls"
              size="small"
              empty-text="本次未设置跟踪 URL"
            >
              <el-table-column
                prop="url"
                label="跟踪 URL"
                min-width="280"
                show-overflow-tooltip
              />
              <el-table-column label="检测结果" width="110"
                ><template #default="{ row }">{{
                  row.found ? "已发现" : fullyChecked ? "未发现" : "无法确认"
                }}</template></el-table-column
              >
              <el-table-column label="最佳来源位置" min-width="120"
                ><template #default="{ row }">{{
                  row.best_rank ?? "—"
                }}</template></el-table-column
              >
              <el-table-column label="出现关键词" min-width="180"
                ><template #default="{ row }">{{
                  row.keywords.join("、") || "—"
                }}</template></el-table-column
              >
            </el-table>
          </el-tab-pane>
          <el-tab-pane label="品牌独立查询" name="brand">
            <QueryResults
              v-if="report.brand_query"
              :query="report.brand_query"
              hide-metrics
            />
            <el-empty v-else description="品牌查询尚未完成" :image-size="60" />
          </el-tab-pane>
        </el-tabs>
      </div>
    </template>
    <el-alert
      v-else-if="task.error_message"
      :title="task.error_message"
      type="warning"
      :closable="false"
      show-icon
    />
    <el-empty
      v-else
      :description="
        task.status < 2
          ? '等待搜索查询结果'
          : '暂无可用报告，请查看任务失败说明'
      "
    />
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, watch } from "vue";
import { dayjs } from "element-plus";
import { Search } from "lucide-vue-next";
import type { SeoTask } from "@/api/biz/seoDiagnose";
import QueryResults from "./QueryResults.vue";
import SeoEngineName from "./SeoEngineName.vue";

const props = defineProps<{ task: SeoTask }>();

const activeTab = ref("keywords");
const reportDetails = ref<HTMLElement | null>(null);

async function showBrandResults() {
  activeTab.value = "brand";
  await nextTick();
  reportDetails.value?.focus({ preventScroll: true });
  reportDetails.value?.scrollIntoView({ block: "start" });
}

const formatTime = computed(
  () => (value: string | number | null) =>
    value && dayjs(value).isValid()
      ? dayjs(value).format("YYYY-MM-DD HH:mm:ss")
      : "—",
);
const report = computed(() => props.task.report);
const engineLabel = computed(() =>
  props.task.engine === "baidu"
    ? "百度"
    : props.task.engine === "bing"
      ? "Bing"
      : props.task.engine,
);
const keywordRows = computed(() => {
  const queries = new Map(
    report.value?.queries.map((query) => [query.keyword, query] as const),
  );
  return props.task.keywords.map((keyword) => {
    const query = queries.get(keyword);
    if (!query) {
      const pending = props.task.status < 2;
      return {
        keyword,
        query,
        label: pending ? "待查询" : "无法确认",
        tone: "info" as const,
        note: pending
          ? `等待 ${engineLabel.value} 返回搜索结果`
          : "没有可用的查询结果",
      };
    }
    if (query.status === "failed") {
      return {
        keyword,
        query,
        label: "查询失败",
        tone: "warning" as const,
        note: query.error.includes("Baidu跳转链接")
          ? "百度跳转链接无法核验"
          : query.error || "无法判断官网是否出现",
      };
    }
    const skipped = query.unverified_count ?? 0;
    const incomplete = skipped > 0 || query.capture_incomplete;
    if (query.best_rank != null) {
      const note = incomplete
        ? `已核验结果中第 ${query.best_rank} 位 · 检测范围不完整`
        : `本次结果中第 ${query.best_rank} 位`;
      return {
        keyword,
        query,
        label: "发现官网",
        tone: "success" as const,
        note,
      };
    }
    if (incomplete) {
      return {
        keyword,
        query,
        label: "无法确认",
        tone: "warning" as const,
        note:
          query.capture_error ||
          `查询范围不完整，已保留 ${query.results_count} 条`,
      };
    }
    return {
      keyword,
      query,
      label: "未发现官网",
      tone: "info" as const,
      note: `已检查 ${query.results_count} 条返回结果`,
    };
  });
});
const found = computed(
  () =>
    keywordRows.value.filter(({ query }) => query?.best_rank != null).length,
);
const checked = computed(
  () =>
    keywordRows.value.filter(
      ({ query }) =>
        query?.status === "success" &&
        !query.unverified_count &&
        !query.capture_incomplete,
    ).length,
);
const uncertain = computed(
  () =>
    keywordRows.value.filter(({ query }) =>
      query
        ? query.status === "failed" ||
          !!query.unverified_count ||
          !!query.capture_incomplete
        : props.task.status >= 2,
    ).length,
);
const fullyChecked = computed(
  () => checked.value > 0 && checked.value === props.task.keywords.length,
);
const conclusion = computed(() => {
  if (found.value) return `${found.value} 个关键词找到了官网`;
  if (props.task.status < 2) return "正在检测官网是否出现";
  if (checked.value) return "已完成核验的关键词中未发现官网";
  return "本次无法确认官网是否出现";
});
const assessment = computed(() => {
  const base = `${checked.value} / ${props.task.keywords.length} 个关键词完成核验`;
  const detail = uncertain.value
    ? `，${uncertain.value} 个关键词结果不完整或查询失败`
    : "";
  return `${base}${detail}。检测范围为本次 ${engineLabel.value} 返回的结果。`;
});
const metrics = computed(() => [
  {
    label: "发现官网",
    value: found.value
      ? `${found.value} 个词`
      : checked.value
        ? "未发现"
        : "待确认",
    note: "仅统计已匹配官网的关键词",
    tone: found.value ? "success" : checked.value ? "not-found" : "warning",
  },
  {
    label: "结果不完整或失败",
    value: `${uncertain.value} 个词`,
    note: "可在关键词结论中查看详情",
    tone: uncertain.value ? "warning" : "neutral",
  },
]);

const brandQuery = computed(() => report.value?.brand_query);
const brandConclusion = computed(() => {
  const query = brandQuery.value;
  if (!query) return "";
  if (query.status === "failed") return query.error || "品牌搜索失败";
  const incomplete = query.capture_incomplete || query.unverified_count;
  if (query.best_rank != null) {
    return `官网出现在${incomplete ? "已核验结果" : "本次搜索结果"}第 ${query.best_rank} 位${incomplete ? "，部分结果待核验" : ""}。`;
  }
  return incomplete
    ? "部分结果待核验，暂无法确认官网是否出现。"
    : "本次搜索结果中未发现官网。";
});
const brandMetrics = computed(() => {
  const query = brandQuery.value;
  if (!query) return [];
  const canConfirm =
    query.status === "success" &&
    !query.capture_incomplete &&
    !query.unverified_count;
  const missingTone = canConfirm ? "danger" : "warning";
  return [
    {
      label: "官网已核验位置",
      value:
        query.best_rank != null
          ? `第 ${query.best_rank} 位`
          : canConfirm
            ? "未发现"
            : "待确认",
      tone: query.best_rank != null ? "rank" : missingTone,
    },
    {
      label: "官网结果",
      value: `${query.official_count} 条`,
      tone:
        query.official_count > 0
          ? "official"
          : canConfirm
            ? "neutral"
            : "warning",
    },
    {
      label: "品牌提及",
      value: `${query.brand_mention_count} 条`,
      tone: "mention",
    },
    {
      label: "标题匹配",
      value: `${query.title_keyword_count} 条`,
      tone: "title-match",
    },
    {
      label: "摘要匹配",
      value: `${query.snippet_keyword_count} 条`,
      tone: "snippet-match",
    },
    { label: "返回结果", value: `${query.results_count} 条`, tone: "volume" },
  ];
});
const nextStep = computed(() => {
  if (props.task.status < 2) return "";
  if (
    uncertain.value ||
    report.value?.brand_query?.status === "failed" ||
    report.value?.brand_query?.unverified_count ||
    report.value?.brand_query?.capture_incomplete
  ) {
    return "先展开查询查看自动查询和桌面补采的结果。需要重新核验时，可在检测记录按原条件重试。";
  }
  if (!found.value && checked.value)
    return "先展开关键词，看占据靠前位置的是哪些页面，再确认官网是否有对应主题的页面。";
  return found.value
    ? "展开已找到官网的关键词，查看具体页面和位置，再到历史变化看同条件下的表现。"
    : "";
});
const changeLabel = computed(
  () => (change: string) =>
    (
      ({
        up: "上升",
        down: "下降",
        unchanged: "持平",
        new: "本次新发现",
        lost: "本次未发现",
        not_found: "两次均未发现",
        not_comparable: "不可比较",
      }) as Record<string, string>
    )[change] || "不可比较",
);

watch(
  () => props.task.id,
  () => {
    activeTab.value = "keywords";
  },
);
</script>

<style scoped lang="scss">
.seo-report {
  --seo-header: #142c27;
  --seo-header-text: #f1faf6;
  --seo-header-muted: #c2d8cf;
  --seo-success-bg: #e4f3e9;
  --seo-success-text: #174931;
  --seo-brand-bg: #e7effa;
  --seo-brand-text: #244674;
  --seo-warning-bg: #fff0d5;
  --seo-warning-text: #67420e;

  min-width: 0;
  padding: 20px;
  color: var(--el-text-color-primary);
  container: seo-report / inline-size;
  .seo-report-heading {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    padding: 18px 24px;
    margin: -20px -20px 0;
    background: var(--seo-header);
    color: var(--seo-header-text);
    > div {
      min-width: 0;
    }
    .seo-report-title {
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      gap: 8px 12px;
      margin-bottom: 6px;
    }
    h2 {
      font-size: 24px;
      font-weight: 500;
      margin: 0;
      overflow-wrap: anywhere;
    }
    .seo-engine-label {
      display: inline-flex;
      align-items: center;
      justify-content: center;
      padding: 7px 9px;
      border-radius: 50px;
      background: #515b6b;
      color: #fff;
      font-size: 13px;
      font-weight: 600;
    }
    .seo-engine-label--baidu {
      background: #234bd6;
    }
    .seo-engine-label--bing {
      background: #7139a2;
    }
    p {
      margin: 0;
      color: var(--seo-header-muted);
      font-size: 12px;
      overflow-wrap: anywhere;
      line-height: 1.7;
    }
    .seo-report-id {
      font-size: 12px;
      color: var(--seo-header-text);
      font-variant-numeric: tabular-nums;
      overflow-wrap: anywhere;
      small {
        display: block;
        margin-top: 8px;
        font-size: 11px;
        color: var(--seo-header-muted);
      }
    }
  }
  .seo-summary {
    display: grid;
    gap: 12px;
    margin: 16px 0 12px;
  }
  .seo-overview,
  .seo-brand-overview {
    min-width: 0;
    padding: 16px;
  }
  .seo-overview {
    border: 1px solid var(--el-border-color-light);
    border-radius: 10px;
    background: var(--el-bg-color);
  }
  .seo-overview h3 {
    margin: 0 0 6px;
    font-size: 19px;
    overflow-wrap: anywhere;
  }
  .seo-overview p,
  .seo-next-step {
    color: var(--el-text-color-regular);
    font-size: 13px;
    line-height: 1.6;
  }
  .seo-overview p {
    margin: 0;
  }
  .seo-next-step {
    margin: 0 0 14px;
  }
  .seo-report-details {
    padding-top: 4px;
    scroll-margin-top: 12px;
    &:focus-visible {
      outline: 2px solid var(--el-color-primary);
      outline-offset: 3px;
      border-radius: 8px;
    }
  }
  .seo-keyword {
    border-top: 1px solid var(--el-border-color-lighter);
  }
  .seo-keyword summary {
    cursor: pointer;
    padding: 13px 8px;
    line-height: 1.8;
    overflow-wrap: anywhere;
    strong,
    .el-tag {
      margin-right: 10px;
    }
    > span:last-child {
      color: var(--el-text-color-regular);
    }
    &:focus-visible {
      outline: 2px solid var(--el-color-primary);
      outline-offset: -2px;
    }
  }
  .el-alert {
    margin-bottom: 12px;
  }
  .seo-metrics {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 120px), 1fr));
    gap: 8px;
    margin-top: 16px;
    .seo-metric {
      min-width: 0;
      border-radius: 10px;
      padding: 12px;
      display: flex;
      flex-direction: column;
      gap: 6px;
      span,
      small {
        font-size: 12px;
        line-height: 1.5;
      }
      strong {
        font-size: clamp(18px, 2.2cqw, 26px);
        line-height: 1.2;
        font-weight: 500;
        font-variant-numeric: tabular-nums;
        overflow-wrap: anywhere;
      }
      small {
        margin-top: auto;
      }
    }
  }
  .seo-brand-header {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    overflow-wrap: anywhere;
    h3 {
      margin: 0;
      font-size: 17px;
    }
  }
  .seo-brand-search {
    display: flex;
    align-items: center;
    gap: 9px;
    margin-top: 10px;
    padding: 9px 12px;
    border: 1px solid var(--el-border-color);
    border-radius: 8px;
    background: var(--el-bg-color);
    line-height: 1.5;
    svg {
      flex: none;
      color: var(--el-text-color-secondary);
    }
    strong {
      min-width: 0;
      font-size: 15px;
      overflow-wrap: anywhere;
      user-select: text;
    }
  }
  .seo-brand-search-label {
    flex: none;
    color: var(--el-text-color-secondary);
    font-size: 12px;
  }
  .seo-brand-conclusion {
    margin: 8px 0 0;
    font-size: 13px;
    line-height: 1.6;
    overflow-wrap: anywhere;
  }
  .seo-brand-metrics {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 112px), 1fr));
    gap: 8px;
    margin: 14px 0 0;
    > div {
      padding: 10px 12px;
      border-radius: 8px;
    }
    > .seo-tone--rank,
    > .seo-tone--mention {
      color: var(--el-color-success);
      background: var(--el-color-success-light-9);
    }
    > .seo-tone--rank dd {
      font-size: 24px;
    }
    > .seo-tone--official {
      color: #752639;
      background: #ffd7dc;
    }
    > .seo-tone--danger {
      color: var(--el-color-danger);
      background: var(--el-color-danger-light-9);
      dd {
        font-size: 22px;
      }
    }
    > .seo-tone--title-match {
      color: #674b10;
      background: #fff1c4;
    }
    > .seo-tone--snippet-match {
      color: #593a92;
      background: #f1e8ff;
    }
    > .seo-tone--volume {
      color: var(--el-text-color-regular);
      background: var(--el-fill-color-light);
    }
    dt {
      font-size: 12px;
      line-height: 1.5;
    }
    dd {
      margin: 4px 0 0;
      font-size: 19px;
      font-weight: 650;
      font-variant-numeric: tabular-nums;
    }
  }
  .seo-tone--success {
    color: var(--seo-success-text);
    background: var(--seo-success-bg);
  }
  .seo-tone--not-found {
    color: #d00000;
    background: #ffebeb;
  }
  .seo-tone--warning {
    color: var(--seo-warning-text);
    background: var(--seo-warning-bg);
  }
  .seo-tone--neutral {
    color: var(--el-text-color-primary);
    background: var(--el-fill-color-light);
  }
  .seo-brand-action {
    --el-button-text-color: var(--seo-brand-text);
    --el-button-bg-color: var(--seo-brand-bg);
    --el-button-border-color: var(--seo-brand-bg);
    --el-button-hover-text-color: #fff;
    --el-button-hover-bg-color: var(--seo-brand-text);
    --el-button-hover-border-color: var(--seo-brand-text);
  }
  .seo-report-note {
    font-size: 11px;
    color: var(--el-text-color-secondary);
    line-height: 1.8;
    margin: 12px 0;
  }
  .seo-query-expand {
    padding: 8px 16px 16px;
  }
  :deep(.el-tabs__header) {
    margin-bottom: 12px;
  }
  :deep(.el-tabs__nav-wrap) {
    border-radius: 10px;
    background: var(--el-fill-color-lighter);
    padding: 4px 12px;
    &::after {
      display: none;
    }
  }
  :deep(.el-tabs__active-bar) {
    display: none;
  }
  :deep(.el-tabs__item) {
    height: 36px;
    font-size: 12px;
    font-weight: 400;
    padding: 0 16px !important;
    color: var(--el-text-color-secondary);
    border-radius: 6px;
    transition:
      background-color 180ms ease,
      color 180ms ease;
    &:hover {
      color: var(--el-text-color-primary);
    }
    &.is-active {
      color: var(--seo-success-text);
      background: var(--seo-success-bg);
    }
  }
  :deep(.el-tabs__content) {
    min-width: 0;
  }
  :deep(.el-table) {
    font-size: 12px;
    --el-table-header-bg-color: var(--el-fill-color-lighter);
    --el-table-border-color: var(--el-border-color-extra-light);
    .el-table__cell {
      padding: 12px 0;
      font-variant-numeric: tabular-nums;
    }
    th.el-table__cell {
      font-weight: 400;
      font-size: 11px;
    }
  }
}
@container seo-report (min-width: 800px) {
  .seo-report .seo-summary--with-brand {
    grid-template-columns: minmax(0, 2fr) minmax(0, 3fr);
  }
}
@container seo-report (max-width: 560px) {
  .seo-report .seo-report-heading {
    padding: 20px;
    h2 {
      font-size: 20px;
    }
  }
}
@media (prefers-reduced-motion: reduce) {
  .seo-report :deep(.el-tabs__item) {
    transition: none;
  }
}
</style>
