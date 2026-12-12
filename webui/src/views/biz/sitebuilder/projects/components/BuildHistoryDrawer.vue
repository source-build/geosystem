<template>
  <el-drawer
    v-model="visible"
    :title="`${project?.name || '站点项目'} · 构建记录`"
    size="min(640px, 100vw)"
    append-to-body
    destroy-on-close
    :show-close="!publishingId && !recoveryBusy"
    :close-on-click-modal="!publishingId && !recoveryBusy"
    :close-on-press-escape="!publishingId && !recoveryBusy"
  >
    <div v-loading="loading" class="build-records">
      <p class="records-hint"
        >包含普通构建与已确认的 AI
        优化版本。下载无需发布；发布或回滚会立即改变线上站点。</p
      >
      <div v-if="loadError" class="records-error" role="alert">
        <el-alert :title="loadError" type="error" :closable="false" show-icon />
        <el-button :loading="loading" @click="loadRecords">重新加载</el-button>
      </div>
      <BuildStatusPanel
        v-if="trackedBuildId"
        :build="build"
        :events="events"
        :polling-error="pollingError"
        :query-loading="buildLoading"
        @clear="clear"
        @reconnect="resumePolling"
      />
      <BuildHistoryPanel
        v-if="!loadError"
        :key="project?.id"
        :builds="displayBuilds"
        :retrying-id="retryingId"
        :settling-id="settlingId"
        @retry="handleRetry"
        @settle="handleSettle"
        :loading="loading || !!publishingId"
        :publication="publication"
        :publishing-id="publishingId"
        @refresh="loadRecords"
        previewable
        @publish="handlePublish"
        @preview="openPreview"
      />
    </div>
  </el-drawer>
  <el-dialog
    v-model="previewVisible"
    title="构建版本预览"
    width="min(1200px, 96vw)"
    append-to-body
    destroy-on-close
  >
    <div class="preview-toolbar">
      <el-select
        :model-value="preview?.page_id"
        placeholder="选择页面"
        :disabled="previewLoading"
        aria-label="预览页面"
        @change="loadPreview"
      >
        <el-option
          v-for="page in previewPages"
          :key="page.id"
          :label="page.name || page.id"
          :value="page.id"
        />
      </el-select>
      <span>隔离运行动态脚本，预览链接不跳转；内容使用当前运营发布快照。</span>
    </div>
    <div v-loading="previewLoading" class="build-preview">
      <SitePreviewFrame
        v-if="preview"
        :document="preview.html"
        :channel="preview.channel"
        :module-ids="preview.module_ids"
        :request-module="requestPreviewModule"
      />
      <el-empty v-else :description="previewError || '正在加载预览'" />
    </div>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from "vue";
import {
  getSiteBuildPreview,
  getSiteBuildPreviewModule,
  type SitePreviewDocument,
} from "@/api/biz/sitePreview";
import SitePreviewFrame from "../../components/SitePreviewFrame.vue";
import { ElMessageBox } from "element-plus";
import {
  getSitePublication,
  publishSiteRevision,
  querySiteBuildHistory,
  type SiteBuildHistoryItem,
  type SiteProject,
  type SitePublication,
} from "@/api/biz/siteBuilder";
import BuildHistoryPanel from "../../editor/components/BuildHistoryPanel.vue";
import BuildStatusPanel from "../../editor/components/BuildStatusPanel.vue";
import { useSiteBuildPolling } from "../../editor/composables/useSiteBuildPolling";
import { useSiteBuildRecovery } from "../../editor/composables/useSiteBuildRecovery";

const visible = defineModel<boolean>({ default: false });
const props = defineProps<{
  project: Pick<SiteProject, "id" | "name"> | null;
}>();
const emit = defineEmits<{ (event: "published", projectId: number): void }>();
const builds = ref<SiteBuildHistoryItem[]>([]);
const publication = ref<SitePublication>();
const loading = ref(false);
const loadError = ref("");
const publishingId = ref<number>();
const trackingProjectId = computed(() =>
  visible.value ? props.project?.id || 0 : 0,
);
const {
  build,
  events,
  buildLoading,
  pollingError,
  trackedBuildId,
  resumePolling,
  startPolling,
  clear,
} = useSiteBuildPolling(trackingProjectId, loadRecords);
const { retryingId, settlingId, recoveryBusy, handleRetry, handleSettle } =
  useSiteBuildRecovery(trackingProjectId, {
    blocked: () => !visible.value || loading.value || !!publishingId.value,
    track: startPolling,
    refresh: loadRecords,
  });
const displayBuilds = computed(() => {
  if (!build.value) return builds.value;
  const current = build.value;
  const terminal = ["completed", "failed", "cancelled"].includes(
    current.status,
  );
  const rows = builds.value.map((item) =>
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
let requestSequence = 0;
const previewVisible = ref(false);
const preview = ref<SitePreviewDocument>();
const previewPages = ref<{ id: string; name: string }[]>([]);
const previewBuildId = ref<number>();
const previewLoading = ref(false);
const previewError = ref("");
const requestPreviewModule = ref<
  (moduleId: string, page: number) => Promise<unknown>
>(async () => {
  throw new Error("预览未加载");
});
let previewSequence = 0;

function resetPreview() {
  previewSequence++;
  preview.value = undefined;
  previewPages.value = [];
  previewBuildId.value = undefined;
  previewLoading.value = false;
}

function openPreview(item: SiteBuildHistoryItem) {
  resetPreview();
  previewBuildId.value = item.id;
  previewVisible.value = true;
  void loadPreview();
}

async function loadPreview(pageId = "") {
  const buildId = previewBuildId.value;
  const projectId = props.project?.id;
  if (!previewVisible.value || !buildId || !projectId) return;
  const sequence = ++previewSequence;
  preview.value = undefined;
  previewLoading.value = true;
  previewError.value = "";
  try {
    const { data } = await getSiteBuildPreview(buildId, pageId);
    if (
      sequence !== previewSequence ||
      !previewVisible.value ||
      props.project?.id !== projectId
    )
      return;
    if (data.code !== 0 || !data.result?.channel) throw data;
    requestPreviewModule.value = async (moduleId, page) => {
      if (
        sequence !== previewSequence ||
        !previewVisible.value ||
        props.project?.id !== projectId
      )
        throw new Error("预览已切换");
      const { data: response } = await getSiteBuildPreviewModule(
        buildId,
        moduleId,
        page,
      );
      if (response.code !== 0 || sequence !== previewSequence)
        throw new Error("读取预览内容失败");
      return response.result;
    };
    previewPages.value = data.result.pages || [];
    preview.value = data.result;
  } catch (error: any) {
    if (sequence === previewSequence)
      previewError.value = error?.err_msg || "加载构建预览失败";
  } finally {
    if (sequence === previewSequence) previewLoading.value = false;
  }
}

watch(
  previewVisible,
  (show) => {
    if (!show) resetPreview();
  },
  { flush: "sync" },
);
onBeforeUnmount(resetPreview);

async function loadRecords() {
  const projectId = props.project?.id;
  if (!visible.value || !projectId || loading.value || publishingId.value)
    return;
  const sequence = ++requestSequence;
  loading.value = true;
  loadError.value = "";
  try {
    const [historyResponse, publicationResponse] = await Promise.all([
      querySiteBuildHistory(projectId),
      getSitePublication(projectId),
    ]);
    if (
      sequence !== requestSequence ||
      !visible.value ||
      props.project?.id !== projectId
    )
      return;
    if (historyResponse.data.code !== 0) throw historyResponse.data;
    if (publicationResponse.data.code !== 0) throw publicationResponse.data;
    builds.value = historyResponse.data.result?.rows || [];
    publication.value = publicationResponse.data.result;
    if (!trackedBuildId.value) {
      const active = builds.value.find(
        (item) =>
          !["completed", "failed", "cancelled"].includes(item.status) ||
          !["free", "consumed", "refunded"].includes(item.billing_status),
      );
      if (active) startPolling(active.id);
    }
  } catch (error: any) {
    if (
      sequence === requestSequence &&
      visible.value &&
      props.project?.id === projectId
    ) {
      loadError.value = error?.err_msg || "加载构建记录失败";
    }
  } finally {
    if (sequence === requestSequence) loading.value = false;
  }
}

async function handlePublish(item: SiteBuildHistoryItem) {
  const projectId = props.project?.id;
  const revisionId = item.revision_id;
  if (
    !visible.value ||
    !projectId ||
    !revisionId ||
    loading.value ||
    publishingId.value ||
    recoveryBusy.value
  )
    return;
  const rollback =
    !!publication.value?.published &&
    (item.version || 0) < (publication.value.published_version || 0);
  publishingId.value = item.id;
  try {
    await ElMessageBox.confirm(
      `确认将 v${item.version || "-"} ${rollback ? "回滚" : "发布"}到正式站点？访客将立即看到该版本。`,
      rollback ? "确认回滚" : "确认发布",
      { type: "warning", confirmButtonText: "确认", cancelButtonText: "取消" },
    );
  } catch {
    publishingId.value = undefined;
    return;
  }
  try {
    if (!visible.value || props.project?.id !== projectId) return;
    const { data: response } = await publishSiteRevision(projectId, revisionId);
    if (response.code !== 0) throw response;
    if (visible.value && props.project?.id === projectId)
      publication.value = response.result;
    emit("published", projectId);
    showToastSuccess(rollback ? "已回滚线上版本" : "站点已发布");
  } catch (error: any) {
    showToastFail(error?.err_msg || "发布站点失败");
  } finally {
    publishingId.value = undefined;
    if (visible.value && props.project?.id === projectId) await loadRecords();
  }
}

watch(
  [visible, () => props.project?.id],
  ([show, projectId]) => {
    requestSequence++;
    previewVisible.value = false;
    resetPreview();
    loading.value = false;
    builds.value = [];
    publication.value = undefined;
    loadError.value = "";
    if (show && projectId) void loadRecords();
  },
  { immediate: true },
);
</script>

<style lang="scss" scoped>
.preview-toolbar {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 12px;
  margin-bottom: 12px;
  .el-select {
    width: 200px;
  }
  span {
    color: var(--el-text-color-secondary);
    font-size: 12px;
  }
}
.build-preview {
  height: min(72vh, 900px);
  min-height: 320px;
  overflow: hidden;
}
.build-records {
  min-height: 180px;

  .records-hint {
    margin: 0 0 16px;
    color: var(--el-text-color-secondary);
    font-size: 12px;
    line-height: 1.7;
  }
  .records-error {
    display: grid;
    justify-items: start;
    gap: 12px;
  }
  :deep(.build-history-panel) {
    padding: 0;
    box-shadow: none;
  }
  :deep(.history-item) {
    flex-wrap: wrap;
  }
  :deep(.history-main) {
    flex: 1 1 240px;
  }
  :deep(.history-meta) {
    flex-wrap: wrap;
    gap: 4px 10px;
    white-space: normal;
  }
  :deep(.history-actions) {
    margin-left: auto;
  }
}
</style>
