<template>
  <div v-loading="loading" class="site-editor">
    <EditorHeader
      :project-name="project?.name"
      :logo-url="project?.logo_image_url"
      :version="revision?.version"
      :saving="saving"
      :building="building"
      @back="goBack"
      @save-project="handleSaveProject"
      @build="handleBuild"
    />

    <PageTabsBar
      v-if="project"
      :pages="pageList"
      :active-page-id="activePageId"
      @select-page="selectPage"
      @add-page="handleAddPage"
      @remove-page="removePage"
      @update-page="updatePage"
    />

    <main v-if="project" class="editor-layout">
      <aside class="editor-left">
        <ProjectSettingsPanel
          :project="project"
          :settings="settings"
          :site-spec="siteSpec"
          :disabled="!isHomePage"
        />
        <SiteStructurePanel
          ref="structurePanelRef"
          :blocks="blockList"
          :selected-id="selectedBlockId"
          @select="handleSelectBlock"
          @move="moveBlock"
          @reorder="reorderBlocks"
          @toggle="toggleBlock"
          @remove="removeBlock"
          @add="handleAddBlock"
        />
        <DynamicStructurePanel
          :modules="dynamicModules"
          :selected-id="selectedDynamicId"
          @add="handleAddDynamicModule"
          @select="handleSelectDynamic"
          @move="moveDynamicModule"
          @remove="removeDynamicModule"
        />
      </aside>

      <section class="editor-main">
        <el-alert
          v-if="templateDynamicHint"
          title="模板包含待配置动态模块，请绑定自己的轮播组或文章分类"
          :description="templateDynamicHint"
          type="info"
          :closable="false"
          show-icon
          style="margin-bottom: 12px"
        />
        <DynamicModuleEditor
          v-if="selectedDynamicModule"
          :module="selectedDynamicModule"
          :blocks="blockList"
          :project-id="project.id"
        />
        <BlockEditorPanel
          v-else
          :block="selectedBlock"
          :initial-media-preview-urls="project?.media_preview_urls"
        />
      </section>

      <aside class="editor-right">
        <section class="publication-panel">
          <div class="publication-head">
            <h3>正式站点</h3>
            <span
              :class="['publication-state', { live: publication?.published }]"
            >
              {{
                publication
                  ? publication.published
                    ? "已发布"
                    : "未发布"
                  : "查询中"
              }}
            </span>
          </div>
          <template
            v-if="publication?.published && publication.publication_url"
          >
            <a
              :href="publication.publication_url"
              target="_blank"
              rel="noopener noreferrer"
              class="publication-url"
            >
              {{ publication.publication_url }}
            </a>
            <div class="publication-actions">
              <span>线上版本 v{{ publication.published_version || "-" }}</span>
              <el-button
                text
                size="small"
                type="primary"
                @click="openPublishedSite"
                >打开站点</el-button
              >
              <el-button
                text
                size="small"
                type="danger"
                :loading="unpublishing"
                :disabled="!!publishingId"
                @click="handleUnpublish"
                >取消发布</el-button
              >
            </div>
          </template>
          <p v-else class="publication-hint"
            >构建完成后，从下方历史记录选择版本发布。</p
          >
        </section>
        <BuildStatusPanel
          :build="build"
          :events="events"
          :polling-error="pollingError"
          :query-loading="buildLoading"
          @clear="handleClearBuild"
          @reconnect="resumePolling"
        />
        <BuildHistoryPanel
          :builds="displayBuildHistory"
          :loading="historyLoading || building || unpublishing"
          :publication="publication"
          :publishing-id="publishingId"
          :retrying-id="retryingId"
          :settling-id="settlingId"
          @refresh="refreshPublicationAndHistory"
          @publish="handlePublish"
          @retry="handleRetry"
          @settle="handleSettle"
        />
      </aside>
    </main>

    <div v-else-if="!loading" class="editor-missing">
      <el-empty description="站点项目不存在或无权访问">
        <el-button type="primary" @click="goProjects"> 返回项目列表 </el-button>
      </el-empty>
    </div>

    <BuildDialog
      v-model="buildDialog.visible"
      :quote="buildDialog.quote"
      :balance="buildDialog.balance"
      :project-name="project?.name"
      :version="revision?.version"
      :building="building"
      @confirm="confirmBuild"
    />
  </div>
</template>

<script setup lang="ts" name="sitebuilderEditor">
import { v4 as uuidv4 } from "uuid";
import { computed, onBeforeUnmount, reactive, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { ElMessageBox } from "element-plus";
import {
  createSiteBuild,
  getSiteBuildQuote,
  getSitePublication,
  publishSiteRevision,
  querySiteBuildHistory,
  unpublishSite,
  type SiteBuildHistoryItem,
  type SitePublication,
  type SiteSpec,
  type SiteBlockType,
  type SiteDynamicModuleType,
  type SiteDynamicData,
} from "@/api/biz/siteBuilder";
import { getTenantUserAccountInfo } from "@/api/tenantAccount";
import { goBack } from "@/utils/route";
import BlockEditorPanel from "./components/BlockEditorPanel.vue";
import BuildHistoryPanel from "./components/BuildHistoryPanel.vue";
import BuildStatusPanel from "./components/BuildStatusPanel.vue";
import EditorHeader from "./components/EditorHeader.vue";
import PageTabsBar from "./components/PageTabsBar.vue";
import ProjectSettingsPanel from "./components/ProjectSettingsPanel.vue";
import BuildDialog, { type SiteBuildQuote } from "./components/BuildDialog.vue";
import SiteStructurePanel from "./components/SiteStructurePanel.vue";
import DynamicStructurePanel from "./components/DynamicStructurePanel.vue";
import DynamicModuleEditor from "./components/DynamicModuleEditor.vue";
import { useSiteDynamicDraft } from "./composables/useSiteDynamicDraft";
import { useSiteBuildPolling } from "./composables/useSiteBuildPolling";
import { useSiteBuildRecovery } from "./composables/useSiteBuildRecovery";
import { sanitizeSiteSpec, useSiteDraft } from "./composables/useSiteDraft";
import { useSiteProject } from "./composables/useSiteProject";
import { createEmptySiteSpec, type EditorSettings } from "./types";

const router = useRouter();
const route = useRoute();

const saving = ref(false);
const building = ref(false);
const buildHistory = ref<SiteBuildHistoryItem[]>([]);
const historyLoading = ref(false);
const publication = ref<SitePublication>();
const publishingId = ref<number>();
const unpublishing = ref(false);
const settings = reactive<EditorSettings>({
  logo_text: "",
  logo_image_key: "",
  favicon_key: "",
  seo_title: "",
  seo_description: "",
  contact_button_text: "联系我们",
});
const projectId = computed(() => Number(route.params.id));
let editorGeneration = 0;
let historyRequest = 0;

const {
  loading,
  project,
  revision,
  loadProject,
  loadRevision,
  loadRevisionList,
  saveProject,
} = useSiteProject();
const {
  siteSpec,
  activePageId,
  selectedBlockId,
  pageList,
  blockList,
  selectedBlock,
  setSiteSpec,
  selectPage,
  addPage,
  removePage,
  updatePage,
  selectBlock,
  moveBlock,
  reorderBlocks,
  toggleBlock,
  removeBlock,
  addBlock,
  validateSiteSpec,
} = useSiteDraft({
  hasDynamicModules: (id) =>
    dynamicDraft.modulesForPage(id).some((module) => module.visible),
  guardAnchorChange: (pageId, blockId) =>
    dynamicDraft.guardAnchorChange(pageId, blockId),
  removeDynamicPage: (id) => dynamicDraft.removeDynamicPage(id),
});
const dynamicDraft: ReturnType<typeof useSiteDynamicDraft> =
  useSiteDynamicDraft(siteSpec, activePageId);
const {
  dynamicModules,
  selectedDynamicId,
  selectedDynamicModule,
  setDynamicData,
  addDynamicModule,
  removeDynamicModule,
  moveDynamicModule,
  validateDynamicData,
  snapshotDynamicData,
} = dynamicDraft;
const templateDynamicHint = computed(() => {
  const raw = project.value?.template_dynamic_data;
  let blueprint: SiteDynamicData | undefined;
  try {
    blueprint = typeof raw === "string" ? JSON.parse(raw) : raw;
  } catch {
    return "模板动态模块蓝图无法读取，请重新加载后配置。";
  }
  const templatePage = blueprint?.pages?.find(
    (page) => page.page_id === activePageId.value,
  );
  if (!templatePage) return "";
  const placementLabels = {
    page_start: "页面开头",
    page_end: "页面末尾",
    before_block: "模块之前",
    after_block: "模块之后",
  };
  const pending = templatePage.modules.filter(
    (module) =>
      !dynamicModules.value.some(
        (current) =>
          current.type === module.type &&
          current.placement.type === module.placement.type &&
          current.placement.block_id === module.placement.block_id &&
          (current.type === "carousel"
            ? current.config.carousel_group_id
            : current.config.category_id),
      ),
  );
  return pending
    .map((module) => {
      const anchor = blockList.value.find(
        (block) => block.id === module.placement.block_id,
      );
      return `${module.type === "carousel" ? "轮播" : "文章列表"}：${anchor ? `「${anchor.title}」` : ""}${placementLabels[module.placement.type] || module.placement.type}`;
    })
    .join("；");
});
const draftError = ref("");

function handleSelectBlock(id: string) {
  selectedDynamicId.value = "";
  selectBlock(id);
}
function handleSelectDynamic(id: string) {
  selectedDynamicId.value = id;
  selectedBlockId.value = "";
}
function handleAddDynamicModule(type: SiteDynamicModuleType) {
  addDynamicModule(type);
  selectedBlockId.value = "";
}
function handleAddBlock(type: SiteBlockType) {
  selectedDynamicId.value = "";
  addBlock(type);
}
const {
  build,
  events,
  buildLoading,
  pollingError,
  resumePolling,
  startPolling,
  restore,
  clear,
} = useSiteBuildPolling(projectId, refreshPublicationAndHistory);
const { retryingId, settlingId, recoveryBusy, handleRetry, handleSettle } =
  useSiteBuildRecovery(projectId, {
    blocked: () =>
      loading.value ||
      historyLoading.value ||
      building.value ||
      buildDialog.visible ||
      !!publishingId.value ||
      unpublishing.value,
    track: startPolling,
    refresh: refreshPublicationAndHistory,
  });
const displayBuildHistory = computed(() => {
  if (!build.value) return buildHistory.value;
  const current = build.value;
  const terminal = ["completed", "failed", "cancelled"].includes(
    current.status,
  );
  const rows = buildHistory.value.map((item) =>
    item.id === current.id
      ? terminal
        ? { ...current, ...item }
        : { ...item, ...current }
      : item,
  );
  return rows.some((item) => item.id === current.id)
    ? rows
    : [current, ...rows];
});

const isHomePage = computed(() => pageList.value[0]?.id === activePageId.value);

const structurePanelRef = ref<InstanceType<typeof SiteStructurePanel>>();

const handleAddPage = () => {
  if (!addPage()) return;
  setTimeout(() => structurePanelRef.value?.openDialog(), 200);
};

const goProjects = () => {
  router.push("/biz/sitebuilder/projects");
};

const parseSettings = (value: unknown): Record<string, any> => {
  if (typeof value === "object" && value) return value as Record<string, any>;

  try {
    return typeof value === "string" ? JSON.parse(value) : {};
  } catch {
    return {};
  }
};

async function loadEditor() {
  const current = ++editorGeneration;
  const id = projectId.value;
  if (!id) return;

  await loadProject(id);
  if (current !== editorGeneration || !project.value || project.value.id !== id)
    return;

  settings.logo_text = project.value.logo_text || project.value.name;
  settings.logo_image_key = project.value.logo_image_key || "";
  settings.favicon_key = project.value.favicon_key || "";
  settings.seo_title = project.value.seo_title || "";
  settings.seo_description = project.value.seo_description || "";
  settings.contact_button_text =
    project.value.contact_button_text || "联系我们";

  const draftData = parseSettings(project.value.draft_data);
  const spec: SiteSpec = draftData.pages?.length
    ? (draftData as SiteSpec)
    : createEmptySiteSpec();
  spec.theme = {
    primary_color:
      project.value.primary_color || spec.theme?.primary_color || "#2563eb",
    style: project.value.visual_style || spec.theme?.style || "商务简约",
  };
  setSiteSpec(spec);
  try {
    setDynamicData(project.value.dynamic_data);
    draftError.value = "";
  } catch (error: any) {
    draftError.value =
      error?.message || "动态数据模块配置读取失败，请刷新后重试";
    showToastFail(draftError.value);
  }
  await refreshPublicationAndHistory();
  if (current === editorGeneration) restoreLastBuild();
}

async function loadBuildHistory() {
  if (!projectId.value || historyLoading.value) return;

  const current = editorGeneration;
  const request = ++historyRequest;
  const id = projectId.value;
  historyLoading.value = true;
  try {
    const { data: response } = await querySiteBuildHistory(id);
    if (current !== editorGeneration || request !== historyRequest) return;
    if (response.code !== 0) throw response;
    buildHistory.value = response.result?.rows || [];
  } catch (error: any) {
    if (current === editorGeneration && request === historyRequest)
      showToastFail(error?.err_msg || "加载构建历史失败");
  } finally {
    if (current === editorGeneration && request === historyRequest)
      historyLoading.value = false;
  }
}

async function refreshPublicationAndHistory() {
  const current = editorGeneration;
  const id = projectId.value;
  if (!id) return;
  try {
    const { data: response } = await getSitePublication(id);
    if (current !== editorGeneration) return;
    if (response.code !== 0) throw response;
    publication.value = response.result;
  } catch (error: any) {
    if (current === editorGeneration)
      showToastFail(error?.err_msg || "加载发布信息失败");
  }
  if (current === editorGeneration) await loadBuildHistory();
}

function openPublishedSite() {
  const url = publication.value?.publication_url;
  if (url) window.open(url, "_blank", "noopener,noreferrer");
}

async function handlePublish(item: SiteBuildHistoryItem) {
  if (
    !projectId.value ||
    !item.revision_id ||
    publishingId.value ||
    unpublishing.value ||
    recoveryBusy.value
  )
    return;
  const current = editorGeneration;
  const targetProjectId = projectId.value;
  const rollback =
    !!publication.value?.published &&
    (item.version || 0) < (publication.value.published_version || 0);
  try {
    await ElMessageBox.confirm(
      `确认将 v${item.version || "-"} ${rollback ? "回滚" : "发布"}到正式站点？访客将立即看到该版本。`,
      rollback ? "确认回滚" : "确认发布",
      { type: "warning", confirmButtonText: "确认", cancelButtonText: "取消" },
    );
  } catch {
    return;
  }

  if (
    current !== editorGeneration ||
    publishingId.value ||
    unpublishing.value ||
    recoveryBusy.value
  )
    return;
  publishingId.value = item.id;
  try {
    const { data: response } = await publishSiteRevision(
      targetProjectId,
      item.revision_id,
    );
    if (current !== editorGeneration) return;
    if (response.code !== 0) throw response;
    publication.value = response.result;
    await Promise.all([loadProject(targetProjectId), loadBuildHistory()]);
    if (current === editorGeneration)
      showToastSuccess(rollback ? "已回滚线上版本" : "站点已发布");
  } catch (error: any) {
    if (current === editorGeneration)
      showToastFail(error?.err_msg || "发布站点失败");
  } finally {
    if (current === editorGeneration) publishingId.value = undefined;
  }
}

async function handleUnpublish() {
  if (
    !projectId.value ||
    unpublishing.value ||
    publishingId.value ||
    recoveryBusy.value
  )
    return;
  const current = editorGeneration;
  const targetProjectId = projectId.value;
  try {
    await ElMessageBox.confirm(
      "取消发布后，访客将无法通过站点域名访问。确认继续？",
      "确认取消发布",
      {
        type: "warning",
        confirmButtonText: "取消发布",
        cancelButtonText: "返回",
      },
    );
  } catch {
    return;
  }

  if (
    current !== editorGeneration ||
    unpublishing.value ||
    publishingId.value ||
    recoveryBusy.value
  )
    return;
  unpublishing.value = true;
  try {
    const { data: response } = await unpublishSite(targetProjectId);
    if (current !== editorGeneration) return;
    if (response.code !== 0) throw response;
    publication.value = response.result;
    await Promise.all([loadProject(targetProjectId), loadBuildHistory()]);
    if (current === editorGeneration) showToastSuccess("已取消发布");
  } catch (error: any) {
    if (current === editorGeneration)
      showToastFail(error?.err_msg || "取消发布失败");
  } finally {
    if (current === editorGeneration) unpublishing.value = false;
  }
}

function restoreLastBuild() {
  const active = buildHistory.value.find(
    (item) =>
      !["completed", "failed", "cancelled"].includes(item.status) ||
      !["free", "consumed", "refunded"].includes(item.billing_status),
  );
  if (active) {
    startPolling(active.id);
    return;
  }
  if (restore() && build.value) startPolling(build.value.id);
}

const handleClearBuild = () => clear();

const handleSaveProject = async () => {
  if (!project.value || saving.value) return;
  const message = draftError.value || validateDynamicData();
  if (message) {
    showToastFail(message);
    return;
  }

  const current = editorGeneration;
  saving.value = true;
  try {
    const cleanSpec = sanitizeSiteSpec(
      JSON.parse(JSON.stringify(siteSpec.value)),
    );
    await saveProject(project.value.id, {
      name: project.value.name,
      site_type: project.value.site_type,
      template_code: project.value.template_code,
      logo_text: settings.logo_text,
      logo_image_key: settings.logo_image_key,
      favicon_key: settings.favicon_key,
      seo_title: settings.seo_title,
      seo_description: settings.seo_description,
      contact_button_text: settings.contact_button_text,
      primary_color: cleanSpec.theme.primary_color,
      visual_style: cleanSpec.theme.style,
      draft_data: { schema_version: 1, pages: cleanSpec.pages },
      dynamic_data: snapshotDynamicData(),
    });
    if (current === editorGeneration) showToastSuccess("网站设置已保存");
  } catch (error: any) {
    if (current === editorGeneration)
      showToastFail(error?.err_msg || "保存网站设置失败");
  } finally {
    if (current === editorGeneration) saving.value = false;
  }
};

let buildSubmitKey = "";
const buildDialog = reactive({
  visible: false,
  quote: undefined as SiteBuildQuote | undefined,
  balance: undefined as number | undefined,
});

const handleBuild = async () => {
  if (
    !project.value ||
    building.value ||
    buildDialog.visible ||
    recoveryBusy.value
  )
    return;

  const validationMessage =
    draftError.value || validateSiteSpec() || validateDynamicData();
  if (validationMessage) {
    showToastFail(validationMessage);
    return;
  }

  const current = editorGeneration;
  const targetProjectId = project.value.id;
  building.value = true;
  try {
    const cleanSpec = sanitizeSiteSpec(
      JSON.parse(JSON.stringify(siteSpec.value)),
    );
    await saveProject(project.value.id, {
      name: project.value.name,
      site_type: project.value.site_type,
      template_code: project.value.template_code,
      logo_text: settings.logo_text,
      logo_image_key: settings.logo_image_key,
      favicon_key: settings.favicon_key,
      seo_title: settings.seo_title,
      seo_description: settings.seo_description,
      contact_button_text: settings.contact_button_text,
      primary_color: cleanSpec.theme.primary_color,
      visual_style: cleanSpec.theme.style,
      draft_data: { schema_version: 1, pages: cleanSpec.pages },
      dynamic_data: snapshotDynamicData(),
    });

    if (current !== editorGeneration) return;
    const [quoteResponse, accountResponse] = await Promise.all([
      getSiteBuildQuote(targetProjectId),
      getTenantUserAccountInfo(),
    ]);
    if (current !== editorGeneration) return;
    if (quoteResponse.data.code !== 0) throw quoteResponse.data;
    buildDialog.quote = quoteResponse.data.result;
    buildDialog.balance =
      parseFloat(accountResponse.data?.result?.balance) || 0;
    buildSubmitKey = uuidv4();
    buildDialog.visible = true;
  } catch (error: any) {
    if (current === editorGeneration)
      showToastFail(error?.err_msg || "获取构建费用失败");
  } finally {
    if (current === editorGeneration) building.value = false;
  }
};

const confirmBuild = async () => {
  if (!project.value || building.value || !buildDialog.visible) return;

  const current = editorGeneration;
  building.value = true;
  try {
    const { data: response } = await createSiteBuild(
      project.value.id,
      { knowledge_base_id: project.value.knowledge_base_id },
      buildSubmitKey || (buildSubmitKey = uuidv4()),
    );
    if (current !== editorGeneration) return;
    if (response.code !== 0) throw response;

    buildDialog.visible = false;
    startPolling(Number(response.result.id));
    showToastSuccess("构建任务已提交，正在等待构建");
  } catch (error: any) {
    if (current === editorGeneration)
      showToastFail(error?.err_msg || "构建失败");
  } finally {
    if (current === editorGeneration) building.value = false;
  }
};

watch(
  projectId,
  () => {
    saving.value = false;
    building.value = false;
    publishingId.value = undefined;
    unpublishing.value = false;
    historyRequest++;
    historyLoading.value = false;
    publication.value = undefined;
    buildHistory.value = [];
    buildDialog.visible = false;
    selectedDynamicId.value = "";
    draftError.value = "";
    loadEditor();
  },
  { immediate: true },
);
onBeforeUnmount(() => {
  editorGeneration++;
  historyRequest++;
});
</script>

<style lang="scss" scoped>
.site-editor {
  display: flex;
  height: 100%;
  flex-direction: column;
  gap: 12px;
  padding: 12px 14px 14px;
  overflow: hidden;

  .editor-layout {
    display: grid;
    flex: 1;
    min-height: 0;
    grid-template-columns: minmax(240px, 0.8fr) minmax(420px, 1.6fr) minmax(
        280px,
        0.9fr
      );
    gap: 12px;
    overflow: hidden;
  }

  .editor-left,
  .editor-right {
    display: grid;
    min-height: 0;
    align-content: start;
    gap: 12px;
    overflow-y: auto;
    padding-right: 2px;
    scrollbar-width: none;
    -ms-overflow-style: none;

    &::-webkit-scrollbar {
      display: none;
    }
  }

  .editor-main {
    display: flex;
    flex-direction: column;
    min-width: 0;
    min-height: 0;

    > .el-alert {
      flex-shrink: 0;
    }
  }

  .editor-missing {
    display: flex;
    flex: 1;
    align-items: center;
    justify-content: center;
  }

  .publication-panel {
    display: grid;
    gap: 9px;
    padding: 16px;
    border-radius: 16px;
    background: var(--el-bg-color);
    box-shadow: 0 1px 2px rgba(15, 23, 42, 0.04);
  }

  .publication-head,
  .publication-actions {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
  }

  .publication-head h3 {
    margin: 0;
    font-size: 14px;
    font-weight: 650;
  }

  .publication-state {
    padding: 2px 8px;
    border-radius: 999px;
    background: var(--el-fill-color);
    color: var(--el-text-color-secondary);
    font-size: 11px;
    white-space: nowrap;

    &.live {
      background: var(--el-color-success-light-9);
      color: var(--el-color-success);
    }
  }

  .publication-url {
    overflow-wrap: anywhere;
    color: var(--el-color-primary);
    font-size: 12px;
    text-decoration: none;
  }

  .publication-actions {
    flex-wrap: wrap;
    justify-content: flex-start;
    color: var(--el-text-color-secondary);
    font-size: 12px;
  }

  .publication-hint {
    margin: 0;
    color: var(--el-text-color-secondary);
    font-size: 12px;
    line-height: 1.5;
  }
}

@media (max-width: 1250px) {
  .site-editor {
    height: auto;
    min-height: 100%;
    overflow: visible;

    .editor-layout {
      grid-template-columns: minmax(240px, 0.8fr) minmax(420px, 1.4fr);
      overflow: visible;
    }

    .editor-left,
    .editor-right {
      overflow: visible;
    }

    .editor-right {
      grid-column: 1 / -1;
      grid-template-columns: 1fr 1fr;
    }
  }
}

@media (max-width: 860px) {
  .site-editor {
    .editor-layout,
    .editor-right {
      grid-template-columns: 1fr;
    }
  }
}

@media (prefers-reduced-motion: reduce) {
  .site-editor * {
    transition-duration: 0.01ms !important;
  }
}
</style>
