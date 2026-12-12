<template>
  <el-dialog
    :model-value="modelValue"
    title="从文章管理选择"
    width="min(1440px, 96vw)"
    align-center
    append-to-body
    destroy-on-close
    class="article-library-dialog"
    @update:model-value="emit('update:modelValue', $event)"
  >
    <div class="library-body">
      <el-alert
        title="仅复制标题和正文为站点草稿，不修改原文章、不自动发布，也不会跟随原文更新。来源分类不会作为站点分类。"
        type="info"
        :closable="false"
        show-icon
      />
      <el-form inline class="library-filters" @submit.prevent="search">
        <el-form-item label="标题"
          ><el-input
            v-model="filters.title"
            placeholder="搜索文章标题"
            clearable
            @keyup.enter="search"
        /></el-form-item>
        <el-form-item label="来源分类"
          ><el-select
            v-model="filters.article_class_id"
            clearable
            placeholder="全部分类"
            :loading="classesLoading"
            style="width: 180px"
            ><el-option
              v-for="item in classes"
              :key="item.id"
              :label="item.label"
              :value="item.id" /></el-select
        ></el-form-item>
        <el-form-item
          ><el-button type="primary" :loading="listLoading" @click="search"
            >查询</el-button
          ></el-form-item
        >
      </el-form>
      <div v-if="classesError" class="request-error" role="alert"
        >{{ classesError
        }}<el-button text type="primary" @click="loadClasses"
          >重试分类</el-button
        ></div
      >
      <div class="library-grid">
        <section class="library-list" aria-label="文章列表">
          <el-alert
            v-if="listError"
            :title="listError"
            type="error"
            :closable="false"
            ><el-button text type="primary" @click="loadList"
              >重新加载</el-button
            ></el-alert
          >
          <el-table
            v-loading="listLoading"
            :data="rows"
            highlight-current-row
            row-key="id"
            :current-row-key="selectedId || undefined"
            empty-text="暂无符合条件的文章"
            @row-click="selectArticle"
          >
            <el-table-column label="选择" width="60"
              ><template #default="{ row }"
                ><el-radio
                  :model-value="selectedId"
                  :value="row.id"
                  :aria-label="`选择${row.title}`"
                  @change="selectArticle(row)"
                  ><span /></el-radio></template
            ></el-table-column>
            <el-table-column
              label="标题"
              prop="title"
              min-width="180"
              show-overflow-tooltip
            />
            <el-table-column label="来源" width="85"
              ><template #default="{ row }">{{
                row.source === 1 ? "手动" : "AI创作"
              }}</template></el-table-column
            >
            <el-table-column
              label="分类"
              prop="article_class_name"
              min-width="100"
              show-overflow-tooltip
            />
            <el-table-column
              label="创建时间"
              prop="created_at"
              min-width="165"
              show-overflow-tooltip
              ><template #default="{ row }">{{
                row.created_at && dayjs(row.created_at).isValid()
                  ? dayjs(row.created_at).format("YYYY-MM-DD HH:mm:ss")
                  : "-"
              }}</template></el-table-column
            >
          </el-table>
          <div class="library-pagination"
            ><el-pagination
              v-model:current-page="filters.page"
              v-model:page-size="filters.page_size"
              :page-sizes="[10, 20, 50]"
              :pager-count="5"
              :total="total"
              layout="total, sizes, prev, pager, next, jumper"
              @size-change="search"
              @current-change="loadList"
          /></div>
        </section>
        <section
          v-loading="detailLoading"
          class="library-preview"
          aria-label="文章正文预览"
        >
          <template v-if="detailError"
            ><el-alert
              :title="detailError"
              type="error"
              :closable="false"
            /><el-button text type="primary" @click="loadDetail(selectedId)"
              >重新加载正文</el-button
            ></template
          >
          <template v-else-if="detail"
            ><h3>{{ detail.title }}</h3
            ><el-alert
              v-if="invalidDetail"
              :title="invalidDetail"
              type="warning"
              :closable="false" /><MdPreview
              :model-value="detail.content"
              language="zh-CN"
              preview-theme="default"
              :no-mermaid="true"
              :sanitize="sanitizeHTML"
          /></template>
          <el-empty
            v-else
            :description="
              detailLoading ? '正在加载正文' : '选择一篇文章预览正文'
            "
            :image-size="64"
          />
        </section>
      </div>
    </div>
    <template #footer
      ><el-button @click="emit('update:modelValue', false)">取消</el-button
      ><el-button
        type="primary"
        :disabled="
          !detail ||
          !!invalidDetail ||
          listLoading ||
          detailLoading ||
          !!detailError
        "
        @click="confirm"
        >使用这篇文章</el-button
      ></template
    >
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, reactive, ref, watch } from "vue";
import dayjs from "dayjs";
import { MdPreview } from "md-editor-v3";
import "md-editor-v3/lib/preview.css";
import { queryArticleList, getArticleDetail } from "@/api/biz/article";
import { queryArticleClassOptions } from "@/api/biz/articleClass";
const props = defineProps<{ modelValue: boolean; projectId: number }>();
const emit = defineEmits<{
  (event: "update:modelValue", visible: boolean): void;
  (
    event: "confirm",
    article: { id: number; title: string; content: string },
  ): void;
}>();
type ArticleRow = {
  id: number;
  title: string;
  source?: number;
  article_class_name?: string;
  created_at?: string;
};
const filters = reactive({
  title: "",
  article_class_id: undefined as number | undefined,
  page: 1,
  page_size: 10,
});
const rows = ref<ArticleRow[]>([]);
const classes = ref<{ id: number; label: string }[]>([]);
const total = ref(0);
const selectedId = ref(0);
const detail = ref<{ id: number; title: string; content: string }>();
const listLoading = ref(false);
const detailLoading = ref(false);
const classesLoading = ref(false);
const listError = ref("");
const detailError = ref("");
const classesError = ref("");
let generation = 0;
let listRequest = 0;
let detailRequest = 0;
let classesRequest = 0;
const invalidDetail = computed(() => {
  if (!detail.value) return "";
  if (!detail.value.title.trim() || !detail.value.content.trim())
    return "该文章缺少标题或正文，无法使用";
  if (detail.value.title.length > 150)
    return "文章标题超过150字，请先在文章管理中调整后再选择";
  if (detail.value.content.length > 100000)
    return "文章正文超过100000字符，请先在文章管理中调整后再选择";
  return "";
});
function sanitizeHTML(html: string) {
  const source = new DOMParser().parseFromString(html, "text/html");
  const output = document.createElement("div");
  const allowed = new Set(
    "p br hr h1 h2 h3 h4 h5 h6 blockquote ul ol li strong em b i s del code pre table thead tbody tr th td a img span div sup sub".split(
      " ",
    ),
  );
  function copy(node: Node, parent: Node) {
    if (node.nodeType === Node.TEXT_NODE) {
      parent.appendChild(document.createTextNode(node.textContent || ""));
      return;
    }
    if (!(node instanceof Element) || !allowed.has(node.tagName.toLowerCase()))
      return;
    const element = document.createElement(node.tagName.toLowerCase());
    for (const name of ["title", "alt"])
      if (node.hasAttribute(name))
        element.setAttribute(name, node.getAttribute(name) || "");
    const attribute =
      node.tagName === "IMG" ? "src" : node.tagName === "A" ? "href" : "";
    const value = attribute ? node.getAttribute(attribute) || "" : "";
    if (value && /^https?:\/\//i.test(value))
      element.setAttribute(attribute, value);
    for (const child of Array.from(node.childNodes)) copy(child, element);
    parent.appendChild(element);
  }
  for (const node of Array.from(source.body.childNodes)) copy(node, output);
  return output.innerHTML;
}
function active(current: number) {
  return props.modelValue && current === generation;
}
function clearSelection() {
  detailRequest++;
  selectedId.value = 0;
  detail.value = undefined;
  detailLoading.value = false;
  detailError.value = "";
}
function search() {
  filters.page = 1;
  loadList();
}
async function loadClasses() {
  const current = generation;
  const request = ++classesRequest;
  classesLoading.value = true;
  classesError.value = "";
  try {
    const { data } = await queryArticleClassOptions();
    if (!active(current) || request !== classesRequest) return;
    if (data.code !== 0) throw data;
    classes.value = Array.isArray(data.result) ? data.result : [];
  } catch (error: any) {
    if (active(current) && request === classesRequest)
      classesError.value = error?.err_msg || "来源分类加载失败，可继续搜索文章";
  } finally {
    if (active(current) && request === classesRequest)
      classesLoading.value = false;
  }
}
async function loadList() {
  const current = generation;
  const request = ++listRequest;
  clearSelection();
  rows.value = [];
  listLoading.value = true;
  listError.value = "";
  try {
    const { data } = await queryArticleList({
      ...filters,
      title: filters.title.trim(),
      article_class_id: filters.article_class_id || undefined,
    });
    if (!active(current) || request !== listRequest) return;
    if (data.code !== 0) throw data;
    rows.value = Array.isArray(data.result?.rows) ? data.result.rows : [];
    total.value = Number(data.result?.total) || 0;
  } catch (error: any) {
    if (active(current) && request === listRequest)
      listError.value =
        error?.err_msg || "文章加载失败，请检查文章管理访问权限";
  } finally {
    if (active(current) && request === listRequest) listLoading.value = false;
  }
}
function selectArticle(row: ArticleRow) {
  if (listLoading.value || !rows.value.some((item) => item.id === row.id))
    return;
  selectedId.value = row.id;
  loadDetail(row.id);
}
async function loadDetail(id: number) {
  if (!id) return;
  const current = generation;
  const request = ++detailRequest;
  detail.value = undefined;
  detailLoading.value = true;
  detailError.value = "";
  try {
    const { data } = await getArticleDetail(id);
    if (
      !active(current) ||
      request !== detailRequest ||
      selectedId.value !== id
    )
      return;
    if (data.code !== 0) throw data;
    if (
      !data.result ||
      Number(data.result.id) !== Number(id) ||
      typeof data.result.title !== "string" ||
      typeof data.result.content !== "string"
    )
      throw new Error("文章详情不完整");
    detail.value = {
      id,
      title: data.result.title,
      content: data.result.content,
    };
  } catch (error: any) {
    if (active(current) && request === detailRequest)
      detailError.value = error?.err_msg || error?.message || "正文加载失败";
  } finally {
    if (active(current) && request === detailRequest)
      detailLoading.value = false;
  }
}
function confirm() {
  if (
    !props.modelValue ||
    !detail.value ||
    detail.value.id !== selectedId.value ||
    invalidDetail.value ||
    listLoading.value ||
    detailLoading.value ||
    detailError.value
  )
    return;
  emit("confirm", { ...detail.value });
}
watch(
  () => [props.modelValue, props.projectId] as const,
  () => {
    generation++;
    listRequest++;
    classesRequest++;
    clearSelection();
    rows.value = [];
    classes.value = [];
    total.value = 0;
    listError.value = "";
    classesError.value = "";
    listLoading.value = false;
    classesLoading.value = false;
    Object.assign(filters, { title: "", article_class_id: undefined, page: 1 });
    if (props.modelValue) {
      loadList();
      loadClasses();
    }
  },
  { immediate: true, flush: "sync" },
);
onBeforeUnmount(() => {
  generation++;
  listRequest++;
  detailRequest++;
  classesRequest++;
});
</script>

<style scoped lang="scss">
.library-body {
  height: min(650px, calc(90vh - 140px));
  min-height: 0;
  overflow: auto;
  display: flex;
  flex-direction: column;
  gap: 14px;
}
.library-filters {
  flex-shrink: 0;
}
.library-filters :deep(.el-form-item) {
  margin-bottom: 0;
}
.library-grid {
  flex: 1;
  min-height: 0;
  display: grid;
  grid-template-columns: minmax(0, 1.15fr) minmax(0, 1fr);
  gap: 16px;
}
.library-list,
.library-preview {
  min-width: 0;
  overflow: auto;
}
.library-preview {
  padding: 16px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 8px;
  background: var(--el-bg-color);
  overflow-wrap: anywhere;
}
.library-preview h3 {
  margin: 0 0 20px;
  color: var(--el-text-color-primary);
  font-size: 22px;
  font-weight: 700;
  line-height: 1.5;
}
.library-preview :deep(img) {
  max-width: 100%;
}
.library-preview :deep(pre),
.library-preview :deep(table) {
  max-width: 100%;
  overflow-x: auto;
}
.library-pagination {
  display: flex;
  justify-content: flex-end;
  padding-top: 12px;
}
.library-pagination :deep(.el-pagination) {
  flex-wrap: wrap;
  justify-content: flex-end;
  gap: 8px 0;
}
.request-error {
  color: var(--el-color-danger);
}
@media (max-width: 760px) {
  .library-grid {
    display: flex;
    flex-direction: column;
    min-height: auto;
  }
  .library-list,
  .library-preview {
    flex-shrink: 0;
    max-height: 380px;
  }
  .library-filters :deep(.el-form-item) {
    display: flex;
    margin: 0 0 8px;
  }
  .library-pagination {
    justify-content: flex-start;
  }
}
</style>
