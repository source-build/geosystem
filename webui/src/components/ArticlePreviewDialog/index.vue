<template>
  <el-dialog v-model="show" title="文章预览" append-to-body align-center
    width="min(1080px, calc(100vw - 24px))" destroy-on-close>
    <div class="article-reader" :class="{ 'has-images': detail && images.length }">
      <div v-if="loading" class="article-reader-state" role="status">
        <el-icon class="is-loading" aria-hidden="true"><Loading /></el-icon>
        <span>正在加载文章…</span>
      </div>
      <div v-else-if="loadFailed" class="article-reader-state" role="alert">
        <p>文章加载失败</p>
        <el-button link type="primary" @click="loadDetail">重新加载</el-button>
      </div>
      <div v-else-if="!detail" class="article-reader-state">没有可预览的文章</div>
      <template v-else>
        <article class="article-reader-content" aria-label="文章正文">
          <div class="article-reader-inner">
            <header class="article-reader-heading">
              <h1>{{ detail.title || "未命名文章" }}</h1>
              <div v-if="detail.created_at || detail.article_class_name || detail.keyword_text" class="article-reader-meta">
                <time v-if="detail.created_at" :datetime="detail.created_at">{{ dayjs(detail.created_at).format("YYYY-MM-DD") }}</time>
                <span v-if="detail.article_class_name">{{ detail.article_class_name }}</span>
                <span v-if="detail.keyword_text">{{ detail.keyword_text }}</span>
              </div>
            </header>
            <MdPreview v-if="hasContent" :model-value="detail.content || ''" language="zh-CN" preview-theme="default" code-theme="github" />
            <p v-else class="article-reader-empty">这篇文章暂无正文。</p>
          </div>
        </article>

        <aside v-if="images.length" class="article-reader-media" aria-label="文章配图">
          <header class="article-reader-media-heading">
            <h2>文章配图</h2><span>{{ images.length }} 张</span>
          </header>
          <div class="article-reader-gallery">
            <el-image v-for="(image, index) in images" :key="image" class="article-reader-thumbnail"
              :src="image" :alt="`文章配图 ${index + 1}`" :preview-src-list="images" :initial-index="index"
              fit="cover" preview-teleported lazy>
              <template #error><span class="article-reader-image-error">图片无法加载</span></template>
            </el-image>
          </div>
        </aside>
      </template>
    </div>

    <template #footer>
      <div class="article-reader-footer">
        <el-button v-if="images.length" link icon="Download" :loading="downloadBusy === 'images'"
          :disabled="loading || downloadBusy !== ''" @click="downloadImages">仅下载配图</el-button>
        <div class="article-reader-actions">
          <el-button @click="show = false">关闭</el-button>
          <el-button :disabled="!detail?.title?.trim() || loading" @click="copyTitle">复制标题</el-button>
          <el-button icon="CopyDocument" :disabled="!hasContent || loading" @click="copyArticle">复制文章</el-button>
          <el-button type="primary" icon="Download" :loading="downloadBusy === 'article'"
            :disabled="!hasContent || loading || downloadBusy !== ''" @click="downloadArticle">下载文章</el-button>
        </div>
      </div>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import dayjs from "dayjs";
import { MdPreview } from "md-editor-v3";
import JSZip from "jszip";
import { getArticleDetail, getArticleDetailMember } from "@/api/biz/article";

interface PreviewArticle {
  title?: string;
  content?: string;
  created_at?: string;
  article_class_name?: string;
  keyword_text?: string;
  imageover_urls?: string | string[];
}

const props = defineProps<{ modelValue: boolean; articleId: number | string; member?: boolean }>();
const emit = defineEmits<{ (e: "update:modelValue", val: boolean): void }>();

const show = computed({
  get: () => props.modelValue,
  set: (val: boolean) => emit("update:modelValue", val),
});
const loading = ref(false);
const loadFailed = ref(false);
const detail = ref<PreviewArticle | null>(null);
const hasContent = computed(() => Boolean(detail.value?.content?.trim()));
const downloadBusy = ref<"article" | "images" | "">("");
let detailRequestId = 0;

const images = computed<string[]>(() => {
  const stored = detail.value?.imageover_urls;
  try {
    const parsed: unknown = typeof stored === "string" ? JSON.parse(stored) : stored;
    if (!Array.isArray(parsed)) return [];
    return [...new Set(parsed.filter((image): image is string => typeof image === "string" && image.trim() !== ""))];
  } catch {
    return [];
  }
});

/** 拉取文章详情；切换文章或关闭时，不允许上一次请求覆盖当前预览。 */
async function loadDetail() {
  const requestId = ++detailRequestId;
  const articleId = props.articleId;
  detail.value = null;
  loadFailed.value = false;
  loading.value = Boolean(articleId);
  if (!articleId) return;
  try {
    const { data: res } = await (props.member ? getArticleDetailMember : getArticleDetail)(articleId);
    if (requestId !== detailRequestId || !props.modelValue) return;
    detail.value = res?.result ?? null;
  } catch {
    if (requestId === detailRequestId && props.modelValue) loadFailed.value = true;
  } finally {
    if (requestId === detailRequestId) loading.value = false;
  }
}

async function copyText(text: string, successMessage: string) {
  try {
    await navigator.clipboard.writeText(text);
    showToastOk(successMessage);
  } catch {
    showToastFail("复制失败，请手动复制");
  }
}

function copyTitle() {
  const title = detail.value?.title?.trim();
  if (title) void copyText(title, "已复制标题");
}

/** 复制文章标题和 Markdown 正文。 */
function copyArticle() {
  if (!hasContent.value || !detail.value) return;
  const { title, content } = detail.value;
  void copyText(`${title || ""}\n\n${content || ""}`, "已复制文章");
}

/** 打包正文与配图，或只下载配图；按钮显示真实打包状态。 */
async function download(kind: "article" | "images") {
  if (downloadBusy.value || !detail.value || (kind === "article" ? !hasContent.value : !images.value.length)) return;
  const title = detail.value.title || "文章";
  const body = detail.value.content || "";
  const attachments = [...images.value];
  downloadBusy.value = kind;
  try {
    const zip = new JSZip();
    if (kind === "article") zip.file("文章.txt", `${title}\n\n${body}`);
    let downloaded = 0;
    for (const [index, address] of attachments.entries()) {
      try {
        const response = await fetch(address);
        if (!response.ok) continue;
        const blob = await response.blob();
        const extension = blob.type.split("/")[1]?.split(/[+;]/)[0] || "jpg";
        zip.file(`配图${index + 1}.${extension}`, blob);
        downloaded++;
      } catch {
        // 单张图片失败不影响已经下载的配图或正文。
      }
    }
    if (kind === "images" && downloaded === 0) {
      showToastFail("配图无法下载，请稍后重试");
      return;
    }
    const file = await zip.generateAsync({ type: "blob" });
    const url = URL.createObjectURL(file);
    const link = document.createElement("a");
    link.href = url;
    link.download = kind === "images" ? `${title}-配图.zip` : `${title}.zip`;
    link.click();
    URL.revokeObjectURL(url);
    showToastOk(downloaded < attachments.length ? "已下载可用内容，部分图片无法获取" : "下载成功");
  } catch {
    showToastFail("下载失败，请稍后重试");
  } finally {
    downloadBusy.value = "";
  }
}

const downloadArticle = () => download("article");
const downloadImages = () => download("images");

watch(() => [props.modelValue, props.articleId, props.member], () => {
  if (props.modelValue) void loadDetail();
  else {
    detailRequestId++;
    loading.value = false;
  }
}, { immediate: true });
onBeforeUnmount(() => { detailRequestId++; });
</script>

<style lang="scss" scoped>
.article-reader {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  grid-template-rows: minmax(0, 1fr);
  gap: 24px;
  height: min(640px, 66vh);
  min-height: 0;
}
.article-reader.has-images { grid-template-columns: minmax(0, 1fr) 176px; }
.article-reader-content, .article-reader-media { min-width: 0; min-height: 0; overflow-y: auto; }
.article-reader-content { scrollbar-gutter: stable; }
.article-reader-inner { max-width: 712px; margin-inline: auto; padding: 12px 16px 32px; }
.article-reader-heading { margin-bottom: 24px; padding-bottom: 16px; border-bottom: 1px solid var(--el-border-color-lighter); }
.article-reader-heading h1 { margin: 0; font-size: clamp(20px, 2.4vw, 27px); font-weight: 600; line-height: 1.45; color: var(--el-text-color-primary); overflow-wrap: anywhere; }
.article-reader-meta { display: flex; flex-wrap: wrap; gap: 4px 16px; margin-top: 12px; color: var(--el-text-color-secondary); font-size: 13px; }
.article-reader-meta time { font-variant-numeric: tabular-nums; }
.article-reader-inner :deep(.md-editor) { --md-bk-color: var(--el-bg-color); --md-color: var(--el-text-color-primary); }
.article-reader-inner :deep(.md-editor-preview) { color: var(--el-text-color-primary); font-size: 15px; line-height: 1.8; overflow-wrap: anywhere; }
.article-reader-inner :deep(.md-editor-preview-wrapper) { padding-inline: 0; }
.article-reader-inner :deep(.md-editor-preview img) { max-width: 100%; height: auto; }
.article-reader-media { align-self: start; max-height: 100%; box-sizing: border-box; padding: 12px; border-radius: 8px; background: var(--el-fill-color-light); }
.article-reader-media-heading { display: flex; align-items: baseline; justify-content: space-between; gap: 8px; margin-bottom: 12px; }
.article-reader-media-heading h2 { margin: 0; color: var(--el-text-color-primary); font-size: 13px; font-weight: 600; }
.article-reader-media-heading span { color: var(--el-text-color-secondary); font-size: 12px; }
.article-reader-gallery { display: grid; gap: 8px; }
.article-reader-thumbnail { display: block; width: 100%; aspect-ratio: 16 / 10; border-radius: 4px; background: var(--el-fill-color); }
.article-reader-image-error { display: grid; place-items: center; height: 100%; font-size: 12px; color: var(--el-text-color-secondary); }
.article-reader-state { align-self: center; justify-self: center; display: flex; align-items: center; gap: 8px; flex-wrap: wrap; justify-content: center; padding: 16px; color: var(--el-text-color-secondary); }
.article-reader-state p, .article-reader-empty { margin: 0; color: var(--el-text-color-secondary); }
.article-reader-footer { display: flex; align-items: center; flex-wrap: wrap; gap: 8px 16px; border-top: 1px solid var(--el-border-color-lighter); padding-top: 12px; }
.article-reader-actions { display: flex; flex-wrap: wrap; gap: 8px; margin-left: auto; }
.article-reader-actions .el-button + .el-button { margin-left: 0; }
@media (max-width: 680px) {
  .article-reader, .article-reader.has-images { display: block; height: min(520px, 60vh); overflow-y: auto; }
  .article-reader-content, .article-reader-media { overflow-y: visible; }
  .article-reader-inner { padding: 8px 4px 20px; }
  .article-reader-gallery { grid-template-columns: repeat(auto-fill, minmax(88px, 1fr)); }
  .article-reader-state { min-height: 180px; }
}
</style>
