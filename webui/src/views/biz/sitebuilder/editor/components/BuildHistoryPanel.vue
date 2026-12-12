<template>
  <section class="editor-panel build-history-panel">
    <div class="panel-head">
      <h3>构建历史</h3>
      <el-button
        text
        size="small"
        icon="Refresh"
        :loading="loading"
        :disabled="loading"
        @click="emit('refresh')"
      >
        刷新
      </el-button>
    </div>

    <div v-if="builds.length" class="history-list">
      <div v-for="item in builds" :key="item.id" class="history-item">
        <div class="history-main">
          <div class="history-info">
            <div class="history-title">
              <div class="history-labels">
                <span
                  class="version-badge"
                  :class="{ 'not-generated': !item.version }"
                  >{{ item.version ? `v${item.version}` : "未生成" }}</span
                >
                <span :class="['mini-pill', statusTone(item.status)]">{{
                  statusLabel(item.status)
                }}</span>
                <span
                  v-if="publication?.published_build_id === item.id"
                  class="mini-pill published"
                  >当前已发布</span
                >
              </div>
              <div class="history-time">
                <span
                  v-if="item.billing_status === 'refunded'"
                  class="refund-label"
                  >已退款</span
                >
                <time>{{ formatTime(item.created_at) }}</time>
              </div>
            </div>
            <div class="history-meta">
              <span v-if="(item.recovery_count || 0) > 0"
                >自动恢复 {{ item.recovery_count }} 次</span
              >
              <span v-if="item.resume_from_build_id"
                >续建自 #{{ item.resume_from_build_id }}</span
              >
              <span v-if="needsSettlement(item)">账务待处理</span>
            </div>
            <p v-if="buildProgressLabel(item)" class="recovery-hint">{{
              buildProgressLabel(item)
            }}</p>
            <p
              v-if="item.status === 'failed' && item.resume_expires_at"
              class="recovery-hint"
              >恢复资料保留至
              {{
                dayjs(item.resume_expires_at).format("YYYY-MM-DD HH:mm")
              }}，默认保留 7 天，期间占用云空间。</p
            >
            <p
              v-if="
                item.status === 'failed' &&
                !canRetry(item) &&
                item.resume_block_reason
              "
              class="recovery-hint"
              >{{ item.resume_block_reason }}</p
            >
          </div>
        </div>
        <div class="history-footer">
          <div class="history-summary">
            <span v-if="item.page_count">{{ item.page_count }} 个页面</span>
            <span>{{
              item.deduct_amount > 0 ? `${item.deduct_amount} 算力` : "免费"
            }}</span>
            <span v-if="item.total_pages != null && item.total_pages > 0"
              >已保存 {{ item.saved_pages ?? 0 }}/{{
                item.total_pages
              }}
              页</span
            >
            <span v-else-if="(item.saved_pages || 0) > 0"
              >已保存 {{ item.saved_pages }} 页</span
            >
          </div>
          <div class="history-actions">
            <el-button
              v-if="item.error_message || item.billing_error"
              text
              size="small"
              type="danger"
              @click="errorItem = item"
              >错误详情</el-button
            >
            <el-button
              v-if="canRetry(item)"
              text
              size="small"
              type="primary"
              :loading="retryingId === item.id"
              :disabled="
                loading || !!retryingId || !!settlingId || !!publishingId
              "
              @click="emit('retry', item)"
              >{{
                (item.saved_pages || 0) > 0 ? "续建" : "按原快照重试"
              }}</el-button
            >
            <el-button
              v-if="needsSettlement(item)"
              text
              size="small"
              type="warning"
              :loading="settlingId === item.id"
              :disabled="
                loading || !!retryingId || !!settlingId || !!publishingId
              "
              @click="emit('settle', item)"
              >恢复账务</el-button
            >
            <template v-if="item.status === 'completed'">
              <el-button
                v-if="
                  previewable &&
                  ['free', 'consumed'].includes(item.billing_status)
                "
                text
                size="small"
                type="primary"
                @click="emit('preview', item)"
                >预览</el-button
              >
              <el-button
                v-if="
                  item.revision_id &&
                  publication?.published_revision_id !== item.revision_id &&
                  ['free', 'consumed'].includes(item.billing_status)
                "
                text
                size="small"
                type="primary"
                :loading="publishingId === item.id"
                :disabled="
                  loading || !!publishingId || !!retryingId || !!settlingId
                "
                @click="emit('publish', item)"
              >
                {{
                  publication?.published &&
                  (item.version || 0) < (publication.published_version || 0)
                    ? "回滚"
                    : "发布"
                }}
              </el-button>
              <el-button
                text
                size="small"
                type="primary"
                :loading="downloadingId === item.id"
                @click="handleDownload(item)"
              >
                下载
              </el-button>
            </template>
          </div>
        </div>
      </div>
    </div>
    <el-empty v-else description="暂无构建记录" :image-size="72" />
    <p v-if="builds.some((item) => item.can_resume)" class="recovery-hint"
      >自动重试不另收重试费。失败任务续建会创建新任务，使用原快照并重新预扣原金额；已保存页面仅在兼容时复用。</p
    >
    <el-dialog
      :model-value="!!errorItem"
      title="构建错误详情"
      width="min(860px, 94vw)"
      align-center
      append-to-body
      @update:model-value="
        (value) => {
          if (!value) errorItem = undefined;
        }
      "
    >
      <pre class="error-detail">{{
        errorItem?.error_message || "无构建错误"
      }}</pre>
      <template v-if="errorItem?.billing_error"
        ><h4>账务错误</h4
        ><pre class="error-detail">{{ errorItem.billing_error }}</pre>
      </template>
    </el-dialog>
  </section>
</template>

<script setup lang="ts">
import dayjs from "dayjs";
import { ref } from "vue";
import {
  downloadBuildZip,
  type SiteBuildHistoryItem,
  type SiteBuildStatus,
  type SitePublication,
} from "@/api/biz/siteBuilder";
import { buildProgressLabel, buildStatusViews } from "../types";

defineProps<{
  builds: SiteBuildHistoryItem[];
  loading?: boolean;
  publication?: SitePublication;
  publishingId?: number;
  previewable?: boolean;
  retryingId?: number;
  settlingId?: number;
}>();

const emit = defineEmits<{
  (event: "refresh"): void;
  (event: "publish", item: SiteBuildHistoryItem): void;
  (event: "preview", item: SiteBuildHistoryItem): void;
  (event: "retry", item: SiteBuildHistoryItem): void;
  (event: "settle", item: SiteBuildHistoryItem): void;
}>();
const errorItem = ref<SiteBuildHistoryItem>();
const canRetry = (item: SiteBuildHistoryItem) =>
  item.status === "failed" &&
  item.can_resume === true &&
  ["free", "refunded"].includes(item.billing_status);
const needsSettlement = (item: SiteBuildHistoryItem) =>
  ["settling", "consuming", "refunding"].includes(item.billing_status) ||
  (["completed", "failed", "cancelled"].includes(item.status) &&
    !["free", "consumed", "refunded"].includes(item.billing_status));

const downloadingId = ref<number>();

const formatTime = (value: string) =>
  value ? dayjs(value).format("MM-DD HH:mm") : "-";

const statusLabel = (status: SiteBuildStatus) => buildStatusViews[status].label;

const statusTone = (status: SiteBuildStatus) => buildStatusViews[status].type;

const handleDownload = async (item: SiteBuildHistoryItem) => {
  if (downloadingId.value) return;
  downloadingId.value = item.id;
  try {
    const response = await downloadBuildZip(item.id);
    const url = URL.createObjectURL(
      new Blob([response.data], { type: "application/zip" }),
    );
    const link = document.createElement("a");
    link.href = url;
    link.download = `site-build-${item.id}.zip`;
    link.click();
    URL.revokeObjectURL(url);
  } catch (error: any) {
    showToastFail(error?.err_msg || "下载构建产物失败");
  } finally {
    downloadingId.value = undefined;
  }
};
</script>

<style lang="scss" scoped>
.error-detail {
  max-height: 55vh;
  overflow: auto;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  font-size: 12px;
  line-height: 1.7;
}
.recovery-hint {
  margin: 4px 0;
  color: var(--el-text-color-secondary);
  font-size: 12px;
  line-height: 1.7;
  overflow-wrap: anywhere;
}
.editor-panel {
  border-radius: 16px;
  background: var(--el-bg-color);
  box-shadow: 0 1px 2px rgba(15, 23, 42, 0.04);
}

.build-history-panel {
  padding: 16px;

  .panel-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 12px;

    h3 {
      display: flex;
      align-items: center;
      gap: 7px;
      margin: 0;
      color: var(--el-text-color-primary);
      font-size: 14px;
      font-weight: 650;

      &::before {
        width: 8px;
        height: 8px;
        border-radius: 3px;
        background: var(--el-color-success);
        content: "";
      }
    }
  }

  .history-list {
    display: grid;
    gap: 8px;
  }

  .history-item {
    display: grid;
    min-width: 0;
    gap: 6px;
    padding: 10px 11px;
    border-radius: 10px;
    background: var(--el-fill-color-lighter);
    transition: background-color 0.18s ease;

    &:hover {
      background: var(--el-fill-color-light);
    }
  }

  .history-main {
    display: flex;
    align-items: center;
    gap: 10px;
    min-width: 0;
  }

  .version-badge {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    flex: none;
    min-width: 34px;
    height: 28px;
    padding: 0 8px;
    border-radius: 9px;
    background: var(--el-color-primary-light-9);
    color: var(--el-color-primary);
    font-size: 12px;
    font-weight: 700;
    font-variant-numeric: tabular-nums;

    &.not-generated {
      background: var(--el-color-warning-light-9);
      color: var(--el-color-warning);
    }
  }

  .history-info {
    display: grid;
    flex: 1;
    grid-template-columns: minmax(0, 1fr);
    gap: 3px;
    min-width: 0;
  }

  .history-title {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    min-width: 0;

    time {
      flex: none;
      color: var(--el-text-color-secondary);
      font-size: 12px;
      font-variant-numeric: tabular-nums;
      white-space: nowrap;
    }
  }

  .history-time {
    display: flex;
    flex: none;
    align-items: center;
    gap: 8px;
    white-space: nowrap;
  }

  .refund-label {
    color: var(--el-color-success);
    font-size: 12px;
    font-weight: 600;
  }

  .history-labels {
    display: flex;
    flex: none;
    align-items: center;
    gap: 6px;
  }

  .history-footer {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 6px 12px;
    flex-wrap: wrap;
    min-width: 0;
  }

  .history-summary {
    display: flex;
    flex: 1;
    align-items: center;
    flex-wrap: wrap;
    gap: 4px 8px;
    min-width: 0;
    color: var(--el-text-color-secondary);
    font-size: 12px;
    font-variant-numeric: tabular-nums;

    span {
      white-space: nowrap;
    }
  }

  .mini-pill {
    display: inline-flex;
    align-items: center;
    padding: 1px 8px;
    border-radius: 999px;
    font-size: 11px;
    font-weight: 600;
    line-height: 18px;
    white-space: nowrap;

    &.warning {
      background: var(--el-color-warning-light-9);
      color: var(--el-color-warning);
    }

    &.success {
      background: var(--el-color-success-light-9);
      color: var(--el-color-success);
    }

    &.danger {
      background: var(--el-color-danger-light-9);
      color: var(--el-color-danger);
    }

    &.info {
      background: var(--el-fill-color);
      color: var(--el-text-color-secondary);
    }

    &.published {
      background: var(--el-color-primary-light-9);
      color: var(--el-color-primary);
    }
  }

  .history-meta {
    display: flex;
    align-items: center;
    gap: 10px;
    color: var(--el-text-color-secondary);
    font-size: 12px;
    font-variant-numeric: tabular-nums;
    flex-wrap: wrap;
    white-space: normal;

    .meta-error {
      color: var(--el-color-danger);
      cursor: pointer;
      text-decoration: underline dotted;
    }
  }

  .history-actions {
    display: flex;
    flex: none;
    align-items: center;
    justify-content: flex-end;
    margin-left: auto;
  }
}
</style>
