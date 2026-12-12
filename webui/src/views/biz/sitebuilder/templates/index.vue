<template>
  <div class="site-templates page-table-layout">
    <section class="templates-panel">
      <div class="templates-tabs-row">
        <el-tabs v-model="scope" @tab-change="loadTemplates(true)"
          ><el-tab-pane label="全部模板" name="all" /><el-tab-pane
            label="系统模板"
            name="system" /><el-tab-pane
            label="用户分享"
            name="user" /><el-tab-pane
            label="我的分享"
            name="mine" /><el-tab-pane
            label="我的收藏"
            name="favorites" /><el-tab-pane
            v-if="permission.isSuperAdmin"
            label="系统管理"
            name="manage"
        /></el-tabs>
        <div class="header-actions"
          ><el-button type="primary" icon="Share" @click="openShare">{{
            scope === "manage" ? "发布系统模板" : "分享模版"
          }}</el-button></div
        >
      </div>
      <section class="template-toolbar">
        <el-input
          v-model="query.name"
          clearable
          placeholder="搜索模板名称"
          aria-label="搜索模板名称"
          @keyup.enter="loadTemplates(true)"
          @clear="loadTemplates(true)"
          ><template #prefix
            ><el-icon><Search /></el-icon></template
        ></el-input>
        <el-select
          v-model="query.site_type"
          placeholder="全部站点类型"
          aria-label="站点类型"
          @change="loadTemplates(true)"
          ><el-option label="全部站点类型" value="" /><el-option
            label="企业官网"
            value="company" /><el-option
            label="产品落地页"
            value="product" /><el-option label="解决方案" value="solution"
        /></el-select>
        <el-button icon="Search" @click="loadTemplates(true)">搜索</el-button
        ><el-button icon="Refresh" :loading="loading" @click="loadTemplates()"
          >刷新</el-button
        >
        <el-button
          v-if="scope === 'manage'"
          :loading="importing"
          @click="importDefaults"
          >导入内置模板</el-button
        >
        <span class="result-count">共 {{ total }} 个模板</span>
      </section>
      <main v-loading="loading" :aria-busy="loading" class="templates-content">
        <el-empty v-if="loadError" :description="loadError"
          ><el-button @click="loadTemplates()">重新加载</el-button></el-empty
        >
        <section v-else-if="templateList.length" class="template-grid"
          ><TemplateCard
            v-for="item in templateList"
            :key="item.id"
            :template="item"
            :reacting="reacting"
            :manage="scope === 'manage'"
            @use="useTemplate"
            @detail="showDetail"
            @react="reactToTemplate"
            @edit="editTemplate"
            @status="changeStatus"
            @delete="removeTemplate"
        /></section>
        <el-empty v-else-if="!loading" description="暂无符合条件的模板"
          ><el-button v-if="scope === 'mine'" type="primary" @click="openShare"
            >分享第一个模板</el-button
          ></el-empty
        >
      </main>
      <el-pagination
        v-if="total"
        v-model:current-page="query.page"
        :page-size="query.page_size"
        :total="total"
        layout="prev, pager, next"
        class="template-pagination"
        @current-change="loadTemplates()"
      />
    </section>
    <TemplateDetailDialog
      v-model="detailVisible"
      :template-id="detailId"
      :admin="scope === 'manage'"
      @use="useTemplate"
    />
    <TemplateEditDialog
      v-model="editVisible"
      :item="editItem"
      :admin="scope === 'manage'"
      @saved="loadTemplates()"
    />
    <CreateProjectDialog
      v-model="createVisible"
      :template="selectedTemplate"
      @created="(id) => router.push(`/biz/sitebuilder/editor/${id}`)"
    />
  </div>
</template>

<script setup lang="ts" name="sitebuilderTemplates">
import { ref } from "vue";
import { useRouter } from "vue-router";
import { ElMessageBox } from "element-plus";
import { usePermissionStore } from "@/store/permission";
import {
  deleteSiteTemplate,
  getSiteTemplate,
  importDefaultSiteTemplates,
  setSiteTemplateStatus,
  type SiteTemplate,
} from "@/api/biz/siteTemplate";
import CreateProjectDialog from "../projects/components/CreateProjectDialog.vue";
import TemplateCard from "./components/TemplateCard.vue";
import TemplateDetailDialog from "./components/TemplateDetailDialog.vue";
import TemplateEditDialog from "./components/TemplateEditDialog.vue";
import { useSiteTemplates } from "./composables/useSiteTemplates";
const router = useRouter();
const permission = usePermissionStore();
const {
  scope,
  query,
  templateList,
  total,
  loading,
  loadError,
  reacting,
  loadTemplates,
  reactToTemplate,
} = useSiteTemplates();
const detailVisible = ref(false);
const detailId = ref<number>();
const editVisible = ref(false);
const editItem = ref<SiteTemplate>();
const createVisible = ref(false);
const selectedTemplate = ref<SiteTemplate>();
const importing = ref(false);
const operating = new Set<number>();
function showDetail(item: SiteTemplate) {
  detailId.value = item.id;
  detailVisible.value = true;
}
function useTemplate(item: SiteTemplate) {
  selectedTemplate.value = item;
  detailVisible.value = false;
  createVisible.value = true;
}
function openShare() {
  editItem.value = undefined;
  editVisible.value = true;
}

async function editTemplate(item: SiteTemplate) {
  if (operating.has(item.id)) return;
  operating.add(item.id);
  try {
    const { data: response } = await getSiteTemplate(
      item.id,
      scope.value === "manage",
    );
    if (response.code !== 0) throw response;
    editItem.value = response.result;
    editVisible.value = true;
  } catch (error: any) {
    showToastFail(error?.err_msg || "读取模板失败");
  } finally {
    operating.delete(item.id);
  }
}
async function changeStatus(item: SiteTemplate) {
  if (operating.has(item.id)) return;
  const status = item.status === "published" ? "offline" : "published";
  try {
    await ElMessageBox.confirm(
      status === "offline"
        ? "下架后其他用户无法继续使用此模板，已创建项目不受影响。是否下架？"
        : "上架后模板及展示图将面向全平台公开，是否继续？",
      status === "offline" ? "下架模板" : "上架模板",
      { type: "warning", confirmButtonText: "确认", cancelButtonText: "取消" },
    );
  } catch {
    return;
  }
  operating.add(item.id);
  try {
    const { data: response } = await setSiteTemplateStatus(
      item.id,
      status,
      item.version,
      scope.value === "manage",
    );
    if (response.code !== 0) throw response;
    showToastSuccess(status === "offline" ? "模板已下架" : "模板已上架");
    await loadTemplates();
  } catch (error: any) {
    showToastFail(error?.err_msg || "操作失败，请刷新后重试");
  } finally {
    operating.delete(item.id);
  }
}
async function removeTemplate(item: SiteTemplate) {
  if (operating.has(item.id)) return;
  try {
    await ElMessageBox.confirm(
      `删除「${item.name}」后将不可使用，展示图只解除关联，云空间文件由你自行管理，已创建项目不受影响。是否继续？`,
      "删除模板",
      {
        type: "warning",
        confirmButtonText: "确认删除",
        cancelButtonText: "取消",
      },
    );
  } catch {
    return;
  }
  operating.add(item.id);
  try {
    const { data: response } = await deleteSiteTemplate(
      item.id,
      scope.value === "manage",
    );
    if (response.code !== 0) throw response;
    showToastSuccess("模板已删除");
    if (templateList.value.length === 1 && query.page > 1) query.page--;
    await loadTemplates();
  } catch (error: any) {
    showToastFail(error?.err_msg || "删除模板失败");
  } finally {
    operating.delete(item.id);
  }
}
async function importDefaults() {
  if (importing.value) return;
  importing.value = true;
  try {
    const { data: response } = await importDefaultSiteTemplates();
    if (response.code !== 0) throw response;
    showToastSuccess("内置模板草稿已导入，请补充封面后上架");
    await loadTemplates(true);
  } catch (error: any) {
    showToastFail(error?.err_msg || "导入模板失败");
  } finally {
    importing.value = false;
  }
}
</script>

<style lang="scss" scoped>
.site-templates {
  display: flex;
  flex-direction: column;
  box-sizing: border-box;
  min-width: 0;
  min-height: 100%;
  padding: 14px 16px 20px;
}

.templates-tabs-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20px;
  border-bottom: 1px solid var(--el-border-color-light);

  > .el-tabs {
    flex: 1;
    min-width: 0;
  }
}

.header-actions {
  display: flex;
  flex-shrink: 0;
  flex-wrap: wrap;
  gap: 8px;
  .el-button {
    margin-left: 0;
  }
}

.templates-panel {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-width: 0;
  padding: 4px 16px 16px;
  border-radius: 16px;
  background: var(--el-bg-color);
  box-shadow: 0 1px 3px rgba(15, 23, 42, 0.04);

  :deep(.el-tabs__header) {
    margin-bottom: 0;
  }
  :deep(.el-tabs__item) {
    height: 52px;
  }
  :deep(.el-tabs__nav-wrap::after) {
    display: none;
  }
}

.template-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  margin: 20px 0;
  padding: 14px 16px;
  border-radius: 8px;
  background: var(--el-fill-color-light);

  .el-input {
    width: 240px;
    max-width: 100%;
  }
  .el-select {
    width: 170px;
    max-width: 100%;
  }
  .el-button {
    margin-left: 0;
  }
}

.result-count {
  margin-left: auto;
  color: var(--el-text-color-regular);
  font-size: 12px;
  white-space: nowrap;
}

.templates-content {
  flex: 1;
  min-height: 300px;
}
.template-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(min(280px, 100%), 1fr));
  gap: 18px;
}
.template-pagination {
  flex: 0 0 auto;
  justify-content: flex-end;
  margin-top: 8px;
  padding-top: 8px;
  border-top: 1px solid var(--el-border-color-lighter);
}

@media (max-width: 680px) {
  .site-templates {
    padding: 10px 12px 16px;
  }
  .templates-tabs-row {
    flex-wrap: wrap;
    gap: 8px;
    padding-bottom: 8px;

    > .el-tabs {
      flex-basis: 100%;
    }
    .header-actions {
      margin-left: auto;
    }
  }
  .templates-panel {
    padding: 0 12px 12px;
  }
  .template-toolbar {
    padding: 12px;
  }
  .template-toolbar .el-input {
    width: 100%;
  }
  .template-toolbar .el-select {
    flex: 1;
    min-width: 140px;
  }
  .result-count {
    margin-left: 0;
  }
  .template-pagination {
    justify-content: center;
    overflow-x: auto;
  }
}
</style>
