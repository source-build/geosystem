<template>
  <section id="competitor-analysis" class="card report-section">
    <div class="section-heading">
      <div>
        <h2
          title="保留报告中的品牌提取与分析。名称可能存在别名拆分，也可能包含案例客户，请结合问题原文核对。"
        >
          <ReportSectionIcon kind="competitors" />竞品与其他提及品牌
        </h2>
      </div>
      <div class="competitor-heading-actions">
        <el-button
          v-if="competitors.length > 12"
          text
          type="primary"
          data-pdf-exclude
          @click="showAll = !showAll"
          >{{
            showAll ? "收起更多品牌" : `查看全部 ${competitors.length} 个品牌`
          }}</el-button
        >
        <span class="tag">{{ competitors.length }} 个品牌</span>
      </div>
    </div>
    <p v-if="!competitors.length" class="empty-message">暂无品牌提取记录。</p>
    <div class="competitor-grid">
      <article
        v-for="(item, index) in competitors"
        :key="item.brand"
        class="competitor-item"
        :class="{ 'competitor-item--hidden': !showAll && index >= 12 }"
      >
        <header class="competitor-head">
          <span class="competitor-number">{{
            String(index + 1).padStart(2, "0")
          }}</span>
          <h3>{{ item.brand }}</h3>
          <span
            v-if="item.mentioned_platforms?.length"
            class="competitor-platform-count"
            >覆盖
            <strong>{{
              new Set(item.mentioned_platforms.filter(Boolean)).size
            }}</strong>
            个平台</span
          >
        </header>
        <div class="competitor-metrics">
          <div>
            <span>报告提取次数</span
            ><strong class="metric-frequency"
              >{{ item.mentioned_count || 0 }}<small>次</small></strong
            >
          </div>
          <div>
            <span>报告平均排位</span
            ><strong>{{
              item.avg_position && item.avg_position > 0
                ? Number(item.avg_position).toFixed(1)
                : "—"
            }}</strong>
          </div>
        </div>
        <div class="competitor-coverage">
          <div class="coverage-row">
            <span class="coverage-label">出现平台</span>
            <div class="coverage-values">
              <span
                v-for="platform in item.mentioned_platforms"
                :key="platform"
                class="platform"
                ><img
                  v-if="platformIcons[platform]"
                  :src="platformIcons[platform]"
                  alt=""
                />{{ platformNames[platform] || platform }}</span
              >
              <span v-if="!item.mentioned_platforms?.length" class="muted"
                >未记录</span
              >
            </div>
          </div>
          <div class="coverage-row">
            <span class="coverage-label">问题角度</span>
            <div class="coverage-values">
              <span
                v-for="angle in item.mentioned_angles"
                :key="angle"
                class="tag"
                >{{ angle }}</span><span
                v-if="!item.mentioned_angles?.length"
                class="muted"
                >未记录</span
              >
            </div>
          </div>
        </div>
        <details class="competitor-detail">
          <summary>查看品牌分析与来源</summary>
          <section v-if="item.ai_positioning" class="analysis-block">
            <h4>AI 如何定位</h4>
            <p>{{ item.ai_positioning }}</p>
          </section>
          <section v-if="item.recommend_reasons?.length" class="analysis-block">
            <h4>报告归纳的推荐理由</h4>
            <ul>
              <li v-for="reason in item.recommend_reasons" :key="reason">{{
                reason
              }}</li>
            </ul>
          </section>
          <section
            v-if="item.strong_angles?.length || item.weak_angles?.length"
            class="analysis-block"
          >
            <h4>强弱项分析</h4>
            <div v-if="item.strong_angles?.length" class="analysis-point">
              <span class="point-label point-label--strong">强项</span>
              <p>{{ item.strong_angles.join("、") }}</p>
            </div>
            <div v-if="item.weak_angles?.length" class="analysis-point">
              <span class="point-label point-label--weak">弱项</span>
              <p>{{ item.weak_angles.join("、") }}</p>
            </div>
          </section>
          <section v-if="item.advantage_over_target" class="analysis-block">
            <h4>与目标品牌的差异</h4>
            <p>{{ item.advantage_over_target }}</p>
          </section>
          <section
            v-if="normalizeSources(item.top_sources).length"
            class="analysis-block"
          >
            <h4>关联网页</h4>
            <div class="source-list">
              <a
                v-for="source in normalizeSources(item.top_sources)"
                :key="source.url"
                :href="source.url"
                target="_blank"
                rel="noopener noreferrer"
                class="source-link"
                ><strong>{{ source.title || sourceHost(source.url) }} ↗</strong
                ><small
                  >{{ sourceHost(source.url) }} · 报告关联
                  {{ source.count || 0 }} 次</small
                ></a
              >
            </div>
          </section>
          <p class="analysis-note"
            >以上为 AI 归纳，能力与排名需结合原文核验。</p
          >
        </details>
      </article>
    </div>
  </section>
</template>
<script setup lang="ts">
import ReportSectionIcon from "./ReportSectionIcon.vue";
import { ref } from "vue";
import {
  normalizeSources,
  platformIcons,
  platformNames,
  sourceHost,
} from "./reportData";
import type { Competitor } from "./reportTypes";
defineProps<{ competitors: Competitor[] }>();
const showAll = ref(false);
</script>
<style scoped lang="scss">
.competitor-heading-actions {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

.competitor-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 340px), 1fr));
  gap: 16px;
}
.competitor-item {
  display: flex;
  flex-direction: column;
  min-width: 0;
  padding: 18px;
  background: #fff;
  border-radius: 10px;
  box-shadow: 0 3px 14px rgba(25, 36, 56, 0.045);
  transition: box-shadow 0.16s;
  &:hover {
    box-shadow: 0 6px 22px rgba(25, 36, 56, 0.08);
  }
}
.competitor-item--hidden {
  display: none;
}
.competitor-head {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 10px;
  h3 {
    margin: 0;
    font-size: 16px;
    line-height: 1.6;
    overflow-wrap: anywhere;
  }
}
.competitor-platform-count {
  margin-left: auto;
  flex: none;
  white-space: nowrap;
  font-size: 11px;
  color: var(--report-muted);
  strong {
    color: #8000ff;
    font-size: 13px;
    font-weight: 600;
  }
}
.competitor-number {
  flex: none;
  font-size: 11px;
  font-weight: 500;
  color: var(--report-muted);
}
.competitor-metrics {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-start;
  gap: 12px 32px;
  margin: 14px 0 18px;
  > div {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: 5px;
  }
  span {
    order: 1;
    color: var(--report-muted);
    font-size: 11px;
  }
  strong {
    color: var(--report-text);
    font-size: 24px;
    line-height: 1.2;
    font-weight: 600;
  }
  .metric-frequency {
    color: var(--el-color-success);
  }
  small {
    margin-left: 3px;
    color: var(--report-muted);
    font-size: 11px;
    font-weight: 400;
  }
}
.competitor-coverage {
  display: grid;
  gap: 14px;
  padding-bottom: 16px;
}
.coverage-row {
  display: grid;
  grid-template-columns: 56px minmax(0, 1fr);
  gap: 10px;
  align-items: start;
}
.coverage-label {
  padding-top: 2px;
  color: var(--report-muted);
  font-size: 11px;
  line-height: 1.7;
}
.coverage-values {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px 10px;
  .platform {
    font-size: 11px;
    font-weight: 500;
    img {
      width: 16px;
      height: 16px;
    }
  }
  .tag {
    padding: 2px 6px;
    font-size: 11px;
  }
}
.competitor-detail {
  margin-top: auto;
  padding-top: 12px;
  border-top: 1px solid rgba(36, 42, 56, 0.04);
  summary {
    font-size: 12px;
    color: var(--report-body);
  }
}
.analysis-block {
  margin-top: 16px;
  h4 {
    margin: 0 0 8px;
    font-size: 12px;
    font-weight: 600;
    color: var(--report-text);
  }
  p,
  ul {
    margin: 0;
    font-size: 12px;
    color: var(--report-body);
    line-height: 1.85;
    overflow-wrap: anywhere;
  }
  ul {
    padding-left: 18px;
  }
  li + li {
    margin-top: 5px;
  }
}
.analysis-point {
  display: flex;
  align-items: baseline;
  gap: 8px;
  + .analysis-point {
    margin-top: 8px;
  }
}
.point-label {
  flex: none;
  font-size: 10px;
  padding: 1px 5px;
  border-radius: 3px;
}
.point-label--strong {
  color: var(--el-color-success);
  background: var(--el-color-success-light-9);
}
.point-label--weak {
  color: #bd5b00;
  background: #fff2df;
}
.analysis-note {
  margin: 14px 0 0;
  color: var(--report-muted);
  font-size: 11px;
  line-height: 1.7;
}
@media (max-width: 760px) {
  .competitor-grid {
    grid-template-columns: 1fr;
  }
}
@media print {
  .competitor-item--hidden {
    display: flex;
  }
}
</style>
