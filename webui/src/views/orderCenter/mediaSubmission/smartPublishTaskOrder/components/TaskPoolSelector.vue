<template>
  <div class="task-pool-selector">
    <section class="pool-panel">
      <div class="panel-header">
        <div>
          <h3>选择文章</h3>
          <p>仅展示任务文章池内尚未发布的文章</p>
        </div>
        <el-input
          v-model="articleKeyword"
          clearable
          size="small"
          placeholder="搜索文章标题"
        />
      </div>
      <div class="pool-list">
        <el-radio
          v-for="article in filteredArticles"
          :key="article.id"
          v-model="articleModel"
          :value="Number(article.id)"
          class="pool-option"
          :class="{ 'is-selected': articleModel === Number(article.id) }"
        >
          <div class="pool-option-content">
            <strong>{{ article.title || `文章 #${article.id}` }}</strong>
            <div class="pool-option-meta">
              <span>{{ formatDateTime(article.created_at) }}</span>
              <el-button
                link
                type="primary"
                @click.stop="() => emit('preview', article.id)"
                >预览</el-button
              >
            </div>
          </div>
        </el-radio>
        <el-empty
          v-if="filteredArticles.length === 0"
          :image-size="70"
          description="暂无可发布文章"
        />
      </div>
    </section>

    <section class="pool-panel">
      <div class="panel-header">
        <div>
          <h3>选择媒体</h3>
          <p>发布时按所选媒体算力实时划扣预算</p>
        </div>
        <el-input
          v-model="mediaKeyword"
          clearable
          size="small"
          placeholder="搜索媒体名称"
        />
      </div>
      <div class="pool-list">
        <el-radio
          v-for="media in filteredMedia"
          :key="media.id"
          v-model="mediaModel"
          :value="Number(media.id)"
          class="pool-option"
          :class="{ 'is-selected': mediaModel === Number(media.id) }"
        >
          <div class="media-option-content">
            <f-image :src="media.logo_url" class="media-logo" />
            <div class="media-summary">
              <div class="media-name-row">
                <strong>{{ media.name || `媒体 #${media.id}` }}</strong>
                <el-link
                  v-if="media.site_url"
                  :href="media.site_url"
                  target="_blank"
                  type="primary"
                  @click.stop="() => undefined"
                >
                  站点
                </el-link>
              </div>
              <div class="pool-option-meta">
                <span>{{ formatPower(media.power) }} 算力</span>
                <span>{{ formatPublishDuration(media.publish_duration) }}</span>
                <span>出稿率 {{ formatPublishRate(media.publish_rate) }}</span>
              </div>
            </div>
          </div>
        </el-radio>
        <el-empty
          v-if="filteredMedia.length === 0"
          :image-size="70"
          description="暂无可用媒体"
        />
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import type { TaskArticle, TaskMedia } from "../types";
import {
  formatDateTime,
  formatPower,
  formatPublishDuration,
  formatPublishRate,
} from "../utils";

const props = defineProps<{
  articles: TaskArticle[];
  media: TaskMedia[];
  articleId?: number;
  mediaId?: number;
}>();
const emit = defineEmits<{
  (event: "update:articleId", value?: number): void;
  (event: "update:mediaId", value?: number): void;
  (event: "preview", value: number | string): void;
}>();
const articleKeyword = ref("");
const mediaKeyword = ref("");
const articleModel = computed({
  get: () => props.articleId,
  set: (value?: number) => emit("update:articleId", value),
});
const mediaModel = computed({
  get: () => props.mediaId,
  set: (value?: number) => emit("update:mediaId", value),
});
const filteredArticles = computed(() => {
  const keyword = articleKeyword.value.trim().toLowerCase();
  return keyword
    ? props.articles.filter((article) =>
        article.title.toLowerCase().includes(keyword),
      )
    : props.articles;
});
const filteredMedia = computed(() => {
  const keyword = mediaKeyword.value.trim().toLowerCase();
  return keyword
    ? props.media.filter((media) => media.name.toLowerCase().includes(keyword))
    : props.media;
});
</script>

<style lang="scss" scoped>
.task-pool-selector {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;

  .pool-panel {
    min-width: 0;
    padding: 16px;
    background-color: var(--el-bg-color);
    border: 1px solid var(--el-border-color-lighter);
    border-radius: 8px;

    .panel-header {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 16px;
      margin-bottom: 14px;

      h3 {
        margin: 0;
        font-size: 15px;
        font-weight: 600;
        color: var(--el-text-color-primary);
      }

      p {
        margin: 3px 0 0;
        font-size: 12px;
        color: var(--el-text-color-secondary);
      }

      > .el-input {
        width: 190px;
        flex-shrink: 0;
      }
    }

    .pool-list {
      display: flex;
      flex-direction: column;
      gap: 8px;
      height: 292px;
      overflow-y: auto;
      padding-right: 3px;

      .pool-option {
        width: 100%;
        height: auto;
        min-height: 66px;
        margin-right: 0;
        padding: 10px 12px;
        background-color: var(--el-bg-color);
        border: 1px solid var(--el-border-color-lighter);
        border-radius: 6px;
        transition:
          border-color 0.2s ease,
          background-color 0.2s ease;

        &:hover,
        &.is-selected {
          background-color: var(--el-color-primary-light-9);
          border-color: var(--el-color-primary-light-5);
        }

        :deep(.el-radio__label) {
          flex: 1;
          min-width: 0;
          padding-left: 9px;
        }

        .pool-option-content,
        .media-summary {
          display: flex;
          flex: 1;
          min-width: 0;
          flex-direction: column;
          gap: 7px;

          strong {
            overflow: hidden;
            color: var(--el-text-color-primary);
            text-overflow: ellipsis;
            white-space: nowrap;
          }
        }

        .pool-option-meta,
        .media-name-row {
          display: flex;
          align-items: center;
          gap: 12px;
        }

        .pool-option-meta {
          font-size: 12px;
          color: var(--el-text-color-secondary);
        }

        .media-option-content {
          display: flex;
          align-items: center;
          gap: 10px;
          min-width: 0;

          .media-logo {
            width: 38px;
            height: 38px;
            flex-shrink: 0;
            border-radius: 6px;
          }

          .media-name-row {
            justify-content: space-between;
            min-width: 0;
          }
        }
      }
    }
  }

  @media (max-width: 1200px) {
    grid-template-columns: 1fr;
  }

  @media (max-width: 760px) {
    .pool-panel .panel-header {
      align-items: stretch;
      flex-direction: column;

      > .el-input {
        width: 100%;
      }
    }
  }
}
</style>
