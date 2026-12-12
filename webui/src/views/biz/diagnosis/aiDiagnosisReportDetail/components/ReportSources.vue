<template>
  <section id="reference-materials" class="card report-section">
    <div class="section-heading">
      <div>
        <h2><ReportSectionIcon kind="sources" />研究内容与发布来源</h2>
      </div>
      <div class="source-heading-meta">
        <span class="muted"
          >来源出现次数用于查找线索，不代表网站权重或发布效果。</span
        >
        <span class="tag">{{ sources.length }} 篇去重来源</span>
      </div>
    </div>
    <div class="source-filters" data-pdf-exclude>
      <el-input
        v-model="keyword"
        clearable
        placeholder="搜索标题、网站或关联品牌"
        aria-label="搜索来源"
      /><el-select
        v-model="platform"
        clearable
        placeholder="全部平台"
        aria-label="来源平台"
        ><el-option
          v-for="key in platforms"
          :key="key"
          :label="platformNames[key] || key"
          :value="key" /></el-select
      ><el-select
        v-model="angle"
        clearable
        placeholder="全部问题角度"
        aria-label="来源问题角度"
        ><el-option
          v-for="name in angles"
          :key="name"
          :label="name"
          :value="name"
      /></el-select>
    </div>
    <div class="site-list" data-pdf-exclude>
      <button type="button" :class="{ active: !host }" @click="host = ''"
        >全部网站</button
      ><button
        v-for="site in sites.slice(0, 10)"
        :key="site.host"
        type="button"
        :class="{ active: host === site.host }"
        @click="host = host === site.host ? '' : site.host"
      >
        {{ site.host }} <small>{{ site.count }}篇</small>
      </button>
    </div>
    <p v-if="!filtered.length" class="empty-message">
      {{
        sources.length
          ? "当前条件下没有匹配来源。"
          : "本次未保留可用于研究的公开来源。"
      }}
    </p>
    <div class="sources-grid">
      <article
        v-for="(item, index) in filtered"
        :key="sourceKey(item.source.url)"
        class="source-item"
        :class="{ 'source-item--hidden': index >= visibleLimit }"
      >
        <div class="source-meta">
          <span class="source-domain">{{ sourceHost(item.source.url) }}</span>
          <span class="source-frequency"
            ><strong>{{ item.evidence.size }}</strong> 条回答的来源记录</span
          >
          <span
            :class="[
              'source-type',
              item.linked ? 'source-type--linked' : 'source-type--search',
            ]"
            >{{ item.linked ? "含回答关联来源" : "搜索结果" }}</span
          >
        </div>
        <div class="source-body">
          <a
            :href="item.source.url"
            target="_blank"
            rel="noopener noreferrer"
            class="source-title"
            >{{ item.source.title }} ↗</a
          >
          <p v-if="item.source.summary" class="source-summary">{{
            item.source.summary
          }}</p>
        </div>
        <div class="source-footer">
          <div class="tags">
            <span v-for="name in item.angles" :key="name" class="tag">{{
              name
            }}</span>
          </div>
          <div class="source-platforms">
            <span v-for="key in item.platforms" :key="key" class="platform"
              ><img
                v-if="platformIcons[key]"
                :src="platformIcons[key]"
                alt=""
              />{{ platformNames[key] || key }}</span
            >
          </div>
          <p v-if="item.brands.size" class="report-note">
            系统关联品牌：{{ [...item.brands].join("、") }}
          </p>
          <div class="source-actions">
            <details>
              <summary>查看链接及出现该链接的诊断问题</summary>
              <p class="report-note">
                <a
                  :href="item.source.url"
                  target="_blank"
                  rel="noopener noreferrer"
                  class="source-expanded-link"
                  >{{ item.source.url }} ↗</a
                >
              </p>
              <p class="report-note">出现该链接的诊断问题</p>
              <ul class="source-questions">
                <li v-for="question in item.questions" :key="question">{{
                  question
                }}</li>
              </ul>
            </details>
            <el-button
              class="source-detail-button"
              text
              type="primary"
              size="small"
              data-pdf-exclude
              @click="
                selectedSource = item;
                detailVisible = true;
              "
              >查看全部</el-button
            >
          </div>
        </div>
      </article>
    </div>
    <div v-if="filtered.length > 24" class="source-more" data-pdf-exclude>
      <span class="muted"
        >已展示 {{ Math.min(visibleLimit, filtered.length) }} /
        {{ filtered.length }} 篇</span
      >
      <el-button
        v-if="visibleLimit < filtered.length"
        text
        type="primary"
        @click="visibleLimit += 24"
        >再看 24 篇来源</el-button
      >
      <el-button v-else text @click="visibleLimit = 24">收起更多来源</el-button>
    </div>
    <el-dialog
      v-model="detailVisible"
      title="完整来源记录"
      width="min(900px, 94vw)"
      append-to-body
      destroy-on-close
      @closed="selectedSource = null"
    >
      <div v-if="selectedSource" class="source-detail-content">
        <h3>{{ selectedSource.source.title }}</h3>
        <a
          :href="selectedSource.source.url"
          target="_blank"
          rel="noopener noreferrer"
          >{{ selectedSource.source.url }} ↗</a
        >
        <div class="detail-meta">
          <span>{{ sourceHost(selectedSource.source.url) }}</span><span
            >{{ selectedSource.evidence.size }} 条回答的来源记录</span
          ><span>{{
            selectedSource.linked ? "含回答关联来源" : "搜索结果"
          }}</span>
        </div>
        <h4>完整摘要</h4>
        <p class="detail-summary">
          {{
            selectedSource.source.summary ||
            "该来源未保留摘要，可打开原网页查看。"
          }}
        </p>
        <h4>关联平台</h4>
        <div class="detail-meta">
          <span v-for="key in selectedSource.platforms" :key="key">{{
            platformNames[key] || key
          }}</span>
        </div>
        <template v-if="selectedSource.brands.size"
          ><h4>系统关联品牌</h4>
          <p>{{ [...selectedSource.brands].join("、") }}</p></template
        >
        <h4>出现该链接的诊断问题</h4>
        <ul>
          <li v-for="question in selectedSource.questions" :key="question">{{
            question
          }}</li>
        </ul>
      </div>
      <template #footer
        ><el-button @click="detailVisible = false">关闭</el-button></template
      >
    </el-dialog>
  </section>
</template>
<script setup lang="ts">
import ReportSectionIcon from "./ReportSectionIcon.vue";
import { computed, ref, watch } from "vue";
import {
  platformIcons,
  platformNames,
  sourceHost,
  sourceKey,
} from "./reportData";
import type { QuestionEvidence, ReportSource } from "./reportTypes";
const props = defineProps<{ groups: QuestionEvidence[] }>();
const keyword = ref("");
const platform = ref("");
const angle = ref("");
const host = ref("");
const visibleLimit = ref(24);
watch([keyword, platform, angle, host], () => {
  visibleLimit.value = 24;
});
interface SourceEntry {
  source: ReportSource;
  evidence: Set<string>;
  platforms: Set<string>;
  angles: Set<string>;
  questions: Set<string>;
  brands: Set<string>;
  linked: boolean;
}
const detailVisible = ref(false);
const selectedSource = ref<SourceEntry | null>(null);
const sources = computed(() => {
  const entries = new Map<string, SourceEntry>();
  props.groups
    .filter((group) => !angle.value || group.angle === angle.value)
    .forEach((group) =>
      group.answers
        .filter(
          (item) => !platform.value || item.answer.platform === platform.value,
        )
        .forEach((item) => {
          const add = (source: ReportSource, linked: boolean) => {
            const key = sourceKey(source.url);
            const entry = entries.get(key) || {
              source,
              evidence: new Set<string>(),
              platforms: new Set<string>(),
              angles: new Set<string>(),
              questions: new Set<string>(),
              brands: new Set<string>(),
              linked: false,
            };
            entry.evidence.add(`${item.answer.platform}:${group.question}`);
            entry.platforms.add(item.answer.platform);
            entry.angles.add(group.angle);
            entry.questions.add(group.question);
            (source.linked_brands || []).forEach((brand) =>
              entry.brands.add(brand),
            );
            entry.linked ||= linked;
            entries.set(key, entry);
          };
          item.sources.forEach((source) => add(source, true));
          item.searchSources.forEach((source) => add(source, false));
        }),
    );
  return [...entries.values()].sort(
    (a, b) => b.evidence.size - a.evidence.size,
  );
});
const platforms = computed(() => [
  ...new Set(
    props.groups.flatMap((group) =>
      group.answers.map((item) => item.answer.platform),
    ),
  ),
]);
const angles = computed(() => [
  ...new Set(props.groups.map((group) => group.angle)),
]);
const sites = computed(() => {
  const counts = new Map<string, number>();
  sources.value.forEach((item) => {
    const key = sourceHost(item.source.url);
    counts.set(key, (counts.get(key) || 0) + 1);
  });
  return [...counts]
    .map(([host, count]) => ({ host, count }))
    .sort((a, b) => b.count - a.count);
});
const filtered = computed(() =>
  sources.value.filter((item) => {
    const matchHost = !host.value || sourceHost(item.source.url) === host.value;
    const query = keyword.value.trim().toLowerCase();
    return (
      matchHost &&
      (!query ||
        `${item.source.title} ${item.source.url} ${[...item.brands].join(" ")}`
          .toLowerCase()
          .includes(query))
    );
  }),
);
</script>
<style scoped lang="scss">
.source-expanded-link {
  color: var(--report-body);
  overflow-wrap: anywhere;
  text-decoration: underline;
  text-underline-offset: 3px;
  &:hover {
    color: var(--report-text);
  }
}

.source-actions {
  position: relative;
  summary {
    padding-right: 85px;
    min-height: 24px;
    box-sizing: border-box;
  }
}
.source-detail-button {
  position: absolute;
  top: 0;
  right: 0;
  margin: 0;
}
.source-detail-content {
  overflow-wrap: anywhere;
  color: var(--el-text-color-regular);
  font-size: 13px;
  line-height: 1.8;
  h3 {
    margin: 0 0 8px;
    font-size: 17px;
    color: var(--el-text-color-primary);
  }
  h4 {
    margin: 20px 0 8px;
    font-size: 13px;
    color: var(--el-text-color-primary);
  }
  a {
    color: var(--el-color-primary);
  }
  p {
    margin: 0;
  }
  ul {
    margin: 0;
    padding-left: 20px;
  }
  li + li {
    margin-top: 6px;
  }
  .detail-summary {
    white-space: pre-wrap;
  }
}
.detail-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 6px 14px;
  margin-top: 10px;
  color: var(--el-text-color-secondary);
  font-size: 12px;
}

.source-heading-meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  justify-content: flex-end;
  gap: 8px 12px;
  .tag {
    white-space: nowrap;
  }
}
@media (max-width: 760px) {
  .source-heading-meta {
    justify-content: flex-start;
  }
}

.source-filters {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
  padding: 0;
  background: transparent;
  border-radius: 8px;
  .el-input {
    flex: 1 1 220px;
    min-width: 0;
  }
  .el-select {
    width: 160px;
  }
}
.site-list {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 16px;
  button {
    padding: 6px 10px;
    border: 0;
    background: #fff;
    border-radius: 5px;
    color: var(--report-body);
    font-size: 12px;
    cursor: pointer;
    &:hover {
      background: var(--report-surface-subtle);
    }
  }
  button.active {
    color: var(--report-amber-ink);
    background: var(--report-amber-soft);
    font-weight: 500;
  }
  small {
    margin-left: 5px;
    color: var(--report-muted);
  }
}
.sources-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 340px), 1fr));
  gap: 16px;
  margin-top: 18px;
}
.source-item {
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
  details {
    margin-top: 14px;
  }
}
.source-body {
  flex: 1 0 auto;
  padding-bottom: 12px;
}
.source-footer {
  margin-top: auto;
}
.source-footer .source-actions {
  margin-top: 14px;
  details {
    margin-top: 0;
  }
}
.source-title {
  display: block;
  margin: 14px 0 10px;
  color: var(--report-text);
  font-size: 14px;
  font-weight: 600;
  line-height: 1.8;
  overflow-wrap: anywhere;
  text-decoration: none;
  &:hover {
    color: var(--report-blue);
  }
}
.source-meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px 10px;
  font-size: 11px;
  line-height: 1.6;
}
.source-domain {
  color: var(--report-text);
  font-weight: 600;
  overflow-wrap: anywhere;
}
.source-frequency {
  color: var(--report-muted);
  strong {
    color: var(--el-color-success);
    font-weight: 600;
    margin-right: 2px;
  }
}
.source-type {
  margin-left: auto;
  flex-shrink: 0;
  padding: 1px 6px;
  border-radius: 4px;
  font-size: 10px;
}
.source-type--linked {
  color: var(--el-color-success);
  background: var(--el-color-success-light-9);
}
.source-type--search {
  color: #bd5b00;
  background: #fff2df;
}
.source-item--hidden {
  display: none;
}
.source-more {
  display: flex;
  justify-content: center;
  align-items: center;
  flex-wrap: wrap;
  gap: 12px;
  margin-top: 20px;
}
.source-summary {
  color: var(--report-body);
  font-size: 13px;
  line-height: 1.9;
  display: -webkit-box;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 3;
  overflow: hidden;
}
.source-platforms {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-top: 14px;
}
.source-questions {
  margin: 10px 0 0;
  padding-left: 18px;
  color: var(--report-body);
  font-size: 12px;
  line-height: 1.9;
}
@media (max-width: 760px) {
  .source-filters {
    padding: 12px;
    .el-input {
      flex-basis: 100%;
    }
    .el-select {
      flex: 1;
      min-width: 0;
    }
  }
  .sources-grid {
    grid-template-columns: 1fr;
  }
}
@media print {
  .source-item--hidden {
    display: block;
  }
}
</style>
