<template>
  <section class="self-media-order-detail">
    <article v-if="detail.submission_mode === 1" class="manuscript-paper">
      <header class="manuscript-paper-head">
        <h3 class="manuscript-title">{{ detail.article_title || "未命名稿件" }}</h3>
        <time v-if="publishTime">出稿时间 {{ formatDateTime(publishTime) }}</time>
      </header>
      <div class="manuscript-paper-body">
        <div v-if="detail.article_content" class="manuscript-preview">
          <MdPreview :sanitize="sanitizeMarkdown" :no-mermaid="true" :no-katex="true"
            :model-value="detail.article_content"
            language="zh-CN"
            preview-theme="default"
            code-theme="github"
          />
        </div>
        <el-empty v-else description="暂无正文快照" :image-size="64" />
      </div>
    </article>

    <article v-else class="reprint-paper">
      <header>
        <span>转载原文</span>
        <h3>{{ detail.article_title || "未命名稿件" }}</h3>
      </header>
      <div class="reprint-paper-body">
        <a v-if="detail.reprint_url" :href="detail.reprint_url" target="_blank" rel="noopener noreferrer">
          <span>{{ detail.reprint_url }}</span>
          <el-icon><TopRight /></el-icon>
        </a>
        <strong v-else>-</strong>
      </div>
    </article>

    <footer v-if="hasProfile || detail.remark" class="document-notes">
      <section v-if="hasProfile" class="media-profile">
        <h5>自媒体资料</h5>
        <dl>
          <div v-if="platform"><dt>所属平台</dt><dd>{{ platform }}</dd></div>
          <div v-if="industry"><dt>媒体领域</dt><dd>{{ industry }}</dd></div>
          <div v-if="audience"><dt>粉丝/阅读</dt><dd>{{ audience }}</dd></div>
        </dl>
      </section>
      <div v-if="detail.remark" class="remark-note">
        <el-icon><ChatLineSquare /></el-icon>
        <div>
          <span>投稿备注</span>
          <p>{{ detail.remark }}</p>
        </div>
      </div>
    </footer>
  </section>
</template>

<script setup lang="ts">
import { computed } from "vue";
import { MdPreview } from "md-editor-v3";
import { sanitizeMarkdown } from "@/utils/sanitizeMarkdown";
import { formatDateTime, type SubmissionOrderDetail } from "./detailShared";

const props = defineProps<{ detail: SubmissionOrderDetail }>();

const snapshot = computed<Record<string, any> | null>(() => {
  const value = props.detail.provider_media_snapshot;
  if (!value) return null;
  if (typeof value === "object") return value;
  try {
    const result = JSON.parse(value);
    return result && typeof result === "object" ? result : null;
  } catch {
    return null;
  }
});

const getSnapshotValue = (keys: string[]) => {
  const key = keys.find((item) => {
    const value = snapshot.value?.[item];
    return value !== undefined && value !== null && value !== "";
  });
  return key ? String(snapshot.value?.[key]) : "";
};

const platform = computed(() => getSnapshotValue(["platform", "platform_name"]));
const industry = computed(() => getSnapshotValue(["industry", "category_name"]));
const audience = computed(() => getSnapshotValue(["fans", "followers", "average_reads"]));
const hasProfile = computed(() => [platform, industry, audience].some((item) => Boolean(item.value)));
const publishTime = computed(() => props.detail.published_at || props.detail.provider_published_at);
</script>

<style lang="scss" scoped>
.self-media-order-detail {
  display: flex;
  flex-direction: column;
  box-sizing: border-box;
  height: 100%;
  min-height: 0;
  padding: 14px 0 0;

  .manuscript-paper,
  .reprint-paper {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-height: 0;
    overflow: hidden;
    border: 1px solid var(--el-border-color-lighter);
    border-radius: 8px;
    background: var(--el-bg-color);
    box-shadow: 0 1px 2px rgb(0 0 0 / 4%);
  }

  .manuscript-paper-head {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 16px;
    padding: 18px 24px 14px;

    time {
      flex-shrink: 0;
      padding-top: 4px;
      color: var(--el-text-color-secondary);
      font-size: 11px;
      line-height: 1.5;
      white-space: nowrap;
    }
  }

  .manuscript-title {
    min-width: 0;
    margin: 0;
    color: var(--el-text-color-primary);
    font-size: 17px;
    font-weight: 600;
    line-height: 1.5;
  }

  .manuscript-paper-body {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-height: 0;
  }

  .manuscript-preview {
    flex: 1;
    min-height: 0;
    overflow: auto;
    border-top: 1px solid var(--el-border-color-lighter);
    padding: 15px;

    :deep(.md-editor-preview-wrapper),
    :deep(.md-editor-preview) {
      background: var(--el-bg-color);
    }

    :deep(.md-editor-preview-wrapper) {
      padding: 20px 24px 16px;
    }

    :deep(.md-editor-preview) {
      color: var(--el-text-color-regular);
      font-size: 15px;
      line-height: 1.9;

      p {
        margin: 0 0 16px;
      }

      h1,
      h2,
      h3,
      h4,
      h5,
      h6 {
        margin: 30px 0 14px;
        color: var(--el-text-color-primary);
        font-weight: 600;
        line-height: 1.45;
      }

      h1 {
        font-size: 22px;
      }

      h2 {
        font-size: 19px;
      }

      h3 {
        font-size: 17px;
      }

      h4 {
        font-size: 16px;
      }

      a {
        color: var(--el-color-primary);
        text-decoration: underline;
        text-underline-offset: 3px;
      }

      ul,
      ol {
        padding-left: 24px;
        margin: 0 0 16px;
      }

      li + li {
        margin-top: 6px;
      }

      blockquote {
        padding: 10px 16px;
        margin: 20px 0;
        border-left: 3px solid var(--el-color-primary);
        background: var(--el-fill-color-light);
        color: var(--el-text-color-regular);
      }

      pre,
      code {
        background: var(--el-fill-color-light);
      }

      pre {
        overflow-x: auto;
        padding: 14px 16px;
        border: 1px solid var(--el-border-color-lighter);
        border-radius: 6px;
      }

      table {
        display: block;
        overflow-x: auto;
        max-width: 100%;
      }

      img,
      video {
        display: block;
        max-width: 100%;
        height: auto;
        margin: 20px auto;
        border-radius: 6px;
      }
    }
  }

  .reprint-paper {
    header {
      padding: 18px 24px;
      border-bottom: 1px solid var(--el-border-color-lighter);

      h3 {
        margin: 10px 0 0;
        color: var(--el-text-color-primary);
        font-size: 17px;
        font-weight: 600;
        line-height: 1.5;
      }

      span {
        color: var(--el-text-color-secondary);
        font-size: 12px;
      }
    }
  }

  .reprint-paper-body {
    padding: 24px 32px 32px;

    a {
      display: inline-flex;
      align-items: center;
      gap: 8px;
      max-width: 100%;
      color: var(--el-color-primary);
      font-size: 14px;
      line-height: 1.6;
      text-decoration: none;

      >span {
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
      }

      &:hover {
        text-decoration: underline;
        text-underline-offset: 3px;
      }
    }
  }

  .document-notes {
    flex-shrink: 0;
    padding-top: 20px;
    margin-top: 24px;
    border-top: 1px solid var(--el-border-color-lighter);

    .media-profile {
      h5 {
        margin: 0 0 10px;
        color: var(--el-text-color-primary);
        font-size: 12px;
        font-weight: 600;
      }

      dl {
        display: grid;
        grid-template-columns: repeat(3, minmax(0, 1fr));
        margin: 0;
        border: 1px solid var(--el-border-color-lighter);
        border-radius: 6px;
      }

      div {
        min-width: 0;
        padding: 12px 14px;

        + div {
          border-left: 1px solid var(--el-border-color-lighter);
        }
      }

      dt {
        color: var(--el-text-color-secondary);
        font-size: 11px;
      }

      dd {
        overflow: hidden;
        margin: 5px 0 0;
        color: var(--el-text-color-regular);
        font-size: 13px;
        text-overflow: ellipsis;
        white-space: nowrap;
      }
    }

    .remark-note {
      display: flex;
      gap: 9px;
      padding: 12px 0 0;
      margin-top: 18px;
      border-top: 1px solid var(--el-border-color-lighter);
      color: var(--el-text-color-secondary);

      >.el-icon {
        flex-shrink: 0;
        margin-top: 2px;
        color: var(--el-color-primary);
      }

      span {
        font-size: 11px;
      }

      p {
        margin: 4px 0 0;
        color: var(--el-text-color-regular);
        font-size: 12px;
        line-height: 1.7;
        white-space: pre-wrap;
      }
    }
  }
}

@media (max-width: 760px) {
  .self-media-order-detail {
    padding: 10px 0 0;

    .manuscript-paper-head {
      padding: 16px 20px 12px;
    }

    .manuscript-title {
      font-size: 16px;
    }

    .reprint-paper header {
      padding: 16px 20px;

      h3 {
        font-size: 16px;
      }
    }

    .manuscript-preview {
      :deep(.md-editor-preview-wrapper) {
        padding: 20px 18px 16px;
      }
    }

    .reprint-paper-body {
      padding: 20px;
    }

    .document-notes .media-profile dl {
      grid-template-columns: repeat(2, minmax(0, 1fr));

      div:nth-child(odd) {
        border-left: 0;
      }
    }
  }
}
</style>
