<template>
  <el-dialog
    class="site-article-dialog"
    align-center
    append-to-body
    :show-close="!blocked"
    :before-close="beforeClose"
    :model-value="modelValue"
    :title="articleId ? '编辑文章草稿' : '新建文章'"
    width="min(1440px, 96vw)"
    destroy-on-close
    :close-on-click-modal="!blocked"
    :close-on-press-escape="!blocked"
    @update:model-value="closeEditor"
  >
    <div v-loading="loading" class="article-editor">
      <el-alert
        v-if="published"
        title="当前文章已发布。保存草稿不会改变线上内容；点击「保存并发布」后才会更新公开正文。"
        type="info"
        :closable="false"
        show-icon
      />
      <el-form
        class="article-workspace"
        label-position="top"
        :disabled="loading || blocked"
        @submit.prevent
      >
        <aside class="article-settings" aria-label="文章信息">
          <div class="article-source"
            ><strong>文章信息</strong
            ><el-button :disabled="loading || blocked" @click="openLibrary"
              >从文章管理选择</el-button
            ><p>仅复制标题和正文，不修改原文章或自动发布。</p></div
          >
          <el-form-item label="文章标题" required
            ><el-input
              v-model="form.title"
              placeholder="请输入文章标题"
              maxlength="150"
              show-word-limit
          /></el-form-item>
          <el-form-item label="文章分类" required>
            <el-select
              v-model="form.category_id"
              placeholder="选择分类"
              style="width: 100%"
              ><el-option
                v-for="category in categories"
                :key="category.id"
                :label="category.name"
                :value="category.id"
            /></el-select>
          </el-form-item>
          <el-form-item label="封面图片">
            <div class="cover-picker">
              <img v-if="coverURL" :src="coverURL" alt="文章封面预览" />
              <el-button icon="Picture" @click="openMedia('cover')">{{
                form.cover_key ? "更换封面" : "选择封面"
              }}</el-button>
              <el-button
                v-if="form.cover_key"
                text
                type="danger"
                @click="
                  form.cover_key = '';
                  coverURL = '';
                "
                >移除</el-button
              >
            </div>
          </el-form-item>
          <el-form-item label="内容摘要"
            ><el-input
              v-model="form.summary"
              type="textarea"
              :rows="3"
              maxlength="500"
              show-word-limit
          /></el-form-item>
          <el-collapse v-model="expandedSections">
            <el-collapse-item title="搜索引擎信息（可选）" name="seo">
              <el-form-item label="SEO 标题"
                ><el-input v-model="form.seo_title" maxlength="150"
              /></el-form-item>
              <el-form-item label="SEO 描述"
                ><el-input
                  v-model="form.seo_description"
                  type="textarea"
                  :rows="3"
                  maxlength="500"
              /></el-form-item>
            </el-collapse-item>
          </el-collapse>
        </aside>
        <section class="article-writing" aria-label="文章正文">
          <el-form-item class="article-body-field" label="文章正文" required>
            <div class="markdown-field">
              <MdEditor
                ref="markdownRef"
                v-model="form.markdown"
                height="100%"
                :max-length="100000"
                placeholder="填写正文，图片请使用云空间素材"
              >
                <template #toolbar
                  ><button
                    type="button"
                    class="markdown-image"
                    title="插入云空间图片"
                    aria-label="插入云空间图片"
                    @mousedown.prevent="markdownRef?.saveSelection()"
                    @click="openMedia('body')"
                    ><el-icon><Picture /></el-icon></button
                ></template>
              </MdEditor>
            </div>
          </el-form-item>
          <p class="field-hint"
            >正文以 Markdown
            保存。图片请使用云空间素材；发布时固化和净化，不支持任意远程图片。</p
          >
        </section>
      </el-form>
    </div>
    <template #footer>
      <el-button :disabled="blocked" @click="closeEditor(false)"
        >取消</el-button
      >
      <el-button
        :loading="saving && !publishing"
        :disabled="loading || blocked"
        @click="submit(false)"
        >保存草稿</el-button
      >
      <el-button
        type="primary"
        :loading="publishing"
        :disabled="loading || blocked"
        @click="submit(true)"
        >保存并发布</el-button
      >
    </template>
  </el-dialog>
  <ArticleLibraryPicker
    v-model="libraryVisible"
    :project-id="projectId"
    @confirm="selectLibraryArticle"
  />
  <el-dialog
    v-model="replaceVisible"
    title="替换标题和正文"
    width="min(460px, 94vw)"
    align-center
    append-to-body
  >
    <p
      >当前已有标题或正文，使用所选文章将替换这两项内容。站点分类、封面、摘要和
      SEO 信息保持不变。</p
    >
    <template #footer
      ><el-button @click="replaceVisible = false">保留当前内容</el-button
      ><el-button type="primary" @click="applyLibraryArticle"
        >确认替换</el-button
      ></template
    >
  </el-dialog>
  <el-dialog
    v-model="publishConfirmVisible"
    title="发布文章"
    width="min(460px, 94vw)"
    align-center
    append-to-body
  >
    <p
      >确认保存并发布这篇文章？已发布站点的文章列表和详情将立即更新，无需重新构建。</p
    >
    <template #footer
      ><el-button @click="publishConfirmVisible = false">取消</el-button
      ><el-button type="primary" @click="confirmPublish"
        >发布</el-button
      ></template
    >
  </el-dialog>
  <CloudMediaPicker
    v-model="mediaVisible"
    media-type="image"
    :multiple="mediaTarget === 'body'"
    :max="9"
    :selected-keys="
      mediaTarget === 'cover' && form.cover_key ? [form.cover_key] : []
    "
    @confirm="applyMedia"
  />
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, reactive, ref, watch } from "vue";
import ArticleLibraryPicker from "./ArticleLibraryPicker.vue";
import MdEditor from "@/components/MdEditor/index.vue";
import CloudMediaPicker, {
  type SelectedMedia,
} from "@/components/CloudMediaPicker/index.vue";
import {
  getSiteArticle,
  publishSiteArticle,
  saveSiteArticle,
  type SiteArticlePayload,
  type SiteContentOption,
} from "@/api/biz/siteContent";
const props = defineProps<{
  modelValue: boolean;
  projectId: number;
  articleId?: number;
  categories: SiteContentOption[];
  initialArticle?: { title: string; content: string };
  defaultCategoryId?: number;
}>();
const emit = defineEmits<{
  (event: "update:modelValue", visible: boolean): void;
  (event: "saved"): void;
}>();
const emptyArticle = (): SiteArticlePayload => ({
  category_id: 0,
  title: "",
  summary: "",
  cover_key: "",
  markdown: "",
  seo_title: "",
  seo_description: "",
});
const form = reactive<SiteArticlePayload>(emptyArticle());
const expandedSections = ref<string[]>(["seo"]);
const loading = ref(false);
const saving = ref(false);
const publishing = ref(false);
const published = ref(false);
const coverURL = ref("");
const markdownRef = ref<InstanceType<typeof MdEditor>>();
const mediaVisible = ref(false);
const mediaTarget = ref<"cover" | "body">("cover");
const libraryVisible = ref(false);
const replaceVisible = ref(false);
const publishConfirmVisible = ref(false);
const blocked = computed(
  () =>
    saving.value ||
    mediaVisible.value ||
    libraryVisible.value ||
    replaceVisible.value ||
    publishConfirmVisible.value,
);
let pendingArticle:
  { title: string; content: string; generation: number } | undefined;
let publishGeneration = 0;
let generation = 0;
let mediaGeneration = 0;

function closeEditor(visible: boolean) {
  if (!visible && blocked.value) return;
  emit("update:modelValue", visible);
}

function beforeClose(done: () => void) {
  if (!blocked.value) done();
}

async function loadArticle() {
  const current = ++generation;
  mediaVisible.value = false;
  libraryVisible.value = false;
  replaceVisible.value = false;
  publishConfirmVisible.value = false;
  pendingArticle = undefined;
  Object.assign(form, emptyArticle(), { id: undefined });
  expandedSections.value = ["seo"];
  coverURL.value = "";
  published.value = false;
  if (!props.modelValue || !props.articleId) {
    loading.value = false;
    if (props.modelValue) {
      form.category_id = props.categories.some(
        (item) => item.id === props.defaultCategoryId,
      )
        ? props.defaultCategoryId!
        : 0;
      if (props.initialArticle) {
        form.title = props.initialArticle.title;
        form.markdown = props.initialArticle.content;
      }
    }
    return;
  }
  loading.value = true;
  try {
    const { data } = await getSiteArticle(props.articleId);
    if (current !== generation) return;
    if (data.code !== 0) throw data;
    const article = data.result;
    Object.assign(form, {
      id: article.id,
      category_id: article.category_id,
      title: article.title || "",
      summary: article.summary || "",
      cover_key: article.cover_key || "",
      markdown: article.markdown || "",
      seo_title: article.seo_title || "",
      seo_description: article.seo_description || "",
    });
    coverURL.value = article.cover_url || "";
    published.value = article.status === "published";
  } catch (error: any) {
    if (current === generation) {
      showToastFail(error?.err_msg || "加载文章失败");
      emit("update:modelValue", false);
    }
  } finally {
    if (current === generation) loading.value = false;
  }
}

function openMedia(target: "cover" | "body") {
  if (blocked.value || loading.value) return;
  if (target === "body") markdownRef.value?.saveSelection();
  mediaTarget.value = target;
  mediaGeneration = generation;
  mediaVisible.value = true;
}

function applyMedia(records: SelectedMedia[]) {
  if (!props.modelValue || mediaGeneration !== generation || !records.length)
    return;
  if (mediaTarget.value === "cover") {
    form.cover_key = records[0].key;
    coverURL.value = records[0].url;
    return;
  }
  const markdown = records
    .map(
      (item) =>
        `![云空间图片](cloud://${encodeURI(item.key).replace(/[()]/g, (char) => (char === "(" ? "%28" : "%29"))})`,
    )
    .join("\n\n");
  if (!markdownRef.value?.insertText(`\n\n${markdown}\n\n`))
    showToastFail("正文图片插入失败或正文长度超过限制");
}

function openLibrary() {
  if (props.modelValue && !blocked.value && !loading.value)
    libraryVisible.value = true;
}
function selectLibraryArticle(article: { title: string; content: string }) {
  if (
    !props.modelValue ||
    !libraryVisible.value ||
    loading.value ||
    saving.value
  )
    return;
  if (
    !article.title.trim() ||
    !article.content.trim() ||
    article.title.length > 150 ||
    article.content.length > 100000
  ) {
    showToastFail("来源文章内容为空或超过长度限制");
    return;
  }
  pendingArticle = { ...article, generation };
  libraryVisible.value = false;
  if (form.title.trim() || form.markdown.trim()) replaceVisible.value = true;
  else applyLibraryArticle();
}
function applyLibraryArticle() {
  const article = pendingArticle;
  if (!props.modelValue || !article || article.generation !== generation)
    return;
  form.title = article.title;
  form.markdown = article.content;
  pendingArticle = undefined;
  replaceVisible.value = false;
}
function submit(publish: boolean) {
  if (blocked.value || loading.value) return;
  if (!form.title.trim() || !form.category_id || !form.markdown.trim()) {
    showToastFail("请填写标题、分类和正文");
    return;
  }
  if (publish) {
    publishGeneration = generation;
    publishConfirmVisible.value = true;
  } else saveArticle(false);
}
function confirmPublish() {
  if (
    !props.modelValue ||
    publishGeneration !== generation ||
    !publishConfirmVisible.value
  )
    return;
  publishConfirmVisible.value = false;
  saveArticle(true);
}
async function saveArticle(publish: boolean) {
  if (blocked.value || loading.value) return;
  if (!form.title.trim() || !form.category_id || !form.markdown.trim()) {
    showToastFail("请填写标题、分类和正文");
    return;
  }
  const current = generation;
  const projectId = props.projectId;
  const payload = JSON.parse(JSON.stringify(form)) as SiteArticlePayload;
  saving.value = true;
  publishing.value = publish;
  try {
    const { data } = await saveSiteArticle(projectId, payload);
    if (data.code !== 0) throw data;
    if (current !== generation) return;
    const articleId = Number(data.result?.id || payload.id);
    if (!articleId) throw new Error("保存未返回文章ID");
    form.id = articleId;
    emit("saved");
    if (publish) {
      const { data: result } = await publishSiteArticle(articleId);
      if (result.code !== 0) throw result;
      if (current !== generation) return;
      emit("saved");
    }
    showToastSuccess(publish ? "文章已发布" : "草稿已保存");
    emit("update:modelValue", false);
  } catch (error: any) {
    if (current === generation) {
      showToastFail(
        error?.err_msg ||
          error?.message ||
          (publish ? "发布失败，已保存的草稿仍保留" : "保存草稿失败"),
      );
      emit("saved");
    }
  } finally {
    if (current === generation) {
      saving.value = false;
      publishing.value = false;
    }
  }
}
watch(
  replaceVisible,
  (visible) => {
    if (!visible) pendingArticle = undefined;
  },
  { flush: "sync" },
);
watch(
  () => [props.modelValue, props.projectId, props.articleId] as const,
  () => {
    saving.value = false;
    publishing.value = false;
    loadArticle();
  },
  { immediate: true },
);
onBeforeUnmount(() => {
  generation++;
  pendingArticle = undefined;
});
</script>

<style scoped lang="scss">
.article-editor {
  display: flex;
  flex-direction: column;
  gap: 14px;
  height: calc(90vh - 130px);
  height: calc(90dvh - 130px);
  min-height: 0;
  overflow: hidden;
}
.article-editor > .el-alert {
  flex-shrink: 0;
}
.article-workspace {
  display: grid;
  grid-template-columns: 320px minmax(0, 1fr);
  gap: 24px;
  flex: 1;
  min-height: 0;
}
.article-settings {
  min-width: 0;
  min-height: 0;
  overflow-y: auto;
  padding-right: 18px;
  border-right: 1px solid var(--el-border-color-lighter);
}
.article-source {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 20px;
}
.article-source p {
  flex-basis: 100%;
  margin: 0;
  font-size: 12px;
  color: var(--el-text-color-regular);
  line-height: 1.6;
}
.article-writing {
  display: flex;
  flex-direction: column;
  min-width: 0;
  min-height: 0;
  overflow: hidden;
}
.article-body-field {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-height: 0;
  margin-bottom: 0;
}
.article-body-field :deep(.el-form-item__content) {
  flex: 1;
  min-height: 0;
  align-items: stretch;
}
.article-body-field :deep(.el-form-item__label) {
  flex-shrink: 0;
}
:global(.site-article-dialog .el-dialog__footer) {
  display: flex;
  flex-wrap: wrap;
  justify-content: flex-end;
  gap: 8px;
}
:global(.site-article-dialog .el-dialog__footer .el-button) {
  margin-left: 0;
}
.cover-picker {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}
.cover-picker img {
  width: 90px;
  height: 58px;
  border-radius: 6px;
  object-fit: cover;
}
.markdown-field {
  flex: 1;
  width: 100%;
  height: 100%;
  min-width: 0;
  min-height: 0;
}
.markdown-field :deep(.md-editor-preview h1),
.markdown-field :deep(.md-editor-preview h2),
.markdown-field :deep(.md-editor-preview h3),
.markdown-field :deep(.md-editor-preview h4),
.markdown-field :deep(.md-editor-preview h5),
.markdown-field :deep(.md-editor-preview h6) {
  margin: 24px 0 14px;
  color: var(--el-text-color-primary);
  font-weight: 700;
  line-height: 1.5;
}
.markdown-field :deep(.md-editor-preview h1) {
  font-size: 28px;
}
.markdown-field :deep(.md-editor-preview h2) {
  font-size: 24px;
}
.markdown-field :deep(.md-editor-preview h3) {
  font-size: 20px;
}
.markdown-field :deep(.md-editor-preview h4),
.markdown-field :deep(.md-editor-preview h5),
.markdown-field :deep(.md-editor-preview h6) {
  font-size: 17px;
}
.markdown-image {
  display: flex;
  align-items: center;
  justify-content: center;
  border: 0;
  background: transparent;
  color: var(--el-text-color-regular);
  cursor: pointer;
  font-size: 18px;
}
.markdown-image:focus-visible {
  outline: 2px solid var(--el-color-primary);
}
.field-hint {
  flex-shrink: 0;
  margin: 8px 0 0;
  font-size: 12px;
  color: var(--el-text-color-regular);
  line-height: 1.6;
}
@media (max-width: 900px) {
  .article-editor {
    overflow-y: auto;
  }
  .article-workspace {
    grid-template-columns: minmax(0, 1fr);
    flex: none;
    gap: 20px;
  }
  .article-settings {
    overflow: visible;
    padding-right: 0;
    border-right: 0;
  }
  .article-writing {
    height: max(480px, 65vh);
    height: max(480px, 65dvh);
  }
}
</style>
