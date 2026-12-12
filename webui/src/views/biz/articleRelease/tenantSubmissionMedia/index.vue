<template>
  <div class="vertical-layout page-table-layout">
    <div class="inline-form mb-10 flex">
      <el-form :inline="true" size="small">
        <el-form-item label="名称">
          <el-input
            v-model="queryParams.name"
            placeholder="请输入名称"
            clearable
            style="width: 160px"
            @clear="handleSearch"
            @keyup.enter.native="handleSearch"
          />
        </el-form-item>
        <el-form-item label="行业领域">
          <el-select
            v-model="queryParams.industry_option_id"
            placeholder="全部"
            clearable
            filterable
            style="width: 130px"
            @change="handleSearch"
          >
            <el-option
              v-for="o in optionGroups[1]"
              :key="o.id"
              :label="o.name"
              :value="o.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="综合门户">
          <el-select
            v-model="queryParams.portal_option_id"
            placeholder="全部"
            clearable
            filterable
            style="width: 130px"
            @change="handleSearch"
          >
            <el-option
              v-for="o in optionGroups[2]"
              :key="o.id"
              :label="o.name"
              :value="o.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="所在地区">
          <el-select
            v-model="queryParams.region_option_id"
            placeholder="全部"
            clearable
            filterable
            style="width: 130px"
            @change="handleSearch"
          >
            <el-option
              v-for="o in optionGroups[3]"
              :key="o.id"
              :label="o.name"
              :value="o.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="收录情况">
          <el-select
            v-model="queryParams.inclusion_option_id"
            placeholder="全部"
            clearable
            filterable
            style="width: 130px"
            @change="handleSearch"
          >
            <el-option
              v-for="o in optionGroups[5]"
              :key="o.id"
              :label="o.name"
              :value="o.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="链接类型">
          <el-select
            v-model="queryParams.link_option_id"
            placeholder="全部"
            clearable
            filterable
            style="width: 130px"
            @change="handleSearch"
          >
            <el-option
              v-for="o in optionGroups[6]"
              :key="o.id"
              :label="o.name"
              :value="o.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="发稿时间">
          <el-select
            v-model="queryParams.speed_option_id"
            placeholder="全部"
            clearable
            filterable
            style="width: 130px"
            @change="handleSearch"
          >
            <el-option
              v-for="o in optionGroups[7]"
              :key="o.id"
              :label="o.name"
              :value="o.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="特殊行业">
          <el-select
            v-model="queryParams.special_option_id"
            placeholder="全部"
            clearable
            filterable
            style="width: 130px"
            @change="handleSearch"
          >
            <el-option
              v-for="o in optionGroups[8]"
              :key="o.id"
              :label="o.name"
              :value="o.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="状态">
          <el-select
            v-model="queryParams.status"
            placeholder="全部"
            clearable
            style="width: 100px"
            @change="handleSearch"
          >
            <el-option label="上架" :value="1" />
            <el-option label="下架" :value="0" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" icon="Search" @click="handleSearch"
            >搜索</el-button
          >
          <el-button icon="Refresh" @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>
      <div class="flex-1"></div>
    </div>

    <div class="main">
      <div class="content">
        <div class="container-head justify-between mb-[10px]">
          <div class="container-head-column">
            <h5 class="container-label !mb-0">投稿媒体</h5>
          </div>
          <div class="container-head-actions flex items-center gap-[8px]">
            <div v-if="selection.length" class="batch-inline">
              <span class="batch-count">已选 {{ selection.length }} 项</span>
              <el-button
                size="small"
                type="success"
                :loading="batchLoading"
                @click="handleBatchStatus(1)"
                >批量上架</el-button
              >
              <el-button
                size="small"
                type="warning"
                :loading="batchLoading"
                @click="handleBatchStatus(0)"
                >批量下架</el-button
              >
              <el-button size="small" link @click="tableRef?.clearSelection()"
                >取消选择</el-button
              >
            </div>
            <el-button
              type="primary"
              icon="Download"
              size="small"
              @click="openTemplateDialog"
              >从系统模版拉取</el-button
            >
            <el-button
              type="success"
              icon="Refresh"
              size="small"
              :loading="syncLoading"
              @click="handleSync"
              >同步</el-button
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
          ref="tableRef"
          v-loading="loading"
          :data="dataList"
          :cell-style="{ padding: '5px 0' }"
          size="small"
          @selection-change="handleSelectionChange"
        >
          <el-table-column type="selection" width="45" align="center" />
          <el-table-column
            type="index"
            label="序号"
            width="60"
            align="center"
          />
          <el-table-column
            label="媒体名称"
            prop="name"
            min-width="140"
            show-overflow-tooltip
          >
            <template #default="{ row }">
              <span class="font-medium">{{ row.name || "-" }}</span>
            </template>
          </el-table-column>
          <el-table-column
            label="行业领域"
            width="100"
            align="center"
            show-overflow-tooltip
          >
            <template #default="{ row }">{{
              optionName(1, row.industry_option_id)
            }}</template>
          </el-table-column>
          <el-table-column
            label="综合门户"
            width="100"
            align="center"
            show-overflow-tooltip
          >
            <template #default="{ row }">{{
              row.portal_option_id
                ? optionName(2, row.portal_option_id)
                : "其他门户"
            }}</template>
          </el-table-column>
          <el-table-column
            label="所在地区"
            width="100"
            align="center"
            show-overflow-tooltip
          >
            <template #default="{ row }">{{
              optionName(3, row.region_option_id)
            }}</template>
          </el-table-column>
          <el-table-column
            label="收录情况"
            width="100"
            align="center"
            show-overflow-tooltip
          >
            <template #default="{ row }">{{
              optionName(5, row.inclusion_option_id)
            }}</template>
          </el-table-column>
          <el-table-column
            label="链接类型"
            width="100"
            align="center"
            show-overflow-tooltip
          >
            <template #default="{ row }">{{
              optionName(6, row.link_option_id)
            }}</template>
          </el-table-column>
          <el-table-column
            label="发稿时间"
            width="100"
            align="center"
            show-overflow-tooltip
          >
            <template #default="{ row }">{{
              optionName(7, row.speed_option_id)
            }}</template>
          </el-table-column>
          <el-table-column
            label="特殊行业"
            width="100"
            align="center"
            show-overflow-tooltip
          >
            <template #default="{ row }">{{
              optionName(8, row.special_option_id)
            }}</template>
          </el-table-column>
          <el-table-column
            label="高级选项"
            min-width="140"
            align="center"
            show-overflow-tooltip
          >
            <template #default="{ row }">{{
              advancedOptionNames(row.advanced_option_ids)
            }}</template>
          </el-table-column>
          <el-table-column
            label="算力"
            prop="power"
            width="70"
            align="center"
          />
          <el-table-column label="排序" prop="sort" width="70" align="center">
            <template #default="{ row }">{{ row.sort || "0" }}</template>
          </el-table-column>
          <el-table-column
            label="案例链接"
            min-width="110"
            show-overflow-tooltip
          >
            <template #default="{ row }">
              <el-link
                v-if="row.case_url"
                :href="row.case_url"
                target="_blank"
                type="primary"
                underline="never"
                >查看案例</el-link
              >
              <span v-else>-</span>
            </template>
          </el-table-column>
          <el-table-column label="状态" width="80" align="center" fixed="right">
            <template #default="{ row }">
              <el-switch
                :model-value="row.status === 1"
                :loading="statusLoadingId === row.id"
                inline-prompt
                active-text="上架"
                inactive-text="下架"
                style="
                  --el-switch-on-color: var(--el-color-success);
                  --el-switch-off-color: var(--el-color-danger);
                "
                @change="handleToggleStatus(row)"
              />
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
      title="编辑媒体"
      destroy-on-close
      append-to-body
      align-center
      width="640px"
    >
      <el-form ref="formRef" :model="form" :rules="rules" label-position="top">
        <el-row :gutter="15">
          <el-col :span="12">
            <el-form-item label="媒体名称">
              <el-input :model-value="form.name" disabled />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="排序（值大靠前）" prop="sort">
              <el-input-number
                v-model="form.sort"
                :min="0"
                :step="1"
                step-strictly
                controls-position="right"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
          <el-col :span="24">
            <el-form-item label="算力" prop="power">
              <el-input-number
                v-model="form.power"
                :min="0"
                :max="999999"
                :precision="2"
                :step="1"
                step-strictly
                controls-position="right"
                style="width: 100%"
              />
              <div class="power-quick">
                <span class="power-quick-label">快捷:</span>
                <span
                  v-for="y in [1, 5, 10, 50, 100]"
                  class="power-quick-chip"
                  @click="form.power = y * 100"
                  >{{ y }}元</span
                >
                <el-input-number
                  :model-value="(form.power || 0) / 100"
                  @update:model-value="
                    (v: number) => (form.power = Math.round(v * 100))
                  "
                  :min="0"
                  :precision="1"
                  :step="0.5"
                  size="small"
                  controls-position="right"
                  style="width: 90px"
                />
                <span class="power-quick-label">元</span>
              </div>
            </el-form-item>
          </el-col>
          <el-col :span="24">
            <el-form-item label="案例链接" prop="case_url">
              <el-input
                v-model="form.case_url"
                :maxlength="500"
                placeholder="请输入案例链接"
              />
            </el-form-item>
          </el-col>
          <el-col :span="24">
            <el-form-item label="备注" prop="remark">
              <el-input
                v-model="form.remark"
                type="textarea"
                :rows="3"
                :maxlength="500"
                show-word-limit
                placeholder="请输入备注"
              />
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

    <el-dialog
      v-model="templateDialogShow"
      title="从系统模版拉取媒体"
      destroy-on-close
      append-to-body
      align-center
      width="780px"
    >
      <div class="mb-10 flex items-center justify-between">
        <el-input
          v-model="templateQuery.name"
          placeholder="搜索媒体名称"
          clearable
          size="small"
          style="width: 220px"
          @clear="queryTemplateList"
          @keyup.enter.native="queryTemplateList"
        />
        <el-button
          type="primary"
          size="small"
          icon="Search"
          class="ml-8"
          @click="queryTemplateList"
          >搜索</el-button
        >
        <div class="flex-1"></div>
        <el-button
          type="success"
          size="small"
          icon="Download"
          :disabled="!templateSelection.length"
          @click="handlePullMedia(templateSelection.map((r) => r.id))"
          >拉取选中{{
            templateSelection.length ? `(${templateSelection.length})` : ""
          }}</el-button
        >
      </div>
      <el-table
        ref="templateTableRef"
        v-loading="templateLoading"
        :data="templateList"
        :cell-style="{ padding: '5px 0' }"
        size="small"
        max-height="420"
        @selection-change="handleTemplateSelectionChange"
      >
        <el-table-column type="selection" width="45" align="center" />
        <el-table-column
          label="媒体名称"
          prop="name"
          min-width="130"
          show-overflow-tooltip
        >
          <template #default="{ row }">
            <span class="font-medium">{{ row.name || "-" }}</span>
          </template>
        </el-table-column>
        <el-table-column
          label="行业领域"
          width="90"
          align="center"
          show-overflow-tooltip
        >
          <template #default="{ row }">{{
            optionName(1, row.industry_option_id)
          }}</template>
        </el-table-column>
        <el-table-column
          label="综合门户"
          width="90"
          align="center"
          show-overflow-tooltip
        >
          <template #default="{ row }">{{
            row.portal_option_id
              ? optionName(2, row.portal_option_id)
              : "其他门户"
          }}</template>
        </el-table-column>
        <el-table-column
          label="所在地区"
          width="90"
          align="center"
          show-overflow-tooltip
        >
          <template #default="{ row }">{{
            optionName(3, row.region_option_id)
          }}</template>
        </el-table-column>
        <el-table-column
          label="收录情况"
          width="90"
          align="center"
          show-overflow-tooltip
        >
          <template #default="{ row }">{{
            optionName(5, row.inclusion_option_id)
          }}</template>
        </el-table-column>
        <el-table-column label="算力" prop="power" width="70" align="center" />
        <el-table-column label="操作" width="80" align="center" fixed="right">
          <template #default="{ row }">
            <el-button
              size="small"
              icon="Download"
              link
              type="primary"
              @click="handlePullMedia([row.id])"
              >拉取</el-button
            >
          </template>
        </el-table-column>
      </el-table>
      <div class="footer-pagination-container">
        <el-pagination
          size="small"
          v-model:current-page="templateQuery.page"
          v-model:page-size="templateQuery.page_size"
          :page-sizes="[10, 20, 30]"
          layout="total, prev, pager, next"
          :total="templateTotal"
          @size-change="() => queryTemplateList()"
          @current-change="() => queryTemplateList()"
        />
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts" name="tenantSubmissionMedia">
import { ElMessageBox, FormInstance, FormRules } from "element-plus";
import {
  queryTenantMediaList,
  queryTemplateMediaList,
  createTenantMedia,
  syncTenantMedia,
  updateTenantMedia,
  toggleTenantMediaStatus,
  batchUpdateTenantMediaStatus,
  deleteTenantMedia,
  queryTenantSubmissionOptions,
} from "@/api/biz/tenantSubmissionMedia";

const loading = ref(false);
const syncLoading = ref(false);
const dataList = ref<any[]>([]);
const dataListTotal = ref(0);
const statusLoadingId = ref<number | string | null>(null);
const tableRef = ref();
const selection = ref<any[]>([]);
const batchLoading = ref(false);

const queryParams = ref({
  name: "",
  industry_option_id: undefined as number | undefined,
  portal_option_id: undefined as number | undefined,
  region_option_id: undefined as number | undefined,
  inclusion_option_id: undefined as number | undefined,
  link_option_id: undefined as number | undefined,
  speed_option_id: undefined as number | undefined,
  special_option_id: undefined as number | undefined,
  status: undefined as number | undefined,
  page: 1,
  page_size: 20,
});

const optionGroups = reactive<Record<number, any[]>>({
  1: [],
  2: [],
  3: [],
  5: [],
  6: [],
  7: [],
  8: [],
  9: [],
});

const dialogShow = ref(false);
const submitLoading = ref(false);
const formRef = ref<FormInstance>();
const formInit = {
  id: "" as any,
  name: "",
  power: 0,
  sort: 0,
  case_url: "",
  remark: "",
};
const form = reactive<any>({ ...formInit });
const rules = reactive<FormRules>({});

const optionName = (type: number, optionId: number | undefined): string => {
  if (!optionId) return "不限";
  const found = optionGroups[type]?.find((o) => o.id === optionId);
  return found?.name || "不限";
};

const advancedOptionNames = computed(() => (raw: any): string => {
  if (!raw) return "-";
  let ids: number[] = [];
  try {
    ids = typeof raw === "string" ? JSON.parse(raw) : [...raw];
  } catch {
    return "-";
  }
  if (!Array.isArray(ids) || !ids.length) return "-";
  return ids
    .map((id) => optionGroups[9]?.find((o) => o.id === id)?.name)
    .filter(Boolean)
    .join("、");
});

const templateDialogShow = ref(false);
const templateLoading = ref(false);
const templateList = ref<any[]>([]);
const templateTotal = ref(0);
const templateQuery = reactive({
  name: "",
  page: 1,
  page_size: 10,
});
const templateSelection = ref<any[]>([]);
const templateTableRef = ref();

const handleTemplateSelectionChange = (val: any[]) => {
  templateSelection.value = val;
};

const openTemplateDialog = () => {
  templateQuery.name = "";
  templateQuery.page = 1;
  templateSelection.value = [];
  templateDialogShow.value = true;
  queryTemplateList();
};

async function queryTemplateList() {
  templateLoading.value = true;
  try {
    const params: any = {
      page: templateQuery.page,
      page_size: templateQuery.page_size,
    };
    if (templateQuery.name) params.name = templateQuery.name;
    const { data: response } = await queryTemplateMediaList(params);
    const result = response.result || {};
    templateList.value = result.rows || [];
    templateTotal.value = result.total ?? 0;
  } catch (error: any) {
    showToastFail(error.err_msg || "获取系统模版列表失败");
    templateList.value = [];
    templateTotal.value = 0;
  } finally {
    templateLoading.value = false;
  }
}

const handlePullMedia = async (ids: number[]) => {
  if (!ids.length) return;
  showLoading("拉取中...");
  try {
    await createTenantMedia({ media_ids: ids });
    showToastOk(`成功拉取 ${ids.length} 个媒体`);
    templateTableRef.value?.clearSelection();
    queryListData();
  } catch (error: any) {
    showToastFail(error.err_msg || "拉取失败");
  }
};

const handleSync = async () => {
  try {
    await ElMessageBox.confirm(
      "确认从系统模版同步媒体？同步后将更新到媒体库。",
      "确认同步",
      {
        confirmButtonText: "确认同步",
        cancelButtonText: "取消",
        type: "success",
      },
    );
  } catch {
    return;
  }
  syncLoading.value = true;
  showLoading("同步中...");
  try {
    await syncTenantMedia();
    showToastOk("同步成功");
    queryListData();
  } catch (error: any) {
    showToastFail(error.err_msg || "同步失败");
  } finally {
    syncLoading.value = false;
  }
};

const handleSearch = () => {
  queryParams.value.page = 1;
  queryListData();
};
const handleReset = () => {
  queryParams.value = {
    name: "",
    industry_option_id: undefined,
    portal_option_id: undefined,
    region_option_id: undefined,
    inclusion_option_id: undefined,
    link_option_id: undefined,
    speed_option_id: undefined,
    special_option_id: undefined,
    status: undefined,
    page: 1,
    page_size: 20,
  };
  queryListData();
};
const openDialog = (row: any) => {
  Object.assign(form, formInit);
  form.id = row.id;
  form.name = row.name || "";
  form.power = row.power ?? 0;
  form.sort = row.sort ?? 0;
  form.case_url = row.case_url || "";
  form.remark = row.remark || "";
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
  try {
    await updateTenantMedia(form.id, {
      power: form.power,
      sort: form.sort,
      case_url: form.case_url,
      remark: form.remark,
    });
    showToastOk("编辑成功");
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
    await toggleTenantMediaStatus(row.id);
    showToastOk(newStatus === 1 ? "已上架" : "已下架");
  } catch (error: any) {
    row.status = oldStatus;
    showToastFail(error.err_msg || "操作失败");
  } finally {
    statusLoadingId.value = null;
  }
};
const handleSelectionChange = (val: any[]) => {
  selection.value = val;
};
const handleBatchStatus = async (status: 0 | 1) => {
  const ids = selection.value.map((r) => r.id);
  if (!ids.length) return;
  const action = status === 1 ? "上架" : "下架";
  try {
    await ElMessageBox.confirm(
      `确认将选中的 ${ids.length} 个媒体${action}？`,
      `批量${action}`,
      {
        confirmButtonText: `确认${action}`,
        cancelButtonText: "取消",
        type: status === 1 ? "success" : "warning",
        confirmButtonType: status === 1 ? "success" : "warning",
      },
    );
  } catch {
    return;
  }
  batchLoading.value = true;
  showLoading(`批量${action}中...`);
  try {
    await batchUpdateTenantMediaStatus({ ids, status });
    showToastOk(`批量${action}成功`);
    tableRef.value?.clearSelection();
    queryListData();
  } catch (error: any) {
    showToastFail(error.err_msg || `批量${action}失败`);
  } finally {
    batchLoading.value = false;
  }
};
const handleDelete = async (row: any) => {
  try {
    await ElMessageBox.confirm(
      `确认删除媒体「${row.name || ""}」？删除后不可恢复。`,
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
    await deleteTenantMedia(row.id);
    showToastOk("删除成功");
    if (dataList.value.length === 1 && queryParams.value.page > 1)
      queryParams.value.page -= 1;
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
    const { data: response } = await queryTenantMediaList(params);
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

async function loadOptions() {
  try {
    const { data: res } = await queryTenantSubmissionOptions();
    const groups = res?.result || [];
    groups.forEach((g: any) => {
      if (optionGroups[g.type]) {
        optionGroups[g.type] = g.options || [];
      }
    });
  } catch {}
}

onMounted(() => {
  loadOptions();
  queryListData();
});
</script>

<style lang="scss" scoped>
.font-medium {
  font-weight: 500;
  color: var(--el-text-color-primary);
}

.power-quick {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 6px;
  flex-wrap: wrap;

  .power-quick-label {
    font-size: 11px;
    color: var(--el-text-color-placeholder);
  }

  .power-quick-chip {
    padding: 6px;
    border-radius: 4px;
    font-size: 11px;
    color: var(--el-text-color-secondary);
    background-color: var(--el-fill-color);
    cursor: pointer;
    transition: all 0.15s;
    line-height: 1;

    &:hover {
      color: var(--el-color-primary);
      background-color: var(--el-color-primary-light-9);
    }
  }
}

.batch-inline {
  display: flex;
  align-items: center;
  gap: 8px;
}

.batch-count {
  padding: 2px 8px;
  font-size: 12px;
  font-weight: 500;
  line-height: 1.4;
  color: var(--el-color-primary);
  background-color: var(--el-color-primary-light-9);
  border-radius: 10px;
}
</style>
