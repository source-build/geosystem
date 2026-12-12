<template>
  <el-dialog v-model="listShow" title="任务文章" width="min(760px, calc(100vw - 32px))" append-to-body align-center>
    <div class="task-articles-summary">
      <span v-if="task?.name" class="task-articles-name" :title="task.name">{{ task.name }}</span>
      <span>共 {{ total }} 篇文章</span>
    </div>
    <el-table v-loading="loading" :data="rows" row-key="id" size="small" height="min(420px, 52vh)"
      class="task-articles-table" @row-click="openPreview">
      <el-table-column prop="title" label="文章标题" min-width="160" show-overflow-tooltip />
      <el-table-column prop="created_at" label="创建时间" width="150" align="center">
        <template #default="{ row }">{{ row.created_at ? dayjs(row.created_at).format("YYYY-MM-DD HH:mm") : "-" }}</template>
      </el-table-column>
      <el-table-column label="操作" width="82" align="center">
        <template #default="{ row }">
          <el-button type="primary" link size="small" @click.stop="openPreview(row)">预览</el-button>
        </template>
      </el-table-column>
      <template #empty>
        <div v-if="loadFailed" role="alert">
          加载文章失败 <el-button type="primary" link @click="loadArticles()">重试</el-button>
        </div>
        <span v-else>{{ loading ? "正在加载文章…" : "没有可预览的文章" }}</span>
      </template>
    </el-table>
    <el-pagination v-if="total > PAGE_SIZE" v-model:current-page="page" :page-size="PAGE_SIZE" :total="total"
      size="small" layout="prev, pager, next" class="task-articles-pagination" @current-change="loadArticles()" />
    <template #footer>
      <el-button @click="listShow = false">关闭</el-button>
    </template>
  </el-dialog>
  <ArticlePreviewDialog v-model="previewShow" :article-id="previewArticleId" />
</template>

<script setup lang="ts">
import dayjs from "dayjs";
import { queryArticleList } from "@/api/biz/article";
import ArticlePreviewDialog from "@/components/ArticlePreviewDialog/index.vue";
import { showToastFail } from "@/components/f-toast";

interface TaskArticle {
  id: number | string;
  title: string;
  created_at?: string;
}

const PAGE_SIZE = 15;
const task = ref<{ id: string; name: string }>();
const listShow = ref(false);
const previewShow = ref(false);
const previewArticleId = ref<number | string>("");
const rows = ref<TaskArticle[]>([]);
const page = ref(1);
const total = ref(0);
const loading = ref(false);
const loadFailed = ref(false);
const loadingTaskId = ref<string>();
let requestId = 0;

function openPreview(article: TaskArticle) {
  if (!isArticleID(article.id)) return;
  previewArticleId.value = article.id;
  previewShow.value = true;
}

function isArticleID(id: unknown): id is number | string {
  return (typeof id === "number" && Number.isInteger(id) && id > 0) ||
    (typeof id === "string" && /^[1-9]\d*$/.test(id));
}

async function loadArticles(firstOpen = false) {
  const current = task.value;
  if (!current || (!firstOpen && !listShow.value)) return;
  const request = ++requestId;
  loading.value = true;
  loadFailed.value = false;
  rows.value = [];
  if (firstOpen) loadingTaskId.value = current.id;
  try {
    const { data } = await queryArticleList({ task_id: current.id, page: page.value, page_size: PAGE_SIZE });
    if (request !== requestId || (!firstOpen && !listShow.value)) return;
    const result = data?.result;
    const articles: TaskArticle[] = Array.isArray(result?.rows) ? result.rows : [];
    const count = Number(result?.total ?? articles.length);
    total.value = Number.isFinite(count) ? count : articles.length;
    if (firstOpen && !articles.length) {
      showToastFail("该任务暂无可预览的文章");
      return;
    }
    if (firstOpen && total.value === 1 && articles.length === 1 && isArticleID(articles[0].id)) {
      openPreview(articles[0]);
      return;
    }
    rows.value = articles;
    if (firstOpen) listShow.value = true;
  } catch (error: any) {
    if (request !== requestId) return;
    if (firstOpen) showToastFail(error?.err_msg || "加载任务文章失败");
    else loadFailed.value = true;
  } finally {
    if (request === requestId) {
      loading.value = false;
      loadingTaskId.value = undefined;
    }
  }
}

function open(id: number | string, name?: string) {
  if (!isArticleID(id)) return;
  listShow.value = false;
  previewShow.value = false;
  task.value = { id: String(id), name: name || "" };
  page.value = 1;
  total.value = 0;
  void loadArticles(true);
}

onBeforeUnmount(() => { requestId++; });
defineExpose({ open, loadingTaskId });
</script>

<style lang="scss" scoped>
.task-articles-summary { display: flex; align-items: center; justify-content: space-between; gap: 12px; margin-bottom: 10px; color: var(--el-text-color-secondary); font-size: 13px; }
.task-articles-name { min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.task-articles-summary > :last-child { margin-left: auto; flex: none; }
.task-articles-table :deep(.el-table__row) { cursor: pointer; }
.task-articles-pagination { justify-content: flex-end; margin-top: 10px; }
</style>
