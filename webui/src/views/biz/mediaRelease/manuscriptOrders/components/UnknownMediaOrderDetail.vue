<template>
  <section class="unknown-media-order-detail">
    <div class="detail-head"><el-icon><Document /></el-icon><h4>投稿内容</h4></div>
    <h3>{{ detail.article_title || "未命名稿件" }}</h3>
    <template v-if="detail.submission_mode === 1">
      <div v-if="detail.article_content" class="manuscript-preview"><MdPreview :sanitize="sanitizeMarkdown" :no-mermaid="true" :no-katex="true" :model-value="detail.article_content" language="zh-CN" preview-theme="default" code-theme="github" /></div>
      <el-empty v-else description="暂无正文快照" :image-size="58" />
    </template>
    <div v-else class="reprint-link-row"><span>转载原文</span><a v-if="detail.reprint_url" :href="detail.reprint_url" target="_blank" rel="noopener noreferrer"><span>{{ detail.reprint_url }}</span><el-icon><TopRight /></el-icon></a><strong v-else>-</strong></div>
    <div v-if="detail.remark" class="remark-note"><el-icon><ChatLineSquare /></el-icon><div><span>投稿备注</span><p>{{ detail.remark }}</p></div></div>
  </section>
</template>

<script setup lang="ts">
import { MdPreview } from "md-editor-v3";
import { sanitizeMarkdown } from "@/utils/sanitizeMarkdown";
import type { SubmissionOrderDetail } from "./detailShared";

defineProps<{ detail: SubmissionOrderDetail }>();
</script>

<style lang="scss" scoped>
.unknown-media-order-detail {
  padding: 20px 0 24px;
  .detail-head { display: flex; align-items: center; gap: 7px; margin-bottom: 16px; .el-icon { color: var(--el-color-primary); font-size: 16px; } h4 { margin: 0; color: var(--el-text-color-primary); font-size: 14px; font-weight: 600; } }
  h3 { margin: 0 0 16px; color: var(--el-text-color-primary); font-size: 17px; line-height: 1.5; }
  .manuscript-preview { max-height: 440px; overflow-y: auto; border: 1px solid var(--el-border-color-lighter); border-radius: 6px; :deep(.md-editor-preview-wrapper) { padding: 14px 18px; background: transparent; } }
  .reprint-link-row { display: flex; align-items: center; gap: 16px; padding: 12px 0; border-bottom: 1px solid var(--el-border-color-lighter); > span { flex-shrink: 0; color: var(--el-text-color-secondary); font-size: 12px; } a { display: flex; min-width: 0; align-items: center; gap: 6px; color: var(--el-color-primary); font-size: 12px; text-decoration: none; > span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; } } }
  .remark-note { display: flex; gap: 9px; padding: 4px 0 4px 12px; margin-top: 16px; border-left: 3px solid var(--el-color-warning); color: var(--el-color-warning); > .el-icon { flex-shrink: 0; margin-top: 2px; } span { font-size: 11px; } p { margin: 4px 0 0; color: var(--el-text-color-regular); font-size: 12px; line-height: 1.6; white-space: pre-wrap; } }
}
</style>
