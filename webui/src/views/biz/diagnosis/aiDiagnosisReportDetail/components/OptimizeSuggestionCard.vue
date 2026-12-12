<template>
  <div :class="['card', 'optimize-card', { 'card--locked': !activeReport }]">
    <div class="card-head">
      <svg
        viewBox="0 0 24 24"
        width="18"
        height="18"
        fill="none"
        stroke="var(--report-teal-ink)"
        stroke-width="2"
      >
        <path d="M22 11.08V12a10 10 0 1 1-5.93-9.14" />
        <path d="M22 4 12 14.01l-3-3" />
      </svg>
      <h2>优化方案</h2>
      <div v-if="reports.length" data-pdf-exclude class="optimize-head-actions">
        <span class="optimize-history-btn"
          >历史方案（{{ reports.length }}）</span
        >
        <template v-if="activeReportStatus === 3">
          <el-button
            text
            type="primary"
            size="small"
            @click="openReport(activeReport.id)"
            >查看方案</el-button
          >
          <el-button
            text
            type="primary"
            size="small"
            @click="emit('unlock', true)"
            >重新生成新版方案</el-button
          >
        </template>
      </div>
    </div>

    <template v-if="!activeReport">
      <div class="finding-list finding-list--blur">
        <div
          v-for="(item, index) in priorityFocus"
          :key="index"
          class="finding-item finding-item--green"
        >
          <svg
            viewBox="0 0 24 24"
            width="14"
            height="14"
            fill="none"
            stroke="var(--report-teal-ink)"
            stroke-width="2.5"
          >
            <path d="M5 12h14" />
            <path d="m12 5 7 7-7 7" />
          </svg>
          <p>{{ item }}。</p>
        </div>
      </div>
      <div class="card-lock">
        <svg
          viewBox="0 0 24 24"
          width="20"
          height="20"
          fill="none"
          stroke="var(--el-color-warning)"
          stroke-width="2"
        >
          <rect x="3" y="11" width="18" height="11" rx="2" ry="2" />
          <path d="M7 11V7a5 5 0 0 1 10 0v4" />
        </svg>
        <span class="card-lock-title">解锁优化建议</span>
        <p class="card-lock-desc"
          >本次诊断仅查看结果，解锁后可获取 AI 针对性的优化方案</p
        >
        <el-button
          data-pdf-exclude
          type="primary"
          size="small"
          round
          @click="emit('unlock', false)"
        >
          {{ power }} 算力 解锁优化建议
        </el-button>
      </div>
    </template>

    <div v-else v-loading="loading" class="optimize-card-body">
      <template v-if="activeReportStatus === 1 || activeReportStatus === 2">
        <div class="optimize-state optimize-state--generating">
          <el-icon class="optimize-state-icon is-loading"><Loading /></el-icon>
          <div>
            <strong>AI 引用增长方案生成中</strong>
            <p>正在根据本次诊断结果制定内容、权威建设和执行方案</p>
            <div class="generation-progress">
              <div class="generation-progress-bar">
                <i
                  :style="{
                    width: `${Math.max(0, Math.min(100, Number(activeReport.generation_progress) || 0))}%`,
                  }"
                ></i>
              </div>
              <b
                >{{
                  Math.max(
                    0,
                    Math.min(
                      100,
                      Number(activeReport.generation_progress) || 0,
                    ),
                  )
                }}%</b
              >
            </div>
            <span
              >{{ getStatusLabel(activeReport.status) }} ·
              {{
                formatTime(
                  activeReport.started_at ||
                    activeReport.queued_at ||
                    activeReport.created_at,
                )
              }}</span
            >
          </div>
        </div>
      </template>

      <template v-else-if="activeReportStatus === 3">
        <div class="optimize-state optimize-state--completed">
          <div class="optimize-state-copy">
            <div class="optimize-state-kicker">
              <span>AI 引用增长方案已生成</span>
              <span class="optimize-detail-hint"
                >完整方案请查看右上角「查看方案」</span
              >
            </div>
            <strong>{{
              activeSummary.core_strategy ||
              activeSummary.current_assessment ||
              "查看方案获取专属增长建议"
            }}</strong>
          </div>
        </div>
      </template>

      <template v-else-if="activeReportStatus === 4">
        <div class="optimize-state optimize-state--failed">
          <el-icon class="optimize-state-icon"><CircleCloseFilled /></el-icon>
          <div>
            <strong>AI 引用增长方案生成失败</strong>
            <p>{{
              activeReport.failure_reason ||
              "方案生成出现异常，已为本次失败报告退回算力"
            }}</p>
            <span v-if="activeReport.failed_at"
              >失败时间：{{ formatTime(activeReport.failed_at) }}</span
            >
          </div>
        </div>
        <div data-pdf-exclude class="optimize-actions">
          <el-button type="primary" size="small" @click="emit('unlock', true)"
            >重新生成</el-button
          >
        </div>
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from "vue";
import dayjs from "dayjs";

const props = defineProps<{
  reports: any[];
  loading: boolean;
  power: number;
  priorityFocus: string[];
}>();

const emit = defineEmits<{
  (event: "refresh"): void;
  (event: "unlock", isRegenerate: boolean): void;
}>();

const router = useRouter();

const activeReport = computed(() => {
  return (
    props.reports.find((item) => [1, 2].includes(Number(item.status))) ||
    props.reports.find((item) => Number(item.status) === 3) ||
    props.reports.find((item) => Number(item.status) === 4)
  );
});
const activeReportStatus = computed(() => Number(activeReport.value?.status));

const activeSummary = computed(() => {
  if (typeof activeReport.value?.summary !== "string") return {};
  try {
    const parsed = JSON.parse(activeReport.value.summary);
    return parsed && typeof parsed === "object" ? parsed : {};
  } catch {
    return {};
  }
});

function getStatusLabel(status: number) {
  return (
    (
      { 1: "待生成", 2: "生成中", 3: "已完成", 4: "生成失败" } as Record<
        number,
        string
      >
    )[Number(status)] || "未知状态"
  );
}

function formatTime(value?: string) {
  return value ? dayjs(value).format("YYYY-MM-DD HH:mm") : "刚刚";
}

function openReport(id: number | string) {
  router.push({
    path: "/biz/diagnosis/aiDiagnosisOptimizeReportDetail",
    query: {
      id,
      diagnose_task_id: activeReport.value?.diagnose_task_id,
    },
  });
}
</script>

<style lang="scss" scoped>
.optimize-card {
  position: relative;
  display: flex;
  flex-direction: column;
  margin-bottom: 0;
  padding: 24px;
  border-radius: 12px;
  background: #fff;
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.05);

  .card-head {
    display: flex;
    align-items: center;
    gap: 6px;
    margin-bottom: 12px;

    h2 {
      margin: 0;
      font-size: 14px;
      font-weight: 600;
    }
    .optimize-head-actions {
      display: flex;
      align-items: center;
      gap: 2px;
      margin-left: auto;

      .el-button + .el-button {
        margin-left: 0;
      }
    }

    .optimize-history-btn {
      padding: 0;
      border: 0;
      background: transparent;
      color: var(--report-muted);
      cursor: default;
      font-size: 12px;
    }
  }

  &.card--locked {
    overflow: hidden;
  }

  .finding-list {
    display: flex;
    flex-direction: column;
    gap: 5px;
  }

  .finding-item {
    display: flex;
    align-items: flex-start;
    gap: 8px;
    color: var(--report-body);
    font-size: 13px;
    line-height: 1.6;

    p {
      margin: 0;
    }

    &--green svg {
      flex-shrink: 0;
      margin-top: 3px;
    }
  }

  .finding-list--blur {
    min-height: 160px;
    filter: blur(4px);
    user-select: none;
    pointer-events: none;
    mask-image: linear-gradient(to bottom, black 50%, transparent 100%);
    -webkit-mask-image: linear-gradient(to bottom, black 50%, transparent 100%);
  }

  .card-lock {
    position: absolute;
    right: 0;
    bottom: 0;
    left: 0;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 8px;
    padding: 24px 20px;
    background: linear-gradient(to bottom, rgba(255, 255, 255, 0) 0%, #fff 30%);
  }

  .card-lock-title {
    color: var(--report-text);
    font-size: 14px;
    font-weight: 600;
  }

  .card-lock-desc {
    margin: 0;
    color: var(--report-muted);
    font-size: 12px;
    text-align: center;
  }

  .optimize-card-body {
    min-height: 136px;
  }

  .optimize-state {
    display: flex;
    align-items: flex-start;
    gap: 11px;
    min-height: 80px;
    padding: 15px;
    border-radius: 9px;

    strong {
      display: block;
      color: var(--report-body);
      font-size: 12px;
      font-weight: 400;
    }

    p {
      margin: 6px 0 3px;
      color: var(--report-body);
      font-size: 12px;
      line-height: 1.6;
    }

    span {
      color: var(--report-muted);
      font-size: 12px;
    }

    .generation-progress {
      display: flex;
      align-items: center;
      gap: 7px;
      margin-bottom: 4px;

      .generation-progress-bar {
        width: 150px;
        height: 5px;
        overflow: hidden;
        border-radius: 999px;
        background: rgba(64, 158, 255, 0.18);

        i {
          display: block;
          height: 100%;
          border-radius: inherit;
          background: var(--report-blue);
          transition: width 0.3s ease;
        }
      }

      b {
        color: var(--report-blue);
        font-size: 12px;
      }
    }

    &--generating {
      background: var(--report-blue-soft);

      .optimize-state-icon {
        color: var(--report-blue);
      }
    }

    &--completed {
      background: #fff;
      box-shadow: 0 3px 14px rgba(25, 36, 56, 0.045);

      strong {
        color: var(--report-body);
      }
    }

    &--failed {
      background: var(--report-rose-soft);

      .optimize-state-icon {
        color: var(--report-rose-ink);
      }
    }

    &--empty {
      align-items: center;
      background: #fffbeb;
    }
  }

  .optimize-state-icon {
    flex-shrink: 0;
    margin-top: 2px;
    font-size: 22px;
  }

  .optimize-state-copy {
    flex: 1;
    min-width: 0;

    .optimize-state-kicker {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 8px;
      margin-bottom: 4px;
      color: var(--report-muted);
      font-size: 12px;
      font-weight: 400;
    }

    .optimize-detail-hint {
      padding: 2px 6px;
      border-radius: 4px;
      background: var(--report-blue-soft);
      color: var(--report-blue) !important;
      font-size: 12px !important;
    }
  }

  .optimize-score {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    width: 66px;
    height: 66px;
    border-radius: 8px;
    background: #fff;
    color: var(--report-teal-ink);
    font-size: 22px !important;
    font-weight: 700;

    small {
      margin-top: 2px;
      color: var(--report-muted);
      font-size: 12px;
      font-weight: 400;
    }
  }

  .optimize-actions {
    display: flex;
    gap: 8px;
    margin-top: 12px;

    &--top {
      flex-shrink: 0;
      margin-top: 0;
      margin-left: auto;
    }
  }
}

.optimize-history-list {
  display: flex;
  flex-direction: column;
  gap: 10px;

  .optimize-history-item {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    padding: 13px 14px;
    border-radius: 8px;
    background: #fff;
    box-shadow: 0 3px 14px rgba(25, 36, 56, 0.045);
  }

  .optimize-history-title {
    display: flex;
    align-items: center;
    gap: 7px;
    color: var(--report-text);
    font-size: 13px;
  }

  p {
    margin: 5px 0 0;
    color: var(--report-muted);
    font-size: 12px;
  }

  .optimize-history-status {
    padding: 2px 6px;
    border-radius: 4px;
    font-size: 12px;

    &--1,
    &--2 {
      background: var(--report-blue-soft);
      color: var(--report-blue);
    }
    &--3 {
      background: var(--report-teal-soft);
      color: var(--report-teal-ink);
    }
    &--4 {
      background: var(--report-rose-soft);
      color: var(--report-rose-ink);
    }
  }
}
</style>
