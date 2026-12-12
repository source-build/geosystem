<template>
  <div class="manuscript-orders vertical-layout page-table-layout">
    <section class="release-filter-panel">
      <el-form :inline="true" size="small" @submit.prevent="handleSearch">
        <el-form-item label="订单号">
          <el-input v-model="queryParams.order_no" placeholder="请输入完整订单号" clearable style="width: 210px"
            @clear="handleSearch" @keyup.enter="handleSearch" />
        </el-form-item>
        <el-form-item label="稿件/媒体">
          <el-input v-model="queryParams.keyword" placeholder="搜索稿件标题或媒体名称" clearable style="width: 220px"
            @clear="handleSearch" @keyup.enter="handleSearch" />
        </el-form-item>
        <el-form-item label="投稿方式">
          <el-select v-model="queryParams.submission_mode" placeholder="全部" clearable style="width: 120px"
            @change="handleSearch">
            <el-option label="原创文章" :value="1" />
            <el-option label="转载链接" :value="2" />
          </el-select>
        </el-form-item>
        <el-form-item label="订单状态">
          <el-select v-model="queryParams.status" placeholder="全部" clearable style="width: 140px"
            @change="handleSearch">
            <el-option v-for="item in orderStatusOptions" :key="item.value" :label="item.label" :value="item.value" />
          </el-select>
        </el-form-item>
        <el-form-item label="下单时间">
          <el-date-picker v-model="dateRange" type="daterange" range-separator="至" start-placeholder="开始日期"
            end-placeholder="结束日期" value-format="YYYY-MM-DD" style="width: 240px" @change="handleSearch" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" icon="Search" native-type="submit">搜索</el-button>
          <el-button icon="Refresh" @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>
    </section>

    <div class="main">
      <div class="content">
        <div class="container-head justify-between mb-[10px]">
          <div class="container-head-column">
            <h5 class="container-label !mb-0">全部投稿</h5>
            <div class="order-type-tabs">
              <button
                v-for="tab in orderTypeTabs"
                :key="tab.label"
                type="button"
                class="order-type-tab"
                :class="{ [`is-type-${tab.value ?? 'all'}`]: true, 'is-active': selectedMediaType === tab.value }"
                @click="handleMediaTypeChange(tab.value)"
              >
                {{ tab.label }}
              </button>
            </div>
            <span class="release-total">共 {{ dataListTotal }} 条记录</span>
          </div>
          <el-button icon="RefreshRight" circle size="small" title="刷新列表" @click="queryListData()" />
        </div>

        <el-table v-loading="loading" :data="dataList" row-key="id" size="small" class="release-order-table">
          <el-table-column label="稿件与订单" min-width="300">
            <template #default="{ row }">
              <div class="manuscript-cell">
                <button type="button" class="manuscript-cell-title" :title="row.article_title" @click="openDetail(row)">
                  {{ row.article_title || "未命名稿件" }}
                </button>
                <div class="manuscript-cell-meta">
                  <span class="submission-mode" :class="`is-mode-${row.submission_mode}`">
                    {{ submissionModeLabel(row.submission_mode) }}
                  </span>
                  <span class="order-number">订单 {{ row.order_no || "-" }}</span>
                  <a v-if="row.submission_mode === 2 && row.reprint_url" :href="row.reprint_url" target="_blank"
                    rel="noopener noreferrer">
                    查看原文<el-icon>
                      <TopRight />
                    </el-icon>
                  </a>
                </div>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="投稿媒体" min-width="175">
            <template #default="{ row }">
              <div class="media-cell">
                <span class="media-cell-mark">{{ getMediaInitial(row.provider_media_name) }}</span>
                <div class="media-cell-info">
                  <a
                    v-if="row.media_url"
                    :href="row.media_url"
                    target="_blank"
                    rel="noopener noreferrer"
                    class="media-cell-name-link"
                    :title="row.provider_media_name || '未知媒体'"
                  >
                    <strong>{{ row.provider_media_name || "未知媒体" }}</strong>
                    <el-icon><TopRight /></el-icon>
                  </a>
                  <strong v-else :title="row.provider_media_name">{{ row.provider_media_name || "未知媒体" }}</strong>
                  <span
                    v-if="Number(row.provider_media_type) === 6 && shortVideoPlatformLabel(row)"
                    class="media-subtype is-platform"
                  >
                    <img v-if="shortVideoPlatformIcon(row)" :src="shortVideoPlatformIcon(row)" :alt="shortVideoPlatformLabel(row)" />
                    {{ shortVideoPlatformLabel(row) }}
                  </span>
                  <span
                    v-else-if="row.provider_media_subtype && Number(row.provider_media_type) !== 3"
                    :class="['media-subtype', Number(row.provider_media_type) === 5 ? (isVideoSubtype(row) ? 'is-video' : 'is-image') : '']"
                  >
                    <el-icon v-if="Number(row.provider_media_type) === 5">
                      <VideoPlay v-if="isVideoSubtype(row)" />
                      <Picture v-else />
                    </el-icon>
                    {{ row.provider_media_subtype }}
                  </span>
                </div>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="媒体类型" width="112" align="center">
            <template #default="{ row }">
              <div class="media-type-cell">
                <span class="media-type-label" :class="`is-type-${row.provider_media_type}`">
                  {{ mediaTypeLabel(row.provider_media_type) }}
                </span>
                <span
                  v-if="Number(row.provider_media_type) === 3 && wechatPlacementLabel(row)"
                  class="wechat-placement-label"
                  :class="{ 'is-secondary': wechatPlacementLabel(row) === '普条' }"
                >
                  {{ wechatPlacementLabel(row) }}
                </span>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="投稿费用" width="120">
            <template #default="{ row }">
              <div class="cost-cell">
                <strong><em>{{ formatNumber(row.power) }}</em> 算力</strong>
                <span v-if="Number(row.refund_power) > 0" class="cost-refund">已退 {{ formatNumber(row.refund_power) }}
                  算力</span>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="订单进度" width="130">
            <template #default="{ row }">
              <span class="order-status" :class="orderStatusMeta(row.status).className">
                <i></i>{{ orderStatusMeta(row.status).label }}
              </span>
            </template>
          </el-table-column>
          <el-table-column label="三方状态" width="120">
            <template #default="{ row }">
              <span
                v-if="Number(row.provider_status) !== 0"
                class="provider-status"
                :class="providerStatusMeta(row.provider_status).className"
              >
                <span>{{ providerStatusMeta(row.provider_status).label }}</span>
              </span>
            </template>
          </el-table-column>
          <el-table-column label="时间相关" width="170" align="center">
            <template #default="{ row }">
              <div class="time-cell">
                <span><i>下单</i>{{ formatDateTime(row.created_at) }}</span>
                <span v-if="row.published_at || row.provider_published_at" class="is-published-time">
                  <i>出稿</i>{{ formatDateTime(row.published_at || row.provider_published_at) }}
                </span>
                <span v-else><i>更新</i>{{ formatDateTime(row.updated_at) }}</span>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="195" fixed="right" align="center">
            <template #default="{ row }">
              <div class="row-actions">
                <el-link v-if="row.publish_url" :href="row.publish_url" target="_blank" type="success"
                  underline="never">
                  <el-icon>
                    <Link />
                  </el-icon>出稿
                </el-link>
                <span v-else class="result-pending">{{ resultText(row) }}</span>
                <el-button type="primary" link icon="View" @click="openDetail(row)">详情</el-button>
                <el-dropdown
                  v-if="row.actions?.length"
                  trigger="click"
                  :disabled="actionBusy"
                  @command="(action: MediaResourceOrderAction) => selectOrderAction(action, row.id)"
                >
                  <el-button type="primary" link>
                    更多<el-icon class="row-actions-more-icon"><ArrowDown /></el-icon>
                  </el-button>
                  <template #dropdown>
                    <el-dropdown-menu>
                      <el-dropdown-item v-if="row.actions.includes('withdraw')" command="withdraw">退单</el-dropdown-item>
                      <el-dropdown-item v-if="row.actions.includes('urge')" command="urge">催稿</el-dropdown-item>
                      <el-dropdown-item v-if="row.actions.includes('refund')" command="refund">申请退款</el-dropdown-item>
                    </el-dropdown-menu>
                  </template>
                </el-dropdown>
              </div>
            </template>
          </el-table-column>
          <template #empty>
            <el-empty description="暂无符合条件的投稿记录" :image-size="72" />
          </template>
        </el-table>

        <div class="footer-pagination-container">
          <el-pagination v-model:current-page="queryParams.page" v-model:page-size="queryParams.page_size" size="small"
            :page-sizes="[10, 20, 30, 50]" layout="total, sizes, prev, pager, next, jumper" :total="dataListTotal"
            @size-change="queryListData()" @current-change="queryListData()" />
        </div>
      </div>
    </div>

    <SubmissionOrderDetailDialog
      v-model="detailDialogShow"
      :detail="detailData"
      :loading="detailLoading"
      />

    <OrderReasonDialog
      v-model="actionDialogShow"
      :title="orderActionLabels[selectedAction]"
      notice="请填写操作原因。渠道确认后，订单状态和退款结果会自动更新。"
      :suggestions="selectedAction === 'withdraw' ? ['错误链接', '内容填写错误', '内容需要调整', '重复投稿'] : ['超时未出稿', '出稿内容有误', '链接无法访问']"
      placeholder="填写原因或选择快捷原因"
      @confirm="submitOrderAction"
    />
  </div>
</template>

<script setup lang="ts" name="ManuscriptOrders">
import { ElMessageBox } from "element-plus";
import {
  applyMediaResourceOrderAction,
  type MediaResourceOrderAction,
  queryCemaMarketingCategoryList,
  queryCemaMarketingSubmissionOrderDetail,
  queryCemaMarketingSubmissionOrderList,

} from "@/api/biz/providerMediaResources";
import { showToastFail, showToastOk } from "@/components/f-toast";
import bus from "@/utils/bus";
import OrderReasonDialog from "./components/OrderReasonDialog.vue";
import SubmissionOrderDetailDialog from "./components/SubmissionOrderDetailDialog.vue";
import {
  formatDateTime,
  formatNumber,
  mediaTypeLabel,
  orderStatusMeta,

  submissionModeLabel,
  type SubmissionOrderDetail,
} from "./components/detailShared";

type DateRange = [string, string] | [] | null;

interface QueryParams {
  page: number;
  page_size: number;
  order_no: string;
  keyword: string;
  submission_mode: number | undefined;
  status: number | undefined;
  provider_media_type: number | undefined;
}

const orderStatusOptions = [
  { label: "待提交", value: 1 },
  { label: "处理中", value: 2 },
  { label: "已出稿", value: 3 },
  { label: "退款处理中", value: 4 },
  { label: "异常待处理", value: 5 },
  { label: "已完成", value: 6 },
  { label: "已退款", value: 7 },
  { label: "已关闭", value: 8 },
];

const orderTypeTabs = [
  { value: undefined, label: "全部" },
  { value: 1, label: "网媒" },
  { value: 2, label: "自媒体" },
  { value: 3, label: "公众号" },
  { value: 4, label: "微博" },
  { value: 5, label: "小红书" },
  { value: 6, label: "短视频" },
] as Array<{ value: number | undefined; label: string }>;

const loading = ref(false);
const dataList = ref<any[]>([]);
const dataListTotal = ref(0);
const dateRange = ref<DateRange>([]);
const selectedMediaType = ref<number | undefined>(undefined);
const queryParams = reactive<QueryParams>({
  page: 1,
  page_size: 20,
  order_no: "",
  keyword: "",
  submission_mode: undefined,
  status: undefined,
  provider_media_type: undefined,
});

const detailDialogShow = ref(false);
const detailLoading = ref(false);
const detailData = ref<SubmissionOrderDetail | null>(null);
let detailRequestId = 0;

const actionDialogShow = ref(false);
const actionBusy = ref(false);
const selectedAction = ref<MediaResourceOrderAction>("withdraw");
const selectedOrderID = ref<string | number>("");
const orderActionLabels: Record<MediaResourceOrderAction, string> = {
  withdraw: "退单申请",
  urge: "催稿",
  refund: "申请退款",
};

const submitOrderAction = async (reason = "") => {
  if (actionBusy.value) return;
  actionBusy.value = true;
  actionDialogShow.value = false;
  try {
    const { data: response } = await applyMediaResourceOrderAction(selectedOrderID.value, selectedAction.value, reason);
    const row = response?.result;
    if (selectedAction.value === "withdraw" && row?.id) {
      dataList.value = dataList.value.map((item) => item.id === row.id ? row : item);
      if (detailData.value?.id === row.id) detailData.value = { ...detailData.value, ...row };
    }
    if (selectedAction.value === "withdraw") {
      showToastOk(Number(row?.status) === 8 ? "退单成功" : "退单结果待渠道确认");
    } else {
      showToastOk(selectedAction.value === "urge" ? "催稿成功" : "申请已提交，等待渠道确认");
    }
  } catch (error: any) {
    showToastFail(error?.err_msg || error?.message || "订单操作失败，请稍后重试");
  } finally {
    actionBusy.value = false;
    await queryListData();
  }
};

const selectOrderAction = async (action: MediaResourceOrderAction, id: string | number) => {
  selectedAction.value = action;
  selectedOrderID.value = id;
  if (action !== "urge") {
    actionDialogShow.value = true;
    return;
  }
  try {
    await ElMessageBox.confirm("确认向渠道催稿吗？每笔订单最多催稿两次，间隔至少四小时。", "催稿确认");
  } catch {
    return;
  }
  await submitOrderAction();
};

const getMediaInitial = (name?: string) => (name || "媒").trim().slice(0, 1);

const wechatPlacementLabel = (row: any) => {
  let providerSnapshot: Record<string, any> = {};
  if (typeof row.provider_media_snapshot === "string") {
    try {
      providerSnapshot = JSON.parse(row.provider_media_snapshot);
    } catch {
      providerSnapshot = {};
    }
  } else if (row.provider_media_snapshot && typeof row.provider_media_snapshot === "object") {
    providerSnapshot = row.provider_media_snapshot;
  }

  const placement = [
    row.provider_media_subtype,
    row.media_types,
    row.submission_media_types,
    row.wechat_media_types,
    row.media_position,
    providerSnapshot.media_types,
  ].find((item) => ["头条", "普条"].includes(String(item).trim()));
  return placement ? String(placement).trim() : "";
};

const resultText = (row: any) => {
  if (row.status === 7) return "已退款";
  if (row.status === 8) return "已关闭";
  if (row.status === 5) return "异常待处理";
  return "暂未出稿";
};

const isVideoSubtype = (row: any) => /视频/.test(String(row.provider_media_subtype || ""));

const providerStatusMeta = (status?: number) => {
  const statusMap: Record<number, { label: string; className: string }> = {
    0: { label: "未知", className: "is-unknown" },
    1: { label: "未处理", className: "is-waiting" },
    2: { label: "已收稿", className: "is-processing" },
    3: { label: "已出稿", className: "is-published" },
    4: { label: "申请退款", className: "is-refunding" },
    5: { label: "拒绝退款", className: "is-exception" },
    6: { label: "撤稿", className: "is-closed" },
  };
  return statusMap[Number(status)] || statusMap[0];
};

const handleSearch = () => {
  queryParams.page = 1;
  queryListData();
};

const handleMediaTypeChange = (value: number | undefined) => {
  if (selectedMediaType.value === value) return;
  selectedMediaType.value = value;
  queryParams.provider_media_type = value;
  queryParams.page = 1;
  queryListData();
};

const handleReset = () => {
  Object.assign(queryParams, {
    page: 1,
    page_size: 20,
    order_no: "",
    keyword: "",
    submission_mode: undefined,
    status: undefined,
    provider_media_type: undefined,
  });
  selectedMediaType.value = undefined;
  dateRange.value = [];
  queryListData();
};

let listRequestId = 0;
let orderRefreshTimer: ReturnType<typeof setInterval> | undefined;

async function queryListData(background: boolean = false) {
  const silent = background === true;
  if (silent && loading.value) return;
  const requestId = ++listRequestId;
  if (!silent) loading.value = true;
  try {
    const params: any = { ...queryParams };

    if (Array.isArray(dateRange.value) && dateRange.value.length === 2) {
      params.start_time = dateRange.value[0];
      params.end_time = dateRange.value[1];
    }
    Object.keys(params).forEach((key) => {
      if (params[key] === undefined || params[key] === "") delete params[key];
    });
    const { data: response } = await queryCemaMarketingSubmissionOrderList(params);
    if (requestId !== listRequestId) return;
    const result = response?.result || {};
    dataList.value = Array.isArray(result.rows) ? result.rows : [];
    dataListTotal.value = Number(result.total) || 0;
  } catch (error: any) {
    if (silent || requestId !== listRequestId) return;
    dataList.value = [];
    dataListTotal.value = 0;
    showToastFail(error?.err_msg || "获取投稿记录失败");
  } finally {
    if (requestId === listRequestId) loading.value = false;
  }
}

async function openDetail(row: any) {
  detailDialogShow.value = true;
  detailData.value = null;
  detailLoading.value = true;
  const requestId = ++detailRequestId;
  try {
    const { data: response } = await queryCemaMarketingSubmissionOrderDetail(row.id);
    if (requestId !== detailRequestId) return;
    detailData.value = response?.result || null;
    const updated = detailData.value;
    if (updated) {
      const { article_content, reprint_url, remark, images, ...order } = updated;
      dataList.value = dataList.value.map((item) => item.id === row.id ? order : item);
    }
  } catch (error: any) {
    if (requestId !== detailRequestId) return;
    showToastFail(error?.err_msg || "获取订单详情失败");
  } finally {
    if (requestId === detailRequestId) detailLoading.value = false;
  }
}

watch(detailDialogShow, (visible) => {
  if (!visible) {
    detailRequestId += 1;
    detailData.value = null;
    detailLoading.value = false;
  }
});

const refreshOrdersFromSubmission = () => {
  queryParams.page = 1;
  queryListData();
};

const shortVideoChannelNames = ref<Record<string, string>>({});
const SHORT_VIDEO_PLATFORM_ICONS: Array<{ names: string[]; icon: string }> = [
  { names: ["抖音"], icon: "images/douyin.svg" },
  { names: ["视频号", "微信视频号"], icon: "images/shipinghao.svg" },
  { names: ["快手"], icon: "images/kuaishou.svg" },
  { names: ["好看视频"], icon: "images/haokanship.svg" },
  { names: ["搜狐视频"], icon: "images/souhuship.svg" },
  { names: ["腾讯视频"], icon: "images/tenxunship.svg" },
  { names: ["西瓜视频"], icon: "images/xiguaship.svg" },
  { names: ["爱奇艺"], icon: "images/aqiyi.webp" },
  { names: ["优酷"], icon: "images/youku.svg" },
];

const shortVideoPlatformLabel = (row: any) => {
  const direct = String(row.provider_media_channel ?? "").trim();
  if (!direct) return "";
  if (/^\d+$/.test(direct)) return shortVideoChannelNames.value[direct] || "";
  return direct;
};

const shortVideoPlatformIcon = (row: any) => {
  const name = shortVideoPlatformLabel(row);
  const hit = SHORT_VIDEO_PLATFORM_ICONS.find((item) => item.names.includes(name));
  return hit ? `${import.meta.env.BASE_URL}${hit.icon}` : "";
};

async function loadShortVideoChannelNames() {
  try {
    const { data: response } = await queryCemaMarketingCategoryList({ level: 294 });
    let result = response?.result;
    if (typeof result === "string") {
      try { result = JSON.parse(result); } catch { result = {}; }
    }
    const rows = Array.isArray(result) ? result : Array.isArray(result?.data) ? result.data : Array.isArray(result?.rows) ? result.rows : [];
    shortVideoChannelNames.value = rows.reduce((names: Record<string, string>, item: any) => {
      const id = item?.id ?? item?.ID ?? item?.Id;
      const name = item?.name ?? item?.Name ?? item?.title ?? item?.Title;
      if (id !== undefined && id !== null && name) names[String(id)] = String(name);
      return names;
    }, {});
  } catch {

  }
}

onMounted(() => {
  queryListData();
  loadShortVideoChannelNames();
  bus.on("refresh-submission-orders", refreshOrdersFromSubmission);
  orderRefreshTimer = setInterval(() => {
    if (document.visibilityState === "visible") void queryListData(true);
  }, 60_000);
});

onUnmounted(() => {
  clearInterval(orderRefreshTimer);
  listRequestId++;
  bus.off("refresh-submission-orders", refreshOrdersFromSubmission);
});
</script>

<style lang="scss" scoped>
.manuscript-orders {

  .release-filter-panel {
    padding: 12px 16px 2px;
    margin-bottom: 10px;
    border-radius: 8px;
    background: #fff;

    :deep(.el-form-item) {
      margin-right: 14px;
      margin-bottom: 10px;
    }
  }

  .container-head-column {
    display: flex;
    align-items: center;
    gap: 12px;

    .release-total {
      color: var(--el-text-color-secondary);
      font-size: 12px;
    }
  }

  .order-type-tabs {
    display: flex;
    align-items: center;
    gap: 4px;
    padding: 3px;
    border-radius: 8px;
    background: var(--el-fill-color-light);

    .order-type-tab {
      padding: 4px 12px;
      border: 0;
      border-radius: 6px;
      background: transparent;
      color: var(--el-text-color-regular);
      cursor: pointer;
      font-size: 12px;
      line-height: 18px;
      transition: background-color 0.18s ease, color 0.18s ease;

      &:hover {
        color: var(--el-color-primary);
      }

      &.is-active {
        background: var(--el-bg-color);
        box-shadow: 0 1px 2px rgb(0 0 0 / 8%);
        color: var(--el-color-primary);
        font-weight: 600;
      }

      &.is-type-1.is-active {
        color: #d97706;
      }

      &.is-type-2.is-active {
        color: #4cad2e;
      }

      &.is-type-3.is-active {
        color: #0f9f8e;
      }

      &.is-type-4.is-active {
        color: #e66b78;
      }

      &.is-type-5.is-active {
        color: #e8505b;
      }

      &.is-type-6.is-active {
        color: #6279dc;
      }
    }
  }

  :deep(.release-order-table) {
    .el-table__header th {
      height: 42px;
      background: var(--el-fill-color-light);
      color: var(--el-text-color-secondary);
      font-weight: 500;
    }

    .el-table__row {
      height: 72px;

      td {
        padding: 10px 0;
      }

      &:hover>td.el-table__cell {
        background: var(--el-fill-color-light);
      }
    }
  }

  .manuscript-cell {
    min-width: 0;

    .manuscript-cell-title {
      display: block;
      max-width: 100%;
      padding: 0;
      border: 0;
      background: transparent;
      color: var(--el-text-color-primary);
      cursor: pointer;
      font-size: 13px;
      font-weight: 600;
      line-height: 1.45;
      overflow-wrap: anywhere;
      text-align: left;
      white-space: normal;
      transition: color 0.2s;

      &:hover {
        color: var(--el-color-primary);
      }
    }

    .manuscript-cell-meta {
      display: flex;
      align-items: center;
      gap: 9px;
      min-width: 0;
      margin-top: 7px;

      .order-number {
        overflow: hidden;
        color: var(--el-text-color-secondary);
        font-size: 11px;
        text-overflow: ellipsis;
        white-space: nowrap;
      }

      a {
        display: inline-flex;
        flex-shrink: 0;
        align-items: center;
        gap: 2px;
        color: var(--el-color-warning);
        font-size: 11px;
        text-decoration: none;

        &:hover {
          color: var(--el-color-warning);
        }
      }
    }
  }

  .submission-mode {
    flex-shrink: 0;
    padding: 3px 8px;
    border-radius: 4px;
    font-size: 11px;
    line-height: 1.2;

    &.is-mode-1 {
      background: var(--el-color-success-light-9);
      color: var(--el-color-success);
    }

    &.is-mode-2 {
      background: var(--el-color-warning-light-9);
      color: var(--el-color-warning);
    }
  }

  .media-cell {
    display: flex;
    align-items: center;
    gap: 6px;
    min-width: 0;

    .media-cell-mark {
      display: flex;
      flex-shrink: 0;
      align-items: center;
      justify-content: center;
      width: 32px;
      height: 32px;
      border-radius: 6px;
      background: var(--el-color-primary-light-9);
      color: var(--el-color-primary);
      font-size: 14px;
      font-weight: 600;
    }

    .media-cell-info {
      min-width: 0;
      display: flex;
      flex-direction: column;
      line-height: 1.2;

      strong,
      span {
        display: flex;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
      }

      strong {
        color: var(--el-text-color-primary);
        font-size: 12px;
        font-weight: 600;
      }

      .media-cell-name-link {
        display: flex;
        align-items: center;
        gap: 3px;
        min-width: 0;
        color: var(--el-color-primary);
        text-decoration: none;

        strong {
          color: inherit;
        }

        :deep(.el-icon) {
          flex-shrink: 0;
          font-size: 12px;
        }

        &:hover {
          color: var(--el-color-primary-light-3);
        }
      }

      span {
        margin-top: 3px;
        color: var(--el-text-color-secondary);
        font-size: 11px;
      }

      /* 小红书图文/视频笔记标签：带图标 + 品牌色装饰 */
      .media-subtype {
        &.is-image,
        &.is-video,
        &.is-platform {
          display: inline-flex;
          align-items: center;
          gap: 3px;
          width: fit-content;
          max-width: 100%;
          padding: 1px 7px;
          border-radius: 4px;
          font-size: 10.5px;
          line-height: 16px;
        }

        .el-icon {
          flex-shrink: 0;
          font-size: 11px;
        }

        &.is-image {
          background: #fff0f2;
          color: #e6455a;
        }

        &.is-video {
          background: #fff5e8;
          color: #d97706;
        }

        /* 短视频平台：品牌 logo + 名称，无底色 */
        &.is-platform {
          display: inline-flex;
          align-items: center;
          gap: 4px;
          width: fit-content;
          max-width: 100%;
          padding: 0;
          color: var(--el-text-color-secondary);

          img {
            flex-shrink: 0;
            width: 13px;
            height: 13px;
            object-fit: contain;
          }
        }
      }
    }
  }

  .media-type-cell {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 4px;

    .media-type-label {
      display: inline-flex;
      align-items: center;
      justify-content: center;
      min-width: 48px;
      padding: 3px 8px;
      border-radius: 999px;
      background: var(--el-color-info);
      color: #fff;
      font-size: 11px;
      font-weight: 500;
      line-height: 16px;
      white-space: nowrap;

      &.is-type-1 {
        background: #d97706;
      }

      &.is-type-2 {
        background: #4cad2e;
      }

      &.is-type-3 {
        background: #0f9f8e;
      }

      &.is-type-4 {
        background: #e66b78;
      }

      &.is-type-5 {
        background: #e8505b;
      }

      &.is-type-6 {
        background: #6279dc;
      }
    }

    .wechat-placement-label {
      padding: 1px 6px;
      border-radius: 3px;
      background: var(--el-color-primary-light-9);
      color: var(--el-color-primary);
      font-size: 10px;
      line-height: 15px;

      &.is-secondary {
        background: var(--el-color-warning-light-9);
        color: var(--el-color-warning-dark-2);
      }
    }
  }

  .cost-cell {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    line-height: 1.25;

    strong {
      color: var(--el-text-color-regular);
      font-size: 11px;
      font-weight: 500;

      em {
        color: var(--el-color-warning);
        font-size: 15px;
        font-style: normal;
        font-weight: 700;
      }
    }

    >span {
      margin-top: 5px;
      color: var(--el-text-color-secondary);
      font-size: 11px;

      &.cost-refund {
        color: var(--el-color-success);
      }
    }
  }

  .time-cell {
    display: flex;
    flex-direction: column;

    span {
      display: flex;
      align-items: center;
      color: var(--el-text-color-regular);
      font-size: 11px;
      white-space: nowrap;
      line-height: 1.8;

      i {
        min-width: 28px;
        margin-right: 6px;
        color: var(--el-text-color-secondary);
        font-style: normal;
      }

      &.is-published-time {
        color: var(--el-color-success);

        i {
          color: var(--el-color-success);
        }
      }
    }
  }

  .row-actions {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 12px;

    :deep(.el-link),
    :deep(.el-button) {
      margin: 0;
      font-size: 12px;
    }

    :deep(.el-link) {
      gap: 3px;
    }

    .row-actions-more-icon {
      margin-left: 2px;
      font-size: 11px;
    }
  }

  .order-status {
    display: inline-flex;
    align-items: center;
    gap: 7px;
    color: var(--el-text-color-regular);
    font-size: 12px;
    white-space: nowrap;

    i {
      width: 6px;
      height: 6px;
      border-radius: 50%;
      background: currentColor;
    }

    &.is-waiting,
    &.is-refunding {
      color: var(--el-color-warning);
    }

    &.is-processing {
      color: var(--el-color-primary);

      i {
        animation: order-status-breathing 1.6s ease-in-out infinite;
      }
    }

    &.is-published,
    &.is-completed {
      color: var(--el-color-success);
    }

    &.is-exception {
      color: var(--el-color-danger);
    }

    &.is-refunded,
    &.is-closed {
      color: var(--el-color-info);
    }

    &.is-large {
      font-size: 12px;
    }
  }

  .provider-status {
    display: inline-flex;
    overflow: hidden;
    align-items: stretch;
    border-radius: 4px;
    background: var(--el-fill-color-light);
    color: var(--el-text-color-secondary);
    font-size: 11px;
    line-height: 20px;
    white-space: nowrap;

    >span {
      padding: 0 8px;
      font-weight: 500;
    }

    &.is-waiting,
    &.is-refunding {
      background: var(--el-color-warning-light-9);
      color: var(--el-color-warning-dark-2);
    }

    &.is-processing {
      background: var(--el-color-primary-light-9);
      color: var(--el-color-primary-dark-2);
    }

    &.is-published {
      background: var(--el-color-success-light-9);
      color: var(--el-color-success-dark-2);
    }

    &.is-exception {
      background: var(--el-color-danger-light-9);
      color: var(--el-color-danger-dark-2);
    }

    &.is-closed {
      background: var(--el-color-danger-light-9);
      color: var(--el-color-danger-dark-2);
    }
  }

  .result-pending {
    color: var(--el-text-color-secondary);
    font-size: 12px;
  }
}

@keyframes order-status-breathing {
  0%,
  100% {
    box-shadow: 0 0 0 0 transparent;
    transform: scale(1);
  }

  50% {
    box-shadow: 0 0 0 3px var(--el-color-primary-light-9);
    transform: scale(1.05);
  }
}

@media (max-width: 760px) {
  .manuscript-orders {
    .release-filter-panel :deep(.el-form-item) {
      display: flex;
      margin-right: 0;
    }

    .release-filter-panel :deep(.el-form-item__content > *) {
      width: 100% !important;
    }
  }

}
</style>
