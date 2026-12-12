<template>
  <div class="vertical-layout page-table-layout">
    <!-- 查询表单 -->
    <div class="inline-form mb-10 flex">
      <el-form :inline="true" size="small">
        <el-form-item label="标题">
          <el-input v-model="queryParams.title" placeholder="请输入标题" clearable style="width: 200px" @clear="handleSearch"
            @keyup.enter.native="handleSearch" />
        </el-form-item>
        <el-form-item label="来源">
          <el-select v-model="queryParams.source" placeholder="全部" clearable style="width: 130px"
            @change="handleSearch">
            <el-option label="AI创作" :value="0" />
            <el-option label="手动创作" :value="1" />
          </el-select>
        </el-form-item>
        <el-form-item label="任务">
          <el-select v-model="queryParams.task_id" placeholder="全部" clearable filterable style="width: 180px"
            @change="handleSearch">
            <el-option v-for="o in taskOptions" :key="o.id" :label="o.label" :value="o.id" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" icon="Search" @click="handleSearch">搜索</el-button>
          <el-button icon="Refresh" @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>
      <div class="flex-1"></div>
    </div>

    <!-- 主内容区 -->
    <div class="main article-layout">
      <!-- 左侧：文章分类目录 -->
      <div class="category-sidebar">
        <div class="sidebar-title">文章分类</div>
        <div class="category-item" :class="{ active: !queryParams.article_class_id }"
          @click="selectCategory(undefined)">
          <el-icon>
            <Files />
          </el-icon>
          <span>全部文章</span>
        </div>
        <div v-for="o in articleClassOptions" :key="o.id" class="category-item"
          :class="{ active: queryParams.article_class_id === o.id }" @click="selectCategory(o.id)">
          <el-icon>
            <Folder />
          </el-icon>
          <span>{{ o.label }}</span>
        </div>
      </div>
      <!-- 右侧：表格内容 -->
      <div class="content">
        <div class="container-head justify-between mb-[10px]">
          <div class="container-head-column">
            <h5 class="container-label !mb-0">文章管理</h5>
          </div>
          <div class="container-head-actions flex items-center">
            <el-button type="primary" icon="Plus" size="small" @click="openCreateEdit()">新增文章</el-button>
            <el-button icon="RefreshRight" circle size="small" @click="queryListData" />
          </div>
        </div>

        <el-table v-loading="loading" :data="dataList" :cell-style="{ padding: '5px 0' }" size="small">
          <el-table-column type="index" label="序号" width="60" align="center" />
          <el-table-column label="累计投稿" min-width="70" show-overflow-tooltip align="center">
            <template #default="{ row }">
              <span>{{ row.total_submission_count || "0" }}</span>
            </template>
          </el-table-column>
          <el-table-column label="原始标题(未重写)" prop="title" min-width="200" show-overflow-tooltip>
            <template #default="{ row }">
              <span class="font-medium" v-if="row.source==0&&row.title_rewritten">{{ row.original_title || "-" }}</span>
            </template>
          </el-table-column>
          <el-table-column label="标题" prop="title" min-width="220" show-overflow-tooltip>
            <template #default="{ row }">
              <span class="font-medium">{{ row.title || "-" }}</span>
            </template>
          </el-table-column>
          <el-table-column label="主关键词" min-width="120" align="center" show-overflow-tooltip>
            <template #default="{ row }">
              <span class="font-medium">{{ row.keyword_text || "-" }}</span>
            </template>
          </el-table-column>
          <el-table-column label="品牌命中词" min-width="120" align="center" show-overflow-tooltip>
            <template #default="{ row }">
              <span class="font-medium">{{ row.brand_keywords || "-" }}</span>
            </template>
          </el-table-column>
          <el-table-column label="文章分类" prop="article_class_name" min-width="110" show-overflow-tooltip align="center">
            <template #default="{ row }">{{ row.article_class_name || "-" }}</template>
          </el-table-column>
          <el-table-column label="所属创作任务" min-width="110" show-overflow-tooltip align="center">
            <template #default="{ row }"><span style="color: var(--el-color-warning);">{{ row.task_name || "-"
                }}</span></template>
          </el-table-column>
          <el-table-column label="文章来源" width="100" align="center">
            <template #default="{ row }">
              <span class="source-badge" :class="row.source === 1 ? 'is-manual' : 'is-ai'">{{
                row.source === 1 ? "手动创作" : "AI创作" }}</span>
            </template>
          </el-table-column>
          <el-table-column label="重写标题" width="70" align="center">
            <template #default="{ row }">
              <div class="flex items-center justify-center">
                <el-icon v-if="row.title_rewritten" color="var(--el-color-success)" size="15">
                  <CircleCheckFilled />
                </el-icon>
                <span v-else class="text-muted">-</span>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="企业图库" width="70" align="center">
            <template #default="{ row }">
              <div class="flex items-center justify-center">
                <el-icon v-if="row.imageover_urls" color="var(--el-color-success)" size="15">
                  <CircleCheckFilled />
                </el-icon>
                <span v-else class="text-muted">-</span>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="知识库" width="70" align="center">
            <template #default="{ row }">
              <el-button v-if="row.kb_id" size="small" link type="primary" @click="openKbDetail(row)">查看</el-button>
              <span v-else class="text-muted">-</span>
            </template>
          </el-table-column>
          <el-table-column label="创建时间" width="160" align="center">
            <template #default="{ row }">
              {{ row.created_at ? dayjs(row.created_at).format("YYYY-MM-DD HH:mm") : "-" }}
            </template>
          </el-table-column>
          <el-table-column label="操作" width="200" align="center" fixed="right">
            <template #default="{ row }">
              <el-button size="small" icon="View" link type="warning" @click="openDetail(row)">预览</el-button>
              <el-button size="small" icon="Edit" link type="primary" @click="openCreateEdit(row)">编辑</el-button>
              <el-button size="small" icon="Delete" link type="danger" @click="handleDelete(row)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>

        <!-- 分页 -->
        <div class="footer-pagination-container">
          <el-pagination size="small" v-model:current-page="queryParams.page" v-model:page-size="queryParams.page_size"
            :page-sizes="[10, 20, 30, 50]" layout="total, sizes, prev, pager, next, jumper" :total="dataListTotal"
            @size-change="() => queryListData()" @current-change="() => queryListData()" />
        </div>
      </div>
    </div> 

    <ArticlePreviewDialog v-model="previewShow" :article-id="previewArticleId" />

    <!-- 新增/编辑对话框 -->
    <el-dialog v-model="dialogShow" :title="dialogType === 1 ? '编辑文章' : '新增文章'" destroy-on-close append-to-body
      align-center width="860px">
      <el-form ref="formRef" :model="form" :rules="rules" label-position="top">
        <el-row :gutter="15" >
          <el-col :span="12">
            <el-form-item label="主关键词" prop="keyword_id">
              <el-select v-model="form.keyword_id" placeholder="请选择关键词" filterable style="width: 100%">
                <el-option v-for="o in keywordOptions" :key="o.id" :label="o.label" :value="o.id" />
              </el-select>
              <div class="title-hint">文章的主关键词，体现行业背景与核心覆盖词</div>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="品牌命中词" prop="brand_keywords">
              <el-input v-model="form.brand_keywords" :maxlength="100" show-word-limit placeholder="请输入品牌命中词" />
              <div class="title-hint">品牌达标命中词，推荐格式：xxx品牌,公司，如：小米智能锁,小米科技</div>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="文章标题" prop="title">
              <div class="flex items-center gap-2 w-full">
                <el-input v-model="form.title" :maxlength="255" show-word-limit placeholder="请输入文章标题" class="flex-1" />
                <el-button text type="primary" size="small" :disabled="!form.keyword_id" @click="openTitleTopicDialog">选择选题</el-button>
              </div>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="文章分类" prop="article_class_id">
              <el-select v-model="form.article_class_id" placeholder="请选择分类" filterable style="width: 100%">
                <el-option v-for="o in articleClassOptions" :key="o.id" :label="o.label" :value="o.id" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="24">
            <el-form-item prop="content">
              <MdEditor ref="articleEditorRef" v-model="form.content" height="390px">
                <template #toolbar>
                  <NormalToolbar title="云空间图片" @mousedown.prevent @click="openCloudImagePicker">
                    <ImageIcon class="md-editor-icon" />
                  </NormalToolbar>
                </template>
              </MdEditor>
            </el-form-item>
          </el-col>
        </el-row>
      </el-form>
      <template #footer>
        <el-button @click="dialogShow = false">取消</el-button>
        <el-button type="primary" :loading="submitLoading" @click="submitForm">确定</el-button>
      </template>
    </el-dialog>

    <CloudImagePickerDialog v-if="dialogShow" v-model="cloudImagePickerShow"
      @confirm="handleInsertCloudImages" />

    <!-- 标题选题选择对话框（分页单选） -->
    <el-dialog v-model="titleTopicDialogShow" title="选择选题" width="480px" append-to-body align-center>
      <el-input v-model="titleTopicQuery.keyword" placeholder="搜索选题内容" clearable size="small"
        style="margin-bottom: 10px" @clear="onTitleTopicSearch" @keyup.enter="onTitleTopicSearch">
        <template #prefix><el-icon>
            <Search />
          </el-icon></template>
      </el-input>
      <el-table v-loading="titleTopicLoading" :data="titleTopicList" size="small" max-height="380">
        <el-table-column width="30" align="center">
          <template #default="{ row }">
            <el-radio v-model="titleTopicSelectedId" :value="row.id">&nbsp;</el-radio>
          </template>
        </el-table-column>
        <el-table-column type="index" label="序号" width="40" align="center" />
        <el-table-column label="选题内容" prop="label" show-overflow-tooltip>
          <template #default="{ row }">
            <span v-for="(seg, i) in titleTopicSplitHighlight(row.label)" :key="i"
              :class="{ 'title-topic-hit': seg.hit }">{{ seg.text }}</span>
          </template>
        </el-table-column>
      </el-table>
      <div class="title-topic-pager">
        <span class="title-topic-total">共 {{ titleTopicTotal }} 条</span>
        <el-pagination size="small" v-model:current-page="titleTopicQuery.page"
          v-model:page-size="titleTopicQuery.page_size" :total="titleTopicTotal" layout="prev, pager, next"
          @current-change="loadTitleTopicOptions" />
      </div>
      <template #footer>
        <el-button @click="titleTopicDialogShow = false">取消</el-button>
        <el-button type="primary" :disabled="!titleTopicSelectedId" @click="confirmTitleTopic">确定</el-button>
      </template>
    </el-dialog>

    <!-- 知识库详情对话框 -->
    <KbDetailDialog v-model="kbDetailShow" :kb-id="currentKbId" />
  </div>
</template>

<script setup lang="ts" name="articleList">
import { ElMessageBox, FormInstance, FormRules } from "element-plus";
import dayjs from "dayjs";
import { Image as ImageIcon } from "lucide-vue-next";
import { NormalToolbar } from "md-editor-v3";
import { queryArticleList, createArticle, updateArticle, deleteArticle, getArticleDetail } from "@/api/biz/article";
import { queryArticleClassOptions } from "@/api/biz/articleClass";
import { queryAICreationTaskOptions } from "@/api/biz/aiCreation";
import MdEditor from "@/components/MdEditor/index.vue";
import ArticlePreviewDialog from "@/components/ArticlePreviewDialog/index.vue";
import { queryKeywordOptions } from "@/api/biz/keyword";
import { queryTopicOptions } from "@/api/biz/topic";
import KbDetailDialog from "./components/KbDetailDialog.vue";
import CloudImagePickerDialog from "./components/CloudImagePickerDialog.vue";

const route = useRoute();

/** 列表加载状态 */
const loading = ref(false);
/** 文章列表 */
const dataList = ref<any[]>([]);
/** 文章总数 */
const dataListTotal = ref(0);
/** 文章分类选项 */
const articleClassOptions = ref<any[]>([]);
/** 关键词选项 */
const keywordOptions = ref<any[]>([]);
/** 标题选题弹窗显示状态 */
const titleTopicDialogShow = ref(false);
/** 标题选题列表加载状态 */
const titleTopicLoading = ref(false);
/** 标题选题列表 */
const titleTopicList = ref<any[]>([]);
/** 标题选题总数 */
const titleTopicTotal = ref(0);
/** 标题选题查询参数 */
const titleTopicQuery = reactive({ page: 1, page_size: 20, keyword: "" });
/** 当前选中的选题ID */
const titleTopicSelectedId = ref<number | undefined>(undefined);
/** AI 创作任务选项 */
const taskOptions = ref<any[]>([]);

/** 列表查询参数 */
const queryParams = ref({
  title: "",
  article_class_id: undefined as number | undefined,
  source: undefined as number | undefined,
  task_id: undefined as number | undefined,
  page: 1,
  page_size: 20,
});

/** 当前预览文章由共享弹窗加载。 */
const previewShow = ref(false);
const previewArticleId = ref<number | string>("");

/** 知识库详情弹窗 */
const kbDetailShow = ref(false);
/** 当前查看的知识库 ID */
const currentKbId = ref<number | string>("");

/** 新增/编辑弹窗显示状态 */
const dialogShow = ref(false);
/** 弹窗类型：0=新增，1=编辑 */
const dialogType = ref<0 | 1>(0);
/** 提交按钮加载状态 */
const submitLoading = ref(false);
/** 表单实例引用 */
const formRef = ref<FormInstance>();
/** 正文编辑器及云空间选择弹窗 */
const articleEditorRef = ref<InstanceType<typeof MdEditor>>();
const cloudImagePickerShow = ref(false);
/** 表单初始值 */
const formInit = {
  id: "" as any,
  title: "",
  content: "",
  image_keys: [] as string[],
  article_class_id: undefined as number | undefined,
  keyword_id: undefined as number | undefined,
  brand_keywords: "",
};
const form = reactive<any>({ ...formInit });
const rules = reactive<FormRules>({
  title: [
    { required: true, message: "请输入文章标题", trigger: "blur" },
    { max: 255, message: "标题最多 255 个字符", trigger: "blur" },
  ],
  content: [
    { required: true, message: "请输入文章正文", trigger: "blur" },
  ],
  article_class_id: [{ required: true, message: "请选择文章分类", trigger: "change" }],
  keyword_id: [{ required: true, message: "请选择关键词", trigger: "change" }],
  brand_keywords: [{ required: true, message: "请输入品牌命中词", trigger: "blur" }],
});
/** 将选题内容按搜索关键字拆分为命中/非命中片段（用于高亮，不区分大小写） */
const titleTopicSplitHighlight = computed(() => (text: string) => {
  const q = (titleTopicQuery.keyword || "").trim();
  if (!q || !text) return [{ text: text || "", hit: false }];
  const lower = text.toLowerCase();
  const ql = q.toLowerCase();
  const len = ql.length;
  const parts: { text: string; hit: boolean }[] = [];
  let from = 0;
  while (from < text.length) {
    const idx = lower.indexOf(ql, from);
    if (idx === -1) {
      parts.push({ text: text.slice(from), hit: false });
      break;
    }
    if (idx > from) parts.push({ text: text.slice(from, idx), hit: false });
    parts.push({ text: text.slice(idx, idx + len), hit: true });
    from = idx + len;
  }
  return parts;
});
/** 保存当前选区后打开独立云空间选图弹窗 */
const openCloudImagePicker = () => {
  articleEditorRef.value?.saveSelection();
  cloudImagePickerShow.value = true;
};
/** 插入普通 Markdown 图片，原始 key 按选图清单去重保存 */
const handleInsertCloudImages = (files: { storage_key: string; previewUrl: string }[]) => {
  const markdown = files.map((file) => `![云空间图片](<${file.previewUrl}>)`).join("\n\n");
  if (!articleEditorRef.value?.insertText(`\n\n${markdown}\n\n`)) {
    showToastFail("正文编辑器未就绪，无法插入图片");
    return;
  }
  form.image_keys = [...new Set([...form.image_keys, ...files.map((file) => file.storage_key)])];
  cloudImagePickerShow.value = false;
};
/** 打开标题选题弹窗（需先选关键词） */
const openTitleTopicDialog = () => {
  if (!form.keyword_id) return;
  titleTopicQuery.page = 1;
  titleTopicQuery.keyword = "";
  titleTopicSelectedId.value = undefined;
  titleTopicDialogShow.value = true;
  loadTitleTopicOptions();
};
/** 选题搜索：回到第一页重新加载 */
const onTitleTopicSearch = () => {
  titleTopicQuery.page = 1;
  loadTitleTopicOptions();
};
/** 确认选中选题 → 填入标题并关闭弹窗 */
const confirmTitleTopic = () => {
  const selected = titleTopicList.value.find((r) => r.id === titleTopicSelectedId.value);
  if (selected) {
    form.title = selected.label;
    titleTopicDialogShow.value = false;
  }
};
/** 打开知识库详情（仅引用状态可点） */
const openKbDetail = (row: any) => {
  if (!row.kb_id) return;
  currentKbId.value = row.kb_id;
  kbDetailShow.value = true;
};
/** 选择分类（左侧目录点击，传 undefined 为全部） */
const selectCategory = (id: number | undefined) => {
  queryParams.value.article_class_id = id;
  queryParams.value.page = 1;
  queryListData();
};
/** 搜索（回到第一页） */
const handleSearch = () => {
  queryParams.value.page = 1;
  queryListData();
};
/** 重置查询条件 */
const handleReset = () => {
  queryParams.value = {
    title: "",
    article_class_id: undefined,
    source: undefined,
    task_id: undefined,
    page: 1,
    page_size: 20,
  };
  queryListData();
};
/** 原地打开共享文章预览。 */
const openDetail = (row: { id: number | string }) => {
  if (!row.id) return;
  previewArticleId.value = row.id;
  previewShow.value = true;
};
/** 打开新增/编辑弹窗（传入 row 为编辑） */
const openCreateEdit = async (row?: any) => {
  Object.assign(form, formInit);
  cloudImagePickerShow.value = false;
  if (row) {
    dialogType.value = 1;
    form.id = row.id;
    form.title = row.title || "";
    form.article_class_id = row.article_class_id || undefined;
    form.keyword_id = row.keyword_id || undefined;
    form.brand_keywords = row.brand_keywords || "";
    dialogShow.value = true;
    /** 编辑时请求详情拿到 content 和 keyword_id（list 不返回这两个字段） */
    try {
      const { data: res } = await getArticleDetail(row.id);
      const detail = res?.result || {};
      const raw = detail.content || "";
      form.content = raw;
      form.image_keys = detail.image_keys ?? [];
      form.keyword_id = detail.keyword_ref_id || undefined;
    } catch {
      form.content = "";
    }
  } else {
    dialogType.value = 0;
    dialogShow.value = true;
  }
};
/** 提交新增/编辑 */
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
    const payload = {
      title: form.title,
      content: form.content,
      image_keys: form.image_keys,
      article_class_id: form.article_class_id,
      keyword_id: form.keyword_id,
      brand_keywords: form.brand_keywords || undefined,
    };
    if (dialogType.value === 1) {
      await updateArticle(form.id, payload);
      showToastOk("编辑成功");
    } else {
      await createArticle(payload);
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
/** 确认删除文章 */
const handleDelete = async (row: any) => {
  try {
    await ElMessageBox.confirm(`确认删除文章「${row.title || ""}」？删除后不可恢复。`, "确认删除", {
      confirmButtonText: "确认删除",
      cancelButtonText: "取消",
      type: "warning",
      confirmButtonType: "danger",
    });
  } catch {
    return;
  }
  showLoading("删除中...");
  try {
    await deleteArticle(row.id);
    showToastOk("删除成功");
    if (dataList.value.length === 1 && queryParams.value.page > 1) {
      queryParams.value.page -= 1;
    }
    queryListData();
  } catch (error: any) {
    showToastError(error.err_msg || "删除失败");
  }
};

/** 获取文章分页列表 */
async function queryListData() {
  loading.value = true;
  try {
    const params: any = { ...queryParams.value };
    Object.keys(params).forEach((k) => {
      if (params[k] === undefined || params[k] === "") delete params[k];
    });
    const { data: res } = await queryArticleList(params);
    const result = res?.result || {};
    dataList.value = result.rows || [];
    dataListTotal.value = result.total ?? 0;
  } catch (error: any) {
    showToastFail(error.err_msg || "获取文章列表失败");
    dataList.value = [];
    dataListTotal.value = 0;
  } finally {
    loading.value = false;
  }
}
/** 加载标题选题选项（分页，按当前关键词过滤） */
async function loadTitleTopicOptions() {
  if (!form.keyword_id) return;
  titleTopicLoading.value = true;
  try {
    const params: any = {
      page: titleTopicQuery.page,
      page_size: titleTopicQuery.page_size,
      keyword_id: form.keyword_id,
    };
    if (titleTopicQuery.keyword) params.keyword = titleTopicQuery.keyword.trim();
    const { data: res } = await queryTopicOptions(params);
    const result = res?.result || {};
    titleTopicList.value = result.rows || [];
    titleTopicTotal.value = result.total ?? 0;
  } catch {
    titleTopicList.value = [];
    titleTopicTotal.value = 0;
  } finally {
    titleTopicLoading.value = false;
  }
}
/** 加载关键词选项 */
async function loadKeywordOptions() {
  try {
    const { data: res } = await queryKeywordOptions();
    keywordOptions.value = res?.result || [];
  } catch {
    keywordOptions.value = [];
  }
}
/** 加载文章分类选项 */
async function loadClassOptions() {
  try {
    const { data: res } = await queryArticleClassOptions();
    articleClassOptions.value = res?.result || [];
  } catch {
    articleClassOptions.value = [];
  }
}
/** 加载 AI 创作任务选项 */
async function loadTaskOptions() {
  try {
    const { data: res } = await queryAICreationTaskOptions();
    taskOptions.value = res?.result || [];
  } catch {
    taskOptions.value = [];
  }
}

onMounted(() => {
  if (route.query.category_id) queryParams.value.article_class_id = Number(route.query.category_id);
  if (route.query.task_id) queryParams.value.task_id = Number(route.query.task_id);
  loadClassOptions();
  loadKeywordOptions();
  loadTaskOptions();
  queryListData();
});
</script>

<style lang="scss" scoped>
.article-layout {
  display: flex;
  gap: 12px;

  >.content {
    position: relative;
    inset: auto;
    flex: 1;
    min-width: 0;
  }
}

.category-sidebar {
  flex-shrink: 0;
  width: 200px;
  padding: 10px 0;
  background-color: var(--el-bg-color);
  border-radius: 6px;

  .sidebar-title {
    padding: 0 14px 8px;
    font-size: 13px;
    font-weight: 600;
    color: var(--el-text-color-secondary);
  }

  .category-item {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 8px 14px;
    cursor: pointer;
    font-size: 13px;
    color: var(--el-text-color-regular);
    transition: all 0.15s;

    .el-icon {
      flex-shrink: 0;
      font-size: 14px;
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

.title-hint {
  flex-shrink: 0;
  font-size: 12px;
  color: var(--el-text-color-placeholder);
  line-height: 1.2;
  margin-top: 4px;
}

.title-topic-pager {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: 10px;

  .title-topic-total {
    font-size: 13px;
    color: var(--el-text-color-secondary);
  }
}

.title-topic-hit {
  color: var(--el-color-danger);
  font-weight: 600;
}

.font-medium {
  font-weight: 500;
  color: var(--el-text-color-primary);
}

.text-muted {
  color: var(--el-text-color-placeholder);
}


.source-badge {
  display: inline-block;
  padding: 5px 10px;
  border-radius: 10px;
  font-size: 12px;
  font-weight: 500;
  line-height: 1;

  &.is-ai {
    background: var(--el-color-primary-light-9);
    color: var(--el-color-primary);
  }

  &.is-manual {
    background: rgba(245, 158, 11, 0.1);
    color: #d97706;
  }
}
</style>
