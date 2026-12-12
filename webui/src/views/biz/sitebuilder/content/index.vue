<template>
  <div class="site-content" v-loading="projectLoading">
    <header class="content-header">
      <div class="header-copy">
        <el-button
          class="back-button"
          icon="ArrowLeft"
          circle
          aria-label="返回项目"
          @click="goBack"
        />
        <div class="header-title"
          ><h1>{{ project?.name || "站点" }}</h1
          ><span class="header-label">内容管理</span></div
        >
        <el-tabs v-model="activeTab" class="header-tabs" aria-label="内容类型">
          <el-tab-pane label="轮播内容" name="carousel" />
          <el-tab-pane label="新闻 / 文章" name="article" />
        </el-tabs>
      </div>
      <el-button
        icon="Edit"
        @click="router.push(`/admin/biz/sitebuilder/editor/${projectId}`)"
        >进入站点编辑器</el-button
      >
    </header>
    <el-alert
      v-if="projectError"
      :title="projectError"
      type="error"
      :closable="false"
      show-icon
    />
    <section v-if="project" class="content-workspace" aria-label="站点内容管理">
      <SiteContentManager
        v-model="activeTab"
        :key="projectId"
        :project-id="projectId"
        hide-tabs
      />
    </section>
  </div>
</template>

<script setup lang="ts" name="sitebuilderContent">
import { computed, onBeforeUnmount, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { goBack } from "@/utils/route";
import { getSiteProjectDetail, type SiteProject } from "@/api/biz/siteBuilder";
import SiteContentManager from "../editor/components/SiteContentManager.vue";
const router = useRouter();
const route = useRoute();
const projectId = computed(() => Number(route.params.projectId));
const project = ref<SiteProject>();
const activeTab = ref<"carousel" | "article">("carousel");
const projectLoading = ref(false);
const projectError = ref("");
let generation = 0;

async function loadProject() {
  const current = ++generation;
  project.value = undefined;
  projectError.value = "";
  if (!Number.isInteger(projectId.value) || projectId.value <= 0) {
    projectError.value = "项目ID无效";
    projectLoading.value = false;
    return;
  }
  projectLoading.value = true;
  try {
    const { data } = await getSiteProjectDetail(projectId.value);
    if (current !== generation) return;
    if (data.code !== 0) throw data;
    project.value = data.result;
  } catch (error: any) {
    if (current === generation)
      projectError.value = error?.err_msg || "项目不存在或无权访问";
  } finally {
    if (current === generation) projectLoading.value = false;
  }
}
watch(projectId, loadProject, { immediate: true });
onBeforeUnmount(() => {
  generation++;
});
</script>

<style scoped lang="scss">
.site-content {
  display: flex;
  flex-direction: column;
  gap: 14px;
  padding: 16px;
  min-width: 0;
  min-height: 100%;
  box-sizing: border-box;
}
.content-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  padding: 16px 20px;
  gap: 12px;
  border-radius: 14px;
  background: var(--el-bg-color);
  box-shadow: 0 1px 3px rgb(0 0 0 / 3%);
}
h1 {
  margin: 0;
  font-size: 18px;
  font-weight: 650;
  line-height: 1.4;
  color: var(--el-text-color-primary);
}
.header-copy {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 14px;
  min-width: 0;
}
.header-tabs {
  flex-shrink: 0;
  min-width: 0;
}
.header-tabs :deep(.el-tabs__header) {
  margin: 0;
  padding: 0;
  border: 0;
  background: transparent;
}
.header-tabs :deep(.el-tabs__nav-wrap) {
  padding: 0;
}
.header-tabs :deep(.el-tabs__nav-wrap::after),
.header-tabs :deep(.el-tabs__active-bar),
.header-tabs :deep(.el-tabs__content) {
  display: none;
}
.header-tabs :deep(.el-tabs__nav) {
  display: flex;
  gap: 4px;
  padding: 4px;
  border-radius: 9px;
  background: var(--el-fill-color-light);
}
.header-tabs :deep(.el-tabs__item) {
  height: 34px;
  padding: 0 18px !important;
  border-radius: 6px;
  color: var(--el-text-color-regular);
  font-size: 13px;
  transition:
    color 0.18s ease,
    background-color 0.18s ease;
}
.header-tabs :deep(.el-tabs__item:hover) {
  color: var(--el-color-primary);
}
.header-tabs :deep(.el-tabs__item.is-active) {
  color: var(--el-color-primary);
  background: var(--el-bg-color);
  font-weight: 600;
  box-shadow: 0 1px 3px rgb(0 0 0 / 8%);
}
.header-tabs :deep(.el-tabs__item:focus-visible) {
  outline: 2px solid var(--el-color-primary);
  outline-offset: -2px;
}
.header-title {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 12px;
  min-width: 0;
}
.back-button {
  flex-shrink: 0;
  border-color: var(--el-border-color-lighter);
  background: var(--el-fill-color-light);
}
.header-label {
  padding: 4px 10px;
  border-radius: 6px;
  background: var(--el-color-primary-light-9);
  color: var(--el-color-primary);
  font-size: 12px;
  line-height: 1.5;
}
.header-copy h1 {
  overflow-wrap: anywhere;
}
.content-workspace {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-width: 0;
  padding: 20px;
  border-radius: 14px;
  background: var(--el-bg-color);
  box-shadow: 0 1px 3px rgb(0 0 0 / 3%);
}
.content-workspace :deep(.site-content-manager),
.content-workspace :deep(.content-tabs),
.content-workspace :deep(.content-tabs > .el-tabs__content),
.content-workspace :deep(.content-tabs > .el-tabs__content > .el-tab-pane) {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-width: 0;
}
.content-workspace :deep(.content-tabs > .el-tabs__header) {
  flex-shrink: 0;
}
.content-workspace :deep(.content-tabs > .el-tabs__content) {
  overflow: visible;
}
.content-workspace :deep(.content-tabs > .el-tabs__header) {
  margin-bottom: 20px;
  padding-bottom: 16px;
  border-bottom: 1px solid var(--el-border-color-lighter);
}
.content-workspace :deep(.content-layout) {
  flex: 1;
  gap: 20px;
  min-height: 440px;
}
.content-workspace :deep(.content-groups) {
  padding: 16px 12px;
  border: 0;
  background: var(--el-fill-color-lighter);
}
.content-workspace :deep(.content-groups .panel-head) {
  margin: 0 4px 12px;
  padding-bottom: 12px;
  border-color: var(--el-border-color-lighter);
}
.content-workspace :deep(.group-row) {
  margin-bottom: 4px;
}
.content-workspace :deep(.group-row::after) {
  background: var(--el-border-color-lighter);
}
.content-workspace :deep(.group-row.active::before) {
  position: absolute;
  left: 0;
  top: 12px;
  bottom: 12px;
  width: 3px;
  border-radius: 3px;
  background: var(--el-color-primary);
  content: "";
}
.content-workspace :deep(.group-name) {
  padding: 12px;
}
.content-workspace :deep(.content-main) {
  padding: 4px 0 0;
  border: 0;
  border-radius: 0;
  gap: 18px;
}
.content-workspace :deep(.section-toolbar) {
  padding-bottom: 18px;
  gap: 12px;
}
.content-workspace :deep(.section-toolbar h2) {
  font-size: 18px;
  font-weight: 650;
  line-height: 1.5;
}
.content-workspace :deep(.section-toolbar p) {
  margin-top: 5px;
  color: var(--el-text-color-regular);
  line-height: 1.7;
}
.content-workspace :deep(.toolbar-actions) {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}
.content-workspace :deep(.toolbar-actions .el-button) {
  margin-left: 0;
}
.content-workspace :deep(.article-filters) {
  padding: 14px;
  border-radius: 10px;
  background: var(--el-fill-color-lighter);
}
.content-workspace :deep(.article-filters .el-button) {
  margin-left: 0;
}
.content-workspace :deep(.article-table) {
  --el-table-header-bg-color: var(--el-fill-color-lighter);
  --el-table-header-text-color: var(--el-text-color-regular);
  --el-table-border-color: var(--el-border-color-lighter);
}
.content-workspace :deep(.article-table .el-table__cell) {
  padding: 12px 0;
}
.content-workspace :deep(.article-table th.el-table__cell) {
  font-weight: 600;
}
.content-workspace :deep(.article-title) {
  font-size: 14px;
  font-weight: 500;
  line-height: 22px;
}
.content-workspace :deep(.article-summary) {
  margin-top: 5px;
}
.content-workspace :deep(.sort-hint) {
  padding: 10px 14px;
  border-radius: 8px;
  background: var(--el-fill-color-lighter);
  color: var(--el-text-color-regular);
}
.content-workspace :deep(.carousel-card) {
  padding: 20px 0;
  border-color: var(--el-border-color-lighter);
}
.content-workspace :deep(.carousel-card:first-child) {
  padding-top: 4px;
}
.content-workspace :deep(.carousel-copy strong) {
  font-size: 15px;
  color: var(--el-text-color-primary);
}
.content-workspace :deep(.carousel-copy > p) {
  margin: 8px 0;
}
.content-workspace :deep(.item-meta) {
  flex-wrap: wrap;
  gap: 8px;
}
.content-workspace :deep(.content-main > .el-pagination) {
  justify-content: flex-end;
  padding-top: 14px;
  border-top: 1px solid var(--el-border-color-lighter);
}
@media (max-width: 760px) {
  .site-content {
    padding: 12px;
    gap: 12px;
  }
  .content-header {
    padding: 14px;
  }
  .content-workspace {
    padding: 14px;
  }
  .content-workspace :deep(.content-layout) {
    grid-template-columns: minmax(0, 1fr);
    min-height: 0;
    gap: 16px;
  }
  .content-workspace :deep(.content-main > .el-pagination) {
    justify-content: flex-start;
    overflow-x: auto;
  }
}
</style>
