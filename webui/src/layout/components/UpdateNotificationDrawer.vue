<template>
  <el-drawer
    v-model="visible"
    size="min(560px, 100vw)"
    class="update-notification-drawer"
    @open="handleOpen"
    @closed="handleClosed"
  >
    <template #header>
      <div class="drawer-heading">
        <span class="heading-icon"
          ><el-icon><Bell /></el-icon
        ></span>
        <span class="heading-copy"
          ><strong>{{ drawerTitle }}</strong
          ><small>重要消息，及时送达</small></span
        >
      </div>
    </template>
    <div class="notification-shell">
      <div class="notification-toolbar">
        <div class="toolbar-title"
          >全部通知 <span>{{ total }}</span></div
        >
        <el-button
          class="refresh-button"
          :loading="listLoading"
          @click="loadList"
          ><el-icon v-if="!listLoading"><RefreshRight /></el-icon>
          刷新</el-button
        >
      </div>
      <el-alert
        v-if="listError"
        :title="listError"
        type="error"
        :closable="false"
        show-icon
        class="notification-error"
      />
      <div v-loading="listLoading" class="notification-list" aria-live="polite">
        <div v-if="!listLoading && !notifications.length" class="empty-state"
          ><el-empty description="暂无通知，稍后再来看看"
        /></div>
        <button
          v-for="item in notifications"
          :key="item.id"
          type="button"
          class="notification-item"
          :class="[{ unread: !item.read_at }, `kind-${notificationKind(item)}`]"
          :disabled="detailLoading"
          @click="handleDetail(item)"
        >
          <span class="item-icon" aria-hidden="true">
            <f-svg-icon :name="notificationIconName(item)" size="34px" />
          </span>
          <span class="item-main">
            <span class="item-heading"
              ><span class="item-title">{{ item.title }}</span
              ><span
                v-if="!item.read_at"
                class="unread-dot"
                aria-label="未读"
              ></span
              ><span v-if="item.read_at" class="read-label">已读</span></span
            >
            <span class="item-meta"
              ><span class="item-kind">{{ notificationLabel(item) }}</span
              ><span class="item-date"
                >{{ formatTime(item.published_at)
                }}<span v-if="item.published_at"
                  >（{{ dayjs(item.published_at).fromNow() }}）</span
                ></span
              ></span
            >
          </span>
          <span class="item-arrow" aria-hidden="true"
            ><el-icon><ArrowRight /></el-icon
          ></span>
        </button>
      </div>
      <div class="pagination" v-if="total > page.page_size">
        <el-pagination
          v-model:current-page="page.page"
          :page-size="page.page_size"
          :total="total"
          layout="prev, pager, next"
          small
          @current-change="loadList"
        />
      </div>
      <div
        v-if="detailLoading"
        class="detail-loading"
        v-loading="true"
        aria-label="正在加载通知详情"
      ></div>
    </div>
  </el-drawer>
  <el-dialog
    :model-value="!!detail"
    width="min(860px, calc(100vw - 32px))"
    align-center
    append-to-body
    class="notification-detail-dialog"
    :show-close="false"
    @close="detail = null"
  >
    <template #header>
      <div class="detail-dialog-header">
        <span class="detail-dialog-label">通知详情</span>
        <button
          type="button"
          class="close-button"
          aria-label="关闭通知详情"
          @click="detail = null"
          ><el-icon><Close /></el-icon
        ></button>
      </div>
    </template>
    <div v-if="detail" class="detail-page">
      <article
        class="detail-article"
        :class="`kind-${notificationKind(detail)}`"
      >
        <header class="detail-hero">
          <div class="detail-hero-top">
            <span class="detail-hero-icon" aria-hidden="true">
              <f-svg-icon :name="notificationIconName(detail)" size="42px" />
            </span>
            <div class="detail-meta">
              <span class="type-tag">{{ notificationLabel(detail) }}</span>
              <span class="detail-date"
                >{{ formatTime(detail.published_at)
                }}<span v-if="detail.published_at"
                  >（{{ dayjs(detail.published_at).fromNow() }}）</span
                ></span
              >
            </div>
          </div>
          <h1>{{ detail.title }}</h1>
        </header>
        <div class="detail-content">
          <MdPreview
            :model-value="detail.content || ''"
            :sanitize="sanitizeNotificationHtml"
            language="zh-CN"
            preview-theme="default"
            code-theme="github"
            :no-mermaid="true"
            :no-katex="true"
          />
        </div>
      </article>
    </div>
    <template #footer>
      <div class="detail-security"
        ><span class="detail-sender">总站下发</span
        ><span aria-hidden="true">·</span><el-icon><Lock /></el-icon
        ><span>与系统间全链路加密传输</span></div
      >
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import {
  ArrowRight,
  Bell,
  Close,
  Lock,
  RefreshRight,
} from "@element-plus/icons-vue";
import dayjs from "dayjs";
import { MdPreview } from "md-editor-v3";
import "md-editor-v3/lib/style.css";
import {
  getCustomerNotificationDetail,
  queryCustomerNotifications,
  type CustomerNotification,
  type CustomerNotificationDetail,
  type CustomerNotificationPage,
} from "@/api/system/updateNotification";

const visible = defineModel<boolean>({ default: false });
const emit = defineEmits<{ (event: "read" | "open"): void }>();
const drawerTitle = "全站通知";

const page = reactive({ page: 1, page_size: 10 });
const total = ref(0);
const notifications = ref<CustomerNotification[]>([]);
const detail = ref<CustomerNotificationDetail | null>(null);
const listLoading = ref(false);
const detailLoading = ref(false);
const listError = ref("");
let detailRequestId = 0;

const formatTime = computed(
  () => (value: string | null) =>
    value ? dayjs(value).format("YYYY-MM-DD HH:mm") : "—",
);

const notificationLabel = (item: CustomerNotification) => {
  if (item.notification_type === "announcement") return "通知公告";
  if (item.notification_type === "todo") return "待办提醒";
  return `版本更新 · ${item.version || `版本 ${item.version_code}`}`;
};

const notificationKind = (item: CustomerNotification) => item.notification_type;
const notificationIconName = (item: CustomerNotification) => {
  switch (notificationKind(item)) {
    case "announcement":
      return "announcement";
    case "todo":
      return "todo";
    case "version":
      return "upgrade";
    default:
      return "";
  }
};

const isSafeUrl = (value: string, link = false) => {
  const url = value.trim();
  return (
    /^https?:\/\//i.test(url) ||
    (url.startsWith("/") && !url.startsWith("//")) ||
    (link && (/^mailto:/i.test(url) || url.startsWith("#")))
  );
};

const sanitizeNotificationHtml = (html: string): string => {
  const doc = new DOMParser().parseFromString(html, "text/html");
  const allowed = new Set([
    "p",
    "br",
    "hr",
    "h1",
    "h2",
    "h3",
    "h4",
    "h5",
    "h6",
    "strong",
    "b",
    "em",
    "i",
    "del",
    "s",
    "blockquote",
    "ul",
    "ol",
    "li",
    "pre",
    "code",
    "span",
    "div",
    "table",
    "thead",
    "tbody",
    "tr",
    "th",
    "td",
    "a",
    "img",
    "video",
    "source",
  ]);
  const clean = (node: Element) => {
    for (const child of Array.from(node.children)) {
      const tag = child.tagName.toLowerCase();
      if (!allowed.has(tag)) {
        child.remove();
        continue;
      }
      const url = child.getAttribute(tag === "a" ? "href" : "src") || "";
      const alt = child.getAttribute("alt") || "更新内容图片";
      for (const attribute of Array.from(child.attributes))
        child.removeAttribute(attribute.name);
      if (tag === "a" && isSafeUrl(url, true)) {
        child.setAttribute("href", url);
        child.setAttribute("rel", "noopener noreferrer");
        child.setAttribute("target", "_blank");
      }
      if (["img", "video", "source"].includes(tag) && isSafeUrl(url))
        child.setAttribute("src", url);
      if (tag === "img") child.setAttribute("alt", alt);
      if (tag === "video") {
        child.setAttribute("controls", "");
        child.setAttribute("preload", "metadata");
        child.setAttribute("playsinline", "");
      }
      clean(child);
    }
  };
  clean(doc.body);
  return doc.body.innerHTML;
};

const handleOpen = () => {
  page.page = 1;
  detail.value = null;
  emit("open");
  loadList();
};

const handleClosed = () => {
  detailRequestId++;
  detail.value = null;
};

const openNoticeDetail = async (
  item: CustomerNotification,
  fromBanner = false,
) => {
  const requestId = ++detailRequestId;
  detailLoading.value = true;
  try {
    const { data: response } = await getCustomerNotificationDetail(item.id);
    if (requestId !== detailRequestId || (!fromBanner && !visible.value))
      return;
    if (response.code !== 0) throw response;
    detail.value = response.result as CustomerNotificationDetail;
    if (!item.read_at) {
      item.read_at = detail.value.read_at || new Date().toISOString();
      emit("read");
    }
  } catch (error: any) {
    if (requestId === detailRequestId)
      showToastFail(error?.err_msg || "加载通知详情失败");
  } finally {
    if (requestId === detailRequestId) detailLoading.value = false;
  }
};
const handleDetail = (item: CustomerNotification) => openNoticeDetail(item);
defineExpose({
  openNoticeDetail: (item: CustomerNotification) =>
    openNoticeDetail(item, true),
});

async function loadList() {
  listLoading.value = true;
  listError.value = "";
  try {
    const { data: response } = await queryCustomerNotifications({ ...page });
    if (response.code !== 0) throw response;
    const result = response.result as CustomerNotificationPage;
    notifications.value = result?.rows || [];
    total.value = result?.total || 0;
  } catch (error: any) {
    notifications.value = [];
    total.value = 0;
    listError.value = error?.err_msg || "加载通知失败，请重试";
  } finally {
    listLoading.value = false;
  }
}
</script>

<style scoped lang="scss">
:global(.update-notification-drawer .el-drawer__header) {
  margin: 0;
  padding: 18px 24px 12px;
}
:global(.update-notification-drawer .el-drawer__body) {
  padding: 0;
  background: var(--el-bg-color);
}
.drawer-heading {
  display: flex;
  align-items: center;
  gap: 13px;
  min-width: 0;
}
.heading-icon {
  width: 40px;
  height: 40px;
  flex: none;
  display: grid;
  place-items: center;
  color: var(--el-color-primary);
  font-size: 20px;
}
.heading-copy {
  display: flex;
  flex-direction: column;
  gap: 3px;
  color: var(--el-text-color-primary);
  strong {
    font-size: 18px;
    line-height: 1.3;
  }
  small {
    font-size: 12px;
    color: var(--el-text-color-secondary);
  }
}
.notification-shell {
  min-height: 100%;
  position: relative;
  display: flex;
  flex-direction: column;
  padding: 14px 24px 28px;
  box-sizing: border-box;
}
.notification-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 14px;
}
.toolbar-title {
  color: var(--el-text-color-primary);
  font-size: 15px;
  font-weight: 600;
  line-height: 1.4;
  span {
    margin-left: 5px;
    padding: 2px 7px;
    border-radius: 20px;
    background: var(--el-color-primary-light-9);
    color: var(--el-color-primary);
    font-size: 11px;
    vertical-align: 2px;
  }
}
.refresh-button {
  border: 0;
  background: transparent;
  border-radius: 8px;
  color: var(--el-text-color-secondary);
  &:hover,
  &:focus-visible {
    background: transparent;
    color: var(--el-color-primary);
  }
}
.notification-error {
  margin-bottom: 12px;
}
.notification-list {
  min-height: 150px;
  display: flex;
  flex-direction: column;
  .empty-state {
    padding: 22px 0;
  }

  .notification-item {
    width: 100%;
    min-height: 78px;
    display: flex;
    align-items: center;
    gap: 14px;
    padding: 14px 12px;
    text-align: left;
    border: 0;
    border-bottom: 1px solid var(--el-border-color-extra-light);
    background: transparent;
    color: var(--el-text-color-primary);
    cursor: pointer;
    transition: opacity 0.2s ease;

    &.kind-version {
      --tag-color: #fc5a22;
      --tag-bg: #fff2e7;
    }
    &.kind-announcement {
      --tag-color: #fc4956;
      --tag-bg: #fff0f1;
    }
    &.kind-todo {
      --tag-color: #f76e39;
      --tag-bg: #fff2ec;
    }
    &:not(.unread) {
      opacity: 0.72;
    }
    &:last-child {
      border-bottom: 0;
    }
    &.unread:hover:not(:disabled) .item-icon,
    &.unread:focus-visible .item-icon {
      transform: scale(1.08);
    }
    &.unread:hover:not(:disabled) .item-arrow,
    &.unread:focus-visible .item-arrow {
      transform: translateX(3px) scale(1.14);
      color: var(--el-color-primary);
      opacity: 1;
    }
    &:focus-visible {
      outline: 2px solid var(--el-color-primary);
      outline-offset: -2px;
    }
    &:disabled {
      cursor: wait;
    }

    .item-icon {
      width: 38px;
      height: 38px;
      flex: none;
      display: grid;
      place-items: center;
      color: var(--el-color-primary);
      font-size: 21px;
      transition: transform 0.28s cubic-bezier(0.22, 1, 0.36, 1);
    }
    .item-main {
      display: flex;
      flex: 1;
      min-width: 0;
      flex-direction: column;
      gap: 6px;
    }
    .item-heading {
      display: flex;
      align-items: center;
      gap: 8px;
      min-width: 0;
    }
    .item-title {
      min-width: 0;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
      font-size: 14px;
      font-weight: 500;
      line-height: 1.5;
    }
    &.unread .item-title {
      font-weight: 650;
    }
    .unread-dot {
      width: 6px;
      height: 6px;
      flex: none;
      border-radius: 50%;
      background: var(--el-color-primary);
    }
    .read-label {
      flex: none;
      color: var(--el-text-color-secondary);
      font-size: 11px;
    }
    .item-meta {
      display: flex;
      align-items: center;
      flex-wrap: wrap;
      gap: 5px 9px;
      min-width: 0;
      font-size: 12px;
      line-height: 1.4;
    }
    .item-kind {
      max-width: 65%;
      flex: none;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
      padding: 3px 8px;
      border-radius: 5px;
      background: var(--tag-bg);
      color: var(--tag-color);
      font-size: 11px;
      font-weight: 600;
    }
    .item-date {
      color: var(--el-text-color-secondary);
    }
    .item-date {
      min-width: 0;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .item-arrow {
      flex: none;
      color: var(--el-text-color-placeholder);
      font-size: 14px;
      opacity: 0.65;
      transition:
        transform 0.28s cubic-bezier(0.22, 1, 0.36, 1),
        color 0.2s ease,
        opacity 0.2s ease;
    }
  }
}
.pagination {
  display: flex;
  justify-content: center;
  padding: 18px 0 4px;
}
.detail-loading {
  position: absolute;
  inset: 0;
  z-index: 2;
  background: var(--el-bg-color);
  opacity: 0.75;
}
:global(.notification-detail-dialog.el-dialog) {
  min-width: min(760px, calc(100vw - 32px));
  height: 85vh;
  margin: auto;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  border-radius: 18px;
  background: var(--el-bg-color);
  box-shadow: 0 24px 72px rgba(17, 28, 48, 0.18);
}
:global(.notification-detail-dialog .el-dialog__header) {
  flex: none;
  margin: 0;
  padding: 0;
  background: var(--el-bg-color);
}
:global(.notification-detail-dialog .el-dialog__body) {
  flex: 1;
  min-height: 0;
  padding: 0;
  overflow-y: auto;
  background: var(--el-bg-color);
}
:global(.notification-detail-dialog .el-dialog__footer) {
  flex: none;
  padding: 4px 16px 12px;
  background: var(--el-bg-color);
}
.detail-security {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 6px;
  color: var(--el-text-color-secondary);
  font-size: 11px;
  line-height: 1.5;
  .detail-sender {
    color: var(--el-text-color-regular);
    font-weight: 600;
  }
  .el-icon {
    color: var(--el-color-success);
    font-size: 13px;
  }
}
.detail-dialog-header {
  height: 54px;
  padding: 0 16px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}
.detail-dialog-label {
  font-size: 14px;
  font-weight: 600;
  color: var(--el-text-color-regular);
}
.close-button {
  width: 34px;
  height: 34px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border: 0;
  border-radius: 8px;
  background: transparent;
  color: var(--el-text-color-secondary);
  font-size: 18px;
  cursor: pointer;
  &:hover {
    color: var(--el-color-primary);
  }
  &:focus-visible {
    outline: 2px solid var(--el-color-primary);
    outline-offset: 2px;
  }
}
.detail-page {
  min-height: 100%;
  padding: 16px 16px 32px;
  box-sizing: border-box;
  background: var(--el-bg-color);

  .detail-article {
    width: 100%;
    overflow-wrap: anywhere;
    --tag-color: #fc5a22;
    --tag-bg: #fff2e7;

    &.kind-announcement {
      --tag-color: #fc4956;
      --tag-bg: #fff0f1;
    }
    &.kind-todo {
      --tag-color: #f76e39;
      --tag-bg: #fff2ec;
    }

    .detail-hero {
      display: flex;
      flex-direction: column;
      gap: 12px;
      padding-bottom: 20px;
      margin-bottom: 22px;
      border-bottom: 1px solid var(--el-border-color-extra-light);

      .detail-hero-top {
        display: flex;
        align-items: center;
        gap: 12px;
        min-width: 0;
      }
      .detail-hero-icon {
        width: 46px;
        height: 46px;
        flex: none;
        display: grid;
        place-items: center;
        color: var(--el-color-primary);
        font-size: 28px;
      }
      .detail-meta {
        display: flex;
        align-items: center;
        flex-wrap: wrap;
        gap: 8px 12px;
        color: var(--el-text-color-secondary);
        font-size: 12px;

        .type-tag {
          display: inline-flex;
          align-items: center;
          padding: 4px 9px;
          border-radius: 5px;
          background: var(--tag-bg);
          color: var(--tag-color);
          font-size: 11px;
          font-weight: 600;
          line-height: 1.4;
        }
      }
      h1 {
        width: 100%;
        margin: 0;
        color: var(--el-text-color-primary);
        font-size: clamp(23px, 3vw, 28px);
        font-weight: 650;
        line-height: 1.4;
        letter-spacing: -0.02em;
      }
    }
    .detail-content {
      min-width: 0;
      overflow-x: auto;
      color: var(--el-text-color-primary);
      :deep(.md-editor-preview-wrapper) {
        padding: 0;
        background: transparent;
      }
      :deep(.md-editor-preview) {
        font-size: 15px;
        line-height: 1.85;
      }
      :deep(img),
      :deep(video) {
        max-width: 100%;
        height: auto;
      }
    }
  }
}
@media (max-width: 600px) {
  :global(.update-notification-drawer .el-drawer__header) {
    padding: 16px;
  }
  .notification-shell {
    padding: 10px 16px;
    .notification-list .notification-item {
      padding: 10px;
    }
  }
  .detail-page {
    .detail-article .detail-hero {
      .detail-hero-top {
        gap: 10px;
      }
      .detail-hero-icon {
        width: 38px;
        height: 38px;
        svg {
          width: 34px;
          height: 34px;
        }
      }
    }
  }
}
@media (prefers-reduced-motion: reduce) {
  .item-icon,
  .item-arrow {
    transition: none;
  }
  .notification-item.unread:hover:not(:disabled) .item-icon,
  .notification-item.unread:focus-visible .item-icon,
  .notification-item.unread:hover:not(:disabled) .item-arrow,
  .notification-item.unread:focus-visible .item-arrow {
    transform: none;
  }
}
</style>
