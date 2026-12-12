<template>
  <section class="editor-panel build-status-panel">
    <div class="panel-head">
      <h3>构建状态</h3>
      <div class="head-actions">
        <span v-if="elapsed" class="elapsed">耗时 {{ elapsed }}</span>
        <span v-if="build" :class="['status-pill', statusTone]">
          <span class="pill-dot" />
          {{ statusLabel }}
        </span>
        <el-tooltip v-if="hasData" content="清除本次构建记录" placement="top">
          <button class="clear-btn" type="button" @click="handleClear">
            <el-icon><Delete /></el-icon>
          </button>
        </el-tooltip>
      </div>
    </div>

    <div v-if="build && (build.total_pages || 0) > 0" class="progress-line">
      <div class="progress-track">
        <div
          class="progress-fill"
          :class="{ error: statusTone === 'danger' }"
          :style="{ width: `${progress}%` }"
        />
      </div>
      <span class="progress-num"
        >已保存 {{ build.saved_pages ?? 0 }}/{{ build.total_pages }} 页</span
      >
    </div>
    <p v-if="progressLabel" class="empty-hint">{{ progressLabel }}</p>
    <p v-if="build" class="empty-hint"
      >内部自动重试不另收费<span v-if="(build.recovery_count || 0) > 0">
        · 已自动恢复 {{ build.recovery_count }} 次</span
      ><span v-if="build.resume_from_build_id">
        · 续建自 #{{ build.resume_from_build_id }}</span
      ></p
    >
    <p
      v-if="build?.status === 'failed' && build.resume_expires_at"
      class="empty-hint"
      >已保留 {{ build.saved_pages ?? 0 }} 页。恢复资料默认保留 7 天，至
      {{
        dayjs(build.resume_expires_at).format("YYYY-MM-DD HH:mm")
      }}，期间占用云空间。</p
    >
    <p
      v-if="
        build &&
        !['free', 'consumed', 'refunded'].includes(build.billing_status) &&
        ['completed', 'failed', 'cancelled', 'settling'].includes(build.status)
      "
      class="empty-hint"
      >账务仍在处理中，正在低频跟踪结算或退款；请勿重新提交构建代替账务恢复。</p
    >
    <div v-if="pollingError" class="polling-recovery">
      <el-alert :title="pollingError" type="warning" :closable="false" />
      <el-button size="small" :loading="queryLoading" @click="emit('reconnect')"
        >重新连接状态</el-button
      >
    </div>

    <p v-if="!build" class="empty-hint">{{
      queryLoading
        ? "正在查询已提交的构建任务…"
        : pollingError
          ? "查询连接中断，已提交任务不会因此丢失。"
          : "尚未提交构建任务，点击顶部“构建”按钮开始"
    }}</p>
    <ol v-else class="stage-list">
      <li v-for="stage in displayStages" :key="stage.key" :class="stage.state">
        <span class="stage-icon">
          <el-icon v-if="stage.state === 'done'"><Check /></el-icon>
          <el-icon v-else-if="stage.state === 'failed'"><Close /></el-icon>
          <span v-else-if="stage.state === 'active'" class="stage-spinner" />
          <span v-else class="stage-blank" />
        </span>
        <div class="stage-body">
          <div class="stage-title">
            <b>{{ stage.label }}</b>
            <time v-if="stage.time">{{ stage.time }}</time>
          </div>
          <p class="stage-desc">{{ stage.message || stage.desc }}</p>
        </div>
      </li>
    </ol>

    <el-button
      v-if="build?.error_message || build?.billing_error"
      text
      type="danger"
      @click="errorVisible = true"
      >查看构建 / 账务错误详情</el-button
    >
    <el-dialog
      v-model="errorVisible"
      title="构建错误详情"
      width="min(860px, 94vw)"
      align-center
      append-to-body
    >
      <pre class="error-detail">{{ build?.error_message || "无构建错误" }}</pre>
      <template v-if="build?.billing_error"
        ><h4>账务错误</h4
        ><pre class="error-detail">{{ build.billing_error }}</pre>
      </template>
    </el-dialog>

    <div v-if="DEMO" class="demo-bar">
      <span>模拟预览</span>
      <el-radio-group v-model="demoStatus" size="small">
        <el-radio-button value="planning">规划中</el-radio-button>
        <el-radio-button value="generating_spec">生成中</el-radio-button>
        <el-radio-button value="completed">已完成</el-radio-button>
        <el-radio-button value="failed">失败</el-radio-button>
      </el-radio-group>
    </div>
  </section>
</template>

<script setup lang="ts">
import dayjs from "dayjs";
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { Check, Close, Delete } from "@element-plus/icons-vue";
import { ElMessageBox } from "element-plus";
import type {
  SiteBuild,
  SiteBuildEvent,
  SiteBuildStatus,
} from "@/api/biz/siteBuilder";
import { buildProgressLabel, buildStatusViews } from "../types";

const DEMO = false;

const props = defineProps<{
  build?: SiteBuild;
  events: SiteBuildEvent[];
  pollingError?: string;
  queryLoading?: boolean;
}>();

const emit = defineEmits<{ clear: []; reconnect: [] }>();
const errorVisible = ref(false);

const handleClear = async () => {
  try {
    await ElMessageBox.confirm(
      "清除后将移除当前构建状态展示并停止状态跟踪，不会取消后台构建任务，也不会删除构建历史。是否继续？",
      "清除本次构建记录",
      {
        type: "warning",
        confirmButtonText: "确认清除",
        cancelButtonText: "取消",
      },
    );
  } catch {
    return;
  }
  emit("clear");
};

const demoStatus = ref<SiteBuildStatus>("generating_spec");

const STAGES: { key: SiteBuildStatus; label: string; desc: string }[] = [
  { key: "preparing", label: "准备构建", desc: "确认费用并准备任务" },
  { key: "queued", label: "等待构建", desc: "任务已提交，等待调度" },
  {
    key: "resolving_context",
    label: "冻结建站资料",
    desc: "固化草稿、素材与企业知识",
  },
  { key: "planning", label: "规划全站创意", desc: "AI 制定全站创作方案" },
  { key: "generating_spec", label: "AI 生成页面", desc: "逐页产出完整 HTML" },
  {
    key: "validating_spec",
    label: "校验页面安全性",
    desc: "净化链接、素材与样式",
  },
  { key: "rendering", label: "生成静态页面", desc: "生成页面和脚本" },
  {
    key: "storing_artifact",
    label: "保存构建产物",
    desc: "上传静态站点并生成版本",
  },
  { key: "settling", label: "结算构建费用", desc: "完成结算后开放新版本" },
];

const TERMINAL_LABELS: Partial<Record<SiteBuildStatus, string>> = {
  completed: "构建完成，可预览新版本",
  failed: "构建失败，已保留草稿",
  cancelled: "构建已取消",
  cancelling: "正在停止执行并处理本次任务账务",
};

const hasData = computed(() => !!props.build);

const build = computed<SiteBuild | undefined>(() =>
  DEMO ? mockBuild(demoStatus.value) : props.build,
);
const progressLabel = computed(() => buildProgressLabel(build.value));

const stageEvents = computed<SiteBuildEvent[]>(() =>
  DEMO ? mockEvents(demoStatus.value) : props.events,
);

const activeIndex = computed(() => {
  const status = build.value?.status;
  if (!status) return -1;
  if (status === "completed") return STAGES.length;
  if (status === "failed" || status === "cancelled") {
    let last = -1;
    stageEvents.value.forEach((event) => {
      const index = STAGES.findIndex((stage) => stage.key === event.status);
      if (index >= 0) last = Math.max(last, index);
    });
    return last;
  }
  return STAGES.findIndex((stage) => stage.key === status);
});

const displayStages = computed(() => {
  const status = build.value?.status;
  const terminal =
    status && TERMINAL_LABELS[status]
      ? {
          key: status,
          label: buildStatusViews[status].label,
          desc: TERMINAL_LABELS[status]!,
        }
      : null;
  const all = [...STAGES, ...(terminal ? [terminal] : [])];
  const failedIndex = status === "failed" ? activeIndex.value : -1;

  const stateOf = (index: number, isTerminal: boolean) => {
    if (status === "failed") {
      if (isTerminal) return "failed";
      if (index < failedIndex) return "done";
      return index === failedIndex ? "failed" : "pending";
    }
    if (status === "cancelled") {
      return index < activeIndex.value ? "done" : "pending";
    }
    if (status === "cancelling") return isTerminal ? "active" : "pending";
    if (index < activeIndex.value) return "done";
    if (index === activeIndex.value) return isTerminal ? "done" : "active";
    return "pending";
  };

  return all
    .map((stage, index) => {
      const event = [...stageEvents.value]
        .reverse()
        .find((item) => item.status === stage.key);
      return {
        ...stage,
        message:
          event?.message && event.message !== stage.label
            ? event.message
            : undefined,
        time: event ? dayjs(event.created_at).format("HH:mm:ss") : "",
        state: stateOf(index, terminal?.key === stage.key),
      };
    })
    .reverse();
});

const progress = computed(() => {
  const total = build.value?.total_pages || 0;
  return total > 0
    ? Math.min(
        100,
        Math.max(
          0,
          Math.round(((build.value?.saved_pages || 0) / total) * 100),
        ),
      )
    : 0;
});

const statusLabel = computed(
  () => buildStatusViews[build.value?.status || "queued"].label,
);

const nowTick = ref(Date.now());
let tickTimer: number | undefined;
onMounted(() => {
  tickTimer = window.setInterval(() => (nowTick.value = Date.now()), 1000);
});
onBeforeUnmount(() => {
  if (tickTimer) window.clearInterval(tickTimer);
});

const elapsed = computed(() => {
  const current = build.value;
  if (!current?.created_at) return "";
  const terminal = ["completed", "failed", "cancelled"].includes(
    current.status,
  );
  const end =
    terminal && current.updated_at
      ? dayjs(current.updated_at)
      : dayjs(nowTick.value);
  const seconds = Math.max(0, end.diff(dayjs(current.created_at), "second"));
  if (seconds < 60) return `${seconds} 秒`;
  if (seconds < 3600)
    return `${Math.floor(seconds / 60)} 分 ${String(seconds % 60).padStart(2, "0")} 秒`;
  return `${Math.floor(seconds / 3600)} 小时 ${Math.floor((seconds % 3600) / 60)} 分`;
});

const statusTone = computed(() => {
  if (!build.value) return "info";
  if (build.value.status === "failed") return "danger";
  if (build.value.status === "completed") return "success";
  return "warning";
});

function mockBuild(status: SiteBuildStatus): SiteBuild {
  const now = Date.now();
  const at = (minutesAgo: number) =>
    new Date(now - minutesAgo * 60_000).toISOString();
  return {
    id: 12,
    project_id: 3,
    status,
    deduct_amount: 12,
    billing_status:
      status === "completed"
        ? "consumed"
        : status === "failed"
          ? "refunded"
          : "pre_deducted",
    error_message:
      status === "failed"
        ? "AI 生成页面失败：模型输出被截断 finish_reason=max_tokens"
        : undefined,
    created_at: at(6),
    updated_at: at(1),
    ai_metadata: JSON.stringify({
      prompt_version: "sitegen-v1",
      plan_tokens: 8210,
      page_tokens: 23450,
      repair_attempts: 1,
    }),
  } as SiteBuild;
}

function mockEvents(status: SiteBuildStatus): SiteBuildEvent[] {
  const now = Date.now();
  const at = (minutesAgo: number) =>
    new Date(now - minutesAgo * 60_000).toISOString();
  const flow: {
    status: SiteBuildStatus;
    message: string;
    minutesAgo: number;
  }[] = [
    { status: "queued", message: "构建任务已排队", minutesAgo: 6 },
    {
      status: "resolving_context",
      message: "整理冻结站点上下文",
      minutesAgo: 5.6,
    },
    { status: "planning", message: "生成全站创作规划", minutesAgo: 5 },
    { status: "generating_spec", message: "AI 生成全部页面", minutesAgo: 4 },
    { status: "validating_spec", message: "校验 AI 页面产物", minutesAgo: 2 },
    { status: "storing_artifact", message: "保存构建产物", minutesAgo: 1.5 },
  ];
  const cutoff: Partial<Record<SiteBuildStatus, number>> = {
    planning: 2,
    generating_spec: 3,
    completed: flow.length - 1,
    failed: 3,
  };
  const list = flow.slice(0, (cutoff[status] ?? 0) + 1);
  if (status === "failed")
    list.push({
      status: "failed",
      message: "AI 生成页面失败",
      minutesAgo: 2.5,
    });
  if (status === "completed")
    list.push({ status: "completed", message: "构建完成", minutesAgo: 1 });
  return list.map((item, index) => ({
    id: index + 1,
    status: item.status,
    message: item.message,
    created_at: at(item.minutesAgo),
  }));
}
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
.polling-recovery {
  display: grid;
  justify-items: start;
  gap: 8px;
}
.editor-panel {
  border-radius: 16px;
  background: var(--el-bg-color);
  box-shadow: 0 1px 2px rgba(15, 23, 42, 0.04);
}

.build-status-panel {
  display: flex;
  flex-direction: column;
  gap: 14px;
  padding: 16px;
  container-type: inline-size;
  container-name: build-status;

  .panel-head {
    display: flex;
    flex-wrap: nowrap;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    white-space: nowrap;

    h3 {
      display: flex;
      align-items: center;
      gap: 7px;
      margin: 0;
      color: var(--el-text-color-primary);
      font-size: 14px;
      font-weight: 650;
      flex-shrink: 0;

      &::before {
        width: 8px;
        height: 8px;
        border-radius: 3px;
        background: var(--el-color-primary);
        content: "";
      }
    }

    .head-actions {
      display: flex;
      flex-shrink: 0;
      flex-wrap: nowrap;
      align-items: center;
      gap: 8px;
    }

    .elapsed {
      color: var(--el-text-color-secondary);
      font-size: 12px;
      font-variant-numeric: tabular-nums;
    }

    .status-pill {
      display: inline-flex;
      align-items: center;
      gap: 6px;
      padding: 3px 12px;
      border-radius: 999px;
      font-size: 12px;
      font-weight: 600;
      line-height: 20px;
      white-space: nowrap;

      .pill-dot {
        width: 6px;
        height: 6px;
        border-radius: 50%;
        background: currentcolor;
        flex: none;
      }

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

      &.warning .pill-dot,
      &.info .pill-dot {
        animation: pulse 1.6s ease-in-out infinite;
      }
    }

    .clear-btn {
      display: flex;
      align-items: center;
      justify-content: center;
      width: 24px;
      height: 24px;
      border: none;
      border-radius: 8px;
      background: transparent;
      color: var(--el-text-color-secondary);
      cursor: pointer;
      transition: all 0.2s;

      &:hover {
        background: var(--el-fill-color);
        color: var(--el-color-danger);
      }
    }
  }

  .progress-line {
    display: flex;
    align-items: center;
    gap: 10px;

    .progress-track {
      flex: 1;
      height: 6px;
      border-radius: 99px;
      background: var(--el-fill-color-light);
      overflow: hidden;
    }

    .progress-fill {
      height: 100%;
      border-radius: 99px;
      background: linear-gradient(
        90deg,
        var(--el-color-primary-light-3),
        var(--el-color-primary)
      );
      transition: width 0.6s ease;

      &.error {
        background: linear-gradient(
          90deg,
          var(--el-color-danger-light-3),
          var(--el-color-danger)
        );
      }
    }

    .progress-num {
      color: var(--el-text-color-secondary);
      font-size: 12px;
      font-variant-numeric: tabular-nums;
      min-width: 34px;
      text-align: right;
    }
  }

  .stage-list {
    display: flex;
    flex-direction: column;
    margin: 0;
    padding: 0;
    list-style: none;

    li {
      position: relative;
      display: flex;
      gap: 12px;
      padding-bottom: 18px;

      &:last-child {
        padding-bottom: 0;
      }

      &:not(:last-child)::before {
        content: "";
        position: absolute;
        top: 26px;
        bottom: -2px;
        left: 11px;
        width: 2px;
        background: var(--el-fill-color);
      }

      &.done:not(:last-child)::before {
        background: var(--el-color-success-light-5);
      }

      .stage-icon {
        position: relative;
        z-index: 1;
        display: flex;
        align-items: center;
        justify-content: center;
        flex: none;
        width: 24px;
        height: 24px;
        border-radius: 50%;
        font-size: 13px;
        margin-top: 2px;
      }

      .stage-body {
        flex: 1;
        min-width: 0;
        padding-top: 3px;
      }

      .stage-title {
        display: flex;
        align-items: baseline;
        justify-content: space-between;
        gap: 8px;

        b {
          color: var(--el-text-color-primary);
          font-size: 13px;
          font-weight: 600;
        }

        time {
          color: var(--el-text-color-placeholder);
          font-size: 11px;
          font-variant-numeric: tabular-nums;
        }
      }

      .stage-desc {
        margin: 3px 0 0;
        color: var(--el-text-color-secondary);
        font-size: 12px;
        line-height: 1.5;
      }

      &.done {
        .stage-icon {
          background: var(--el-color-success);
          color: var(--el-color-white);
        }
      }

      &.active {
        .stage-icon {
          background: var(--el-color-primary-light-8);
          color: var(--el-color-primary);
          box-shadow: 0 0 0 4px var(--el-color-primary-light-9);
        }

        .stage-title b {
          color: var(--el-color-primary);
        }

        .stage-desc {
          color: var(--el-color-primary);
        }
      }

      &.failed {
        .stage-icon {
          background: var(--el-color-danger-light-8);
          color: var(--el-color-danger);
        }

        .stage-title b {
          color: var(--el-color-danger);
        }

        .stage-desc {
          color: var(--el-color-danger);
        }
      }

      &.pending {
        .stage-icon {
          background: var(--el-fill-color);
          color: var(--el-text-color-placeholder);
        }

        .stage-title b {
          color: var(--el-text-color-placeholder);
        }
      }
    }

    .stage-spinner {
      width: 12px;
      height: 12px;
      border: 2px solid var(--el-color-primary-light-5);
      border-top-color: var(--el-color-primary);
      border-radius: 50%;
      animation: spin 0.8s linear infinite;
    }

    .stage-blank {
      width: 6px;
      height: 6px;
      border-radius: 50%;
      background: var(--el-text-color-placeholder);
    }
  }

  .empty-hint {
    margin: 4px 0;
    color: var(--el-text-color-secondary);
    font-size: 12px;
    line-height: 1.6;
  }

  .panel-alert {
    border-radius: 10px;
  }

  .demo-bar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    padding: 8px 10px;
    border: 1px dashed var(--el-border-color);
    border-radius: 10px;

    > span {
      color: var(--el-text-color-secondary);
      font-size: 12px;
      flex: none;
    }
  }
}

@container build-status (max-width: 420px) {
  .build-status-panel .panel-head .status-pill {
    display: none;
  }
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

@keyframes pulse {
  0%,
  100% {
    opacity: 1;
  }
  50% {
    opacity: 0.35;
  }
}
</style>
