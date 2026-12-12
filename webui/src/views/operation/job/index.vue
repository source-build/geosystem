<template>
  <div class="job-page vertical-layout page-table-layout">
    <div class="inline-form filter-bar">
      <el-form :inline="true" size="small" @submit.prevent>
        <el-form-item label="关键词">
          <el-input
            v-model="queryParams.keyword"
            placeholder="任务标识、名称或说明"
            clearable
            style="width: 220px"
            @keyup.enter="handleSearch"
          />
        </el-form-item>
        <el-form-item label="服务标识">
          <el-select
            v-model="queryParams.service_code"
            placeholder="全部服务"
            clearable
            filterable
            :loading="serviceOptionsLoading"
            style="width: 180px"
            @change="handleSearch"
          >
            <el-option
              v-for="item in serviceOptions"
              :key="item.value"
              :label="item.label"
              :value="item.value"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="状态">
          <el-select
            v-model="queryParams.enabled"
            placeholder="全部"
            clearable
            style="width: 120px"
            @change="handleSearch"
          >
            <el-option label="已启用" :value="true" />
            <el-option label="已停用" :value="false" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" icon="Search" @click="handleSearch"
            >搜索</el-button
          >
          <el-button icon="Refresh" @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>
    </div>

    <div class="main">
      <div class="content">
        <div class="container-head justify-between mb-[10px]">
          <div class="container-head-column">
            <h5 class="container-label !mb-0">定时任务</h5>
            <span class="page-description">统一维护系统服务的定时任务配置</span>
          </div>
          <div class="container-head-actions flex items-center gap-[8px]">
            <el-button
              type="primary"
              icon="Plus"
              size="small"
              @click="openCreateDialog"
            >
              新增任务
            </el-button>
            <el-button
              icon="RefreshRight"
              circle
              size="small"
              :loading="loading"
              @click="queryListData"
            />
          </div>
        </div>

        <el-table
          v-loading="loading"
          :data="dataList"
          row-key="id"
          size="small"
          :cell-style="{ padding: '7px 0' }"
        >
          <el-table-column
            type="index"
            label="序号"
            width="60"
            align="center"
          />
          <el-table-column
            label="服务"
            prop="service_code"
            width="120"
            align="center"
          >
            <template #default="{ row }">
              <span class="code-chip">{{ row.service_code || "-" }}</span>
            </template>
          </el-table-column>
          <el-table-column
            label="任务标识"
            prop="job_code"
            min-width="220"
            show-overflow-tooltip
          >
            <template #default="{ row }">
              <span class="code-text">{{ row.job_code || "-" }}</span>
            </template>
          </el-table-column>
          <el-table-column
            label="任务名称"
            prop="job_name"
            min-width="180"
            show-overflow-tooltip
          >
            <template #default="{ row }">
              <span class="job-name">{{ row.job_name || "-" }}</span>
            </template>
          </el-table-column>
          <el-table-column
            label="Cron 表达式"
            prop="cron_spec"
            min-width="160"
            align="center"
          >
            <template #default="{ row }">
              <span class="cron-chip">{{ row.cron_spec || "-" }}</span>
            </template>
          </el-table-column>
          <el-table-column label="状态" width="110" align="center">
            <template #default="{ row }">
              <el-switch
                :model-value="row.enabled"
                :loading="statusLoadingId === row.id"
                inline-prompt
                active-text="启用"
                inactive-text="停用"
                style="
                  --el-switch-on-color: var(--el-color-success);
                  --el-switch-off-color: var(--el-color-danger);
                "
                @change="handleToggleStatus(row)"
              />
            </template>
          </el-table-column>
          <el-table-column
            label="说明"
            prop="description"
            min-width="220"
            show-overflow-tooltip
          >
            <template #default="{ row }">{{ row.description || "-" }}</template>
          </el-table-column>
          <el-table-column label="更新时间" width="165" align="center">
            <template #default="{ row }">{{
              formatTime(row.updated_at)
            }}</template>
          </el-table-column>
          <el-table-column
            label="操作"
            width="375"
            align="center"
            fixed="right"
          >
            <template #default="{ row }">
              <el-button
                link
                type="success"
                size="small"
                icon="VideoPlay"
                :loading="runLoadingId === row.id"
                @click="handleRunOnce(row)"
              >
                立即执行一次
              </el-button>
              <el-button
                link
                type="primary"
                size="small"
                icon="Edit"
                @click="openEditDialog(row)"
              >
                编辑
              </el-button>
              <el-button
                link
                type="info"
                size="small"
                icon="CopyDocument"
                @click="openCopyDialog(row)"
              >
                复制
              </el-button>
              <el-button
                link
                type="danger"
                size="small"
                icon="Delete"
                @click="handleDelete(row)"
              >
                删除
              </el-button>
            </template>
          </el-table-column>
        </el-table>

        <div class="footer-pagination-container">
          <el-pagination
            v-model:custom-page="queryParams.page"
            v-model:page-size="queryParams.page_size"
            :page-sizes="[10, 20, 30, 50]"
            layout="total, sizes, prev, pager, next, jumper"
            :total="dataListTotal"
            @size-change="queryListData"
            @custom-change="queryListData"
          />
        </div>
      </div>
    </div>

    <el-dialog
      v-model="dialogVisible"
      :title="isEditing ? '编辑定时任务' : '新增定时任务'"
      width="640px"
      destroy-on-close
      append-to-body
      align-center
    >
      <el-form ref="formRef" :model="form" :rules="rules" label-position="top">
        <el-row :gutter="15">
          <el-col :span="12">
            <el-form-item label="服务标识" prop="service_code">
              <el-select
                v-model="form.service_code"
                :disabled="isEditing"
                :loading="serviceOptionsLoading"
                filterable
                placeholder="请选择服务"
                style="width: 100%"
              >
                <el-option
                  v-for="item in serviceOptions"
                  :key="item.value"
                  :label="item.label"
                  :value="item.value"
                />
              </el-select>
              <div class="form-hint">服务信息来自系统已注册的 API 服务</div>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="任务标识" prop="job_code">
              <el-input
                v-model="form.job_code"
                :disabled="isEditing"
                maxlength="128"
                show-word-limit
                placeholder="请输入业务服务注册的任务标识"
              />
            </el-form-item>
          </el-col>
          <el-col :span="24">
            <el-form-item label="任务名称" prop="job_name">
              <el-input
                v-model="form.job_name"
                style="width: 100%"
                maxlength="128"
                show-word-limit
                placeholder="请输入任务名称"
              />
            </el-form-item>
          </el-col>
          <el-col :span="24">
            <el-form-item label="Cron 表达式" prop="cron_spec">
              <div class="cron-editor">
                <div class="cron-input-row">
                  <el-input
                    v-model="form.cron_spec"
                    style="width: 100%"
                    maxlength="128"
                    show-word-limit
                    placeholder="请输入五字段 Cron 表达式，例如 0 2 * * *"
                    @input="handleManualCronInput"
                  />
                  <div class="form-hint"
                    >支持自定义表达式；格式为：分 时 日 月 周</div
                  >
                </div>

                <div class="cron-quick-section">
                  <div class="cron-quick-title">
                    <span>快捷设置</span>
                    <span class="cron-quick-desc"
                      >选择后会自动回填上方表达式</span
                    >
                  </div>
                  <div class="cron-editor-row">
                    <el-select
                      v-model="cronEditor.mode"
                      style="width: 150px"
                      @change="handleCronModeChange"
                    >
                      <el-option label="每隔几分钟" value="interval" />
                      <el-option label="每小时" value="hourly" />
                      <el-option label="每天" value="daily" />
                      <el-option label="每周" value="weekly" />
                      <el-option label="每月" value="monthly" />
                      <el-option
                        v-if="cronEditor.mode === 'custom'"
                        label="自定义表达式"
                        value="custom"
                      />
                    </el-select>

                    <template v-if="cronEditor.mode === 'interval'">
                      <span
                        class="cron-editor-text"
                        style="
                          display: inline-flex;
                          margin: 0 6px;
                          padding: 0 2px;
                        "
                        >每</span
                      >
                      <el-select
                        v-model="cronEditor.interval"
                        style="width: 90px"
                        @change="updateCronSpec"
                      >
                        <el-option
                          v-for="item in minuteIntervals"
                          :key="item"
                          :label="`${item} 分钟`"
                          :value="item"
                        />
                      </el-select>
                    </template>

                    <template v-else-if="cronEditor.mode === 'hourly'">
                      <span
                        class="cron-editor-text"
                        style="
                          display: inline-flex;
                          margin: 0 6px;
                          padding: 0 2px;
                        "
                        >每小时的第</span
                      >
                      <el-select
                        v-model="cronEditor.minute"
                        style="width: 90px"
                        @change="updateCronSpec"
                      >
                        <el-option
                          v-for="item in minuteOptions"
                          :key="item"
                          :label="`${item} 分钟`"
                          :value="item"
                        />
                      </el-select>
                      <span
                        class="cron-editor-text"
                        style="
                          display: inline-flex;
                          margin: 0 6px;
                          padding: 0 2px;
                        "
                        >执行</span
                      >
                    </template>

                    <template v-else-if="cronEditor.mode === 'daily'">
                      <span
                        class="cron-editor-text daily-label"
                        style="
                          display: inline-flex;
                          margin: 0 6px;
                          padding: 0 2px;
                        "
                        >每天</span
                      >
                      <el-time-picker
                        v-model="cronEditor.time"
                        format="HH:mm"
                        value-format="HH:mm"
                        style="width: 120px"
                        placeholder="选择时间"
                        @change="updateCronSpec"
                      />
                      <span
                        class="cron-editor-text"
                        style="
                          display: inline-flex;
                          margin: 0 6px;
                          padding: 0 2px;
                        "
                        >执行</span
                      >
                    </template>

                    <template v-else-if="cronEditor.mode === 'weekly'">
                      <el-select
                        v-model="cronEditor.weekday"
                        style="width: 110px"
                        @change="updateCronSpec"
                      >
                        <el-option
                          v-for="item in weekdays"
                          :key="item.value"
                          :label="item.label"
                          :value="item.value"
                        />
                      </el-select>
                      <el-time-picker
                        v-model="cronEditor.time"
                        format="HH:mm"
                        value-format="HH:mm"
                        style="width: 120px"
                        placeholder="选择时间"
                        @change="updateCronSpec"
                      />
                      <span
                        class="cron-editor-text"
                        style="
                          display: inline-flex;
                          margin: 0 6px;
                          padding: 0 2px;
                        "
                        >执行</span
                      >
                    </template>

                    <template v-else-if="cronEditor.mode === 'monthly'">
                      <el-select
                        v-model="cronEditor.dayOfMonth"
                        style="width: 110px"
                        @change="updateCronSpec"
                      >
                        <el-option
                          v-for="item in monthDays"
                          :key="item"
                          :label="`每月 ${item} 日`"
                          :value="item"
                        />
                      </el-select>
                      <el-time-picker
                        v-model="cronEditor.time"
                        format="HH:mm"
                        value-format="HH:mm"
                        style="width: 120px"
                        placeholder="选择时间"
                        @change="updateCronSpec"
                      />
                      <span
                        class="cron-editor-text"
                        style="
                          display: inline-flex;
                          margin: 0 6px;
                          padding: 0 2px;
                        "
                        >执行</span
                      >
                    </template>
                  </div>
                </div>

                <div
                  v-if="cronEditor.mode === 'custom'"
                  class="cron-custom-tip"
                >
                  当前使用自定义表达式；可以直接编辑上方输入框，也可以选择快捷规则重新生成。
                </div>
              </div>
            </el-form-item>
          </el-col>
          <el-col :span="24">
            <el-form-item label="启用状态" prop="enabled">
              <el-switch
                v-model="form.enabled"
                inline-prompt
                active-text="启用"
                inactive-text="停用"
                style="
                  --el-switch-on-color: var(--el-color-success);
                  --el-switch-off-color: var(--el-color-danger);
                "
              />
            </el-form-item>
          </el-col>
          <el-col :span="24">
            <el-form-item label="任务说明" prop="description">
              <el-input
                v-model="form.description"
                type="textarea"
                :rows="3"
                maxlength="512"
                show-word-limit
                resize="none"
                placeholder="请输入任务说明（选填）"
              />
            </el-form-item>
          </el-col>
        </el-row>
        <div v-if="isEditing" class="version-tip">
          当前配置版本：{{
            form.version
          }}。提交时会校验版本，避免覆盖其他管理员的修改。
        </div>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitLoading" @click="submitForm"
          >保存</el-button
        >
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts" name="job">
import dayjs from "dayjs";
import { ElMessageBox, type FormInstance, type FormRules } from "element-plus";
import {
  createSystemJob,
  deleteSystemJob,
  getSystemJobDetail,
  querySystemJobList,
  runSystemJob,
  startSystemJob,
  stopSystemJob,
  updateSystemJob,
  type SystemJob,
} from "@/api/system/job";
import { queryAPIResourceList } from "@/api/system/permissionManage";

interface ServiceOption {
  label: string;
  value: string;
}

const loading = ref(false);
const serviceOptionsLoading = ref(false);
const serviceOptions = ref<ServiceOption[]>([]);
const dataList = ref<SystemJob[]>([]);
const dataListTotal = ref(0);
const statusLoadingId = ref<number | null>(null);
const runLoadingId = ref<number | null>(null);
const submitLoading = ref(false);
const queryParams = ref({
  keyword: "",
  service_code: "",
  enabled: undefined as boolean | undefined,
  page: 1,
  page_size: 20,
});

const dialogVisible = ref(false);
const formRef = ref<FormInstance>();
const form = ref(createEmptyForm());
const isEditing = computed(() => Boolean(form.value.id));

type CronEditorMode =
  "interval" | "hourly" | "daily" | "weekly" | "monthly" | "custom";

const minuteIntervals = [5, 10, 15, 30];
const minuteOptions = Array.from({ length: 60 }, (_, index) => index);
const monthDays = Array.from({ length: 31 }, (_, index) => index + 1);
const weekdays = [
  { label: "周一", value: 1 },
  { label: "周二", value: 2 },
  { label: "周三", value: 3 },
  { label: "周四", value: 4 },
  { label: "周五", value: 5 },
  { label: "周六", value: 6 },
  { label: "周日", value: 0 },
];

const cronEditor = reactive<{
  mode: CronEditorMode;
  interval: number;
  minute: number;
  time: string;
  weekday: number;
  dayOfMonth: number;
}>({
  mode: "daily",
  interval: 5,
  minute: 0,
  time: "02:00",
  weekday: 1,
  dayOfMonth: 1,
});

const rules: FormRules = {
  service_code: [{ required: true, message: "请选择服务", trigger: "change" }],
  job_code: [
    { required: true, message: "请输入任务标识", trigger: "blur" },
    {
      pattern: /^[a-z0-9_-]+$/,
      message: "只允许小写字母、数字、下划线和短横线",
      trigger: "blur",
    },
  ],
  job_name: [{ required: true, message: "请输入任务名称", trigger: "blur" }],
  cron_spec: [
    { required: true, message: "请输入 Cron 表达式", trigger: "blur" },
  ],
};

function createEmptyForm() {
  return {
    id: undefined as number | undefined,
    service_code: "",
    job_code: "",
    job_name: "",
    cron_spec: "0 2 * * *",
    enabled: false,
    version: 0,
    description: "",
  };
}

const getTimeParts = (time: string) => {
  const [hour, minute] = (time || "02:00").split(":").map(Number);
  return {
    hour: Number.isFinite(hour) ? hour : 2,
    minute: Number.isFinite(minute) ? minute : 0,
  };
};

const updateCronSpec = () => {
  const { hour, minute } = getTimeParts(cronEditor.time);
  switch (cronEditor.mode) {
    case "interval":
      form.value.cron_spec = `*/${cronEditor.interval} * * * *`;
      break;
    case "hourly":
      form.value.cron_spec = `${cronEditor.minute} * * * *`;
      break;
    case "daily":
      form.value.cron_spec = `${minute} ${hour} * * *`;
      break;
    case "weekly":
      form.value.cron_spec = `${minute} ${hour} * * ${cronEditor.weekday}`;
      break;
    case "monthly":
      form.value.cron_spec = `${minute} ${hour} ${cronEditor.dayOfMonth} * *`;
      break;
  }
};

const handleCronModeChange = () => {
  if (cronEditor.mode !== "custom") updateCronSpec();
};

const handleManualCronInput = () => {
  cronEditor.mode = "custom";
};

const applyCronEditor = (spec: string) => {
  const parts = (spec || "").trim().split(/\s+/);
  const [minutePart, hourPart, dayPart, monthPart, weekdayPart] = parts;
  const minute = Number(minutePart);
  const hour = Number(hourPart);

  if (
    parts.length === 5 &&
    /^\*\/\d+$/.test(minutePart) &&
    hourPart === "*" &&
    dayPart === "*" &&
    monthPart === "*" &&
    weekdayPart === "*"
  ) {
    cronEditor.mode = "interval";
    cronEditor.interval = Number(minutePart.slice(2)) || 5;
    return;
  }
  if (
    parts.length === 5 &&
    Number.isInteger(minute) &&
    hourPart === "*" &&
    dayPart === "*" &&
    monthPart === "*" &&
    weekdayPart === "*"
  ) {
    cronEditor.mode = "hourly";
    cronEditor.minute = Math.min(Math.max(minute, 0), 59);
    return;
  }
  if (
    parts.length === 5 &&
    Number.isInteger(minute) &&
    Number.isInteger(hour) &&
    dayPart === "*" &&
    monthPart === "*" &&
    weekdayPart === "*"
  ) {
    cronEditor.mode = "daily";
    cronEditor.time = `${String(Math.min(Math.max(hour, 0), 23)).padStart(2, "0")}:${String(Math.min(Math.max(minute, 0), 59)).padStart(2, "0")}`;
    return;
  }
  if (
    parts.length === 5 &&
    Number.isInteger(minute) &&
    Number.isInteger(hour) &&
    dayPart === "*" &&
    monthPart === "*" &&
    /^(?:0|[1-7])$/.test(weekdayPart)
  ) {
    cronEditor.mode = "weekly";
    cronEditor.weekday = Number(weekdayPart);
    cronEditor.time = `${String(Math.min(Math.max(hour, 0), 23)).padStart(2, "0")}:${String(Math.min(Math.max(minute, 0), 59)).padStart(2, "0")}`;
    return;
  }
  if (
    parts.length === 5 &&
    Number.isInteger(minute) &&
    Number.isInteger(hour) &&
    /^(?:[1-9]|[12]\d|3[01])$/.test(dayPart) &&
    monthPart === "*" &&
    weekdayPart === "*"
  ) {
    cronEditor.mode = "monthly";
    cronEditor.dayOfMonth = Number(dayPart);
    cronEditor.time = `${String(Math.min(Math.max(hour, 0), 23)).padStart(2, "0")}:${String(Math.min(Math.max(minute, 0), 59)).padStart(2, "0")}`;
    return;
  }

  cronEditor.mode = "custom";
};

const formatTime = (value?: string) =>
  value ? dayjs(value).format("YYYY-MM-DD HH:mm:ss") : "-";

const handleSearch = () => {
  queryParams.value.page = 1;
  queryListData();
};

const handleReset = () => {
  queryParams.value = {
    keyword: "",
    service_code: "",
    enabled: undefined,
    page: 1,
    page_size: 20,
  };
  queryListData();
};

const loadServiceOptions = async () => {
  if (serviceOptionsLoading.value) return;

  serviceOptionsLoading.value = true;
  try {
    const { data: response }: any = await queryAPIResourceList();
    const result = response?.result || {};
    const rows = Array.isArray(result.rows) ? result.rows : [];
    let serviceNameMap: Record<string, string> = {};

    if (typeof result.map === "string" && result.map) {
      try {
        serviceNameMap = JSON.parse(result.map);
      } catch {
        serviceNameMap = {};
      }
    } else if (result.map && typeof result.map === "object") {
      serviceNameMap = result.map;
    }

    const optionMap = new Map<string, ServiceOption>();
    rows.forEach((item: any) => {
      const serviceCode = String(item?.service || "").trim();
      if (!serviceCode || optionMap.has(serviceCode)) return;

      const serviceName =
        serviceNameMap[serviceCode] || item?.serviceName || "";
      optionMap.set(serviceCode, {
        value: serviceCode,
        label: serviceName ? `${serviceName}（${serviceCode}）` : serviceCode,
      });
    });
    serviceOptions.value = Array.from(optionMap.values());
  } catch (error: any) {
    serviceOptions.value = [];
    showToastFail(error?.err_msg || "获取服务列表失败");
  } finally {
    serviceOptionsLoading.value = false;
  }
};

const openCreateDialog = () => {
  form.value = createEmptyForm();
  applyCronEditor(form.value.cron_spec);
  dialogVisible.value = true;
  if (!serviceOptions.value.length) loadServiceOptions();
};

const openCopyDialog = (row: SystemJob) => {
  form.value = {
    ...createEmptyForm(),
    service_code: row.service_code || "",
    job_code: row.job_code || "",
    job_name: row.job_name || "",
    cron_spec: row.cron_spec || "0 2 * * *",
    enabled: row.enabled === true,
    description: row.description || "",
  };
  applyCronEditor(form.value.cron_spec);
  dialogVisible.value = true;
  if (!serviceOptions.value.length) loadServiceOptions();
};

const openEditDialog = async (row: SystemJob) => {
  showLoading("加载任务详情...");
  try {
    const { data: response } = await getSystemJobDetail(row.id);
    const detail = response?.result;
    if (!detail) {
      showToastFail("未获取到任务详情");
      return;
    }
    form.value = {
      id: detail.id,
      service_code: detail.service_code || "",
      job_code: detail.job_code || "",
      job_name: detail.job_name || "",
      cron_spec: detail.cron_spec || "",
      enabled: detail.enabled === true,
      version: Number(detail.version) || 0,
      description: detail.description || "",
    };
    applyCronEditor(form.value.cron_spec);
    dialogVisible.value = true;
  } catch (error: any) {
    showToastFail(error?.err_msg || "获取任务详情失败");
  } finally {
    hideLoading();
  }
};

const submitForm = async () => {
  if (!formRef.value) return;
  try {
    await formRef.value.validate();
  } catch {
    return;
  }

  submitLoading.value = true;
  showLoading(isEditing.value ? "保存中..." : "创建中...");
  try {
    if (isEditing.value && form.value.id !== undefined) {
      await updateSystemJob(form.value.id, {
        job_name: form.value.job_name,
        cron_spec: form.value.cron_spec,
        enabled: form.value.enabled,
        version: form.value.version,
        description: form.value.description,
      });
      showToastOk("保存成功");
    } else {
      await createSystemJob({
        service_code: form.value.service_code,
        job_code: form.value.job_code,
        job_name: form.value.job_name,
        cron_spec: form.value.cron_spec,
        enabled: form.value.enabled,
        description: form.value.description,
      });
      showToastOk("创建成功");
      queryParams.value.page = 1;
    }
    dialogVisible.value = false;
    queryListData();
  } catch (error: any) {
    showToastFail(error?.err_msg || "操作失败");
  } finally {
    submitLoading.value = false;
    hideLoading();
  }
};

const handleRunOnce = async (row: SystemJob) => {
  if (runLoadingId.value !== null) return;

  try {
    await ElMessageBox.confirm(
      `确定立即执行一次定时任务「${row.job_name || row.job_code}」吗？`,
      "执行确认",
      {
        confirmButtonText: "立即执行",
        cancelButtonText: "取消",
        type: "warning",
      },
    );
  } catch {
    return;
  }

  runLoadingId.value = row.id;
  showLoading("正在触发任务...");
  try {
    await runSystemJob(row.id);
    showToastOk("已触发执行");
  } catch (error: any) {
    showToastFail(error?.err_msg || "任务执行失败");
  } finally {
    runLoadingId.value = null;
    hideLoading();
  }
};

const handleToggleStatus = async (row: SystemJob) => {
  if (statusLoadingId.value !== null) return;

  const nextEnabled = !row.enabled;
  statusLoadingId.value = row.id;
  showLoading(nextEnabled ? "启用中..." : "停用中...");
  try {
    const response = nextEnabled
      ? await startSystemJob(row.id)
      : await stopSystemJob(row.id);
    const result = response?.data?.result;
    row.enabled = result?.enabled ?? nextEnabled;
    if (result?.version !== undefined) row.version = Number(result.version);
    showToastOk(row.enabled ? "已启用" : "已停用");
  } catch (error: any) {
    showToastFail(error?.err_msg || "状态更新失败");
  } finally {
    statusLoadingId.value = null;
    hideLoading();
  }
};

const handleDelete = async (row: SystemJob) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除定时任务「${row.job_name || row.job_code}」吗？删除后不可恢复。`,
      "删除确认",
      {
        confirmButtonText: "删除",
        cancelButtonText: "取消",
        type: "warning",
        confirmButtonType: "danger",
      },
    );
  } catch {
    return;
  }

  showLoading("删除中...");
  try {
    await deleteSystemJob(row.id);
    showToastOk("已删除");
    const restCount = dataList.value.length - 1;
    if (restCount === 0 && queryParams.value.page > 1)
      queryParams.value.page -= 1;
    queryListData();
  } catch (error: any) {
    showToastFail(error?.err_msg || "删除失败");
  } finally {
    hideLoading();
  }
};

async function queryListData() {
  loading.value = true;
  try {
    const params = {
      page: queryParams.value.page,
      page_size: queryParams.value.page_size,
      keyword: queryParams.value.keyword || undefined,
      service_code: queryParams.value.service_code || undefined,
      enabled: queryParams.value.enabled,
    };
    const { data: response } = await querySystemJobList(params);
    const result = response?.result || {};
    dataList.value = result.rows || [];
    dataListTotal.value = Number(result.total) || 0;
  } catch (error: any) {
    showToastFail(error?.err_msg || "获取定时任务列表失败");
    dataList.value = [];
    dataListTotal.value = 0;
  } finally {
    loading.value = false;
  }
}

onMounted(() => {
  queryListData();
  loadServiceOptions();
});
</script>

<style lang="scss" scoped>
.job-page {
  .filter-bar {
    flex-shrink: 0;
    margin-bottom: 10px;
  }

  .main,
  .content {
    min-height: 0;
  }

  .content {
    overflow: hidden;
  }

  .container-head-column {
    display: flex;
    align-items: baseline;
    gap: 10px;
  }

  .page-description {
    color: var(--el-text-color-secondary);
    font-size: 12px;
  }

  .code-chip,
  .cron-chip {
    display: inline-flex;
    align-items: center;
    padding: 4px 8px;
    border-radius: 6px;
    font-family: "SFMono-Regular", Consolas, monospace;
    font-size: 12px;
    line-height: 1;
  }

  .code-chip {
    color: var(--el-color-primary);
    background: var(--el-color-primary-light-9);
  }

  .cron-chip {
    color: var(--el-color-warning-dark-2);
    background: var(--el-color-warning-light-9);
  }

  .code-text {
    color: var(--el-text-color-secondary);
    font-family: "SFMono-Regular", Consolas, monospace;
    font-size: 12px;
  }

  .job-name {
    color: var(--el-text-color-primary);
    font-weight: 500;
  }

  .cron-editor {
    display: flex;
    flex-direction: column;
    width: 100%;
    gap: 14px;

    .cron-input-row {
      display: flex;
      flex-direction: column;
      width: 100%;
      gap: 5px;
    }

    .cron-quick-section {
      display: flex;
      flex-direction: column;
      gap: 8px;
      padding: 10px 12px;
      border-radius: 8px;
      background: var(--el-fill-color-lighter);
    }

    .cron-quick-title {
      display: flex;
      align-items: center;
      flex-wrap: wrap;
      gap: 8px;
      color: var(--el-text-color-primary);
      font-size: 13px;
      font-weight: 500;
    }

    .cron-quick-desc {
      color: var(--el-text-color-secondary);
      font-size: 12px;
      font-weight: 400;
    }

    .cron-editor-row {
      display: flex;
      align-items: center;
      flex-wrap: wrap;
      column-gap: 8px;
      row-gap: 8px;
    }

    .cron-editor-text {
      display: inline-flex;
      flex: 0 0 auto;
      align-items: center;
      min-width: 28px;
      margin-inline: 2px;
      padding-inline: 2px;
      color: var(--el-text-color-regular);
      font-size: 13px;
      line-height: 32px;
      white-space: nowrap;
    }

    .cron-custom-tip {
      margin-top: 8px;
      padding: 7px 10px;
      border-radius: 6px;
      color: var(--el-color-warning-dark-2);
      background: var(--el-color-warning-light-9);
      font-size: 12px;
      line-height: 1.5;
    }

    .cron-preview {
      display: flex;
      align-items: center;
      gap: 6px;
      margin-top: 8px;
      color: var(--el-text-color-secondary);
      font-size: 12px;
    }

    .cron-preview-value {
      padding: 3px 7px;
      border-radius: 4px;
      color: var(--el-color-primary);
      background: var(--el-color-primary-light-9);
      font-family: "SFMono-Regular", Consolas, monospace;
    }
  }

  .form-hint,
  .version-tip {
    color: var(--el-text-color-secondary);
    font-size: 12px;
    line-height: 1.5;
  }

  .form-hint {
    margin-top: 4px;
  }

  .version-tip {
    padding: 8px 10px;
    border-radius: 6px;
    background: var(--el-fill-color-light);
  }
}
</style>
