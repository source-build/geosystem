<template>
  <div class="vertical-layout page-table-layout">
    <div class="inline-form mb-10 flex">
      <el-form :inline="true" size="small">
        <el-form-item label="关键词">
          <el-select
            v-model="queryParams.keyword_id"
            placeholder="全部"
            clearable
            filterable
            style="width: 200px"
            @change="handleSearch"
          >
            <el-option
              v-for="kw in keywordOptions"
              :key="kw.id"
              :label="kw.main_keyword"
              :value="kw.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="内容">
          <el-input
            v-model="queryParams.content"
            placeholder="内容模糊搜索"
            clearable
            style="width: 200px"
            @clear="handleSearch"
            @keyup.enter.native="handleSearch"
          />
        </el-form-item>
        <el-form-item label="状态">
          <el-select
            v-model="queryParams.status"
            placeholder="全部"
            clearable
            style="width: 130px"
            @change="handleSearch"
          >
            <el-option label="未使用" :value="0" />
            <el-option label="已使用" :value="1" />
          </el-select>
        </el-form-item>
        <el-form-item label="收录">
          <el-select
            v-model="queryParams.record_status"
            placeholder="全部"
            clearable
            style="width: 130px"
            @change="handleSearch"
          >
            <el-option label="未收录" :value="0" />
            <el-option label="已收录" :value="1" />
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
            <h5 class="container-label !mb-0">选题管理</h5>
          </div>
          <div class="container-head-actions flex items-center">
            <el-button
              type="primary"
              icon="Plus"
              size="small"
              @click="openDialog()"
              >新增选题</el-button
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
            width="50"
            align="center"
          />
          <el-table-column label="主词" min-width="150" align="center">
            <template #default="{ row }">
              {{ row?.keyword_main_keyword || "-" }}
            </template>
          </el-table-column>
          <el-table-column
            label="问题"
            prop="content"
            min-width="260"
            show-overflow-tooltip
            align="center"
          >
            <template #default="{ row }">
              <span class="font-medium">{{ row.content || "-" }}</span>
            </template>
          </el-table-column>
          <el-table-column label="品牌名称/简称" min-width="120" align="center">
            <template #default="{ row }">
              {{ row?.keyword_brand_name || "-" }}
            </template>
          </el-table-column>
          <el-table-column label="状态" width="90" align="center">
            <template #default="{ row }">
              <el-tag
                size="small"
                :type="row.status === 1 ? 'info' : 'warning'"
                effect="light"
                style="border-radius: 50px"
              >
                {{ row.status === 1 ? "已使用" : "未使用" }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="收录状态" width="100" align="center">
            <template #default="{ row }">
              <div class="flex items-center">
                <span
                  class="record-badge"
                  :class="
                    row.record_status === 1 ? 'is-recorded' : 'is-unrecorded'
                  "
                >
                  <el-icon>
                    <CircleCheckFilled v-if="row.record_status === 1" />
                    <Clock v-else />
                  </el-icon>
                  {{ row.record_status === 1 ? "已收录" : "未收录" }}
                </span>
              </div>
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
            :page-sizes="[10, 20, 30, 50, 100]"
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
      :title="dialogType === 1 ? '编辑选题' : '新增选题'"
      destroy-on-close
      append-to-body
      align-center
      width="560px"
    >
      <el-form ref="formRef" :model="form" :rules="rules" label-position="top">
        <el-form-item
          v-if="dialogType !== 1"
          label="所属关键词"
          prop="keyword_id"
        >
          <el-select
            v-model="form.keyword_id"
            placeholder="请选择关键词"
            filterable
            style="width: 100%"
          >
            <el-option
              v-for="kw in keywordOptions"
              :key="kw.id"
              :label="kw.main_keyword"
              :value="kw.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item v-else label="所属关键词">
          <el-input :model-value="form.keyword_label" disabled />
        </el-form-item>
        <el-form-item label="拓展问题" prop="content">
          <el-input
            v-model="form.content"
            type="textarea"
            :rows="4"
            resize="none"
            :maxlength="255"
            show-word-limit
            placeholder="请输入拓展问题（≤255 字）"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogShow = false">取消</el-button>
        <el-button type="primary" @click="submitForm" :loading="submitLoading"
          >确定</el-button
        >
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts" name="topics">
import { ElMessageBox, FormInstance, FormRules } from "element-plus";
import dayjs from "dayjs";
import {
  queryTopicList,
  createTopic,
  updateTopic,
  deleteTopic,
} from "@/api/biz/topic";
import { queryKeywordList } from "@/api/biz/keyword";
import {
  showToastOk,
  showToastFail,
  showToastError,
  showLoading,
} from "@/components/f-toast";

interface QueryParams {
  keyword_id: number | undefined;
  content: string;
  status: number | undefined;
  record_status: number | undefined;
  page: number;
  page_size: number;
}

interface FormData {
  id: string | number;
  keyword_id: number | undefined;
  keyword_label: string;
  content: string;
}

const loading = ref(false);
const dataList = ref<any[]>([]);
const dataListTotal = ref(0);
const keywordOptions = ref<any[]>([]);

const queryParams = ref<QueryParams>({
  keyword_id: undefined,
  content: "",
  status: undefined,
  record_status: undefined,
  page: 1,
  page_size: 20,
});

const dialogShow = ref(false);
const dialogType = ref<0 | 1>(0);
const submitLoading = ref(false);
const formRef = ref<FormInstance>();
const formInit: FormData = {
  id: "",
  keyword_id: undefined,
  keyword_label: "",
  content: "",
};
const form = reactive<FormData>({ ...formInit });
const rules = reactive<FormRules>({
  keyword_id: [{ required: true, message: "请选择关键词", trigger: "change" }],
  content: [
    { required: true, message: "请输入内容", trigger: "blur" },
    { max: 255, message: "内容最多 255 字", trigger: "blur" },
  ],
});

const handleSearch = () => {
  queryParams.value.page = 1;
  queryListData();
};
const handleReset = () => {
  queryParams.value = {
    keyword_id: undefined,
    content: "",
    status: undefined,
    record_status: undefined,
    page: 1,
    page_size: 20,
  };
  queryListData();
};
const openDialog = (row?: any) => {
  Object.assign(form, formInit);
  if (row) {
    dialogType.value = 1;
    form.id = row.id;
    form.keyword_label = row.keyword_main_keyword || "-";
    form.content = row.content || "";
  } else {
    dialogType.value = 0;
    form.keyword_id = queryParams.value.keyword_id;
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
  try {
    if (dialogType.value === 1) {
      await updateTopic(form.id, { content: form.content });
      showToastOk("编辑成功");
      dialogShow.value = false;
      queryListData();
    } else {
      await createTopic({
        keyword_id: form.keyword_id,
        content: form.content,
      });
      showToastOk("新增成功");
      dialogShow.value = false;
      queryParams.value.page = 1;
      queryListData();
    }
  } catch (error: any) {
    showToastFail(error.err_msg || "操作失败");
  } finally {
    submitLoading.value = false;
  }
};
const handleDelete = async (row: any) => {
  try {
    await ElMessageBox.confirm("确认删除该选题？删除后不可恢复。", "确认删除", {
      confirmButtonText: "确认删除",
      cancelButtonText: "取消",
      type: "warning",
    });
  } catch {
    return;
  }
  showLoading("删除中...");
  try {
    await deleteTopic(row.id);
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
      if (params[key] === undefined || params[key] === "") {
        delete params[key];
      }
    });
    const { data: response } = await queryTopicList(params);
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

async function loadKeywordOptions() {
  try {
    const { data: response } = await queryKeywordList({
      page: 1,
      page_size: 100,
    });
    const result = response.result || {};
    keywordOptions.value = result.rows || [];
  } catch {
    keywordOptions.value = [];
  }
}

onMounted(() => {
  loadKeywordOptions();
  queryListData();
});
</script>

<style lang="scss" scoped>
.font-medium {
  font-weight: 500;
  color: var(--el-text-color-primary);
}

.record-badge {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 4px 8px;
  border-radius: 10px;
  font-size: 12px;
  line-height: 1;

  .el-icon {
    font-size: 14px;
  }

  &.is-recorded {
    background-color: var(--el-color-success-light-9);
    color: var(--el-color-success);
  }

  &.is-unrecorded {
    background-color: var(--el-fill-color-light);
    color: var(--el-text-color-secondary);
  }
}
</style>
