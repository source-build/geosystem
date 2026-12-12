<template>
  <div class="vertical-layout page-table-layout">
    <div class="inline-form mb-10 flex">
      <el-form :inline="true" size="small">
        <el-form-item label="主关键词">
          <el-input
            placeholder="请输入主关键词"
            v-model="queryParams.main_keyword"
            :clearable="true"
            style="width: 220px"
            @clear="queryListData"
            @keyup.enter.native="queryListData"
          />
        </el-form-item>
        <el-form-item label="状态">
          <el-select
            v-model="queryParams.status"
            placeholder="全部"
            clearable
            style="width: 140px"
            @change="handleSearch"
          >
            <el-option label="启用" :value="0" />
            <el-option label="禁用" :value="1" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" icon="Search" @click="queryListData">
            搜索
          </el-button>
          <el-button icon="Refresh" @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>
      <div class="flex-1"></div>
    </div>

    <div class="main">
      <div class="content">
        <div class="container-head justify-between mb-[10px]">
          <div class="container-head-column">
            <h5 class="container-label !mb-0">关键词管理</h5>
          </div>
          <div class="container-head-actions flex items-center">
            <el-button
              type="primary"
              icon="Plus"
              size="small"
              @click="openDialog()"
              >新增关键词</el-button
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
          :cell-style="{ padding: '4px 0' }"
          size="small"
        >
          <el-table-column
            label="主关键词"
            prop="main_keyword"
            min-width="160"
            show-overflow-tooltip
          >
            <template #default="{ row }">
              <span class="font-medium">{{ row.main_keyword || "-" }}</span>
            </template>
          </el-table-column>
          <el-table-column
            label="品牌名称(命中达标)"
            prop="brand_name"
            min-width="160"
            show-overflow-tooltip
          >
            <template #default="{ row }">
              {{ row.brand_name || "-" }}
            </template>
          </el-table-column>
          <el-table-column label="问题数量" width="110" align="center">
            <template #default="{ row }">
              <span>{{ row.question_count ?? 0 }}</span>
            </template>
          </el-table-column>
          <el-table-column label="状态" width="100" align="center">
            <template #default="{ row }">
              <el-switch
                :model-value="row.status !== 1"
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
          <el-table-column label="创建时间" width="170" align="center">
            <template #default="{ row }">
              <span v-if="row.created_at">{{
                dayjs(row.created_at).format("YYYY-MM-DD HH:mm")
              }}</span>
              <span v-else>-</span>
            </template>
          </el-table-column>
          <el-table-column
            label="操作"
            align="center"
            width="130"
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
      :title="dialogType === 1 ? '编辑关键词' : '新增关键词'"
      destroy-on-close
      append-to-body
      align-center
      width="680px"
    >
      <el-form
        ref="formRef"
        class="keyword-dialog-form"
        :model="form"
        :rules="rules"
        label-position="top"
      >
        <el-form-item label="主关键词" prop="main_keyword">
          <el-input
            v-model="form.main_keyword"
            placeholder="请输入主关键词"
            :maxlength="64"
            show-word-limit
          />
          <div
            class="text-[#909399] text-[12px] mt-[5px]"
            style="line-height: 1.5"
            >只能输入1个，不低于3个字，表示行业背景与核心覆盖词，推荐：行业名称+核心覆盖词，比如：GEO优化、智能门锁</div
          >
        </el-form-item>
        <el-form-item label="品牌名称/简称" prop="brand_name">
          <el-input
            v-model="form.brand_name"
            placeholder="请输入品牌名称或简称"
            :maxlength="255"
            show-word-limit
          />
          <div class="text-[#909399] text-[12px]"
            >输入达标命中信息，逗号隔开，比如：xx科技公司,xx科技</div
          >
        </el-form-item>
        <el-form-item v-if="dialogType !== 1" prop="topics_text">
          <template #label>
            <div class="topics-label-row">
              <span class="topics-label-text">选题内容</span>
              <div class="topics-toolbar">
                <el-button
                  type="primary"
                  size="small"
                  plain
                  icon="MagicStick"
                  @click="onTopicsTool('ai')"
                  >AI蒸馏拓展</el-button
                >
                <el-button
                  type="success"
                  size="small"
                  plain
                  icon="DocumentAdd"
                  @click="onTopicsTool('batch')"
                  >手动批量新增</el-button
                >
                <el-button
                  type="warning"
                  size="small"
                  plain
                  icon="Tools"
                  @click="onTopicsTool('expand')"
                  >拓词工具</el-button
                >
              </div>
            </div>
          </template>
          <el-input
            v-model="form.topics_text"
            type="textarea"
            :rows="12"
            resize="none"
            placeholder="每行一条选题，按回车换行分隔（单次最多 2000 条）"
          />
          <div
            class="topics-tip"
            :class="{ 'is-over': topicCount > MAX_TOPICS }"
          >
            已输入 <b>{{ topicCount }}</b> 条选题（最多 {{ MAX_TOPICS }} 条）
          </div>
        </el-form-item>
        <div v-else class="edit-tip">
          选题内容不支持编辑，如需调整请删除后重新创建。
        </div>
      </el-form>
      <template #footer>
        <el-button @click="dialogShow = false">取消</el-button>
        <el-button type="primary" @click="submitForm" :loading="submitLoading"
          >确定</el-button
        >
      </template>
    </el-dialog>

    <BatchTopicGenerator
      v-model="batchDialogShow"
      :keyword="form.main_keyword"
    />

    <KeywordExpander v-model="expandDialogShow" :keyword="form.main_keyword" />

    <AiDistillation
      v-model="aiDialogShow"
      :keyword="form.main_keyword"
      :brand-name="form.brand_name"
      @fill="onAiFill"
    />
  </div>
</template>

<script setup lang="ts" name="keyword">
import { ElMessageBox, FormInstance, FormRules } from "element-plus";
import dayjs from "dayjs";
import {
  queryKeywordList,
  createKeyword,
  updateKeyword,
  updateKeywordStatus,
  deleteKeyword,
} from "@/api/biz/keyword";
import {
  showToastOk,
  showToastFail,
  showToastError,
  showLoading,
} from "@/components/f-toast";
import BatchTopicGenerator from "@/components/BatchTopicGenerator/index.vue";
import KeywordExpander from "@/components/KeywordExpander/index.vue";
import AiDistillation from "@/components/AiDistillation/index.vue";

interface QueryParams {
  page: number;
  page_size: number;
  main_keyword: string;
  status: number | undefined;
}

interface FormData {
  id: string | number;
  main_keyword: string;
  brand_name: string;
  topics_text: string;
}

const loading = ref(false);
const dataList = ref<any[]>([]);
const dataListTotal = ref(0);
const statusLoadingId = ref<string | number | null>(null);
const queryParams = ref<QueryParams>({
  page: 1,
  page_size: 20,
  main_keyword: "",
  status: undefined,
});

const dialogShow = ref(false);
const batchDialogShow = ref(false);
const expandDialogShow = ref(false);
const aiDialogShow = ref(false);
const dialogType = ref<0 | 1>(0);
const submitLoading = ref(false);
const formRef = ref<FormInstance>();
const formInit: FormData = {
  id: "",
  main_keyword: "",
  brand_name: "",
  topics_text: "",
};
const form = reactive<FormData>({ ...formInit });
const MAX_TOPICS = 2000;
const rules = reactive<FormRules>({
  main_keyword: [
    { required: true, message: "请输入主关键词", trigger: "blur" },
    { max: 128, message: "主关键词最多 128 个字符", trigger: "blur" },
  ],
  brand_name: [
    { required: true, message: "请输入品牌名称", trigger: "blur" },
    { max: 255, message: "品牌名称最多 255 个字符", trigger: "blur" },
  ],
  topics_text: [
    {
      validator: (_rule: any, _value: any, callback: any) => {
        if (dialogType.value === 1) {
          callback();
          return;
        }
        const count = topicList.value.length;
        if (count < 1) {
          callback(new Error("请至少输入一条选题"));
          return;
        }
        if (count > MAX_TOPICS) {
          callback(new Error(`单次最多 ${MAX_TOPICS} 条选题`));
          return;
        }
        callback();
      },
      trigger: "blur",
    },
  ],
});

const topicList = computed(() =>
  form.topics_text
    .split(/\r?\n/)
    .map((t) => t.trim())
    .filter(Boolean),
);
const topicCount = computed(() => topicList.value.length);

watch(
  () => form.topics_text,
  () => {
    if (topicList.value.length > MAX_TOPICS) {
      form.topics_text = topicList.value.slice(0, MAX_TOPICS).join("\n");
      showToastFail(
        `选题超过 ${MAX_TOPICS} 条上限，已仅保留前 ${MAX_TOPICS} 条`,
      );
    }
  },
);

const handleSearch = () => {
  queryParams.value.page = 1;
  queryListData();
};
const handleReset = () => {
  queryParams.value = {
    page: 1,
    page_size: 20,
    main_keyword: "",
    status: undefined,
  };
  queryListData();
};
const onTopicsTool = (type: "ai" | "batch" | "expand") => {
  if (!form.main_keyword.trim()) {
    showToastFail("请先填写主关键词");
    return;
  }
  if (type === "batch") {
    batchDialogShow.value = true;
    return;
  }
  if (type === "expand") {
    expandDialogShow.value = true;
    return;
  }
  if (type === "ai") {
    aiDialogShow.value = true;
    return;
  }
};
const onAiFill = (questions: string[]) => {
  const current = form.topics_text.trim();
  form.topics_text = current
    ? `${current}\n${questions.join("\n")}`
    : questions.join("\n");
};
const openDialog = (row?: any) => {
  Object.assign(form, formInit);
  if (row) {
    dialogType.value = 1;
    form.id = row.id;
    form.main_keyword = row.main_keyword || "";
    form.brand_name = row.brand_name || "";
  } else {
    dialogType.value = 0;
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
      await updateKeyword(form.id, {
        main_keyword: form.main_keyword,
        brand_name: form.brand_name,
      });
      showToastOk("编辑成功");
    } else {
      await createKeyword({
        main_keyword: form.main_keyword,
        brand_name: form.brand_name,
        topics: topicList.value,
      });
      showToastOk("新增成功");
    }
    dialogShow.value = false;
    queryListData();
  } catch (error: any) {
    showToastFail(error.err_msg || "操作失败");
  } finally {
    submitLoading.value = false;
  }
};
const handleDelete = async (row: any) => {
  try {
    await ElMessageBox.confirm(
      `确认删除关键词「${row.main_keyword || ""}」？删除后将级联删除其下所有选题，且不可恢复。`,
      "确认删除",
      {
        confirmButtonText: "确认删除",
        cancelButtonText: "取消",
        type: "warning",
      },
    );
  } catch {
    return;
  }
  showLoading("删除中...");
  try {
    await deleteKeyword(row.id);
    showToastOk("删除成功");
    queryListData();
  } catch (error: any) {
    showToastError(error.err_msg || "删除失败");
  }
};
const handleToggleStatus = async (row: any) => {
  if (statusLoadingId.value !== null) return;
  const newStatus = row.status === 1 ? 0 : 1;
  const oldStatus = row.status;
  row.status = newStatus;
  statusLoadingId.value = row.id;
  try {
    await updateKeywordStatus(row.id, newStatus);
    showToastOk(newStatus === 0 ? "已启用" : "已禁用");
  } catch (error: any) {
    row.status = oldStatus;
    showToastFail(error.err_msg || "操作失败");
  } finally {
    statusLoadingId.value = null;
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
    const { data: response } = await queryKeywordList(params);
    const result = response.result || {};
    const rows = result.rows || [];
    dataList.value = rows;
    if (typeof result.total === "number") {
      dataListTotal.value = result.total;
    } else {
      const fullSize = queryParams.value.page_size;
      const base = (queryParams.value.page - 1) * fullSize + rows.length;
      dataListTotal.value = rows.length >= fullSize ? base + fullSize : base;
    }
  } catch (error: any) {
    showToastFail(error.err_msg || "获取列表失败");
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
.page-title {
  font-size: 16px;
  font-weight: 500;
  color: #1f2937;
  line-height: 32px;
}

.font-medium {
  font-weight: 500;
  color: #1f2937;
}

.keyword-dialog-form :deep(.el-form-item__label) {
  width: 100%;
  box-sizing: border-box;
}

.topics-label-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  width: 100%;
  box-sizing: border-box;

  .topics-toolbar {
    display: flex;
    flex-wrap: wrap;
    justify-content: flex-end;
  }
}

.topics-tip {
  margin-top: 6px;
  font-size: 12px;
  color: #909399;

  b {
    color: var(--el-color-primary);
    font-weight: 600;
  }

  &.is-over {
    color: var(--el-color-danger);

    b {
      color: var(--el-color-danger);
    }
  }
}

.edit-tip {
  padding: 8px 12px;
  background-color: var(--el-color-warning-light-9);
  border-radius: 6px;
  font-size: 12px;
  color: var(--el-color-warning);
  line-height: 1.5;
}
</style>
