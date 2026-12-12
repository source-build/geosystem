<template>
  <section v-if="module" class="dynamic-editor">
    <div class="panel-head">
      <div
        ><h2>{{
          module.type === "carousel" ? "轮播展示" : "新闻 / 文章列表"
        }}</h2
        ><p>AI 将根据配置生成展示界面、内容请求与交互代码。</p></div
      >
      <el-switch
        v-model="module.visible"
        active-text="显示"
        inactive-text="隐藏"
      />
    </div>
    <el-form label-position="top" @submit.prevent>
      <el-form-item
        :label="module.type === 'carousel' ? '轮播图组' : '文章分类'"
        required
      >
        <div class="source-field">
          <el-select
            v-if="module.type === 'carousel'"
            v-model="module.config.carousel_group_id"
            :loading="loading"
            placeholder="选择本项目轮播图组"
            style="width: 100%"
          >
            <el-option
              v-for="item in groups"
              :key="item.id"
              :label="item.name"
              :value="item.id"
            />
          </el-select>
          <el-select
            v-else
            v-model="module.config.category_id"
            :loading="loading"
            placeholder="选择本项目文章分类"
            style="width: 100%"
          >
            <el-option
              v-for="item in categories"
              :key="item.id"
              :label="item.name"
              :value="item.id"
            />
          </el-select>
          <el-button
            :loading="loading"
            icon="Refresh"
            aria-label="刷新内容选项"
            @click="loadOptions"
          />
        </div>
        <div class="field-hint"
          ><el-button link type="primary" @click="contentManagerVisible = true"
            >管理轮播和文章内容</el-button
          ><span>，关闭管理窗口后自动刷新选项。</span></div
        >
        <el-alert
          v-if="loadError"
          type="error"
          :title="loadError"
          :closable="false"
          show-icon
        />
      </el-form-item>
      <p v-if="module.type === 'carousel'" class="field-hint"
        >展示图组内全部启用的图片或视频，轮播会根据实际内容数量自动适配。旧版本需重新生成或优化页面后，才能展示视频。</p
      >
      <div v-if="module.type === 'article_list'" class="form-grid">
        <el-form-item label="每页文章数"
          ><el-input-number
            v-model="module.config.page_size"
            :min="1"
            :max="50"
        /></el-form-item>
        <el-form-item label="启用分页"
          ><el-switch v-model="module.config.pagination"
        /></el-form-item>
      </div>
      <el-form-item label="模块位置" required>
        <el-select
          :model-value="module.placement.type"
          style="width: 100%"
          @update:model-value="changePlacement"
        >
          <el-option label="页面内容开头" value="page_start" />
          <el-option label="页面内容末尾" value="page_end" />
          <el-option label="指定静态模块之前" value="before_block" />
          <el-option label="指定静态模块之后" value="after_block" />
        </el-select>
      </el-form-item>
      <el-form-item
        v-if="['before_block', 'after_block'].includes(module.placement.type)"
        label="定位静态模块"
        required
      >
        <el-select
          v-model="module.placement.block_id"
          style="width: 100%"
          placeholder="选择可见静态模块"
        >
          <el-option
            v-for="block in blocks.filter((item) => item.visible)"
            :key="block.id"
            :label="block.title || block.type"
            :value="block.id"
          />
        </el-select>
        <p class="field-hint"
          >同一位置的动态数据模块按左侧顺序展示。定位模块删除或隐藏前需调整此配置。</p
        >
      </el-form-item>
      <el-form-item label="AI 设计与交互要求">
        <el-input
          v-model="module.prompt"
          type="textarea"
          :rows="7"
          maxlength="2000"
          show-word-limit
          placeholder="例如：新闻使用三列卡片，显示封面和摘要；分页采用上一页 / 下一页。轮播使用淡入切换，支持手动切换和自动播放。"
        />
      </el-form-item>
    </el-form>
    <el-alert
      title="这里只保存模块配置，不保存文章正文或轮播素材。修改配置需重新构建并发布；修改运营内容无需重新构建。"
      type="info"
      :closable="false"
      show-icon
    />
    <SiteContentManagerDialog
      v-model="contentManagerVisible"
      :project-id="projectId"
      :initial-tab="module.type === 'carousel' ? 'carousel' : 'article'"
      @closed="loadOptions"
    />
  </section>
</template>

<script setup lang="ts">
import { onBeforeUnmount, ref, watch } from "vue";
import type { SiteBlock, SiteDynamicModule } from "@/api/biz/siteBuilder";
import {
  articleCategoryOptions,
  carouselGroupOptions,
  type SiteContentOption,
} from "@/api/biz/siteContent";
import SiteContentManagerDialog from "./SiteContentManagerDialog.vue";
const props = defineProps<{
  module?: SiteDynamicModule;
  blocks: SiteBlock[];
  projectId: number;
}>();
const contentManagerVisible = ref(false);
const groups = ref<SiteContentOption[]>([]);
const categories = ref<SiteContentOption[]>([]);
const loading = ref(false);
const loadError = ref("");
let requestId = 0;

function changePlacement(value: SiteDynamicModule["placement"]["type"]) {
  if (!props.module) return;
  props.module.placement.type = value;
  if (["page_start", "page_end"].includes(value))
    delete props.module.placement.block_id;
}

async function loadOptions() {
  const id = ++requestId;
  const projectId = props.projectId;
  if (!projectId) return;
  loading.value = true;
  loadError.value = "";
  try {
    const [groupResponse, categoryResponse] = await Promise.all([
      carouselGroupOptions(projectId),
      articleCategoryOptions(projectId),
    ]);
    if (id !== requestId || projectId !== props.projectId) return;
    if (groupResponse.data.code !== 0) throw groupResponse.data;
    if (categoryResponse.data.code !== 0) throw categoryResponse.data;
    groups.value = groupResponse.data.result || [];
    categories.value = categoryResponse.data.result || [];
  } catch (error: any) {
    if (id === requestId)
      loadError.value = error?.err_msg || "加载内容选项失败，请重试";
  } finally {
    if (id === requestId) loading.value = false;
  }
}
watch(
  () => props.projectId,
  () => {
    contentManagerVisible.value = false;
    groups.value = [];
    categories.value = [];
    loadOptions();
  },
  { immediate: true },
);
onBeforeUnmount(() => {
  requestId++;
});
</script>

<style scoped lang="scss">
.dynamic-editor {
  flex: 1;
  min-width: 0;
  min-height: 0;
  width: 100%;
  box-sizing: border-box;
  overflow-y: auto;
  padding: 24px;
  border-radius: 16px;
  background: var(--el-bg-color);
}
.panel-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 22px;
}
h2 {
  margin: 0;
  color: var(--el-text-color-primary);
  font-size: 19px;
}
p {
  color: var(--el-text-color-secondary);
  font-size: 12px;
  line-height: 1.6;
}
.source-field {
  display: flex;
  width: 100%;
  gap: 8px;
}
.field-hint {
  width: 100%;
  margin: 7px 0 0;
  color: var(--el-text-color-secondary);
  font-size: 12px;
  line-height: 1.6;
}
.field-hint a {
  color: var(--el-color-primary);
}
.form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
}
@media (max-width: 540px) {
  .dynamic-editor {
    padding: 16px;
  }
  .form-grid {
    grid-template-columns: 1fr;
  }
}
</style>
