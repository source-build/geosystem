<template>
  <div class="seo-query-results">
    <el-alert
      v-if="query.status === 'failed'"
      :title="query.error || '查询失败，本次不参与指标计算'"
      type="warning"
      :closable="false"
      show-icon
    />
    <el-alert
      v-if="query.capture_error"
      :title="query.capture_error"
      type="warning"
      :closable="false"
      show-icon
    />
    <el-alert
      v-if="query.capture_incomplete && !query.capture_error"
      title="桌面补采未覆盖全部结果，已保留取得的页面。"
      type="warning"
      :closable="false"
      show-icon
    />
    <el-alert
      v-if="query.unverified_count"
      :title="`${query.unverified_count} 条结果无法核验，以下为保留的搜索结果。`"
      type="warning"
      :closable="false"
      show-icon
    />
    <template v-if="query.status === 'success' || query.results.length">
      <div
        v-if="!hideMetrics || query.source === 'desktop'"
        class="seo-query-meta"
      >
        <span v-if="query.source === 'desktop'"
          >桌面补采 · {{ query.captured_pages }} 页</span
        >
        <template v-if="!hideMetrics">
          <span>返回 {{ query.results_count }} 条</span>
          <span>官网 {{ query.official_count }} 条</span>
          <span
            >官网已核验位置
            {{
              query.best_rank ??
              (query.unverified_count ||
              query.capture_incomplete ||
              query.status === "failed"
                ? "无法确认"
                : "未发现")
            }}</span
          >
          <span>品牌提及 {{ query.brand_mention_count }} 条</span>
          <span>标题匹配 {{ query.title_keyword_count }} 条</span>
          <span>摘要匹配 {{ query.snippet_keyword_count }} 条</span>
        </template>
      </div>
      <div
        v-for="(result, index) in query.results"
        :key="`${result.url}-${index}`"
        class="seo-result"
      >
        <span class="seo-result-rank" :aria-label="`来源位置 ${result.rank}`">{{
          result.rank
        }}</span>
        <div class="seo-result-body">
          <div class="seo-result-heading">
            <a
              v-if="safeLink(result.url)"
              :href="safeLink(result.url)"
              target="_blank"
              rel="noopener noreferrer"
              >{{ result.title || result.url }}</a
            >
            <strong v-else>{{ result.title || "无标题结果" }}</strong>
            <span
              v-if="result.type === 'organic'"
              class="seo-result-label seo-result-label--organic"
              >自然结果</span
            >
            <span
              v-else-if="result.type === 'ad'"
              class="seo-result-label seo-result-label--ad"
              >广告</span
            >
            <span v-else class="seo-result-label seo-result-label--other"
              >其他结果</span
            >
            <span
              v-if="result.is_official"
              class="seo-result-label seo-result-label--official"
              >官网</span
            >
            <span
              v-if="result.is_tracked_url"
              class="seo-result-label seo-result-label--tracked"
              >跟踪 URL</span
            >
          </div>
          <div class="seo-result-url">{{ result.url }}</div>
          <p v-if="result.snippet">{{ result.snippet }}</p>
          <div class="seo-result-flags">
            <span v-if="result.brand_mentioned">品牌提及</span>
            <span v-if="result.title_keyword_match">标题含查询词</span>
            <span v-if="result.snippet_keyword_match">摘要含查询词</span>
            <span v-if="result.type !== 'organic'">不计入官网位置统计</span>
          </div>
        </div>
      </div>
      <el-empty
        v-if="!query.results.length"
        description="暂无搜索结果"
        :image-size="60"
      />
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed } from "vue";
import type { SeoQuery } from "@/api/biz/seoDiagnose";

defineProps<{ query: SeoQuery; hideMetrics?: boolean }>();

const safeLink = computed(() => (value: string) => {
  try {
    const url = new URL(value);
    return ["https:", "http:"].includes(url.protocol) &&
      !url.username &&
      !url.password
      ? url.href
      : undefined;
  } catch {
    return undefined;
  }
});
</script>

<style scoped lang="scss">
.seo-query-results {
  .seo-query-meta {
    display: flex;
    flex-wrap: wrap;
    gap: 8px 20px;
    padding: 8px 0 16px;
    color: var(--el-text-color-secondary);
    font-size: 12px;
    font-variant-numeric: tabular-nums;
  }
  .seo-result-label {
    display: inline-flex;
    flex: none;
    align-items: center;
    padding: 2px 7px;
    border-radius: 4px;
    color: #fff;
    font-size: 12px;
    font-weight: 500;
    line-height: 1.5;
    white-space: nowrap;
  }
  .seo-result-label--organic {
    background: var(--el-color-success);
  }
  .seo-result-label--ad {
    background: #e00000;
  }
  .seo-result-label--other {
    background: #595959;
  }
  .seo-result-label--official {
    background: #008800;
  }
  .seo-result-label--tracked {
    background: #8000d8;
  }

  .seo-result {
    display: flex;
    gap: 12px;
    padding: 16px 0;
    border-top: 1px solid var(--el-border-color-lighter);
    .seo-result-rank {
      flex: 0 0 30px;
      color: var(--el-text-color-secondary);
      font-variant-numeric: tabular-nums;
    }
    .seo-result-body {
      min-width: 0;
      flex: 1;
      .seo-result-heading {
        display: flex;
        align-items: center;
        flex-wrap: wrap;
        gap: 8px;
        a {
          color: var(--el-color-primary);
          text-decoration: none;
          overflow-wrap: anywhere;
          &:hover {
            text-decoration: underline;
          }
        }
      }
      .seo-result-url {
        margin-top: 6px;
        font-size: 12px;
        color: var(--el-text-color-secondary);
        overflow-wrap: anywhere;
      }
      p {
        margin: 8px 0;
        line-height: 1.7;
        overflow-wrap: anywhere;
      }
      .seo-result-flags {
        display: flex;
        flex-wrap: wrap;
        gap: 12px;
        font-size: 12px;
        color: var(--el-text-color-secondary);
      }
    }
  }
}
</style>
