<template>
  <div class="vertical-layout page-table-layout">
    <div class="main type-layout">
      <div class="type-sidebar">
        <div class="sidebar-title">维度</div>
        <div
          class="sidebar-item"
          :class="{ active: !queryParams.type }"
          @click="selectType(undefined)"
        >
          <el-icon>
            <Grid />
          </el-icon>
          <span>全部</span>
        </div>
        <div
          v-for="t in typeDicts"
          :key="t.value"
          class="sidebar-item"
          :class="{ active: queryParams.type === t.value }"
          @click="selectType(t.value)"
        >
          <span class="sidebar-dot" :class="typeColorClass(t.value)"></span>
          <span>{{ t.label }}</span>
        </div>
      </div>
      <div class="content">
        <div class="inline-form flex" style="padding: 0">
          <el-form :inline="true" size="small">
            <el-form-item label="名称">
              <el-input
                v-model="queryParams.name"
                placeholder="请输入名称"
                clearable
                style="width: 180px"
                @clear="handleSearch"
                @keyup.enter.native="handleSearch"
              />
            </el-form-item>
            <el-form-item label="状态">
              <el-select
                v-model="queryParams.status"
                placeholder="全部"
                clearable
                style="width: 120px"
                @change="handleSearch"
              >
                <el-option label="启用" :value="1" />
                <el-option label="禁用" :value="0" />
              </el-select>
            </el-form-item>
            <el-form-item>
              <el-button type="primary" icon="Search" @click="handleSearch"
                >搜索</el-button
              >
              <el-button icon="Refresh" @click="handleReset">重置</el-button>
            </el-form-item>
          </el-form>
          <div class="flex-1 flex align-center justify-end">
            <el-button
              type="primary"
              icon="Plus"
              size="small"
              @click="openDialog()"
              >新增选项</el-button
            >
            <el-button
              icon="RefreshRight"
              circle
              size="small"
              @click="queryListData"
            />
          </div>
        </div>
        <el-table
          v-loading="loading"
          :data="dataList"
          :cell-style="{ padding: '5px 0' }"
          size="small"
        >
          <el-table-column
            type="index"
            label="序号"
            width="60"
            align="center"
          />
          <el-table-column label="维度" width="120" align="center">
            <template #default="{ row }">
              <span class="type-badge" :class="typeColorClass(row.type)">{{
                getDictLabel(typeDicts, row.type) || "-"
              }}</span>
            </template>
          </el-table-column>
          <el-table-column
            label="名称"
            prop="name"
            min-width="200"
            show-overflow-tooltip
          >
            <template #default="{ row }">
              <span class="font-medium">{{ row.name || "-" }}</span>
            </template>
          </el-table-column>
          <el-table-column label="排序" prop="sort" width="80" align="center" />
          <el-table-column label="状态" width="100" align="center">
            <template #default="{ row }">
              <el-switch
                :model-value="row.status === 1"
                :loading="statusLoadingId === row.id"
                inline-prompt
                active-text="启用"
                inactive-text="禁用"
                style="
                  --el-switch-on-color: var(--el-color-success);
                  --el-switch-off-color: var(--el-color-danger);
                "
                @change="handleToggleStatus(row)"
              />
            </template>
          </el-table-column>
          <el-table-column label="创建时间" width="160" align="center">
            <template #default="{ row }">
              {{
                row.created_at
                  ? dayjs(row.created_at).format("YYYY-MM-DD HH:mm")
                  : "-"
              }}
            </template>
          </el-table-column>
          <el-table-column
            label="操作"
            width="120"
            align="center"
            fixed="right"
          >
            <template #default="{ row }">
              <el-button
                size="small"
                icon="Edit"
                link
                type="primary"
                @click="openDialog(row)"
                >编辑</el-button
              >
              <el-button
                size="small"
                icon="Delete"
                link
                type="danger"
                @click="handleDelete(row)"
                >删除</el-button
              >
            </template>
          </el-table-column>
        </el-table>
        <div class="footer-pagination-container">
          <el-pagination
            size="small"
            v-model:current-page="queryParams.page"
            v-model:page-size="queryParams.page_size"
            :page-sizes="[10, 20, 30, 50]"
            layout="total, sizes, prev, pager, next, jumper"
            :total="dataListTotal"
            @size-change="() => queryListData()"
            @current-change="() => queryListData()"
          />
        </div>
      </div>
    </div>

    <el-dialog
      v-model="dialogShow"
      :title="dialogType === 1 ? '编辑筛选项' : '新增筛选项'"
      destroy-on-close
      append-to-body
      align-center
      width="520px"
    >
      <el-form ref="formRef" :model="form" :rules="rules" label-position="top">
        <el-row :gutter="15">
          <el-col :span="24">
            <el-form-item label="维度" prop="type">
              <el-select
                v-model="form.type"
                placeholder="请选择维度"
                style="width: 100%"
              >
                <el-option
                  v-for="t in typeDicts"
                  :key="t.value"
                  :label="t.label"
                  :value="t.value"
                />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="24">
            <el-form-item label="名称" prop="name">
              <el-input
                v-model="form.name"
                :maxlength="50"
                show-word-limit
                placeholder="请输入选项名称"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="排序" prop="sort">
              <el-input-number
                v-model="form.sort"
                :min="0"
                :max="9999"
                :step="1"
                step-strictly
                controls-position="right"
                style="width: 100%"
              />
              <div class="form-hint">值小靠前，0 = 默认</div>
            </el-form-item>
          </el-col>
        </el-row>
      </el-form>
      <template #footer>
        <el-button @click="dialogShow = false">取消</el-button>
        <el-button type="primary" :loading="submitLoading" @click="submitForm"
          >确定</el-button
        >
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts" name="submissionOption">
import { ElMessageBox, FormInstance, FormRules } from "element-plus";
import dayjs from "dayjs";
import {
  querySubmissionOptionList,
  createSubmissionOption,
  updateSubmissionOption,
  deleteSubmissionOption,
} from "@/api/biz/submissionOption";
import { queryDict, getDictLabel } from "@/utils/dict";

const typeDicts = ref<any[]>([]);

const typeColorClass = computed(() => (type: number) => {
  const colors = [
    "is-blue",
    "is-green",
    "is-amber",
    "is-red",
    "is-purple",
    "is-teal",
  ];
  return colors[(Number(type) - 1) % colors.length];
});

const loading = ref(false);
const dataList = ref<any[]>([]);
const dataListTotal = ref(0);
const statusLoadingId = ref<number | string | null>(null);

const queryParams = ref({
  type: undefined as number | undefined,
  name: "",
  status: undefined as number | undefined,
  page: 1,
  page_size: 50,
});

const dialogShow = ref(false);
const dialogType = ref<0 | 1>(0);
const submitLoading = ref(false);
const formRef = ref<FormInstance>();
const formInit = {
  id: "" as any,
  type: undefined as number | undefined,
  name: "",
  sort: 0,
};
const form = reactive<any>({ ...formInit });
const rules = reactive<FormRules>({
  type: [{ required: true, message: "请选择维度", trigger: "change" }],
  name: [
    { required: true, message: "请输入名称", trigger: "blur" },
    { max: 50, message: "名称最多 50 个字符", trigger: "blur" },
  ],
});

const selectType = (type: number | undefined) => {
  queryParams.value.type = type;
  queryParams.value.page = 1;
  queryListData();
};
const handleSearch = () => {
  queryParams.value.page = 1;
  queryListData();
};
const handleReset = () => {
  queryParams.value = {
    type: undefined,
    name: "",
    status: undefined,
    page: 1,
    page_size: 50,
  };
  queryListData();
};
const openDialog = (row?: any) => {
  Object.assign(form, formInit);
  if (row) {
    dialogType.value = 1;
    form.id = row.id;
    form.type = row.type;
    form.name = row.name || "";
    form.sort = row.sort ?? 0;
  } else {
    dialogType.value = 0;
    form.type = queryParams.value.type;
  }
  dialogShow.value = true;
};
const submitForm = async () => {
  if (!formRef.value) return;
  try {
    await formRef.value.validate();
  } catch {
    return;
  }
  submitLoading.value = true;
  showLoading("提交中...");
  const payload = { type: form.type, name: form.name, sort: form.sort };
  try {
    if (dialogType.value === 1) {
      await updateSubmissionOption(form.id, payload);
      showToastOk("编辑成功");
    } else {
      await createSubmissionOption(payload);
      showToastOk("新增成功");
      queryParams.value.page = 1;
    }
    dialogShow.value = false;
    queryListData();
  } catch (error: any) {
    showToastFail(error.err_msg || "操作失败");
  } finally {
    submitLoading.value = false;
  }
};
const handleToggleStatus = async (row: any) => {
  if (statusLoadingId.value !== null) return;
  const newStatus = row.status === 1 ? 0 : 1;
  const oldStatus = row.status;
  row.status = newStatus;
  statusLoadingId.value = row.id;
  try {
    await updateSubmissionOption(row.id, {
      type: row.type,
      name: row.name,
      sort: row.sort,
      status: newStatus,
    });
    showToastOk(newStatus === 1 ? "已启用" : "已禁用");
  } catch (error: any) {
    row.status = oldStatus;
    showToastFail(error.err_msg || "操作失败");
  } finally {
    statusLoadingId.value = null;
  }
};
const handleDelete = async (row: any) => {
  try {
    await ElMessageBox.confirm(
      `确认删除筛选项「${row.name || ""}」？删除后不可恢复。`,
      "确认删除",
      {
        confirmButtonText: "确认删除",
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
    await deleteSubmissionOption(row.id);
    showToastOk("删除成功");
    if (dataList.value.length === 1 && queryParams.value.page > 1) {
      queryParams.value.page -= 1;
    }
    queryListData();
  } catch (error: any) {
    showToastError(error.err_msg || "删除失败");
  }
};

async function queryListData() {
  loading.value = true;
  try {
    const params: any = { ...queryParams.value };
    Object.keys(params).forEach((key) => {
      if (params[key] === undefined || params[key] === "") delete params[key];
    });
    const { data: response } = await querySubmissionOptionList(params);
    const result = response.result || {};
    dataList.value = result.rows || [];
    dataListTotal.value = result.total ?? 0;
  } catch (error: any) {
    showToastFail(error.err_msg || "获取列表失败");
    dataList.value = [];
    dataListTotal.value = 0;
  } finally {
    loading.value = false;
  }
}

onMounted(() => {
  queryDict("SubmissionType", "number").then((res) => {
    typeDicts.value = res;
  });
  queryListData();
});
</script>

<style lang="scss" scoped>
.type-layout {
  display: flex;
  gap: 12px;
  overflow: hidden;

  > .content {
    position: relative;
    inset: auto;
    flex: 1;
    min-width: 0;
    height: 100%;
    overflow: hidden;
  }
}

.type-sidebar {
  flex-shrink: 0;
  width: 170px;
  padding: 10px 0;
  background-color: var(--el-bg-color);
  border-radius: 6px;

  .sidebar-title {
    padding: 0 14px 8px;
    font-size: 13px;
    font-weight: 600;
    color: var(--el-text-color-secondary);
  }

  .sidebar-item {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 8px 14px;
    cursor: pointer;
    font-size: 13px;
    color: var(--el-text-color-regular);
    transition: all 0.15s;

    .sidebar-dot {
      width: 8px;
      height: 8px;
      border-radius: 50%;
      flex-shrink: 0;
    }

    &:hover {
      background-color: var(--el-fill-color-light);
    }

    &.active {
      background-color: var(--el-color-primary-light-9);
      color: var(--el-color-primary);
      font-weight: 500;
    }
  }
}

.font-medium {
  font-weight: 500;
  color: var(--el-text-color-primary);
}

.form-hint {
  margin-top: 4px;
  font-size: 12px;
  color: var(--el-text-color-placeholder);
  line-height: 1.5;
}

.type-badge {
  display: inline-block;
  padding: 2px 10px;
  border-radius: 10px;
  font-size: 12px;
  font-weight: 500;

  &.is-blue {
    background-color: rgba(59, 130, 246, 0.1);
    color: #2563eb;
  }

  &.is-green {
    background-color: rgba(16, 185, 129, 0.1);
    color: #059669;
  }

  &.is-amber {
    background-color: rgba(245, 158, 11, 0.1);
    color: #d97706;
  }

  &.is-red {
    background-color: rgba(239, 68, 68, 0.1);
    color: #ef4444;
  }

  &.is-purple {
    background-color: rgba(124, 58, 237, 0.1);
    color: #7c3aed;
  }

  &.is-teal {
    background-color: rgba(13, 148, 136, 0.1);
    color: #0d9488;
  }
}

.sidebar-dot {
  &.is-blue {
    background-color: #2563eb;
  }

  &.is-green {
    background-color: #059669;
  }

  &.is-amber {
    background-color: #d97706;
  }

  &.is-red {
    background-color: #ef4444;
  }

  &.is-purple {
    background-color: #7c3aed;
  }

  &.is-teal {
    background-color: #0d9488;
  }
}
</style>
