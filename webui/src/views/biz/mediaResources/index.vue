<template>
  <main class="media-resources" :class="{ 'provider-media-list vertical-layout': view !== 'orders' }">
    <div v-if="view === 'orders'" class="page-heading">
      <h1>投稿订单</h1>
    </div>

    <el-alert
      v-if="error"
      :title="error"
      type="error"
      :closable="false"
      show-icon
    />

    <section v-if="view !== 'orders'" class="media-filter-panel">
      <div class="media-type-tabs">
        <span class="media-type-tabs-label">媒体类型</span>
        <div class="media-type-tab-list">
          <button v-for="item in mediaTypeOptions" :key="item.id" type="button" class="media-type-tab"
            :class="{ 'is-active': category === item.id }" @click="changeCategory(item.id)">
            <span class="media-type-dot" :class="`is-${item.key}`"></span>
            {{ item.label }}
          </button>
        </div>
      </div>

      <div class="media-filter-header">
        <div class="media-filter-heading">
          <span class="media-filter-icon">
            <el-icon>
              <HelpFilled />
            </el-icon>
          </span>
          <h3 class="media-filter-title">媒体筛选</h3>
        </div>
        <form class="media-search" @submit.prevent="search">
          <span class="media-search-label">媒体名称</span>
          <el-input v-model="keyword" size="small" placeholder="输入媒体名称后按 Enter 搜索"
            aria-label="媒体名称" clearable @clear="search">
            <template #prefix>
              <el-icon>
                <Search />
              </el-icon>
            </template>
          </el-input>
        </form>
        <form class="media-search media-remarks-search" @submit.prevent="search">
          <span class="media-search-label">备注</span>
          <el-input v-model="remarks" size="small" placeholder="输入备注关键词后按 Enter 搜索" aria-label="备注" clearable
            @clear="search">
            <template #prefix>
              <el-icon>
                <Search />
              </el-icon>
            </template>
          </el-input>
        </form>
        <div class="media-filter-spacer"></div>
        <div class="media-filter-actions">
          <span class="media-list-total">
            <template v-if="loading">正在查询媒体</template>
            <template v-else>共 <strong>{{ total }}</strong> 个媒体</template>
          </span>
          <el-button icon="RefreshRight" link @click="refreshList" style="font-size: 12px;">刷新列表</el-button>
          <el-button icon="Refresh" link @click="resetSearch" style="font-size: 12px;">清空筛选</el-button>
        </div>
      </div>
    </section>

    <template v-if="view !== 'orders'">
      <el-button v-if="retrying && !dialog" type="warning" @click="dialog = true">
        继续确认上次投稿
      </el-button>
      <component
        :is="mediaListComponent"
        :rows="items"
        :category-id="category"
        :loading="loading"
        @submit="selectMedia"
      />
      <el-pagination
        v-if="total > pageSize"
        class="media-pagination"
        :current-page="page"
        :page-size="pageSize"
        :total="total"
        :disabled="loading"
        layout="prev, pager, next"
        @current-change="load"
      />
    </template>

    <el-card v-if="view !== 'media' || orderID" shadow="never">
      <template #header><h2>查询订单</h2></template>
      <el-alert v-if="orderError" :title="orderError" type="error" :closable="false" show-icon />
      <el-form inline @submit.prevent="refreshOrder">
        <el-form-item label="订单编号"
          ><el-input v-model="orderID" clearable :disabled="checking" @input="status = null"
        /></el-form-item>
        <el-form-item
          ><el-button
            native-type="submit"
            :loading="checking"
            :disabled="!orderID.trim()"
            >查询</el-button
          ></el-form-item
        >
      </el-form>
      <div v-if="status" role="status">
        {{ statusNames[status.order.status] || status.order.status }}
        <span v-if="status.channel_status !== undefined">
          · {{ channelStatusNames[status.channel_status] || "待确认" }}</span
        >
        <a
          v-if="publishURL"
          :href="publishURL"
          target="_blank"
          rel="noopener noreferrer"
          >查看出稿</a
        >
      </div>
    </el-card>

    <el-dialog
      v-model="dialog"
      :title="selected?.name || '投稿'"
      width="min(580px, 95vw)"
      :close-on-click-modal="false"
      :close-on-press-escape="!submitting && !quoting"
      :show-close="!submitting && !quoting"
    >
      <el-alert
        v-if="submitError"
        :title="submitError"
        type="error"
        :closable="false"
        show-icon
      />
      <el-form label-position="top">
        <el-form-item v-if="kinds.length" label="投稿类型">
          <el-select
            v-model="kind"
            :disabled="submitting || quoting || retrying"
            @change="offer = null"
          >
            <el-option v-for="option in kinds" :key="option" :value="option" />
          </el-select>
        </el-form-item>
        <el-form-item label="标题"
          ><el-input v-model="title" maxlength="255" :disabled="submitting || quoting || retrying"
        /></el-form-item>
        <el-form-item label="正文"
          ><el-input
            v-model="content"
            type="textarea"
            :rows="7"
            :disabled="submitting || quoting || retrying"
        /></el-form-item>
        <el-form-item label="投稿备注"
          ><el-input v-model="remark" maxlength="1000" :disabled="submitting || quoting || retrying"
        /></el-form-item>
        <p v-if="offer" role="status"
          >报价 ¥{{ money(offer.amount_fen) }}，有效至
          {{ new Date(offer.expires_at).toLocaleTimeString() }}
          <span v-if="!retrying && quoteExpired">（已过期）</span></p>
        >
      </el-form>
      <template #footer>
        <el-button :loading="quoting" :disabled="submitting || quoting || retrying" @click="quote"
          >获取报价</el-button
        >
        <el-button
          type="primary"
          :loading="submitting"
          :disabled="!canSubmit"
          @click="submit"
          >{{ retrying ? "重试确认" : "确认投稿" }}</el-button
        >
      </template>
    </el-dialog>
  </main>
</template>

<script setup lang="ts">
import { HelpFilled, Search } from "@element-plus/icons-vue";
import Request from "@/utils/request";
import NormalMediaList from "@/views/biz/mediaRelease/providerMediaList/components/NormalMediaList.vue";
import WechatMediaList from "@/views/biz/mediaRelease/providerMediaList/components/WechatMediaList.vue";
import WeiboMediaList from "@/views/biz/mediaRelease/providerMediaList/components/WeiboMediaList.vue";
import { computed, onMounted, onUnmounted, ref } from "vue";

const { view = "all" } = defineProps<{ view?: "all" | "media" | "orders" }>();

interface Media {
  media_id: number | string;
  name: string;
  category_id: number;
  remarks: string;
  case_url?: string;
  logo_url?: string;
}
interface Quote {
  id: string;
  amount_fen: number;
  expires_at: string;
}
interface Order {
  id: string;
  amount_fen: number;
  status: string;
}
interface OrderStatus {
  order: Order;
  channel_status?: number;
  publish_url?: string;
}
const endpoint = "/geo/media-release/media-resources";
const mediaTypeOptions = [
  { id: 1, key: "news", label: "网媒", component: NormalMediaList },
  { id: 2, key: "self", label: "自媒体", component: NormalMediaList },
  { id: 3, key: "wechat", label: "公众号", component: WechatMediaList },
  { id: 4, key: "weibo", label: "微博", component: WeiboMediaList },
];
const pageSize = 30;
const category = ref(1);
const mediaListComponent = computed(() =>
  mediaTypeOptions.find((option) => option.id === category.value)?.component ?? NormalMediaList,
);
const channelStatusNames: Record<number, string> = {
  0: "待确认",
  1: "待处理",
  2: "已收稿",
  3: "已出稿",
  4: "退款处理中",
  5: "退款未通过",
  6: "已撤稿",
};
const statusNames: Record<string, string> = {
  submitting: "提交中",
  pending_confirmation: "渠道确认中",
  accepted: "已受理",
  rejected: "投稿未受理，款项已退回",
};
const page = ref(1);
const keyword = ref("");
const remarks = ref("");
const total = ref(0);
let mediaRequestId = 0;
const items = ref<Media[]>([]);
const error = ref("");
const loading = ref(false);
const checking = ref(false);
const orderError = ref("");
const orderID = ref("");
const status = ref<OrderStatus | null>(null);
const dialog = ref(false);
const selected = ref<Media | null>(null);
const kind = ref("");
const title = ref("");
const content = ref("");
const remark = ref("");
const offer = ref<Quote | null>(null);
const quoting = ref(false);
const submitting = ref(false);
const submitError = ref("");
const retrying = ref(false);
const now = ref(Date.now());
const quoteExpired = computed(() =>
  offer.value ? Date.parse(offer.value.expires_at) <= now.value : false,
);
const canSubmit = computed(() =>
  !submitting.value && !quoting.value && offer.value !== null &&
  Boolean(title.value.trim()) && Boolean(content.value.trim()) &&
  (retrying.value || !quoteExpired.value),
);
const kinds = computed(() =>
  selected.value?.category_id === 3
    ? ["头条", "普条"]
    : selected.value?.category_id === 4
      ? ["直发", "任务"]
      : [],
);
const publishURL = computed(() => {
  const value = status.value?.publish_url;
  return value && /^https?:\/\//i.test(value) ? value : "";
});
const money = (fen: number) => (fen / 100).toFixed(2);

function errorMessage(value: unknown) {
  const data = value as { message?: string; msg?: string; err_msg?: string };
  return data?.message || data?.msg || data?.err_msg || "媒体资源请求失败";
}

function safeMediaURL(value?: string) {
  return value && /^https?:\/\//i.test(value) ? value : "";
}

async function load(next = 1) {
  const requestId = ++mediaRequestId;
  loading.value = true;
  error.value = "";
  try {
    const { data } = await Request.GET(endpoint + "/media", {
      page: next,
      q: keyword.value.trim(),
      remarks: remarks.value.trim(),
      category_id: category.value,
    });
    if (requestId !== mediaRequestId) return;
    const rows: Media[] = data.result.items || [];
    items.value = rows.map((row) => ({
      ...row,
      case_url: safeMediaURL(row.case_url),
      logo_url: safeMediaURL(row.logo_url),
    }));
    total.value = data.result.total ?? items.value.length;
    page.value = next;
  } catch (value) {
    if (requestId === mediaRequestId) error.value = errorMessage(value);
  } finally {
    if (requestId === mediaRequestId) loading.value = false;
  }
}

function search() {
  void load(1);
}

function changeCategory(next: number) {
  if (next === category.value) return;
  category.value = next;
  items.value = [];
  total.value = 0;
  search();
}

function resetSearch() {
  keyword.value = "";
  remarks.value = "";
  search();
}

function refreshList() {
  void load(page.value);
}

function selectMedia(media: Media) {
  if (retrying.value) {
    dialog.value = true;
    return;
  }
  selected.value = media;
  kind.value = kinds.value[0] || "";
  title.value = "";
  content.value = "";
  remark.value = "";
  offer.value = null;
  submitError.value = "";
  dialog.value = true;
}

async function quote() {
  if (!selected.value || quoting.value || submitting.value || retrying.value) return;
  quoting.value = true;
  offer.value = null;
  submitError.value = "";
  try {
    const { data } = await Request.POST(endpoint + "/quotes", {
      media_id: String(selected.value.media_id),
      media_type: kind.value,
    });
    now.value = Date.now();
    offer.value = data.result;
  } catch (value) {
    submitError.value = errorMessage(value);
  } finally {
    quoting.value = false;
  }
}

async function submit() {
  now.value = Date.now();
  if (!canSubmit.value || !offer.value) return;
  submitting.value = true;
  submitError.value = "";
  const quoteID = offer.value.id;
  try {
    const { data } = await Request.request({
      url: endpoint + "/orders",
      method: "POST",
      params: {
        quote_id: quoteID,
        title: title.value,
        content: content.value,
        remark: remark.value,
      },
      headers: { "Idempotency-Key": quoteID },
      timeout: 65_000,
    });
    retrying.value = false;
    orderID.value = data.result.id;
    dialog.value = false;
    orderError.value = "";
    status.value = { order: data.result };
    void load(page.value);
    void refreshOrder();
  } catch (value) {
    const failure = value as { http_status?: number; code?: number };
    const apiStatus = failure?.http_status;
    retrying.value = failure?.code !== -1 && (!apiStatus || apiStatus >= 500);
    submitError.value = retrying.value
      ? "暂未确认投稿结果，请重试确认。系统会沿用原请求，避免重复下单。"
      : errorMessage(value);
  } finally {
    submitting.value = false;
  }
}

async function refreshOrder() {
  const id = orderID.value.trim();
  if (checking.value || !id) return;
  checking.value = true;
  if (status.value?.order.id !== id) status.value = null;
  orderError.value = "";
  try {
    const { data } = await Request.GET(
      endpoint + "/orders/" + encodeURIComponent(id),
    );
    if (orderID.value.trim() === id) status.value = data.result;
  } catch (value) {
    if (orderID.value.trim() === id) orderError.value = errorMessage(value);
  } finally {
    checking.value = false;
  }
}

let clock: number | undefined;
onMounted(() => {
  if (view === "orders") {
    orderID.value = sessionStorage.getItem("media-resource-last-order") || "";
    if (orderID.value) void refreshOrder();
  } else {
    void load();
  }
  clock = window.setInterval(() => {
    if (dialog.value && offer.value) now.value = Date.now();
  }, 1000);
});
onUnmounted(() => window.clearInterval(clock));
</script>

<style scoped>
.media-resources {
  display: grid;
  gap: 16px;
  padding: 16px;
}
.page-heading,
.actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}
.page-heading h1 {
  font-size: 22px;
  font-weight: 600;
}
h2 {
  font-size: 16px;
  font-weight: 600;
}
.actions {
  justify-content: flex-end;
  margin-top: 12px;
}
</style>

<style lang="scss" scoped>
.provider-media-list {
  display: flex;
  gap: 10px;
  padding: 0;
  box-sizing: border-box;
  overflow-y: auto;
  overflow-x: hidden;
  -ms-overflow-style: none;
  scrollbar-width: none;

  &::-webkit-scrollbar {
    display: none;
  }

  .media-filter-panel {
    position: relative;
    flex-shrink: 0;
    overflow: hidden;
    border: 0;
    border-top: 1.5px solid #fff;
    border-left: 1.5px solid #fff;
    border-radius: var(--el-border-radius-base);
    background: linear-gradient(135deg, #fffaf3 0%, #fffdf9 28%, #fff 58%);

    &::after {
      position: absolute;
      top: 0;
      left: 0;
      width: 240px;
      height: 100%;
      background-image: radial-gradient(rgb(230 162 82 / 20%) 1px, transparent 1.5px);
      background-position: 9px 9px;
      background-size: 15px 15px;
      content: "";
      pointer-events: none;
      opacity: 0.55;
      mask-image: linear-gradient(135deg, rgb(0 0 0 / 85%), transparent 62%);
      -webkit-mask-image: linear-gradient(135deg, rgb(0 0 0 / 85%), transparent 62%);
    }

    .media-type-tabs {
      position: relative;
      z-index: 1;
      display: flex;
      align-items: stretch;
      min-height: 46px;
      padding: 0 14px;
      border-bottom: 1px solid rgb(230 162 82 / 10%);
      background-color: rgb(255 255 255 / 35%);

      .media-type-tabs-label {
        display: flex;
        align-items: center;
        width: 88px;
        flex-shrink: 0;
        padding: 0 12px;
        color: var(--el-text-color-secondary);
        font-size: 12px;
        font-weight: 500;
      }

      .media-type-tab-list {
        display: flex;
        align-items: stretch;
        min-width: 0;
        flex: 1;
        gap: 4px;
        overflow-x: auto;
      }

      .media-type-tab {
        position: relative;
        display: inline-flex;
        align-items: center;
        min-width: 72px;
        padding: 0 12px;
        border: 0;
        background: transparent;
        color: var(--el-text-color-regular);
        cursor: pointer;
        font-size: 12px;
        white-space: nowrap;
        transition: color 0.18s ease, background-color 0.18s ease;

        &:hover {
          background-color: rgb(255 157 61 / 7%);
          color: #d97706;
        }

        &.is-active {
          background-color: rgb(255 157 61 / 7%);
          color: #d97706;
          font-weight: 600;

          &::after {
            position: absolute;
            right: 12px;
            bottom: 0;
            left: 12px;
            height: 3px;
            border-radius: 3px 3px 0 0;
            background: linear-gradient(90deg, #ffb84d, #d97706);
            content: "";
          }
        }
      }

      .media-type-dot {
        width: 6px;
        height: 6px;
        margin-right: 5px;
        border-radius: 50%;
        background: #ff9d3d;

        &.is-self {
          background: #67c23a;
        }

        &.is-wechat {
          background: #36cfc9;
        }

        &.is-weibo {
          background: #f56c6c;
        }

        &.is-xiaohongshu {
          background: #ff2442;
        }

        &.is-shortVideo {
          background: #8b5cf6;
        }
      }
    }

    .media-filter-header {
      position: relative;
      z-index: 1;
      display: flex;
      align-items: center;
      justify-content: flex-start;
      gap: 12px;
      min-height: 48px;
      padding: 8px 14px;

      .media-filter-heading {
        display: flex;
        align-items: center;
        gap: 8px;

        .media-filter-icon {
          display: inline-flex;
          align-items: center;
          justify-content: center;
          width: 28px;
          height: 28px;
          flex-shrink: 0;
          border-radius: 8px;
          background: linear-gradient(135deg, #ffb84d, #ff9d3d);
          box-shadow: 0 2px 6px rgb(255 157 61 / 22%);
          color: #fff;
          font-size: 15px;
        }

        .media-filter-title {
          margin: 0;
          color: #f0820a;
          font-size: 15px;
          font-weight: 600;
          line-height: 20px;
          white-space: nowrap;
        }
      }

      .media-search {
        display: flex;
        min-width: 0;
        align-items: center;
        gap: 6px;

        .media-search-label {
          flex-shrink: 0;
          color: var(--el-text-color-secondary);
          font-size: 12px;
          white-space: nowrap;
        }

        :deep(.el-input) {
          width: 260px;
        }

        :deep(.el-input__wrapper) {
          background-color: rgb(255 255 255 / 50%);
          box-shadow: 0 0 0 1px rgb(245 158 11 / 18%) inset;
        }

        :deep(.el-input__wrapper.is-focus) {
          box-shadow: 0 0 0 1px #ffb84d inset;
        }
      }

      .media-filter-spacer {
        flex: 1;
      }

      .media-filter-actions {
        display: flex;
        align-items: center;
        gap: 6px;

        .media-list-total {
          margin-right: 10px;
          color: var(--el-text-color-secondary);
          font-size: 12px;
          white-space: nowrap;

          strong {
            padding: 0 2px;
            color: #f0820a;
            font-size: 14px;
          }
        }
      }
    }
  }
}

.media-pagination {
  margin: 0 12px 12px auto;
}

@media (max-width: 820px) {
  .provider-media-list {
    .media-filter-panel {
      .media-filter-header {
        flex-wrap: wrap;

        .media-filter-spacer {
          display: none;
        }

        .media-search {
          order: 3;
          width: 100%;
          max-width: none;

          :deep(.el-input) {
            width: 100%;
          }
        }

        .media-filter-actions {
          width: 100%;
        }
      }
    }
  }
}
</style>
