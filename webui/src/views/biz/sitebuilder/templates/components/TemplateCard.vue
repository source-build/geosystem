<template>
  <article class="site-template-card">
    <button
      class="cover-button"
      type="button"
      :aria-label="`查看模板：${template.name}`"
      @click="emit('detail', template)"
    >
      <el-image
        class="template-cover"
        :src="template.cover_url"
        :alt="`${template.name}封面`"
        fit="cover"
        lazy
        ><template #error
          ><span class="image-placeholder">{{
            template.status === "published" ? "封面暂不可用" : "待完善封面"
          }}</span></template
        ></el-image
      >
      <span v-if="template.source === 'system'" class="source-badge"
        >系统模板</span
      >
    </button>
    <div class="template-body">
      <div class="template-heading"
        ><button
          type="button"
          class="title-button"
          @click="emit('detail', template)"
          >{{ template.name }}</button
        ><span class="type-badge">{{ typeLabel }}</span></div
      >
      <p class="description">{{ template.description || "暂无模板介绍" }}</p>
      <div class="author-row">
        <div class="author-info"
          ><el-avatar :size="22" :src="template.author?.avatar">{{
            authorName.slice(0, 1)
          }}</el-avatar
          ><span class="author-name">{{ authorName }}</span
          ><el-tag
            v-if="template.status !== 'published'"
            size="small"
            type="info"
            >{{ template.status === "draft" ? "草稿" : "已下架" }}</el-tag
          ><el-tag
            v-if="template.review_status !== 'approved'"
            size="small"
            type="warning"
            >{{
              template.review_status === "pending" ? "待审核" : "未通过"
            }}</el-tag
          ></div
        >
        <el-button
          v-if="!manage"
          link
          type="primary"
          size="small"
          icon="MagicStick"
          :disabled="!available"
          @click="emit('use', template)"
          >使用模板</el-button
        >
      </div>
      <div class="card-actions">
        <div class="reactions">
          <el-button
            text
            :type="template.liked ? 'primary' : 'info'"
            :loading="reacting.has(`${template.id}:like`)"
            :disabled="!available && !template.liked"
            :aria-pressed="!!template.liked"
            :aria-label="template.liked ? '取消点赞' : '点赞'"
            @click.stop="emit('react', template, 'like')"
            ><el-icon
              ><svg
                viewBox="0 0 24 24"
                :fill="template.liked ? 'currentColor' : 'none'"
                stroke="currentColor"
                stroke-width="1.8"
                stroke-linecap="round"
                stroke-linejoin="round"
                aria-hidden="true"
              >
                <path
                  d="M20.8 4.6a5.5 5.5 0 0 0-7.8 0L12 5.7l-1.1-1.1a5.5 5.5 0 0 0-7.8 7.8L12 21l8.8-8.6a5.5 5.5 0 0 0 0-7.8Z"
                /></svg></el-icon
            >{{ template.like_count || 0 }}</el-button
          >
          <el-button
            text
            :type="template.favorited ? 'warning' : 'info'"
            :loading="reacting.has(`${template.id}:favorite`)"
            :disabled="!available && !template.favorited"
            :aria-pressed="!!template.favorited"
            :aria-label="template.favorited ? '取消收藏' : '收藏'"
            @click.stop="emit('react', template, 'favorite')"
            ><el-icon
              ><component
                :is="template.favorited ? 'StarFilled' : 'Star'" /></el-icon
            >{{ template.favorite_count || 0 }}</el-button
          >
        </div>
        <div v-if="template.is_owner || manage" class="manage-actions">
          <el-button
            v-if="!manage || template.source === 'system'"
            text
            size="small"
            @click="emit('edit', template)"
            >编辑</el-button
          >
          <el-button
            v-if="
              !manage ||
              template.source === 'system' ||
              template.status === 'published'
            "
            text
            size="small"
            :type="template.status === 'published' ? 'warning' : 'primary'"
            @click="emit('status', template)"
            >{{ template.status === "published" ? "下架" : "上架" }}</el-button
          >
          <el-button
            text
            size="small"
            type="danger"
            @click="emit('delete', template)"
            >删除</el-button
          >
        </div>
      </div>
    </div>
  </article>
</template>

<script setup lang="ts">
import { computed } from "vue";
import type { SiteTemplate } from "@/api/biz/siteTemplate";
const props = defineProps<{
  template: SiteTemplate;
  reacting: Set<string>;
  manage?: boolean;
}>();
const emit = defineEmits<{
  (
    event: "use" | "detail" | "edit" | "status" | "delete",
    template: SiteTemplate,
  ): void;
  (event: "react", template: SiteTemplate, kind: "like" | "favorite"): void;
}>();
const typeLabel = computed(
  () =>
    ({ company: "企业官网", product: "产品落地页", solution: "解决方案" })[
      props.template.site_type
    ] || "站点模板",
);
const authorName = computed(() =>
  props.template.source === "system"
    ? "系统发布"
    : props.template.author?.nickname || "分享用户",
);
const available = computed(() => props.template.available);
</script>

<style lang="scss" scoped>
.site-template-card {
  min-width: 0;
  overflow: hidden;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 12px;
  background: var(--el-bg-color);
  transition:
    transform 0.2s ease,
    box-shadow 0.2s ease;
}
.site-template-card:hover {
  transform: scale(1.01);
  box-shadow: 0 6px 18px rgba(15, 23, 42, 0.04);
}
.cover-button {
  position: relative;
  display: block;
  width: 100%;
  overflow: hidden;
  padding: 0;
  border: 0;
  background: var(--el-fill-color-light);
  cursor: pointer;
}
.template-cover {
  display: block;
  width: 100%;
  aspect-ratio: 16 / 10;
}
.template-cover :deep(.el-image__inner) {
  transition: transform 0.3s ease;
}
.site-template-card:hover .template-cover :deep(.el-image__inner) {
  transform: scale(1.05);
}
.image-placeholder {
  display: grid;
  height: 100%;
  place-items: center;
  color: var(--el-text-color-secondary);
  font-size: 13px;
}
.source-badge {
  position: absolute;
  top: 12px;
  left: 12px;
  padding: 4px 10px;
  border-radius: 30px;
  line-height: 1.4;
  color: #fff;
  background: rgba(255, 255, 255, 0.45);
  text-shadow: 0 1px 3px rgba(0, 0, 0, 0.35);
  font-size: 12px;
}
.template-body {
  padding: 15px;
}
.template-heading {
  display: flex;
  align-items: center;
  gap: 8px;
}
.type-badge {
  flex-shrink: 0;
  padding: 4px 10px;
  border-radius: 30px;
  background: var(--el-fill-color-light);
  color: var(--el-text-color-regular);
  font-size: 12px;
  line-height: 1.4;
  white-space: nowrap;
}
.title-button {
  min-width: 0;
  flex: 1;
  overflow: hidden;
  padding: 0;
  border: 0;
  background: transparent;
  color: var(--el-text-color-primary);
  font: inherit;
  font-size: 16px;
  font-weight: 650;
  text-align: left;
  text-overflow: ellipsis;
  white-space: nowrap;
  cursor: pointer;
}
.description {
  display: -webkit-box;
  min-height: 42px;
  margin: 10px 0;
  overflow: hidden;
  color: var(--el-text-color-secondary);
  font-size: 13px;
  line-height: 1.6;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
}
.author-row {
  display: flex;
  min-width: 0;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  color: var(--el-text-color-secondary);
  font-size: 12px;
}
.author-info {
  display: flex;
  flex: 1;
  min-width: 0;
  align-items: center;
  gap: 6px;
  .el-avatar,
  .el-tag {
    flex-shrink: 0;
  }
}
.author-name {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.author-row > .el-button {
  flex-shrink: 0;
  margin-left: auto;
}
.card-actions {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  margin-top: 13px;
  padding-top: 10px;
  border-top: 1px solid var(--el-border-color-extra-light);
}
.reactions {
  display: flex;
  gap: 3px;
  .el-button {
    margin-left: 0;
    padding: 6px;
  }
  .el-icon {
    margin-right: 4px;
  }
}
.manage-actions {
  display: flex;
  justify-content: flex-end;
  gap: 6px;
  margin-left: auto;
  .el-button {
    margin-left: 0;
  }
}
button:focus-visible {
  outline: 2px solid var(--el-color-primary);
  outline-offset: -2px;
}
@media (prefers-reduced-motion: reduce) {
  .site-template-card,
  .template-cover :deep(.el-image__inner) {
    transition: none;
  }
  .site-template-card:hover,
  .site-template-card:hover .template-cover :deep(.el-image__inner) {
    transform: none;
  }
}
</style>
