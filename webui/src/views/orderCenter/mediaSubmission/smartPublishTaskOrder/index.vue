<template>
  <div class="vertical-layout page-table-layout smart-publish-order">
    <template v-if="pageMode === 'list'">
      <div class="task-list-card">
        <div class="task-tabs-row">
          <el-tabs
            v-model="activeTab"
            class="task-tabs"
            @tab-change="(name: string | number) => handleTabChange(name)"
          >
            <el-tab-pane name="active">
              <template #label>
                <el-badge
                  :value="activeTaskCount"
                  :hidden="activeTaskCount === 0"
                  :max="99"
                >
                  <span class="tab-label">可认领任务</span>
                </el-badge>
              </template>
            </el-tab-pane>
            <el-tab-pane name="mine">
              <template #label>
                <el-badge
                  :value="mineTaskCount"
                  :hidden="mineTaskCount === 0"
                  :max="99"
                  type="warning"
                >
                  <span class="tab-label">我的任务</span>
                </el-badge>
              </template>
            </el-tab-pane>
          </el-tabs>
          <el-button
            link
            size="small"
            icon="Refresh"
            :loading="listLoading"
            @click="() => loadTaskLists()"
          >
            刷新任务
          </el-button>
        </div>

        <el-table
          v-loading="listLoading"
          :data="visibleTasks"
          row-key="id"
          size="small"
          empty-text="暂无智能发布任务"
          :cell-style="{ padding: '8px 0' }"
        >
          <el-table-column label="任务" min-width="200" fixed="left">
            <template #default="{ row }">
              <div class="task-name-cell">
                <span class="task-name">{{
                  row.name || `任务 #${row.id}`
                }}</span>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="状态" width="140" align="center">
            <template #default="{ row }">
              <span class="status-text" :class="taskStatusClass(row.status)">
                {{ taskStatusLabel(row.status) }}
              </span>
            </template>
          </el-table-column>
          <el-table-column label="执行周期" min-width="260" align="center">
            <template #default="{ row }">
              <span class="task-cycle">{{ formatTaskCycle(row) }}</span>
            </template>
          </el-table-column>
          <el-table-column label="今日进度" width="130" align="center">
            <template #default="{ row }">
              <div class="progress-cell">
                <strong
                  >{{ toNumber(row.today_published) }}/{{
                    toNumber(row.daily_count)
                  }}</strong
                >
                <span
                  class="todo-count"
                  :class="{ 'is-empty': toNumber(row.today_todo) === 0 }"
                >
                  待发 <b>{{ toNumber(row.today_todo) }}</b> 篇
                </span>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="任务说明" min-width="170" align="center">
            <template #default="{ row }">
              <span class="task-description" :class="taskDescriptionClass(row)">
                {{ taskDescription(row) }}
              </span>
            </template>
          </el-table-column>
          <el-table-column label="文章池" width="90" align="center">
            <template #default="{ row }"
              >{{ toNumber(row.article_pool_total) }} 篇</template
            >
          </el-table-column>
          <el-table-column label="累计发布" width="90" align="center">
            <template #default="{ row }"
              >{{ toNumber(row.published_count) }} 篇</template
            >
          </el-table-column>
          <el-table-column label="预算进度" min-width="180" align="center">
            <template #default="{ row }">
              <div class="budget-cell">
                <span
                  >{{ formatPower(row.spent_power) }} /
                  {{ formatPower(row.total_budget) }}</span
                >
                <small>剩余 {{ formatPower(row.remaining_budget) }} 算力</small>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="状态时间" width="160" align="center">
            <template #default="{ row }">
              <div class="status-time-cell">
                <span>{{ taskStatusTimeLabel(row) }}</span>
                <small>{{ taskStatusTime(row) }}</small>
              </div>
            </template>
          </el-table-column>
          <el-table-column
            label="备注/原因"
            min-width="160"
            show-overflow-tooltip
          >
            <template #default="{ row }">{{ taskRemark(row) }}</template>
          </el-table-column>
          <el-table-column
            label="操作"
            width="170"
            align="center"
            fixed="right"
          >
            <template #default="{ row }">
              <el-button
                v-if="row.status === 1"
                link
                type="primary"
                :loading="operatingTaskId === row.id"
                @click="() => handleClaim(row)"
              >
                认领
              </el-button>
              <template
                v-else-if="
                  (row.status === 2 || row.status === 3) && activeTab === 'mine'
                "
              >
                <el-button
                  link
                  type="primary"
                  @click="() => enterWorkbench(row)"
                  >工作台</el-button
                >
                <el-button
                  v-if="row.status === 2"
                  link
                  type="danger"
                  :loading="operatingTaskId === row.id"
                  @click="() => handleRelease(row)"
                >
                  释放
                </el-button>
              </template>
              <span v-else>-</span>
            </template>
          </el-table-column>
        </el-table>
      </div>
    </template>

    <TaskWorkbench
      v-else-if="selectedTask"
      :task="selectedTask"
      :releasing="operatingTaskId === selectedTask.id"
      @back="() => handleWorkbenchBack()"
      @release="(task: SmartPublishTask) => handleRelease(task)"
      @published="(taskId: number | string) => handleWorkbenchPublished(taskId)"
    />
  </div>
</template>

<script setup lang="ts" name="smartPublishTaskOrder">
import { ElMessageBox } from "element-plus";
import {
  claimSmartPublishTask,
  queryActiveSmartPublishTaskList,
  queryMineSmartPublishTaskList,
  releaseSmartPublishTask,
} from "@/api/biz/smartPublishTask";
import TaskWorkbench from "./components/TaskWorkbench.vue";
import type { SmartPublishTask, SmartPublishTaskStatus } from "./types";
import {
  formatDateTime,
  formatPower,
  formatTaskCycle,
  toNumber,
} from "./utils";

const pageMode = ref<"list" | "workbench">("list");
const activeTab = ref<"active" | "mine">("mine");
const listLoading = ref(false);
let listRequestId = 0;
const activeTasks = ref<SmartPublishTask[]>([]);
const mineTasks = ref<SmartPublishTask[]>([]);
const operatingTaskId = ref<number | string>();
const selectedTask = ref<SmartPublishTask>();
const visibleTasks = computed(() =>
  activeTab.value === "active" ? activeTasks.value : mineTasks.value,
);
const activeTaskCount = computed(
  () => activeTasks.value.filter((task) => task.status === 1).length,
);
const mineTaskCount = computed(
  () => mineTasks.value.filter((task) => task.status === 2).length,
);
const taskStatusLabels: Record<SmartPublishTaskStatus, string> = {
  1: "进行中",
  2: "处理中",
  3: "已完成",
  4: "已终止",
};
const taskStatusClasses: Record<SmartPublishTaskStatus, string> = {
  1: "status-running",
  2: "status-processing",
  3: "status-done",
  4: "status-canceled",
};

function taskStatusLabel(status?: SmartPublishTaskStatus) {
  return status ? taskStatusLabels[status] || "未知状态" : "未知状态";
}

function taskStatusClass(status?: SmartPublishTaskStatus) {
  return status
    ? taskStatusClasses[status] || "status-canceled"
    : "status-canceled";
}

function taskStatusTimeLabel(task: SmartPublishTask) {
  if (task.status === 2) return "认领时间";
  if (task.status === 3) return "完成时间";
  if (task.status === 4) return "终止时间";
  return "创建时间";
}

function taskStatusTime(task: SmartPublishTask) {
  if (task.status === 2) return formatDateTime(task.claim_at);
  if (task.status === 3) return formatDateTime(task.complete_at);
  if (task.status === 4) return formatDateTime(task.cancel_at);
  return formatDateTime(task.created_at);
}

function taskRemark(task: SmartPublishTask) {
  if (task.status === 4) return task.cancel_reason || task.remark || "-";
  return task.remark || "-";
}

function taskDescription(task: SmartPublishTask) {
  if (task.status === 3) return "任务已完成";
  if (task.status === 4) return "任务已终止";
  if (task.status === 1) return "等待认领处理";
  if (toNumber(task.today_todo) <= 0) return "今日任务已完成";
  if (toNumber(task.today_published) <= 0)
    return `今日尚未开始，待发 ${toNumber(task.today_todo)} 篇`;
  return `今日进行中，待发 ${toNumber(task.today_todo)} 篇`;
}

function taskDescriptionClass(task: SmartPublishTask) {
  if (
    task.status === 3 ||
    (task.status === 2 && toNumber(task.today_todo) <= 0)
  )
    return "is-success";
  if (task.status === 4) return "is-info";
  if (task.status === 2 && toNumber(task.today_published) > 0)
    return "is-primary";
  return "is-warning";
}

function handleTabChange(name: string | number) {
  if (name === "active" || name === "mine") activeTab.value = name;
}

async function loadTaskLists() {
  const requestId = ++listRequestId;
  listLoading.value = true;
  try {
    const [activeResponse, mineResponse] = await Promise.all([
      queryActiveSmartPublishTaskList(),
      queryMineSmartPublishTaskList(),
    ]);
    if (requestId !== listRequestId) return;
    activeTasks.value = Array.isArray(activeResponse.data?.result)
      ? activeResponse.data.result
      : [];
    mineTasks.value = Array.isArray(mineResponse.data?.result)
      ? mineResponse.data.result
      : [];
  } catch (error: any) {
    if (requestId === listRequestId)
      showToastError(error.err_msg || "获取智能发布任务失败");
  } finally {
    if (requestId === listRequestId) listLoading.value = false;
  }
}

async function handleClaim(task: SmartPublishTask) {
  if (task.status !== 1) {
    showToastError("当前任务状态不可认领");
    await loadTaskLists();
    return;
  }
  try {
    await ElMessageBox.confirm(
      `确认认领任务“${task.name || task.id}”？`,
      "认领任务",
      {
        confirmButtonText: "确认认领",
        cancelButtonText: "取消",
        type: "warning",
      },
    );
  } catch {
    return;
  }

  operatingTaskId.value = task.id;
  try {
    await claimSmartPublishTask(task.id);
    showToastOk("认领成功");
    activeTab.value = "mine";
    await loadTaskLists();
  } catch (error: any) {
    showToastError(error.err_msg || "认领失败");
    await loadTaskLists();
  } finally {
    operatingTaskId.value = undefined;
  }
}

async function handleRelease(task: SmartPublishTask) {
  if (task.status !== 2) {
    showToastError("当前任务状态不可释放");
    await loadTaskLists();
    return;
  }
  try {
    await ElMessageBox.confirm(
      `确认释放任务“${task.name || task.id}”？已发布记录会保留，任务将回到可认领列表。`,
      "释放任务",
      {
        confirmButtonText: "确认释放",
        cancelButtonText: "取消",
        type: "warning",
      },
    );
  } catch {
    return;
  }

  operatingTaskId.value = task.id;
  try {
    await releaseSmartPublishTask(task.id);
    showToastOk("任务已释放");
    pageMode.value = "list";
    selectedTask.value = undefined;
    activeTab.value = "active";
    await loadTaskLists();
  } catch (error: any) {
    showToastError(error.err_msg || "释放任务失败");
  } finally {
    operatingTaskId.value = undefined;
  }
}

function enterWorkbench(task: SmartPublishTask) {
  if (task.status !== 2 && task.status !== 3) {
    showToastError("只有处理中或已完成任务可以进入工作台");
    loadTaskLists();
    return;
  }
  selectedTask.value = task;
  pageMode.value = "workbench";
}

function handleWorkbenchBack() {
  pageMode.value = "list";
  selectedTask.value = undefined;
  activeTab.value = "mine";
  loadTaskLists();
}

async function handleWorkbenchPublished(taskId: number | string) {
  await loadTaskLists();
  const refreshedTask = mineTasks.value.find(
    (task) => String(task.id) === String(taskId),
  );
  if (refreshedTask) {
    selectedTask.value = refreshedTask;
    return;
  }

  pageMode.value = "list";
  selectedTask.value = undefined;
  activeTab.value = "mine";
  showToastOk("任务已完成或状态已更新");
}

onMounted(() => {
  loadTaskLists();
});

onBeforeUnmount(() => {
  listRequestId += 1;
});
</script>

<style lang="scss" scoped>
.smart-publish-order {
  gap: 12px;
  overflow: auto;
  background-color: var(--el-fill-color-extra-light);

  .task-list-card {
    min-height: 0;
    padding: 0 16px 16px;
    background-color: var(--el-bg-color);
    border: 1px solid var(--el-border-color-lighter);
    border-radius: 8px;

    .task-tabs-row {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 16px;
      border-bottom: 1px solid var(--el-border-color-light);

      .task-tabs {
        flex: 1;
        min-width: 0;

        :deep(.el-tabs__header) {
          margin-bottom: 0;
        }

        :deep(.el-tabs__nav-wrap::after) {
          display: none;
        }

        .tab-label {
          display: inline-block;
          padding-right: 8px;
        }
      }
    }

    .task-name-cell,
    .progress-cell,
    .budget-cell,
    .status-time-cell {
      display: flex;
      flex-direction: column;
      gap: 3px;
    }

    .task-name-cell {
      .task-name {
        font-weight: 600;
        color: var(--el-text-color-primary);
      }
    }

    .task-cycle {
      white-space: nowrap;
    }

    .progress-cell {
      gap: 5px;
      line-height: 1.1;

      strong {
        color: var(--el-color-primary);
        line-height: 1.1;
      }

      .todo-count {
        font-size: 11px;
        font-weight: 400;
        line-height: 1.1;
        color: var(--el-text-color-secondary);

        b {
          font-size: inherit;
          font-weight: inherit;
        }

        &.is-empty {
          color: var(--el-text-color-placeholder);
        }
      }
    }

    .status-text {
      display: inline-flex;
      align-items: center;
      gap: 5px;
      font-size: 12px;
      font-weight: 500;
      line-height: 1;

      &::before {
        content: "";
        width: 6px;
        height: 6px;
        border-radius: 50%;
        background-color: currentColor;
        flex-shrink: 0;
      }

      &.status-running {
        color: var(--el-color-warning);
      }

      &.status-processing {
        color: var(--el-color-primary);
      }

      &.status-done {
        color: var(--el-color-success);
      }

      &.status-canceled {
        color: var(--el-text-color-placeholder);
      }
    }

    .task-description {
      font-size: 12px;
      font-weight: 500;

      &.is-warning {
        color: var(--el-color-warning-dark-2);
      }

      &.is-primary {
        color: var(--el-color-primary);
      }

      &.is-success {
        color: var(--el-color-success-dark-2);
      }

      &.is-info {
        color: var(--el-color-info-dark-2);
      }
    }

    .budget-cell {
      align-items: center;

      small {
        font-size: 12px;
        color: var(--el-text-color-secondary);
      }
    }

    .status-time-cell {
      align-items: center;

      span {
        font-size: 12px;
        color: var(--el-text-color-secondary);
      }

      small {
        color: var(--el-text-color-regular);
      }
    }
  }

  @media (max-width: 760px) {
    .task-list-card .task-tabs-row {
      align-items: flex-end;
    }
  }
}
</style>
