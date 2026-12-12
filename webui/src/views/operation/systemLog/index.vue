<template>
  <div class="system-log-page vertical-layout page-table-layout">
    <div class="inline-form filter-bar">
      <el-form :inline="true" size="small" @submit.prevent>
        <el-form-item label="关键词">
          <el-input
            v-model="queryParams.keyword"
            placeholder="搜索日志正文"
            clearable
            style="width: 150px"
            @keyup.enter="handleSearch"
          />
        </el-form-item>
        <el-form-item label="服务名称">
          <el-input
            v-model="queryParams.service_name"
            placeholder="请输入服务名称"
            clearable
            style="width: 140px"
            @keyup.enter="handleSearch"
          />
        </el-form-item>
        <el-form-item label="服务类型">
          <el-select
            v-model="queryParams.service_role"
            placeholder="请选择"
            clearable
            style="width: 100px"
            @change="handleSearch"
          >
            <el-option label="api" value="api" />
            <el-option label="rpc" value="rpc" />
          </el-select>
        </el-form-item>
        <el-form-item label="日志来源">
          <el-input
            v-model="queryParams.log_source"
            placeholder="如 app"
            clearable
            style="width: 100px"
            @keyup.enter="handleSearch"
          />
        </el-form-item>
        <el-form-item label="日志级别">
          <el-select
            v-model="queryParams.level"
            placeholder="级别"
            clearable
            style="width: 100px"
            @change="handleSearch"
          >
            <el-option label="DEBUG" value="debug">
              <span class="level-option level-option-debug">DEBUG</span>
            </el-option>
            <el-option label="INFO" value="info">
              <span class="level-option level-option-info">INFO</span>
            </el-option>
            <el-option label="WARN" value="warn">
              <span class="level-option level-option-warn">WARN</span>
            </el-option>
            <el-option label="ERROR" value="error">
              <span class="level-option level-option-error">ERROR</span>
            </el-option>
          </el-select>
        </el-form-item>
        <el-form-item label="时间范围">
          <el-date-picker
            v-model="queryParams.time_range"
            type="datetimerange"
            range-separator="至"
            start-placeholder="开始时间"
            end-placeholder="结束时间"
            value-format="YYYY-MM-DD HH:mm:ss"
            style="width: 340px"
          />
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
            <h5 class="container-label !mb-0">系统日志</h5>
            <span></span>
          </div>
          <el-button
            icon="RefreshRight"
            circle
            size="small"
            :loading="loading"
            @click="queryListData"
          />
        </div>

        <el-table
          v-loading="loading"
          :data="dataList"
          :row-class-name="getLogRowClass"
          row-key="_id"
          size="small"
          :cell-style="{ padding: '7px 0' }"
        >
          <el-table-column
            type="index"
            label="序号"
            width="60"
            align="center"
          />
          <el-table-column label="采集时间" width="160" align="center">
            <template #default="{ row }">{{
              formatTime(row._source?.["@timestamp"])
            }}</template>
          </el-table-column>
          <el-table-column label="日志时间" width="160" align="center">
            <template #default="{ row }">{{
              getLogTime(row._source?.log?.content)
            }}</template>
          </el-table-column>
          <el-table-column label="时间" width="90" align="center">
            <template #default="{ row }">{{
              getLogRelativeTime(row._source?.log?.content)
            }}</template>
          </el-table-column>
          <el-table-column label="服务名称" width="105" show-overflow-tooltip>
            <template #default="{ row }">
              <span class="service-name">
                <i class="service-dot" />
                {{ row._source?.service?.name || "-" }}
              </span>
            </template>
          </el-table-column>
          <el-table-column label="类型" width="60" align="center">
            <template #default="{ row }">{{
              row._source?.service?.role || "-"
            }}</template>
          </el-table-column>
          <el-table-column label="来源" width="80" align="center">
            <template #default="{ row }">{{
              row._source?.log?.source || "-"
            }}</template>
          </el-table-column>
          <el-table-column label="级别" width="70" align="center">
            <template #default="{ row }">{{
              getLogLevel(row._source?.log?.content)?.toUpperCase() || "-"
            }}</template>
          </el-table-column>
          <el-table-column
            label="日志内容(点击查看详情)"
            min-width="620"
            show-overflow-tooltip
          >
            <template #default="{ row }">
              <span class="log-content" @click="handleLogContentClick(row)">
                {{ getLogContent(row._source?.log?.content) }}
              </span>
            </template>
          </el-table-column>
          <el-table-column label="Caller" min-width="220" show-overflow-tooltip>
            <template #default="{ row }">
              <span class="caller-text">{{
                getLogCaller(
                  row._source?.log?.content,
                  row._source?.log?.source,
                )
              }}</span>
            </template>
          </el-table-column>
          <el-table-column
            label="日志文件"
            min-width="220"
            show-overflow-tooltip
          >
            <template #default="{ row }">
              <span class="file-path">{{
                row._source?.log?.file?.path ||
                row._source?.log?.file?.name ||
                "-"
              }}</span>
            </template>
          </el-table-column>
          <el-table-column label="主机" width="110" show-overflow-tooltip>
            <template #default="{ row }">{{
              row._source?.host?.name || "-"
            }}</template>
          </el-table-column>
        </el-table>

        <div class="footer-pagination-container">
          <el-pagination
            v-model:current-page="queryParams.page"
            :page-size="queryParams.page_size"
            layout="total, prev, pager, next, jumper"
            :total="dataListTotal"
            @current-change="queryListData"
          />
        </div>
      </div>
    </div>

    <el-dialog
      v-model="previewDialogShow"
      title="日志详情"
      width="min(960px, 92vw)"
    >
      <div class="log-preview">
        <div class="preview-meta">
          <span
            >采集时间：{{
              formatTime(previewLog?._source?.["@timestamp"])
            }}</span
          >
          <span
            >日志时间：{{ getLogTime(previewLog?._source?.log?.content) }}</span
          >
          <span>服务：{{ previewLog?._source?.service?.name || "-" }}</span>
          <span>服务类型：{{ previewLog?._source?.service?.role || "-" }}</span>
          <span
            >级别：{{
              getLogLevel(previewLog?._source?.log?.content) || "未识别"
            }}</span
          >
        </div>
        <div class="preview-content">
          <VueJsonPretty
            v-if="previewJsonData !== null"
            :data="previewJsonData"
            :deep="2"
            show-length
            show-line
            show-double-quotes
          />
          <pre v-else class="plain-preview-content">{{
            previewLog?._source?.log?.content || "-"
          }}</pre>
        </div>

        <div v-if="previewLog" class="full-item-preview">
          <div class="full-item-title">完整日志记录</div>
          <div class="full-item-content">
            <VueJsonPretty
              :data="previewLog"
              :deep="2"
              show-icon
              show-length
              show-line
              show-double-quotes
            />
          </div>
        </div>
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts" name="systemLog">
import VueJsonPretty from "vue-json-pretty";
import "vue-json-pretty/lib/styles.css";
import dayjs from "dayjs";
import relativeTime from "dayjs/plugin/relativeTime";
import "dayjs/locale/zh-cn";
import { querySystemLogList, type SystemLogHit } from "@/api/system/log";

dayjs.extend(relativeTime);

type TimeRange = [string, string] | [];

const loading = ref(false);
const dataList = ref<SystemLogHit[]>([]);
const dataListTotal = ref(0);
const previewDialogShow = ref(false);
const previewLog = ref<SystemLogHit>();
const queryParams = ref({
  keyword: "",
  service_name: "",
  service_role: "",
  log_source: "",
  level: "",
  time_range: [] as TimeRange,
  page: 1,
  page_size: 100,
});

const previewJsonData = computed(() => {
  const content = previewLog.value?._source?.log?.content;
  if (!content) return null;

  try {
    return JSON.parse(content);
  } catch {
    return null;
  }
});

const formatTime = (value?: string) =>
  value ? dayjs(value).format("YYYY-MM-DD HH:mm:ss") : "-";

const formatRelativeTime = (value?: string) => {
  if (!value || value === "-") return "-";
  const time = dayjs(value);
  return time.isValid() ? time.locale("zh-cn").fromNow() : "-";
};

const handleSearch = () => {
  queryParams.value.page = 1;
  queryListData();
};

const handleReset = () => {
  queryParams.value = {
    keyword: "",
    service_name: "",
    service_role: "",
    log_source: "",
    time_range: [],
    page: 1,
    page_size: 100,
  };
  queryListData();
};

const handleLogContentClick = (row: SystemLogHit) => {
  if (window.getSelection()?.toString()) return;
  openPreviewDialog(row);
};

const openPreviewDialog = (row: SystemLogHit) => {
  previewLog.value = row;
  previewDialogShow.value = true;
};

const parseLogContent = (content?: string) => {
  if (!content) return {};

  try {
    const data = JSON.parse(content);
    return data && typeof data === "object" ? data : {};
  } catch {
    return {};
  }
};

const getLogContent = (content?: string) => {
  if (!content) return "-";

  const data = parseLogContent(content);
  const text = [
    data.content,
    data.message,
    data.msg,
    data.log?.content,
    data.data?.content,
  ].find((item) => typeof item === "string" && item.trim());
  return text || content;
};

const getLogCaller = (content?: string, logSource?: string) => {
  const data = parseLogContent(content);
  const source = logSource?.toLowerCase();
  const caller =
    source === "mysql" || source === "postgres"
      ? data.source || data.log?.source || data.data?.source
      : data.caller || data.log?.caller || data.data?.caller;
  return typeof caller === "string" && caller ? caller : "-";
};

const getLogTime = (content?: string) => {
  if (!content) return "-";

  const data = parseLogContent(content);
  const value = data.ts || data.timestamp || data.time || data.datetime;
  if (typeof value === "string") return formatTime(value);
  if (typeof value === "number")
    return dayjs(value).format("YYYY-MM-DD HH:mm:ss");

  const match = content.match(
    /\b20\d{2}[-/]\d{2}[-/]\d{2}[ T]\d{2}:\d{2}:\d{2}(?:\.\d{1,6})?(?:Z|[+-]\d{2}:?\d{2})?\b/,
  );
  return match?.[0] || "-";
};

const getLogRelativeTime = (content?: string) =>
  formatRelativeTime(getLogTime(content));

const getLogLevel = (content?: string) => {
  if (!content) return "";

  const data = parseLogContent(content);
  const levelValue = data.level || data.log?.level || data.data?.level;
  const level =
    typeof levelValue === "string"
      ? levelValue
      : content.match(
          /(?:["']?level["']?\s*[:=]\s*["']?|\[)(trace|debug|info|warn(?:ing)?|error|fatal)/i,
        )?.[1] || "";
  const normalizedLevel = level.toLowerCase();
  return normalizedLevel === "warning" ? "warn" : normalizedLevel;
};

const getLogRowClass = ({ row }: { row: SystemLogHit }) => {
  const level = getLogLevel(row._source?.log?.content);
  return level ? `log-level-${level}` : "";
};

function formatQueryTime(value?: string) {
  if (!value) return undefined;
  const time = new Date(value.replace(" ", "T"));
  return Number.isNaN(time.getTime()) ? undefined : time.toISOString();
}

const formatQueryLevel = (value?: string) => {
  const level = value?.trim().toLowerCase() || "";
  if (!level) return undefined;
  return level === "warning" || level === "warm" ? "warn" : level;
};

async function queryListData() {
  loading.value = true;
  try {
    const [startTime, endTime] = queryParams.value.time_range;
    const params: any = {
      page: queryParams.value.page,
      page_size: queryParams.value.page_size,
      keyword: queryParams.value.keyword || undefined,
      service_name: queryParams.value.service_name || undefined,
      service_role: queryParams.value.service_role || undefined,
      log_source: queryParams.value.log_source || undefined,
      level: formatQueryLevel(queryParams.value.level),
      start_time: formatQueryTime(startTime),
      end_time: formatQueryTime(endTime),
    };
    const { data: response } = await querySystemLogList(params);
    const result = response?.result || {};
    dataList.value = Array.isArray(result.rows) ? result.rows : [];
    dataListTotal.value = Number(result.total) || 0;
  } catch (error: any) {
    showToastFail(error?.err_msg || "获取系统日志列表失败");
    dataList.value = [];
    dataListTotal.value = 0;
  } finally {
    loading.value = false;
  }
}

onMounted(() => {
  queryListData();
});
</script>

<style lang="scss" scoped>
.system-log-page {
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

  .level-option {
    font-family: "SFMono-Regular", Consolas, monospace;
    font-size: 12px;
    font-weight: 600;

    &.level-option-debug {
      color: var(--el-text-color-secondary);
    }

    &.level-option-info {
      color: var(--el-color-primary);
    }

    &.level-option-warn {
      color: var(--el-color-warning);
    }

    &.level-option-error {
      color: var(--el-color-danger);
    }
  }

  .service-name {
    display: inline-flex;
    align-items: center;
    gap: 7px;
    color: inherit;
    font-size: 13px;
    font-weight: 500;

    .service-dot {
      display: inline-block;
      flex: 0 0 auto;
      width: 7px;
      height: 7px;
      border-radius: 50%;
      background: currentColor;
    }
  }

  .log-content {
    display: block;
    width: 100%;
    overflow: hidden;
    padding: 0;
    border: 0;
    color: inherit;
    background: transparent;
    cursor: pointer;
    font-family: "SFMono-Regular", Consolas, monospace;
    font-size: 12px;
    line-height: inherit;
    text-align: left;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .log-content {
    user-select: text;
  }

  .caller-text,
  .file-path {
    color: inherit;
    font-family: "SFMono-Regular", Consolas, monospace;
    font-size: 12px;
  }

  .log-preview {
    display: flex;
    flex-direction: column;
    gap: 12px;

    .preview-meta {
      display: flex;
      flex-wrap: wrap;
      gap: 12px 28px;
      padding: 2px 0 6px;
      color: var(--el-text-color-secondary);
      font-size: 13px;
      line-height: 1.6;

      span {
        display: inline-flex;
        align-items: center;
        min-height: 22px;
      }
    }

    .preview-content {
      width: 100%;
      max-width: 100%;
      min-width: 0;
      max-height: 55vh;
      box-sizing: border-box;
      margin: 0;
      padding: 14px;
      overflow: auto;
      border-radius: 8px;
      color: var(--el-text-color-primary);
      background: var(--el-fill-color-light);
      font-family: "SFMono-Regular", Consolas, monospace;
      font-size: 13px;
      line-height: 1.7;
      :deep(.vjs-value) {
        overflow-wrap: anywhere;
        white-space: pre-wrap;
        word-break: break-all;
      }

      .plain-preview-content {
        margin: 0;
        overflow-wrap: anywhere;
        white-space: pre-wrap;
        word-break: break-all;
      }

      .full-item-preview {
        display: flex;
        flex-direction: column;
        gap: 8px;
        min-width: 0;

        .full-item-title {
          color: var(--el-text-color-primary);
          font-size: 14px;
          font-weight: 600;
        }

        .full-item-content {
          max-height: 55vh;
          padding: 14px;
          overflow: auto;
          border-radius: 8px;
          color: var(--el-text-color-primary);
          background: var(--el-fill-color-light);
          font-family: "SFMono-Regular", Consolas, monospace;
          font-size: 13px;
          line-height: 1.7;

          :deep(.vjs-value) {
            overflow-wrap: anywhere;
            white-space: pre-wrap;
            word-break: break-all;
          }
        }
      }
    }
  }

  :deep(.el-table__row.log-level-fatal .el-table__cell),
  :deep(.el-table__row.log-level-error .el-table__cell) {
    color: var(--el-color-danger);
  }

  :deep(.el-table__row.log-level-warn .el-table__cell) {
    color: var(--el-color-warning);
  }

  :deep(.el-table__row.log-level-debug .el-table__cell) {
    color: var(--el-text-color-secondary);
  }

  :deep(.el-table__row.log-level-trace .el-table__cell) {
    color: var(--el-text-color-placeholder);
  }
}
</style>
