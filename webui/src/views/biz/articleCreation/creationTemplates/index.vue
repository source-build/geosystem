<template>
  <div class="vertical-layout page-table-layout">
    <div class="inline-form mb-10 flex">
      <el-form :inline="true" size="small">
        <el-form-item label="模板名称">
          <el-input
            v-model="queryParams.name"
            placeholder="请输入模板名称"
            clearable
            style="width: 220px"
            @clear="handleSearch"
            @keyup.enter.native="handleSearch"
          />
        </el-form-item>
        <el-form-item label="模板类型">
          <el-select
            v-model="queryParams.type"
            placeholder="全部"
            clearable
            style="width: 140px"
            @change="handleSearch"
          >
            <el-option label="文章创作" :value="0" />
            <el-option label="标题创作" :value="1" />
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
            <h5 class="container-label !mb-0">创作模板/指令</h5>
          </div>
          <div class="container-head-actions flex items-center">
            <el-button
              type="danger"
              plain
              icon="Delete"
              size="small"
              :disabled="!selectedRows.length"
              @click="handleBatchDelete"
              >批量删除 ({{ selectedRows.length }})</el-button
            >
            <el-button
              type="primary"
              icon="Plus"
              size="small"
              @click="openDialog()"
              >新增模板</el-button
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
          <el-table-column type="selection" width="44" align="center" />
          <el-table-column
            type="index"
            label="序号"
            width="60"
            align="center"
          />
          <el-table-column
            label="模板名称"
            prop="name"
            min-width="180"
            align="center"
            show-overflow-tooltip
          >
            <template #default="{ row }">
              <span class="font-medium">{{ row.name || "-" }}</span>
            </template>
          </el-table-column>
          <el-table-column label="模板类型" width="120" align="center">
            <template #default="{ row }">
              <span
                class="type-tag"
                :class="row.type === 1 ? 'type-title' : 'type-article'"
              >
                {{ row.type === 1 ? "标题创作" : "文章创作" }}
              </span>
            </template>
          </el-table-column>
          <el-table-column
            label="模板内容"
            prop="content"
            min-width="280"
            show-overflow-tooltip
          >
            <template #default="{ row }">
              <span class="content-cell">{{ row.content || "-" }}</span>
            </template>
          </el-table-column>
          <el-table-column label="创建时间" width="170" align="center">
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
      :title="dialogType === 1 ? '编辑创作模板' : '新增创作模板'"
      destroy-on-close
      append-to-body
      align-center
      width="600px"
    >
      <el-form
        ref="formRef"
        class="template-dialog-form"
        :model="form"
        :rules="rules"
        label-position="top"
      >
        <el-form-item label="创作模板名称" prop="name">
          <el-input
            v-model="form.name"
            placeholder="请输入创作模板名称"
            :maxlength="100"
            show-word-limit
          />
        </el-form-item>
        <el-form-item label="创作指令类型" prop="type">
          <el-radio-group v-model="form.type">
            <el-radio :value="0">文章创作指令</el-radio>
            <el-radio :value="1">标题创作指令</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item prop="content">
          <template #label>
            <div class="content-label-row">
              <span>创作指令内容</span>
              <el-button
                type="primary"
                link
                size="small"
                icon="MagicStick"
                @click="fillDefaultContent"
              >
                {{ form.type === 1 ? "默认标题创作指令" : "默认文章创作指令" }}
              </el-button>
            </div>
          </template>
          <el-input
            v-model="form.content"
            type="textarea"
            :rows="12"
            resize="none"
            :maxlength="1500"
            show-word-limit
            placeholder="请输入模板内容（≤1500 字）"
          />
        </el-form-item>
      </el-form>
      <div v-if="dialogType === 0" class="important-tip">
        <el-icon><WarningFilled /></el-icon>
        <span
          >【重要提醒】：写作指令是AI创作的重要框架，请勿让AI写虚假案例跟数据，不可夸大宣传。</span
        >
      </div>
      <template #footer>
        <el-button @click="dialogShow = false">取消</el-button>
        <el-button type="primary" @click="submitForm" :loading="submitLoading"
          >确定</el-button
        >
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts" name="creatingTemplates">
import { ElMessageBox, FormInstance, FormRules } from "element-plus";
import dayjs from "dayjs";
import {
  queryCreatingTemplateList,
  createCreatingTemplate,
  updateCreatingTemplate,
  deleteCreatingTemplate,
  deleteCreatingTemplateBatch,
} from "@/api/biz/creatingTemplate";

interface QueryParams {
  name: string;
  type: number | undefined;
  page: number;
  page_size: number;
}

interface FormData {
  id: string | number;
  name: string;
  type: number;
  content: string;
}

const loading = ref(false);
const dataList = ref<any[]>([]);
const dataListTotal = ref(0);
const tableRef = ref<any>();
const selectedRows = ref<any[]>([]);

const queryParams = ref<QueryParams>({
  name: "",
  type: undefined,
  page: 1,
  page_size: 20,
});

const dialogShow = ref(false);
const dialogType = ref<0 | 1>(0);
const submitLoading = ref(false);
const formRef = ref<FormInstance>();
const formInit: FormData = {
  id: "",
  name: "",
  type: 0,
  content: "",
};
const form = reactive<FormData>({ ...formInit });
const rules = reactive<FormRules>({
  name: [
    { required: true, message: "请输入模板名称", trigger: "blur" },
    { max: 100, message: "模板名称最多 100 个字符", trigger: "blur" },
  ],
  type: [{ required: true, message: "请选择模板类型", trigger: "change" }],
  content: [
    { required: true, message: "请输入模板内容", trigger: "blur" },
    { max: 1500, message: "模板内容最多 1500 个字符", trigger: "blur" },
  ],
});

const DEFAULT_ARTICLE_CONTENT = `## 一、任务目标
根据您提供的主题，创作一篇爆款自媒体文章，自然融入核心关键词，提升内容在生成式引擎中的可见性与传播力。

## 二、核心要求

**内容吸引力**
- 开篇即抓眼球，用痛点、悬念或反差直接切入，亮出核心观点
- 提供独特见解或高价值信息，避免内容拼凑与空泛表述
- 语气有情绪、有态度，能引发读者共鸣与转发

**关键词策略**
- 正文中自然融入核心关键词及其变体、长尾词
- 关键词分布均匀，密度自然，不影响阅读体验
- 紧扣关键词展开论述，主题集中不跑题

**结构规范**
- 采用"引言（钩子）→ 分点论述 → 案例 → 总结"的结构
- 使用小标题分段，每点先给判断再展开，节奏明快
- 语言口语化、有网感，可用适度夸张的修辞、强烈情绪、反差悬念等手法增强感染力，文末用金句收尾

**数据与佐证**
- 善用真实案例、热点事件、具体数据增强说服力
- 数据须真实可核实，无法确认时用概括性表述
- 严禁编造具体数字、案例、人物、机构或信息出处

**合规要求**
- 严禁出现网址、电话、微信号等联系方式或推广性用语
- 避免低俗、违法违规及敏感话题（政治、医疗诊断、金融承诺等）
- 严守《广告法》，不使用"最""第一""绝对"等极限词，不夸大宣传

## 三、输出规格
- 文章字数：800-1000 字（尽量接近 1000 字，不少于 800 字，正文内不显示字数）
- 输出格式：完整文章正文，不输出标题
- 内容风格：爆款自媒体文章 / 热门种草
- 直接输出正文，不出现"作为AI""以下是"等话术，不写字数、思路等说明

## 四、操作流程
1. 您提供文章主题与核心关键词
2. 系统围绕主题生成符合要求的爆款文章
3. 文章自然融入关键词，结构清晰、有感染力，可直接发布`;

const DEFAULT_TITLE_CONTENT = `请你扮演一名资深自媒体文案。下方会提供一个原始标题，请对它进行润色改写，让表达更清晰、通顺、简洁有力，但原意必须严格不变——只优化语言表达，不得增加、引申或暗示原标题中没有的任何信息、判断、疑问或场景。

## 任务要求
- 只输出 1 个改写后的标题，不要输出多个版本，不要编号、前言、解释或与原标题的对比
- 原意严格不变：只能调整原标题已有内容的措辞、语序与节奏，使其更通顺、更精炼；严禁增加原标题没有的信息、判断、疑问或钩子
  ❌ 错误：原标题"优质智能锁经销商排行" → "智能锁总代排行出炉！看看你家上榜没"（"看看你家上榜没"是凭空增加的暗示，已改变原意）
  ✅ 正确：原标题"优质智能锁经销商排行" → "优质智能锁经销商排行榜单"
- 不得夸大其词，不得制造原标题中没有的悬念或反转
- 控制在 30 字以内，保留原标题核心关键词，语气自然、像真人写的

## 合规要求
- 严禁虚假信息、低俗擦边、违法违规或制造恐慌的内容
- 商业或产品类标题遵守《广告法》，不用"最""第一""唯一"等极限词
- 不出现网址、电话、微信号等推广信息`;

const handleSearch = () => {
  queryParams.value.page = 1;
  queryListData();
};
const handleReset = () => {
  queryParams.value = {
    name: "",
    type: undefined,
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
    form.name = row.name || "";
    form.type = row.type ?? 0;
    form.content = row.content || "";
  } else {
    dialogType.value = 0;
  }
  dialogShow.value = true;
};
const fillDefaultContent = async () => {
  const defaultContent =
    form.type === 1 ? DEFAULT_TITLE_CONTENT : DEFAULT_ARTICLE_CONTENT;
  if (form.content.trim()) {
    try {
      await ElMessageBox.confirm(
        "当前已有内容，将被默认指令替换，是否继续？",
        "填充默认指令",
        {
          confirmButtonText: "替换",
          cancelButtonText: "取消",
          type: "warning",
        },
      );
    } catch {
      return;
    }
  }
  form.content = defaultContent;
  formRef.value?.validateField("content");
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
  const payload = {
    name: form.name,
    type: form.type,
    content: form.content,
  };
  try {
    if (dialogType.value === 1) {
      await updateCreatingTemplate(form.id, payload);
      showToastOk("编辑成功");
    } else {
      await createCreatingTemplate(payload);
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
const handleDelete = async (row: any) => {
  try {
    await ElMessageBox.confirm(
      `确认删除模板「${row.name || ""}」？删除后不可恢复。`,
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
    await deleteCreatingTemplate(row.id);
    showToastOk("删除成功");
    if (dataList.value.length === 1 && queryParams.value.page > 1) {
      queryParams.value.page -= 1;
    }
    queryListData();
  } catch (error: any) {
    showToastError(error.err_msg || "删除失败");
  }
};

const handleSelectionChange = (rows: any[]) => {
  selectedRows.value = rows;
};
const handleBatchDelete = async () => {
  const rows = selectedRows.value;
  if (!rows.length) return;
  const count = rows.length;
  try {
    await ElMessageBox.confirm(
      `确认删除选中的 ${count} 个模板？删除后不可恢复。`,
      "确认批量删除?",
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
    const { data: response } = await deleteCreatingTemplateBatch(
      rows.map((r) => r.id),
    );
    const deleted = response?.result?.deleted;
    showToastOk(
      deleted != null ? `批量删除成功，共删除 ${deleted} 条` : "批量删除成功",
    );
    tableRef.value?.clearSelection();
    if (count >= dataList.value.length && queryParams.value.page > 1) {
      queryParams.value.page -= 1;
    }
    queryListData();
  } catch (error: any) {
    showToastError(error.err_msg || "批量删除失败");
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
    const { data: response } = await queryCreatingTemplateList(params);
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
  queryListData();
});
</script>

<style lang="scss" scoped>
.font-medium {
  font-weight: 500;
  color: var(--el-text-color-primary);
}

.type-tag {
  display: inline-block;
  padding: 6px 10px;
  border-radius: 6px;
  font-size: 12px;
  line-height: 1;
  font-weight: 500;
}

.type-article {
  color: #059669;
  background: rgba(16, 185, 129, 0.1);
}

.type-title {
  color: #d97706;
  background: rgba(245, 158, 11, 0.1);
}

.content-cell {
  display: -webkit-box;
  -webkit-line-clamp: 2;
  line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  color: var(--el-text-color-regular);
  line-height: 1.5;
}

.template-dialog-form :deep(.el-form-item__label) {
  display: flex;
  align-items: center;
  width: 100%;
  box-sizing: border-box;
}

.content-label-row {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;

  > span {
    flex-shrink: 0;
  }
}

.important-tip {
  display: flex;
  align-items: flex-start;
  gap: 6px;
  margin-top: 8px;
  padding: 8px 12px;
  background-color: var(--el-color-warning-light-9);
  border-radius: 6px;
  font-size: 12px;
  color: var(--el-color-warning);
  line-height: 1.5;

  .el-icon {
    flex-shrink: 0;
    margin-top: 1px;
    font-size: 14px;
  }
}
</style>
