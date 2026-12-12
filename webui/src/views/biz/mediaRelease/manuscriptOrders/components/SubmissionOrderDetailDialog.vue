<template>
  <el-dialog v-model="visible" title="投稿订单详情" width="70vw" append-to-body align-center destroy-on-close
    class="submission-order-detail-dialog">
    <div v-loading="loading" class="submission-order-detail">
      <template v-if="detail">
        <header class="detail-overview">
          <div class="detail-overview-identity">
            <span class="order-status" :class="orderStatusMeta(detail.status).className">
              <i></i>{{ orderStatusMeta(detail.status).label }}
            </span>
            <div class="detail-overview-order">
              <span>订单号</span>
              <strong>{{ detail.order_no || "-" }}</strong>
            </div>
          </div>
          <div class="detail-overview-facts">
            <div><span>投稿方式</span><strong>{{ submissionModeLabel(detail.submission_mode) }}</strong></div>
            <div><span>投稿媒体</span><strong>{{ detail.provider_media_name || "-" }}</strong></div>
            <div><span>消耗算力</span><strong class="is-power">{{ formatNumber(detail.power) }}</strong></div>
          </div>
          <div class="detail-overview-actions">
            <span v-if="Number(detail.status) === 5" class="detail-actions-hint">
              该订单需人工确认，请联系客服，部分异常会自动恢复
            </span>

          </div>
        </header>

        <div class="detail-grid">
          <div class="detail-primary">
            <component :is="detailComponent" :key="`${detail.provider_media_type}-${detail.id || detail.order_no}`" :detail="detail" />
          </div>

          <aside class="detail-sidebar">
            <section class="detail-section info-section">
              <div class="detail-section-head"><div><el-icon><Tickets /></el-icon><h4>订单信息</h4></div></div>
              <dl>
                <div><dt>媒体类型</dt><dd>{{ mediaTypeLabel(detail.provider_media_type) }}</dd></div>
                <div v-if="detail.provider_media_subtype"><dt>投稿子类型</dt><dd>{{ detail.provider_media_subtype }}</dd></div>
                <div>
                  <dt>渠道状态</dt>
                  <dd :class="providerStatusMeta(detail.provider_status).className">
                    {{ providerStatusMeta(detail.provider_status).label }}
                  </dd>
                </div>
                <div v-if="detail.request_order_number"><dt>渠道订单号</dt><dd>{{ detail.request_order_number }}</dd></div>
                <div v-if="Number(detail.current_action || 0) !== 0">
                  <dt>系统动作</dt>
                  <dd class="is-warning">{{ currentActionText }}</dd>
                </div>
                <div><dt>付款账户</dt><dd>{{ Number(detail.payer_type) === 1 ? "租户算力" : "个人算力" }}</dd></div>
                <div>
                  <dt>算力状态</dt>
                  <dd :class="{ 'is-danger': [1, 8].includes(Number(detail.user_power_status)) }">
                    {{ powerStatusText }}
                  </dd>
                </div>
                <div v-if="detail.status_polled_at"><dt>数据同步</dt><dd>{{ formatDateTime(detail.status_polled_at) }}</dd></div>
                <div v-if="urgeRecord"><dt>催稿记录</dt><dd>{{ urgeRecord }}</dd></div>
                <div v-if="Number(detail.refund_apply_count) > 0">
                  <dt>退款记录</dt>
                  <dd>已申请 {{ detail.refund_apply_count }}/2 次{{ refundRejectText }}</dd>
                </div>
                <div v-if="Number(detail.refund_power) > 0"><dt>退款算力</dt><dd class="is-success">{{ formatNumber(detail.refund_power) }}</dd></div>
                <div v-if="detail.publish_url" class="is-result"><dt>发布稿件</dt><dd><a :href="detail.publish_url" target="_blank" rel="noopener noreferrer">查看稿件<el-icon><TopRight /></el-icon></a></dd></div>
                <div v-if="detail.provider_case_file" class="is-result"><dt>案例文件</dt><dd><a :href="detail.provider_case_file" target="_blank" rel="noopener noreferrer">查看附件<el-icon><TopRight /></el-icon></a></dd></div>
                <div v-for="item in resultMessages" :key="item.label" class="is-message" :class="item.type"><dt>{{ item.label }}</dt><dd>{{ item.value }}</dd></div>
              </dl>
            </section>
            <section class="detail-section timeline-section">
              <div class="detail-section-head">
                <div><el-icon class="is-info"><Clock /></el-icon><h4>订单进度</h4></div>
                <el-radio-group v-model="timelineView" size="small" class="timeline-view-switch">
                  <el-radio-button value="order">订单进度</el-radio-button>
                  <el-radio-button value="power">算力进度</el-radio-button>
                </el-radio-group>
              </div>
              <el-timeline v-if="activeTimeline.length">
                <el-timeline-item
                  v-for="item in activeTimeline"
                  :key="item.key"
                  :timestamp="item.time ? `${formatDateTime(item.time)}（${formatRelativeTime(item.time)}）` : undefined"
                  :type="timelineItemType(item.status)"
                  :hollow="item.status === 'wait'"
                  placement="top"
                >
                  <div class="timeline-node" :class="`is-${item.status}`">
                    <div class="timeline-node-title">
                      <strong>{{ item.title }}</strong>
                      <span v-if="item.isCurrent" class="timeline-current-label">当前</span>
                    </div>
                    <p v-if="item.description">{{ item.description }}</p>
                    <div v-if="item.actions?.length" class="timeline-node-actions">
                      <a v-for="action in item.actions" :key="action.label" :href="action.url" target="_blank" rel="noopener noreferrer">
                        {{ action.label }}<el-icon><TopRight /></el-icon>
                      </a>
                    </div>
                  </div>
                </el-timeline-item>
              </el-timeline>
            </section>
          </aside>
        </div>
      </template>
      <el-empty v-else-if="!loading" description="未获取到订单详情" />
    </div>

  </el-dialog>
</template>

<script setup lang="ts">
import dayjs from "dayjs";
import { computed, ref, watch, type Component } from "vue";
import NormalWebMediaOrderDetail from "./NormalWebMediaOrderDetail.vue";
import SelfMediaOrderDetail from "./SelfMediaOrderDetail.vue";
import WechatOrderDetail from "./WechatOrderDetail.vue";
import WeiboOrderDetail from "./WeiboOrderDetail.vue";
import XiaohongshuOrderDetail from "./XiaohongshuOrderDetail.vue";
import ShortVideoOrderDetail from "./ShortVideoOrderDetail.vue";
import UnknownMediaOrderDetail from "./UnknownMediaOrderDetail.vue";
import {
  formatDateTime,
  formatNumber,
  mediaDetailKindMap,
  mediaTypeLabel,
  orderStatusMeta,
  powerStatusLabel,
  providerStatusMeta,

  submissionModeLabel,
  type MediaDetailKind,
  type SubmissionOrderDetail,
} from "./detailShared";

const props = defineProps<{
  modelValue: boolean;
  detail: SubmissionOrderDetail | null;
  loading: boolean;
}>();
const emit = defineEmits<{
  "update:modelValue": [value: boolean];
  refresh: [];
}>();

const visible = computed({
  get: () => props.modelValue,
  set: (value) => emit("update:modelValue", value),
});

type TimelineView = "order" | "power";

const timelineView = ref<TimelineView>("order");

watch(
  () => [props.modelValue, props.detail?.id],
  () => {
    timelineView.value = "order";
  },
);

const detailComponents: Record<MediaDetailKind, Component> = {
  normalWeb: NormalWebMediaOrderDetail,
  selfMedia: SelfMediaOrderDetail,
  wechat: WechatOrderDetail,
  weibo: WeiboOrderDetail,
  xiaohongshu: XiaohongshuOrderDetail,
  shortVideo: ShortVideoOrderDetail,
  unknown: UnknownMediaOrderDetail,
};

const detailComponent = computed(() => detailComponents[mediaDetailKindMap[Number(props.detail?.provider_media_type)] || "unknown"]);
const urgeRecord = computed(() => {
  const detail = props.detail;
  const count = Number(detail?.urge_count ?? 0);
  if (!detail || !Number.isFinite(count) || count <= 0) return "";
  const result = `已催稿 ${count} 次`;
  return detail.last_urged_at ? `${result} · 最近：${formatDateTime(detail.last_urged_at)}` : result;
});
const resultMessages = computed(() => {
  if (!props.detail) return [];
  return [
    { label: "处理说明", value: props.detail.provider_reason, type: "is-danger" },
    { label: "退款原因", value: props.detail.refund_reason, type: "is-warning" },
    { label: "撤稿原因", value: props.detail.withdraw_reason, type: "is-warning" },
    { label: "异常原因", value: props.detail.exception_reason, type: "is-danger" },
    { label: "同步信息", value: props.detail.error_message, type: "is-danger" },
    { label: "算力处理信息", value: props.detail.power_error_message, type: "is-danger" },
  ].filter((item) => item.value);
});
const refundRejectText = computed(() => {
  const count = Number(props.detail?.refund_reject_count) || 0;
  return count > 0 ? `，被拒 ${count} 次` : "";
});
const currentActionText = computed(() => {
  const actionMap: Record<number, string> = {
    1: "正在提交渠道投稿",
    2: "正在扣除冻结算力",
    3: "正在解冻冻结算力",
    4: "正在冻结退款准备金",
    5: "正在提交渠道退款申请",
    7: Number(props.detail?.payer_type) === 1 ? "正在退回原租户账户" : "正在结算退款",
    10: "正在确认租户预扣",
    11: "租户订单待发送",
  };
  return actionMap[Number(props.detail?.current_action)] || "系统正在处理订单";
});
const powerStatusText = computed(() => {
  const detail = props.detail;
  if (!detail) return "-";
  const power = formatNumber(detail.power);
  const refundPower = formatNumber(detail.refund_power);
  const statusTextMap: Record<number, string> = {
    1: `已冻结 ${power} 算力`,
    2: "算力处理中",
    3: `已扣除 ${power} 算力`,
    4: "算力处理中",
    5: !detail.user_power_frozen_at && Number(detail.payer_type) === 1 ? "预扣已核对，订单已关闭" : `已解冻 ${power} 算力`,
    6: "算力处理中",
    7: `已退还 ${refundPower} 算力`,
    8: "处理异常",
  };
  return statusTextMap[Number(detail.user_power_status)] || powerStatusLabel(detail.user_power_status);
});

type TimelineStatus = "finish" | "process" | "error" | "wait";
type TimelineNode = {
  key: string;
  title: string;
  time?: string;
  description?: string;
  status: TimelineStatus;
  actions?: Array<{ label: string; url: string }>;
  isCurrent?: boolean;
};

const formatRelativeTime = (value?: string) => (value ? dayjs(value).fromNow() : "");

const timelineItemType = (status: TimelineStatus) => ({
  finish: "success",
  process: "primary",
  error: "danger",
  wait: "info",
})[status];

const orderTimeline = computed<TimelineNode[]>(() => {
  const detail = props.detail;
  if (!detail) return [];

  const nodes: TimelineNode[] = [];
  const push = (node: TimelineNode) => nodes.push(node);
  const done = () => nodes.reverse();
  const power = formatNumber(detail.power);
  const refundPower = formatNumber(detail.refund_power);
  const publishTime = detail.provider_published_at || detail.published_at;
  const refundApplyTime = detail.last_refund_applied_at || detail.refunding_at;
  const mediaName = detail.provider_media_name || "媒体";
  const addCreated = () => {
    if (detail.created_at) push({ key: "created", title: "订单创建", time: detail.created_at, description: "已创建投稿订单", status: "finish" });
  };
  const addFrozen = () => {
    if (detail.user_power_frozen_at) push({ key: "frozen", title: "算力冻结", time: detail.user_power_frozen_at, description: `已冻结 ${power} 算力`, status: "finish" });
  };
  const addSubmitted = () => {
    const received = ["accepted", "withdrawn", "refunded"].includes(detail.order_state ?? "");
    if (detail.submitted_at || received) push({ key: "submitted", title: "提交媒体", time: detail.submitted_at, description: `稿件已提交至 ${mediaName}`, status: "finish" });
  };
  const addPublished = () => {
    if (!publishTime) return;
    const descriptions = [`稿件已由 ${mediaName} 发布`];
    if (detail.published_at && detail.provider_published_at) descriptions.push(`系统确认：${formatDateTime(detail.published_at)}`);
    if (detail.user_power_deducted_at) descriptions.push(`算力扣除：${formatDateTime(detail.user_power_deducted_at)}`);
    if (detail.refund_window_expires_at) descriptions.push(`退款申请截止：${formatDateTime(detail.refund_window_expires_at)}`);
    const actions = [
      detail.publish_url && { label: "查看发布内容", url: detail.publish_url },
      detail.provider_case_file && { label: "查看出稿截图", url: detail.provider_case_file },
    ].filter(Boolean) as Array<{ label: string; url: string }>;
    push({ key: "published", title: "出稿成功", time: publishTime, description: descriptions.join("；"), status: "finish", actions });
  };
  const addRefundApplication = () => {
    if (!refundApplyTime && detail.pending_action !== "refund" && Number(detail.provider_status) !== 4) return;
    const descriptions = ["退款申请已提交至渠道"];
    if (Number(detail.refund_apply_count) > 0) descriptions.push(`已申请退款 ${detail.refund_apply_count} 次`);
    push({ key: "refund-applied", title: "申请退款", time: refundApplyTime, description: descriptions.join("；"), status: "finish" });
  };
  const addRefundRejected = () => {
    if (!detail.last_refund_rejected_at && Number(detail.provider_status) !== 5) return;
    push({
      key: "refund-rejected",
      title: "渠道拒绝退款",
      time: detail.last_refund_rejected_at || detail.provider_updated_at,
      description: [
        detail.provider_reason || "渠道暂未同意退款申请",
        Number(detail.refund_reject_count) > 0 && `渠道已拒绝 ${detail.refund_reject_count} 次`,
      ].filter(Boolean).join("；"),
      status: "error",
    });
  };
  const addWithdrawal = () => {
    if (detail.withdraw_requested_at) {
      push({ key: "withdraw-requested", title: "申请撤稿", time: detail.withdraw_requested_at, description: "已向渠道提交撤稿申请", status: "finish" });
    }
    if (detail.withdrawn_at || detail.order_state === "withdrawn") {
      push({ key: "withdrawn", title: "渠道确认撤稿", time: detail.withdrawn_at || detail.provider_updated_at, description: "渠道已确认稿件撤回", status: "finish" });
    }
  };

  addCreated();
  addFrozen();
  const status = Number(detail.status);

  if (status === 1) {
    push({ key: "waiting-submit", title: "等待提交", description: "正在向第三方媒体提交稿件", status: "process" });
    return done();
  }

  addSubmitted();

  if (status === 2) {
    const providerStatus = Number(detail.provider_status);
    if (detail.last_urged_at) {
      push({
        key: "urged",
        title: "催稿",
        time: detail.last_urged_at,
        description: `已向渠道催稿，共 ${detail.urge_count || 1} 次`,
        status: "finish",
      });
    }
    addRefundApplication();
    addRefundRejected();
    const providerNodeMap: Record<number, Pick<TimelineNode, "title" | "description">> = {
      0: { title: "等待渠道状态", description: "正在等待渠道确认稿件状态" },
      1: { title: "渠道待处理", description: "稿件已进入渠道处理队列" },
      2: { title: "渠道已收稿", description: "媒体已接收稿件，等待发布" },
    };
    const current = providerNodeMap[providerStatus] || providerNodeMap[0];
    const descriptions = [current.description];
    if (detail.status_polled_at) descriptions.push(`最近同步：${formatDateTime(detail.status_polled_at)}`);
    push({
      key: "provider-processing",
      title: current.title,
      time: detail.provider_updated_at || detail.status_polled_at,
      description: descriptions.join("；"),
      status: "process",
    });
    if (detail.withdraw_requested_at || detail.pending_action === "withdraw") {
      push({
        key: "withdraw-requested",
        title: "撤稿申请中",
        time: detail.withdraw_requested_at,
        description: "撤稿申请已提交，等待渠道确认后关闭订单并退回算力",
        status: "process",
      });
    }
    return done();
  }

  if (status === 5) {
    const exceptionStage = Number(detail.exception_from_status);
    if (exceptionStage >= 2) addPublished();
    if (exceptionStage >= 4) addRefundApplication();
    const titleMap: Record<number, string> = { 1: "投稿提交异常", 2: Number(detail.provider_status) === 3 ? "出稿结算异常" : "订单处理异常", 3: "售后处理异常", 4: "退款处理异常" };
    const descriptions = [detail.exception_reason || "订单处理出现异常"];
    if (detail.power_error_message) descriptions.push(`算力处理异常：${detail.power_error_message}`);
    push({ key: "exception", title: titleMap[exceptionStage] || "订单处理异常", time: detail.updated_at, description: descriptions.join("；"), status: "error" });
    return done();
  }

  addRefundApplication();
  addPublished();

  if (status === 3) {
    const descriptions = [`已扣除 ${power} 算力`];
    if (detail.refund_window_expires_at) descriptions.push(`退款申请截止：${formatDateTime(detail.refund_window_expires_at)}`);
    push({ key: "after-sales", title: "售后期", time: detail.published_at, description: descriptions.join("；"), status: "process" });
    return done();
  }

  if (status === 4) {
    addRefundApplication();
    addRefundRejected();
    const isCollectStageRefund = Number(detail.user_power_status) === 1 && Number(detail.tenant_refund_power_status) === 0;
    const refundingDescription = isCollectStageRefund
      ? `渠道正在处理退款申请；退款成功后将解冻 ${power} 算力`
      : `渠道正在处理退款申请；退款成功后将退还 ${Number(detail.refund_power) > 0 ? refundPower : power} 算力`;
    push({ key: "refunding", title: "退款处理中", time: detail.refunding_at, description: refundingDescription, status: "process" });
    return done();
  }

  if (status === 6) {
    if (detail.refund_window_expires_at) push({ key: "after-sales-ended", title: "售后期结束", time: detail.refund_window_expires_at, description: "订单售后申请期限已结束", status: "finish" });
    if (detail.completed_at) push({ key: "completed", title: "订单已完成", time: detail.completed_at, description: "订单服务流程已结束", status: "finish" });
    return done();
  }

  if (status === 7) {
    addPublished();
    if (detail.order_state === "rejected") {
      push({ key: "submission-rejected", title: "渠道未受理", description: "渠道拒绝本次投稿", status: "error" });
    }
    addRefundApplication();
    addRefundRejected();
    if (detail.refunded_at) {
      const descriptions = [`已退还 ${refundPower} 算力`];
      if (detail.user_power_refunded_at) descriptions.push(`算力到账：${formatDateTime(detail.user_power_refunded_at)}`);
      push({ key: "refunded", title: "退款成功", time: detail.refunded_at, description: descriptions.join("；"), status: "finish" });
    }
    return done();
  }

  if (status === 8) {
    const refundClosed = Number(detail.refund_apply_count) > 0 || Boolean(detail.refunding_at);
    if (refundClosed) {
      addRefundApplication();
    } else {
      addWithdrawal();
    }
    if (!detail.closed_at && detail.order_state !== "withdrawn") return done();
    const descriptions = [detail.exception_reason || detail.provider_reason || "订单已终止"];
    if (detail.user_power_released_at) descriptions.push(`冻结的 ${power} 算力已解冻`);
    const closedTitle = refundClosed
      ? "收稿阶段退款成功，订单已关闭"
      : Number(detail.provider_status) === 6 ? "渠道已撤稿，订单已关闭" : "订单已关闭";
    if (detail.refunded_at) descriptions.push(`已退还 ${refundPower} 算力`);
    push({ key: "closed", title: closedTitle, time: detail.closed_at || detail.refunded_at, description: descriptions.join("；"), status: "finish" });
  }
  return done();
});

const powerTimeline = computed<TimelineNode[]>(() => {
  const detail = props.detail;
  if (!detail) return [];

  const nodes: TimelineNode[] = [];
  const power = formatNumber(detail.power);
  const refundPower = formatNumber(detail.refund_power);
  const status = Number(detail.user_power_status);
  const push = (node: TimelineNode) => nodes.push(node);
  const addFrozen = (isCurrent = false) => {
    push({
      key: "power-frozen",
      title: "算力已冻结",
      time: detail.user_power_frozen_at,
      description: `已冻结 ${power} 算力`,
      status: "finish",
      isCurrent,
    });
  };
  const addDeducted = (isCurrent = false) => {
    push({
      key: "power-deducted",
      title: "算力已扣除",
      time: detail.user_power_deducted_at,
      description: `已扣除 ${power} 算力`,
      status: "finish",
      isCurrent,
    });
  };

  if (status === 9) {
    push({ key: "power-freezing", title: "预扣确认中", description: "正在核对这笔订单的租户预扣，尚未发稿", status: "process", isCurrent: true });
  } else if (status === 1) {
    addFrozen(true);
  } else if (status === 2) {
    addFrozen();
    push({ key: "power-deducting", title: "算力扣除中", description: `正在扣除 ${power} 算力`, status: "process", isCurrent: true });
  } else if (status === 3) {
    addFrozen();
    addDeducted(true);
  } else if (status === 4) {
    addFrozen();
    push({ key: "power-releasing", title: "算力解冻中", description: `正在解冻 ${power} 算力`, status: "process", isCurrent: true });
  } else if (status === 5) {
    addFrozen();
    push({
      key: "power-released",
      title: "算力已解冻",
      time: detail.user_power_released_at,
      description: `已解冻 ${power} 算力`,
      status: "finish",
      isCurrent: true,
    });
  } else if (status === 6) {
    addFrozen();
    addDeducted();
    push({ key: "power-refunding", title: "算力退还中", description: `正在退还 ${refundPower} 算力`, status: "process", isCurrent: true });
  } else if (status === 7) {
    addFrozen();
    addDeducted();
    push({
      key: "power-refunded",
      title: "算力已退还",
      time: detail.user_power_refunded_at,
      description: `已退还 ${refundPower} 算力`,
      status: "finish",
      isCurrent: true,
    });
  } else if (status === 8) {
    if (detail.user_power_frozen_at) addFrozen();
    if (detail.user_power_deducted_at) addDeducted();
    if (detail.user_power_released_at) {
      push({
        key: "power-released",
        title: "算力已解冻",
        time: detail.user_power_released_at,
        description: `已解冻 ${power} 算力`,
        status: "finish",
      });
    }
    if (detail.user_power_refunded_at) {
      push({
        key: "power-refunded",
        title: "算力已退还",
        time: detail.user_power_refunded_at,
        description: `已退还 ${refundPower} 算力`,
        status: "finish",
      });
    }
    push({
      key: "power-exception",
      title: "算力处理异常",
      time: detail.updated_at,
      description: detail.power_error_message || "算力状态处理异常",
      status: "error",
      isCurrent: true,
    });
  } else {
    push({ key: "power-waiting", title: "等待算力状态", description: "暂未获取到算力处理状态", status: "wait", isCurrent: true });
  }

  return nodes.reverse();
});

const activeTimeline = computed(() => {
  return timelineView.value === "order" ? orderTimeline.value : powerTimeline.value;
});
</script>

<style lang="scss" scoped>
:global(.submission-order-detail-dialog .el-dialog__body) {
  display: flex;
  flex-direction: column;
  box-sizing: border-box;
  height: min(780px, calc(100dvh - 160px));
  padding-top: 12px;
  padding-bottom: 16px;
  overflow: hidden;
}

.submission-order-detail {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;
  color: var(--el-text-color-regular);

  .detail-overview {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 24px;
    flex-shrink: 0;
    padding: 4px 0 10px;
    border-bottom: 1px solid var(--el-border-color-lighter);

    .detail-overview-identity,
    .detail-overview-facts {
      display: flex;
      align-items: center;
    }

    .detail-overview-identity { gap: 16px; }

    .detail-overview-order,
    .detail-overview-facts > div {
      span, strong { display: block; }
      span { color: var(--el-text-color-secondary); font-size: 11px; }
      strong { margin-top: 4px; color: var(--el-text-color-primary); font-size: 13px; font-weight: 600; }
    }

    .detail-overview-order {
      padding-left: 16px;
      border-left: 1px solid var(--el-border-color-lighter);
      strong { font-size: 14px; }
    }

    .detail-overview-facts {
      align-items: stretch;
      margin-left: auto;
      > div {
        min-width: 108px;
        padding: 0 16px;
        border-left: 1px solid var(--el-border-color-lighter);
        &:first-child { border-left: 0; }
        strong { overflow: hidden; max-width: 160px; text-overflow: ellipsis; white-space: nowrap; }
        .is-power { color: var(--el-color-warning); font-size: 16px; }
      }
    }

    .detail-overview-actions {
      display: flex;
      flex-shrink: 0;
      align-items: center;
      justify-content: flex-end;
      padding-left: 16px;
      border-left: 1px solid var(--el-border-color-lighter);

      :deep(.el-button) {
        display: inline-flex;
        align-items: center;
        gap: 4px;
        margin: 0;

        .el-icon {
          font-size: 13px;
        }

        + .el-button {
          margin-left: 8px;
        }
      }
    }
  }

  .order-status {
    display: inline-flex;
    align-items: center;
    gap: 7px;
    font-size: 12px;
    white-space: nowrap;
    i { width: 6px; height: 6px; border-radius: 50%; background: currentColor; }
    &.is-waiting, &.is-refunding { color: var(--el-color-warning); }
    &.is-processing { color: var(--el-color-primary); }
    &.is-published, &.is-completed { color: var(--el-color-success); }
    &.is-exception { color: var(--el-color-danger); }
    &.is-refunded, &.is-closed { color: var(--el-color-info); }
  }

  .detail-grid {
    display: grid;
    flex: 1;
    grid-template-columns: minmax(0, 1.7fr) minmax(260px, 0.7fr);
    min-height: 0;
    gap: 24px;

    .detail-primary,
    .detail-sidebar {
      min-width: 0;
    }

    .detail-primary {
      display: flex;
      min-height: 0;
      height: 100%;
    }

    .detail-sidebar {
      display: flex;
      flex-direction: column;
      min-height: 0;
      height: 100%;
      padding-left: 24px;
      border-left: 1px solid var(--el-border-color-lighter);
    }
  }

  .detail-actions-hint {
    display: block;
    max-width: 240px;
    color: var(--el-color-warning);
    font-size: 12px;
    line-height: 1.5;
    text-align: right;
  }

  .detail-section {
    padding: 14px 0;
    border-bottom: 1px solid var(--el-border-color-lighter);
    &:last-child { border-bottom: 0; }
  }

  .detail-section-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding-right: 5px;
    margin-bottom: 16px;
    > div { display: flex; align-items: center; gap: 7px; }
    .el-icon { color: var(--el-color-primary); font-size: 16px; &.is-success { color: var(--el-color-success); } &.is-info { color: var(--el-color-info); } }
    h4 { margin: 0; color: var(--el-text-color-primary); font-size: 14px; font-weight: 600; }
  }

  .info-section dl {
    margin: 0;
    div {
      display: grid;
      grid-template-columns: 82px minmax(0, 1fr);
      gap: 14px;
      padding: 10px 0;
      border-bottom: 1px solid var(--el-border-color-lighter);
      &:first-child { padding-top: 0; }
      &:last-child { padding-bottom: 0; border-bottom: 0; }
      dt { color: var(--el-text-color-secondary); font-size: 12px; }
      dd {
        margin: 0;
        overflow-wrap: anywhere;
        color: var(--el-text-color-regular);
        font-size: 12px;
        text-align: right;

        &.is-success {
          color: var(--el-color-success);
          font-weight: 600;
        }

        &.is-warning {
          color: var(--el-color-warning);
          font-weight: 600;
        }

        &.is-info {
          color: var(--el-text-color-secondary);
          font-weight: 600;
        }

        &.is-processing {
          color: var(--el-color-primary);
          font-weight: 600;
        }

        &.is-danger {
          color: var(--el-color-danger);
          font-weight: 600;
        }

        a {
          display: inline-flex;
          align-items: center;
          gap: 3px;
          color: var(--el-color-primary);
          text-decoration: none;
        }
      }

      &.is-message {
        align-items: start;

        dd {
          line-height: 1.55;
          text-align: right;
          white-space: pre-wrap;
        }

        &.is-danger dt,
        &.is-danger dd {
          color: var(--el-color-danger);
        }

        &.is-warning dt {
          color: var(--el-color-warning);
        }
      }
    }
  }

  .timeline-section {
    display: grid;
    grid-template-rows: auto minmax(0, 1fr);
    flex: 1;
    min-height: 0;
    overflow: hidden;

    .detail-section-head {
      margin-bottom: 12px;

      .timeline-view-switch {
        flex-shrink: 0;
        gap: 0;
      }
    }

    :deep(.el-timeline) { min-height: 0; padding-left: 4px; margin-bottom: 0; overflow-y: auto; overscroll-behavior: contain; }
    :deep(.el-timeline-item__timestamp) { margin-bottom: 3px; color: var(--el-text-color-secondary); font-size: 11px; }
    :deep(.el-timeline-item__content) { color: var(--el-text-color-regular); font-size: 12px; }
    :deep(.el-timeline-item:last-child) { padding-bottom: 0; }

    .timeline-node {
      .timeline-node-title {
        display: flex;
        align-items: center;
        gap: 6px;
      }

      strong { display: block; color: var(--el-text-color-primary); font-size: 13px; font-weight: 600; line-height: 1.5; }
      p { margin: 4px 0 0; color: var(--el-text-color-secondary); font-size: 12px; line-height: 1.6; white-space: pre-wrap; }

      .timeline-current-label {
        padding: 0 5px;
        border-radius: 3px;
        background: var(--el-color-primary-light-9);
        color: var(--el-color-primary);
        font-size: 10px;
        font-weight: 500;
        line-height: 16px;
      }

      &.is-process strong { color: var(--el-color-primary); }
      &.is-error strong, &.is-error p { color: var(--el-color-danger); }
      &.is-error .timeline-current-label { background: var(--el-color-danger-light-9); color: var(--el-color-danger); }
      &.is-wait strong { color: var(--el-text-color-secondary); }

      .timeline-node-actions {
        display: flex;
        flex-wrap: wrap;
        gap: 8px;
        margin-top: 8px;

        a {
          display: inline-flex;
          align-items: center;
          gap: 3px;
          color: var(--el-color-primary);
          font-size: 12px;
          text-decoration: none;

          &:hover { text-decoration: underline; text-underline-offset: 3px; }
        }
      }
    }
  }

}

@media (max-width: 760px) {
  :global(.submission-order-detail-dialog .el-dialog__body) {
    display: block;
    height: auto;
    max-height: calc(100dvh - 132px);
    overflow-y: auto;
  }

  .submission-order-detail {
    .detail-overview {
      align-items: flex-start;
      flex-direction: column;

      .detail-overview-facts { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); width: 100%; > div { min-width: 0; padding: 0 10px; &:first-child { padding-left: 0; } strong { max-width: 100%; } } }

      .detail-overview-actions {
        width: 100%;
        padding: 12px 0 0;
        border-left: 0;

        .detail-actions-hint {
          max-width: 100%;
          text-align: left;
        }
      }
    }
    .detail-grid { grid-template-columns: minmax(0, 1fr); .detail-sidebar { height: auto; padding: 20px 0 0; border-top: 1px solid var(--el-border-color-lighter); border-left: 0; } }
    .timeline-section { flex: none; min-height: auto; }
  }
}
</style>
