<template>
  <el-dialog
    v-model="visible"
    title="模板详情"
    width="min(1080px, 94vw)"
    append-to-body
    destroy-on-close
  >
    <div v-loading="loading" class="detail-body">
      <template v-if="item">
        <div class="detail-overview">
          <section class="detail-gallery" aria-label="模板展示图">
            <el-image
              :src="item.cover_url"
              :alt="`${item.name}封面`"
              fit="contain"
              class="detail-cover"
              :preview-src-list="imageUrls"
              preview-teleported
            >
              <template #error
                ><div class="image-placeholder"
                  ><el-icon><Picture /></el-icon><span>封面暂不可用</span></div
                ></template
              >
            </el-image>
            <div v-if="item.screenshots?.length" class="gallery-caption"
              ><span>效果预览</span><small>点击图片查看大图</small></div
            >
            <div v-if="item.screenshots?.length" class="detail-screenshots">
              <el-image
                v-for="(image, index) in item.screenshots"
                :key="image.id"
                :src="image.url"
                :alt="`效果图 ${index + 1}`"
                fit="cover"
                :preview-src-list="imageUrls"
                :initial-index="index + (item.cover_url ? 1 : 0)"
                preview-teleported
              >
                <template #error
                  ><div class="image-placeholder"
                    ><el-icon><Picture /></el-icon></div
                ></template>
              </el-image>
            </div>
          </section>
          <section class="detail-info">
            <div class="detail-badges"
              ><span
                v-if="item.source === 'system'"
                class="detail-badge system-badge"
                >系统模板</span
              ><span class="detail-badge">{{ typeLabel }}</span
              ><span v-if="item.visual_style" class="detail-badge">{{
                item.visual_style
              }}</span></div
            >
            <h2>{{ item.name }}</h2>
            <div class="detail-author"
              ><el-avatar :size="28" :src="item.author?.avatar">{{
                authorName.slice(0, 1)
              }}</el-avatar
              ><span>{{ authorName }}</span
              ><span class="author-caption">{{
                item.source === "system" ? "系统发布" : "分享者"
              }}</span></div
            >
            <div class="detail-metrics"
              ><span
                ><el-icon
                  ><svg
                    viewBox="0 0 24 24"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="1.8"
                    stroke-linecap="round"
                    stroke-linejoin="round"
                    aria-hidden="true"
                  >
                    <path
                      d="M20.8 4.6a5.5 5.5 0 0 0-7.8 0L12 5.7l-1.1-1.1a5.5 5.5 0 0 0-7.8 7.8L12 21l8.8-8.6a5.5 5.5 0 0 0 0-7.8Z"
                    /></svg></el-icon
                >{{ item.like_count || 0 }} 点赞</span
              ><span
                ><el-icon><Star /></el-icon
                >{{ item.favorite_count || 0 }} 收藏</span
              ><span v-if="item.snapshot"
                ><el-icon><DocumentCopy /></el-icon
                >{{ item.snapshot.draft.pages.length }} 个页面</span
              ></div
            >
            <div class="info-section"
              ><h3>模板介绍</h3
              ><p class="description">{{
                item.description || "暂无模板介绍"
              }}</p></div
            >
            <div v-if="item.snapshot?.instructions" class="info-section"
              ><h3>通用创作要求</h3
              ><p class="description">{{ item.snapshot.instructions }}</p></div
            >
            <div class="usage-note"
              ><el-icon><InfoFilled /></el-icon
              ><p
                >复用页面结构与视觉风格，创建独立项目。使用后需选择自己的知识库并进行
                AI 构建，实际效果以构建结果为准。</p
              ></div
            >
          </section>
        </div>
        <section v-if="item.snapshot" class="structure-section">
          <div class="section-heading"
            ><h3>页面结构</h3
            ><span>{{ item.snapshot.draft.pages.length }} 个页面</span></div
          >
          <ul class="page-summary">
            <li
              v-for="(page, index) in item.snapshot.draft.pages"
              :key="page.id"
            >
              <div class="page-heading"
                ><span class="page-number">{{
                  String(index + 1).padStart(2, "0")
                }}</span
                ><strong>{{ page.name }}</strong
                ><span class="page-path">{{ page.path }}</span></div
              >
              <div class="page-blocks"
                ><span v-for="block in page.blocks" :key="block.id">{{
                  block.title || block.type
                }}</span
                ><span v-if="!page.blocks.length">动态内容页面</span></div
              >
            </li>
          </ul>
        </section>
      </template>
      <el-empty v-else-if="!loading" :description="error || '模板不可用'" />
    </div>
    <template #footer
      ><div class="detail-footer"
        ><span v-if="item" class="footer-hint">{{
          item.available ? "使用模板后可继续编辑与 AI 构建" : "该模板暂不可使用"
        }}</span
        ><div class="footer-actions"
          ><el-button
            v-if="item && !admin"
            link
            type="primary"
            icon="MagicStick"
            :disabled="!item.available"
            @click="emit('use', item)"
            >使用模板创建项目</el-button
          ></div
        ></div
      ></template
    >
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { getSiteTemplate, type SiteTemplate } from "@/api/biz/siteTemplate";
const props = defineProps<{
  modelValue: boolean;
  templateId?: number;
  admin?: boolean;
}>();
const emit = defineEmits<{
  (event: "update:modelValue", value: boolean): void;
  (event: "use", item: SiteTemplate): void;
}>();
const visible = computed({
  get: () => props.modelValue,
  set: (value) => emit("update:modelValue", value),
});
const item = ref<SiteTemplate>();
const loading = ref(false);
const error = ref("");
let version = 0;
const typeLabel = computed(
  () =>
    ({ company: "企业官网", product: "产品落地页", solution: "解决方案" })[
      item.value?.site_type || ""
    ] || "站点模板",
);
const authorName = computed(() =>
  item.value?.source === "system"
    ? "系统"
    : item.value?.author?.nickname || "分享用户",
);
const imageUrls = computed(() =>
  item.value
    ? [
        item.value.cover_url,
        ...(item.value.screenshots || []).map((value) => value.url),
      ].filter(Boolean)
    : [],
);
watch([visible, () => props.templateId], async ([show]) => {
  const current = ++version;
  if (!show || !props.templateId) return;
  item.value = undefined;
  error.value = "";
  loading.value = true;
  try {
    const { data: response } = await getSiteTemplate(
      props.templateId,
      props.admin,
    );
    if (current !== version) return;
    if (response.code !== 0) throw response;
    item.value = response.result;
  } catch (err: any) {
    if (current === version) error.value = err?.err_msg || "获取模板详情失败";
  } finally {
    if (current === version) loading.value = false;
  }
});
</script>

<style lang="scss" scoped>
.detail-body {
  min-height: 200px;
}
.detail-overview {
  display: grid;
  grid-template-columns: minmax(0, 1.3fr) minmax(0, 1fr);
  align-items: start;
  gap: 28px;
}
.detail-gallery,
.detail-info {
  min-width: 0;
}
.detail-cover {
  display: block;
  width: 100%;
  aspect-ratio: 16 / 10;
  overflow: hidden;
  border-radius: 12px;
  background: var(--el-fill-color-light);
}
.image-placeholder {
  display: flex;
  width: 100%;
  height: 100%;
  align-items: center;
  justify-content: center;
  flex-direction: column;
  gap: 10px;
  color: var(--el-text-color-secondary);
  font-size: 13px;
  .el-icon {
    font-size: 26px;
  }
}
.gallery-caption {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin: 14px 0 8px;
  color: var(--el-text-color-regular);
  font-size: 12px;
  small {
    color: var(--el-text-color-secondary);
    font-size: 11px;
  }
}
.detail-screenshots {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(72px, 1fr));
  gap: 8px;
  .el-image {
    display: block;
    width: 100%;
    aspect-ratio: 4 / 3;
    border-radius: 8px;
    background: var(--el-fill-color-light);
    cursor: zoom-in;
  }
}
.detail-badges {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.detail-badge {
  padding: 4px 10px;
  border-radius: 30px;
  background: var(--el-fill-color-light);
  color: var(--el-text-color-regular);
  font-size: 12px;
  line-height: 1.4;
}
.system-badge {
  background: var(--el-color-primary-light-9);
  color: var(--el-color-primary);
}
.detail-info h2 {
  margin: 14px 0 16px;
  color: var(--el-text-color-primary);
  font-size: 24px;
  line-height: 1.4;
  overflow-wrap: anywhere;
}
.detail-author {
  display: flex;
  align-items: center;
  gap: 8px;
  color: var(--el-text-color-regular);
  font-size: 13px;
  .el-avatar {
    flex-shrink: 0;
  }
  > span:not(.el-avatar) {
    min-width: 0;
    overflow-wrap: anywhere;
  }
  .author-caption {
    margin-left: auto;
    flex-shrink: 0;
    color: var(--el-text-color-secondary);
    font-size: 12px;
  }
}
.detail-metrics {
  display: flex;
  flex-wrap: wrap;
  gap: 16px;
  margin-top: 14px;
  color: var(--el-text-color-secondary);
  font-size: 12px;
  > span {
    display: inline-flex;
    align-items: center;
    gap: 5px;
  }
  .el-icon {
    font-size: 15px;
  }
}
.info-section {
  margin-top: 22px;
}
h3 {
  margin: 0;
  color: var(--el-text-color-primary);
  font-size: 14px;
  font-weight: 650;
}
.description {
  margin: 8px 0 0;
  color: var(--el-text-color-regular);
  font-size: 13px;
  line-height: 1.8;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}
.usage-note {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  margin-top: 22px;
  padding: 12px;
  border-radius: 10px;
  background: var(--el-fill-color-light);
  color: var(--el-text-color-secondary);
  .el-icon {
    flex-shrink: 0;
    margin-top: 3px;
    font-size: 14px;
  }
  p {
    margin: 0;
    font-size: 12px;
    line-height: 1.7;
  }
}
.structure-section {
  margin-top: 28px;
}
.section-heading {
  display: flex;
  align-items: center;
  gap: 10px;
  > span {
    color: var(--el-text-color-secondary);
    font-size: 12px;
  }
}
.page-summary {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
  margin: 12px 0 0;
  padding: 0;
  list-style: none;
  li {
    min-width: 0;
    padding: 14px;
    border-radius: 10px;
    background: var(--el-fill-color-light);
  }
}
.page-heading {
  display: flex;
  align-items: center;
  gap: 8px;
  strong {
    min-width: 0;
    color: var(--el-text-color-primary);
    font-size: 13px;
    overflow-wrap: anywhere;
  }
}
.page-number {
  flex-shrink: 0;
  color: var(--el-text-color-secondary);
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}
.page-path {
  min-width: 0;
  margin-left: auto;
  overflow: hidden;
  color: var(--el-text-color-secondary);
  font-size: 12px;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.page-blocks {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 10px;
  span {
    padding: 3px 8px;
    border-radius: 6px;
    background: var(--el-bg-color);
    color: var(--el-text-color-regular);
    font-size: 12px;
    overflow-wrap: anywhere;
  }
}
.detail-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
}
.footer-hint {
  color: var(--el-text-color-secondary);
  font-size: 12px;
}
.footer-actions {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  gap: 16px;
  margin-left: auto;
  .el-button {
    margin-left: 0;
  }
}
@media (max-width: 720px) {
  .detail-overview {
    grid-template-columns: minmax(0, 1fr);
    gap: 20px;
  }
  .detail-info h2 {
    font-size: 20px;
  }
  .page-summary {
    grid-template-columns: minmax(0, 1fr);
  }
  .detail-footer {
    flex-wrap: wrap;
    gap: 12px;
  }
}
</style>
