<template>
  <el-dialog
    :model-value="modelValue"
    width="1280px"
    align-center
    destroy-on-close
    :show-close="false"
    class="short-video-media-submission-dialog"
    @update:model-value="handleDialogModelValueChange"
    @closed="handleDialogClosed"
  >
    <template #header>
      <div class="short-video-media-submission-header">
        <div>
          <h2>短视频投稿</h2>
          <p>选择文章与云空间视频后提交，报价仅作预估。</p>
        </div>
        <el-button text circle aria-label="关闭投稿弹层" @click="handleCloseDialog">
          <el-icon><Close /></el-icon>
        </el-button>
      </div>
    </template>

    <div class="short-video-media-submission-shell">
      <section v-if="mediaRow" class="short-video-media-submission-media-bar">
        <div class="short-video-media-submission-media-main">
          <div class="short-video-media-submission-media-logo">
            <span>{{ mediaInitial }}</span>
          </div>
          <div class="short-video-media-submission-media-info">
            <div>
              <span>短视频</span>
              <a v-if="mediaUrl" :href="mediaUrl" target="_blank" rel="noopener noreferrer" class="short-video-media-submission-media-name-link" :title="mediaName">
                {{ mediaName }}
              </a>
              <strong v-else :title="mediaName">{{ mediaName }}</strong>
            </div>
            <p v-if="mediaMetaList.length">
              <span v-for="item in mediaMetaList" :key="item.label">{{ item.label }} {{ item.value }}</span>
            </p>
          </div>
        </div>
        <div class="short-video-media-submission-price">
          <span>参考报价</span>
          <strong>{{ formatPrice(submissionPrice) }}<em v-if="hasValue(submissionPrice)">元</em></strong>
          <small v-if="submissionPower !== null">约 {{ formatAmount(submissionPower) }} 算力</small>
        </div>
        <div class="short-video-media-submission-price-notice">预估价格，实际以渠道冻结为准</div>
      </section>

      <section class="short-video-media-submission-workspace">
        <aside class="short-video-media-submission-browser">
          <div class="short-video-media-submission-panel-head">
            <div><strong>文章库</strong><span>共 {{ articleTotal }} 篇</span></div>
            <span v-if="selectedArticle" class="short-video-media-submission-count" :class="{ 'is-over': isTitleOverLimit }">
              标题 {{ effectiveTitle.length }}/{{ maxTitleLength }}
            </span>
          </div>
          <div class="short-video-media-submission-browser-filters">
            <el-input v-model="articleQuery.title" size="small" clearable placeholder="搜索文章标题" @clear="handleArticleSearch" @keyup.enter="handleArticleSearch">
              <template #prefix><el-icon><Search /></el-icon></template>
            </el-input>
            <el-select v-model="articleQuery.articleClassId" size="small" clearable filterable placeholder="全部分类" :loading="articleClassLoading" @change="handleArticleSearch">
              <el-option v-for="item in articleClassOptions" :key="item.id" :label="item.label" :value="item.id" />
            </el-select>
          </div>
          <div v-loading="articleLoading" class="short-video-media-submission-resource-list">
            <el-empty v-if="articleError" description="文章列表加载失败" :image-size="54"><el-button type="primary" size="small" @click="handleReloadArticles">重新加载</el-button></el-empty>
            <el-empty v-else-if="!articleLoading && !articleList.length" description="暂无可选择的文章" :image-size="54" />
            <button v-for="article in articleList" :key="article.id" type="button" class="short-video-media-submission-resource-card" :class="{ 'is-selected': sameId(selectedArticle?.id, article.id) }" @click="handleSelectArticle(article)">
              <span class="short-video-media-submission-select-indicator"><el-icon><Check /></el-icon></span>
              <span class="short-video-media-submission-resource-content">
                <strong>{{ article.title || "未命名文章" }}</strong>
                <span><small v-if="article.article_class_name">{{ article.article_class_name }}</small><small>{{ formatArticleSource(article.source) }}</small><small>已投 {{ article.total_submission_count || 0 }} 次</small></span>
                <em>{{ getArticleMeta(article) }}</em>
              </span>
            </button>
          </div>
          <div class="short-video-media-submission-pagination"><el-pagination v-model:current-page="articleQuery.page" size="small" background layout="prev, pager, next" :page-size="articleQuery.pageSize" :total="articleTotal" @current-change="handleArticlePageChange" /></div>
        </aside>

        <main class="short-video-media-submission-detail">
          <div class="short-video-media-submission-panel-head">
            <div><strong>投稿内容</strong><span v-if="selectedArticle">已选择</span></div>
            <div v-if="selectedArticle && !articleDetailLoading && !articleDetailError" class="short-video-media-submission-edit-actions">
              <span class="short-video-media-submission-edit is-title" role="button" tabindex="0" @click="openTitleEditor" @keydown.enter="openTitleEditor"><el-icon><EditPen /></el-icon>修改标题</span>
              <span class="short-video-media-submission-edit" role="button" tabindex="0" @click="openContentEditor" @keydown.enter="openContentEditor"><el-icon><EditPen /></el-icon>修改正文</span>
            </div>
            <span v-if="selectedArticle" class="short-video-media-submission-count" :class="{ 'is-over': isContentOverLimit }">正文 {{ effectiveContent.trim().length }}/{{ maxContentLength }}</span>
          </div>
          <div class="short-video-media-submission-detail-body">
            <el-empty v-if="!selectedArticle" description="从左侧文章库选择一篇文章" :image-size="86" />
            <div v-else-if="articleDetailLoading" v-loading="articleDetailLoading" class="short-video-media-submission-loading" />
            <el-empty v-else-if="articleDetailError" description="文章详情加载失败" :image-size="64"><el-button type="primary" size="small" @click="handleSelectArticle(selectedArticle)">重新加载</el-button></el-empty>
            <article v-else class="short-video-media-submission-article-preview">
              <h1>{{ effectiveTitle }}</h1>
              <div><span v-if="articleDetail.article_class_name">{{ articleDetail.article_class_name }}</span><span v-if="articleDetail.keyword_text">{{ articleDetail.keyword_text }}</span><time v-if="articleDetail.created_at">{{ formatDate(articleDetail.created_at) }}</time></div>
              <MdPreview :model-value="effectiveContent" language="zh-CN" preview-theme="default" code-theme="github" />
            </article>
          </div>
          <div class="short-video-media-submission-remark"><label>投稿备注 <span>选填，最多 1000 字</span></label><el-input v-model="remark" maxlength="1000" show-word-limit placeholder="可填写发布要求或其他说明" /></div>
        </main>

        <aside class="short-video-media-submission-video">
          <div class="short-video-media-submission-panel-head"><div><strong>投稿视频（<em>必选</em>）</strong><span>{{ selectedVideo ? "已选择 1 个" : "请选择 1 个" }}</span></div></div>
          <div class="short-video-media-submission-video-body">
            <template v-if="selectedVideo">
              <video :src="selectedVideo.url" :poster="selectedVideo.coverUrl" controls controlslist="nodownload" disablepictureinpicture preload="metadata" />
              <strong :title="selectedVideo.name">{{ selectedVideo.name || "未命名视频" }}</strong>
              <span>投稿仅传递云空间文件，不传公开视频地址</span>
            </template>
            <div v-else class="short-video-media-submission-video-empty"><el-icon><VideoCameraFilled /></el-icon><strong>请选择一个云空间视频</strong><span>仅支持已上传到云空间的视频文件</span><el-button type="primary" @click="openVideoPicker">从云空间选择视频</el-button></div>
          </div>
          <div v-if="selectedVideo" class="short-video-media-submission-video-actions"><el-button size="small" @click="openVideoPicker">更换视频</el-button><el-button size="small" type="danger" plain @click="handleRemoveVideo">移除</el-button></div>
        </aside>
      </section>
    </div>

    <template #footer>
      <div class="short-video-media-submission-footer">
        <div class="short-video-media-submission-power-summary">
          <span>预计消耗</span>
          <strong>{{ submissionPower === null ? "-" : `${formatAmount(submissionPower)} 算力` }}</strong>
          <small>账户可用 {{ accountBalanceLoaded ? `${formatAmount(accountBalance)} 算力` : accountBalanceLoading ? "算力加载中" : "暂无法获取算力" }}</small>
        </div>
        <div class="short-video-media-submission-footer-actions">
          <el-button class="short-video-media-submission-cancel-button" @click="handleCloseDialog">取消</el-button>
          <el-tooltip :disabled="!disabledReason" :content="disabledReason">
            <span>
              <el-button class="short-video-media-submission-submit-button" type="primary" :loading="submitting" :disabled="Boolean(disabledReason)" @click="handleConfirmSubmit">确认投稿</el-button>
            </span>
          </el-tooltip>
        </div>
      </div>
    </template>

    <el-dialog v-model="pickerShow" title="选择云空间视频" width="980px" align-center destroy-on-close class="short-video-picker-dialog">
      <div class="short-video-picker">
        <aside><div>云空间目录</div><div v-loading="pickerTreeLoading" class="short-video-picker-tree"><el-tree v-if="pickerTree.length" ref="pickerTreeRef" :data="pickerTree" node-key="id" :props="{ label: 'label', children: 'children' }" highlight-current default-expand-all @node-click="handlePickerNodeClick" /><el-empty v-else-if="!pickerTreeLoading" description="暂无云空间目录" :image-size="54" /></div></aside>
        <main><el-scrollbar v-loading="pickerLoading" class="short-video-picker-scroll" @end-reached="handlePickerEndReached"><div class="short-video-picker-grid"><el-empty v-if="pickerError" description="视频加载失败" :image-size="54"><el-button type="primary" size="small" @click="handleReloadPickerFiles">重新加载</el-button></el-empty><el-empty v-else-if="!pickerLoading && !pickerFiles.length" description="当前目录暂无视频" :image-size="54" /><div v-for="file in pickerFiles" :key="file.storage_key" class="short-video-picker-card" :class="{ 'is-checked': pickerCheckedKey === file.storage_key }" role="button" tabindex="0" @click="handlePickerFileSelect(file)" @keydown.enter="handlePickerFileSelect(file)"><el-image v-if="getPickerCoverUrl(file)" :src="getPickerCoverUrl(file)" fit="cover" lazy /><div v-else class="short-video-picker-placeholder"><el-icon><VideoCameraFilled /></el-icon><span>视频</span></div><span class="short-video-picker-check"><el-icon><Check /></el-icon></span><small v-if="formatPickerFileSize(file.file_size)">{{ formatPickerFileSize(file.file_size) }}</small><strong :title="file.file_name">{{ file.file_name }}</strong></div></div></el-scrollbar></main>
      </div>
      <template #footer><div class="short-video-picker-footer"><span>请选择 1 个视频</span><div><el-button @click="handleClosePicker">取消</el-button><el-button type="primary" :disabled="!pickerCheckedKey" @click="handlePickerConfirm">确认选择</el-button></div></div></template>
    </el-dialog>
    <el-dialog v-model="contentEditorVisible" title="修改投稿正文" width="920px" align-center destroy-on-close><MdEditor v-model="editableContent" height="560px" /><template #footer><el-button @click="handleCloseContentEditor">完成修改</el-button></template></el-dialog>
    <el-dialog v-model="titleEditorVisible" title="修改投稿标题" width="520px" align-center destroy-on-close class="short-video-title-editor"><el-input v-model="titleDraft" placeholder="请输入投稿标题" /><div><span :class="{ 'is-over': titleDraft.length > maxTitleLength }">当前字数 {{ titleDraft.length }}/{{ maxTitleLength }}</span><span v-if="titleDraft.length > maxTitleLength" class="is-over">标题超字，可能会被退单</span></div><template #footer><el-button @click="handleCloseTitleEditor">取消</el-button><el-button type="primary" @click="handleTitleConfirm">确认修改</el-button></template></el-dialog>
  </el-dialog>
</template>

<script setup lang="ts">
import { Check, Close, EditPen, Search, VideoCameraFilled } from "@element-plus/icons-vue";
import { ElMessageBox } from "element-plus";
import { MdPreview } from "md-editor-v3";
import { computed, h, nextTick, onMounted, reactive, ref, watch, type PropType } from "vue";
import { getArticleDetail, queryArticleList } from "@/api/biz/article";
import { queryArticleClassOptions } from "@/api/biz/articleClass";
import {
  queryCemaMarketingSubmissionAccount,
  submitCemaMarketingShortVideoMedia,
  type CemaMarketingShortVideoMediaSubmissionPayload,
} from "@/api/biz/providerMediaResources";
import { getUserCloudFileList } from "@/api/biz/userCloudFile";
import { getUserCloudFolderTree } from "@/api/biz/userCloudFolder";
import { showLoading, showToastFail, showToastOk } from "@/components/f-toast";
import MdEditor from "@/components/MdEditor/index.vue";
import bus from "@/utils/bus";
import { listToTreeOptimized } from "@/utils/array";

type SelectedVideo = {
  storage_key: string;
  url: string;
  coverUrl: string;
  name: string;
};

const props = defineProps({
  modelValue: Boolean,
  mediaRow: {
    type: Object as PropType<Record<string, any> | null>,
    default: null,
  },
});
const emit = defineEmits(["update:modelValue", "close"]);

const maxTitleLength = 20;
const maxContentLength = 3000;
const articleQuery = reactive({
  page: 1,
  pageSize: 20,
  title: "",
  articleClassId: undefined as number | string | undefined,
});
const articleList = ref<any[]>([]);
const articleTotal = ref(0);
const articleLoading = ref(false);
const articleError = ref(false);
const articleClassOptions = ref<any[]>([]);
const articleClassLoading = ref(false);
const selectedArticle = ref<any>(null);
const articleDetail = ref<any>({});
const articleDetailLoading = ref(false);
const articleDetailError = ref(false);
const originalTitle = ref("");
const editableTitle = ref("");
const titleDraft = ref("");
const titleEditorVisible = ref(false);
const originalContent = ref("");
const editableContent = ref("");
const contentEditorVisible = ref(false);
const remark = ref("");
const selectedVideo = ref<SelectedVideo | null>(null);
const submitting = ref(false);
const accountBalance = ref(0);
const accountBalanceLoading = ref(false);
const accountBalanceLoaded = ref(false);
const pickerShow = ref(false);
const pickerTree = ref<any[]>([]);
const pickerTreeLoading = ref(false);
const pickerTreeRef = ref<any>();
const pickerCurrentDir = ref("");
const pickerFiles = ref<any[]>([]);
const pickerCursor = ref("");
const pickerBaseUrl = ref("");
const pickerLoading = ref(false);
const pickerError = ref(false);
const pickerCheckedKey = ref("");
const pickerLoadedFiles = new Map<string, any>();
let articleRequestId = 0;
let articleDetailRequestId = 0;
let pickerRequestId = 0;
let accountBalanceRequestId = 0;

const hasValue = (value: any) => value !== undefined && value !== null && String(value).trim() !== "";
const sameId = (left: any, right: any) => hasValue(left) && hasValue(right) && String(left) === String(right);
const getValue = (row: any, keys: string[]) => keys.map((key) => row?.[key]).find(hasValue);

const mediaName = computed(() => String(getValue(props.mediaRow, ["account_name", "accountName", "name", "media_name", "nickname"]) || "未命名短视频账号").trim());
const mediaInitial = computed(() => mediaName.value.slice(0, 1) || "短");
const mediaUrl = computed(() => String(getValue(props.mediaRow, ["case_url", "caseUrl", "avatar_url", "avatarUrl"]) || "").trim());
const mediaMetaList = computed(() => [
  { label: "平台", value: getValue(props.mediaRow, ["platform_name", "platformName", "platform"]) },
  { label: "粉丝", value: formatCount(getValue(props.mediaRow, ["fans", "followers_count", "followersCount"])) },
  { label: "地区", value: getValue(props.mediaRow, ["province", "city", "area"]) },
].filter((item) => hasValue(item.value)).map((item) => ({ ...item, value: String(item.value) })));
const submissionPrice = computed(() => getValue(props.mediaRow, ["price", "price0", "cooperation_price", "cooperationPrice", "quote", "video_price"]));
const submissionPower = computed<number | null>(() => {
  const price = Number(submissionPrice.value);
  return hasValue(submissionPrice.value) && Number.isFinite(price) && price > 0 ? price * 100 : null;
});
const effectiveTitle = computed(() => editableTitle.value !== originalTitle.value ? editableTitle.value : originalTitle.value);
const effectiveContent = computed(() => editableContent.value !== originalContent.value ? editableContent.value : originalContent.value);
const hasTitleOverride = computed(() => editableTitle.value !== originalTitle.value);
const hasContentOverride = computed(() => editableContent.value !== originalContent.value);
const isTitleOverLimit = computed(() => Boolean(selectedArticle.value) && effectiveTitle.value.length > maxTitleLength);
const isContentOverLimit = computed(() => Boolean(selectedArticle.value) && effectiveContent.value.trim().length > maxContentLength);
const mediaId = computed(() => getValue(props.mediaRow, ["provider_media_id", "providerMediaId", "media_id"]));
const disabledReason = computed(() => {
  if (submitting.value) return "正在提交投稿，请勿关闭页面";
  if (!hasValue(mediaId.value)) return "投稿媒体信息不完整";
  if (!selectedArticle.value?.id) return "请先选择一篇文章";
  if (isContentOverLimit.value) return `正文字数超过 ${maxContentLength} 字上限`;
  if (!selectedVideo.value?.storage_key) return "请从云空间选择一个投稿视频";
  if (submissionPower.value === null) return "当前媒体暂无可用报价";
  if (accountBalanceLoading.value) return "正在获取媒体资源账户可用算力";
  if (!accountBalanceLoaded.value) return "无法获取媒体资源账户算力，请重新打开投稿窗口后重试";
  if (accountBalance.value < submissionPower.value) return "媒体资源账户可用算力不足，暂无法投稿。请联系平台管理员充值。";
  return "";
});

watch([() => props.modelValue, () => props.mediaRow], ([visible, row], [oldVisible, oldRow]) => {
  if (visible && row && (!oldVisible || row !== oldRow)) resetDialog();
});

const handleDialogModelValueChange = (visible: boolean) => {
  emit("update:modelValue", visible);
};

const handleDialogClosed = () => {
  emit("close");
};

const handleCloseDialog = () => {
  emit("update:modelValue", false);
};

const openTitleEditor = () => {
  titleDraft.value = effectiveTitle.value;
  titleEditorVisible.value = true;
};

const openContentEditor = () => {
  contentEditorVisible.value = true;
};

const handleTitleConfirm = () => {
  editableTitle.value = titleDraft.value;
  titleEditorVisible.value = false;
};

const handleCloseContentEditor = () => {
  contentEditorVisible.value = false;
};

const handleCloseTitleEditor = () => {
  titleEditorVisible.value = false;
};

const handleArticleSearch = () => {
  articleQuery.page = 1;
  clearSelectedArticle();
  loadArticles();
};

const handleArticlePageChange = () => {
  clearSelectedArticle();
  loadArticles();
};

const handleReloadArticles = () => {
  loadArticles();
};

const handleReloadPickerFiles = () => {
  loadPickerFiles(true);
};

const handleSelectArticle = (article: any) => {
  if (!hasValue(article?.id)) return;
  clearSelectedArticle();
  selectedArticle.value = article;
  articleDetail.value = { ...article };
  loadArticleDetail(article);
};

const openVideoPicker = () => {
  pickerCheckedKey.value = "";
  pickerShow.value = true;
  if (!pickerTree.value.length) loadPickerTree();
  else loadPickerFiles(true);
};

const handlePickerNodeClick = (data: any) => {
  const directory = String(data?.dir_path || data?.key || "").trim();
  if (!directory || directory === pickerCurrentDir.value) return;
  pickerCurrentDir.value = directory;
  loadPickerFiles(true);
};

const handlePickerEndReached = (direction: string) => {
  if (direction === "bottom") loadPickerFiles(false);
};

const handlePickerFileSelect = (file: any) => {
  pickerCheckedKey.value = file.storage_key;
};

const handlePickerConfirm = () => {
  const file = pickerLoadedFiles.get(pickerCheckedKey.value);
  if (!pickerCheckedKey.value || !file) return;
  selectedVideo.value = {
    storage_key: pickerCheckedKey.value,
    url: getPickerPreviewUrl(file),
    coverUrl: getPickerCoverUrl(file),
    name: file.file_name || "",
  };
  pickerShow.value = false;
};

const handleRemoveVideo = () => {
  selectedVideo.value = null;
};

const handleClosePicker = () => {
  pickerShow.value = false;
};

const handleConfirmSubmit = async () => {
  if (disabledReason.value) {
    showToastFail(disabledReason.value);
    return;
  }

  const trimmedRemark = remark.value.trim();
  const payload: CemaMarketingShortVideoMediaSubmissionPayload = {
    media_id: mediaId.value,
    article_id: selectedArticle.value.id,
    video: selectedVideo.value!.storage_key,
    ...(hasTitleOverride.value ? { title: editableTitle.value } : {}),
    ...(hasContentOverride.value ? { content: editableContent.value } : {}),
    ...(trimmedRemark ? { remark: trimmedRemark } : {}),
  };

  try {
    await ElMessageBox.confirm(
      h("div", { class: "short-video-submit-confirm" }, [
        ["投稿媒体", mediaName.value],
        ["投稿文章", selectedArticle.value.title || "未命名文章"],
        ["投稿标题", effectiveTitle.value],
        ["投稿视频", selectedVideo.value?.name || "未命名视频"],
        ["参考报价", `${formatPrice(submissionPrice.value)} 元（最终以渠道冻结为准）`],
        ["预计消耗", `${formatAmount(submissionPower.value)} 算力`],
      ].map(([label, value]) => h("div", [h("span", label), h("strong", value)]))),
      "确认投稿信息",
      {
        confirmButtonText: "确认并投稿",
        cancelButtonText: "返回修改",
        type: "warning",
      },
    );
  } catch {
    return;
  }

  submitting.value = true;
  showLoading("正在提交投稿，请勿关闭页面");
  try {
    await submitCemaMarketingShortVideoMedia(payload, submissionPower.value, { category: 6, mediaName: mediaName.value });
    bus.emit("refresh-account-balance");
    bus.emit("refresh-submission-orders");
    showToastOk("投稿已提交，请在投稿订单中查看进度");
    emit("update:modelValue", false);
  } catch (error: any) {
    showToastFail(error?.err_msg || "投稿失败");
  } finally {
    submitting.value = false;
  }
};

const formatPrice = (value: any) => {
  const price = Number(value);
  return hasValue(value) && Number.isFinite(price)
    ? new Intl.NumberFormat("zh-CN", { maximumFractionDigits: 2 }).format(price)
    : "-";
};

const formatAmount = (value: any) => {
  const amount = Number(value);
  return Number.isFinite(amount)
    ? new Intl.NumberFormat("zh-CN", { maximumFractionDigits: 2 }).format(amount)
    : "-";
};

const formatCount = (value: any) => {
  const count = Number(value);
  if (!Number.isFinite(count)) return "";
  return count >= 10000
    ? `${new Intl.NumberFormat("zh-CN", { maximumFractionDigits: 1 }).format(count / 10000)}万`
    : new Intl.NumberFormat("zh-CN").format(count);
};

const formatArticleSource = (source: any) => (Number(source) === 1 ? "手动创作" : "AI创作");

const getArticleMeta = (article: any) => [
  article?.keyword_text,
  article?.created_at ? String(article.created_at).slice(0, 10) : "",
].filter(hasValue).join(" · ") || "暂无文章信息";

const formatDate = (value: any) => (hasValue(value) ? String(value).slice(0, 10) : "");

const getPickerPreviewUrl = (file: any) => file.presigned_url || pickerBaseUrl.value + file.storage_key;

const getPickerCoverUrl = (file: any) => file.cover_preview_url
  || file.cover_presigned_url
  || (file.cover_url ? pickerBaseUrl.value + file.cover_url : "");

const formatPickerFileSize = (value: any) => {
  const bytes = Number(value);
  if (!Number.isFinite(bytes) || bytes < 0) return "";
  if (bytes < 1024 ** 2) return `${(bytes / 1024).toFixed(1)} KB`;
  if (bytes < 1024 ** 3) return `${(bytes / 1024 ** 2).toFixed(1)} MB`;
  return `${(bytes / 1024 ** 3).toFixed(1)} GB`;
};

function clearSelectedArticle() {
  articleDetailRequestId += 1;
  selectedArticle.value = null;
  articleDetail.value = {};
  originalTitle.value = "";
  editableTitle.value = "";
  originalContent.value = "";
  editableContent.value = "";
  titleEditorVisible.value = false;
  contentEditorVisible.value = false;
  articleDetailLoading.value = false;
  articleDetailError.value = false;
}

function resetDialog() {
  remark.value = "";
  selectedVideo.value = null;
  Object.assign(articleQuery, { page: 1, title: "", articleClassId: undefined });
  clearSelectedArticle();
  pickerShow.value = false;
  pickerTree.value = [];
  pickerCurrentDir.value = "";
  pickerFiles.value = [];
  pickerCursor.value = "";
  pickerBaseUrl.value = "";
  pickerCheckedKey.value = "";
  pickerLoadedFiles.clear();
  pickerRequestId += 1;
  loadAccountBalance();
  loadArticleClasses();
  loadArticles();
}

async function loadArticleDetail(article: any) {
  articleDetailLoading.value = true;
  const requestId = ++articleDetailRequestId;
  try {
    const { data } = await getArticleDetail(article.id);
    if (requestId !== articleDetailRequestId || !sameId(selectedArticle.value?.id, article.id)) return;
    articleDetail.value = { ...article, ...(data?.result || {}) };
    originalTitle.value = String(articleDetail.value.title || article.title || "未命名文章").trim();
    editableTitle.value = originalTitle.value;
    originalContent.value = String(articleDetail.value.content ?? "");
    editableContent.value = originalContent.value;
  } catch {
    if (requestId === articleDetailRequestId) articleDetailError.value = true;
  } finally {
    if (requestId === articleDetailRequestId) articleDetailLoading.value = false;
  }
}

async function loadArticleClasses() {
  articleClassLoading.value = true;
  try {
    const { data } = await queryArticleClassOptions();
    articleClassOptions.value = Array.isArray(data?.result) ? data.result : [];
  } catch {
    articleClassOptions.value = [];
  } finally {
    articleClassLoading.value = false;
  }
}

async function loadArticles() {
  const requestId = ++articleRequestId;
  articleLoading.value = true;
  articleError.value = false;
  try {
    const params: any = { page: articleQuery.page, page_size: articleQuery.pageSize };
    if (articleQuery.title.trim()) params.title = articleQuery.title.trim();
    if (hasValue(articleQuery.articleClassId)) params.article_class_id = articleQuery.articleClassId;
    const { data } = await queryArticleList(params);
    if (requestId !== articleRequestId) return;
    articleList.value = Array.isArray(data?.result?.rows) ? data.result.rows : [];
    articleTotal.value = Number(data?.result?.total) || 0;
  } catch {
    if (requestId !== articleRequestId) return;
    articleList.value = [];
    articleTotal.value = 0;
    articleError.value = true;
  } finally {
    if (requestId === articleRequestId) articleLoading.value = false;
  }
}

async function loadAccountBalance() {
  const requestId = ++accountBalanceRequestId;
  accountBalanceLoading.value = true;
  accountBalanceLoaded.value = false;

  try {
    const { data } = await queryCemaMarketingSubmissionAccount();
    if (requestId !== accountBalanceRequestId) return;
    accountBalance.value = Number(data?.result?.balance) || 0;
    accountBalanceLoaded.value = data?.result?.balance !== undefined;
  } catch {
    if (requestId !== accountBalanceRequestId) return;
    accountBalance.value = 0;
    accountBalanceLoaded.value = false;
  } finally {
    if (requestId === accountBalanceRequestId) accountBalanceLoading.value = false;
  }
}

async function loadPickerTree() {
  pickerTreeLoading.value = true;
  try {
    const { data } = await getUserCloudFolderTree();
    const list = Array.isArray(data?.result) ? data.result : [];
    pickerTree.value = listToTreeOptimized(list) as any[];
    if (!pickerTree.value.length) return;
    const first = pickerTree.value[0];
    pickerCurrentDir.value = String(first.dir_path || first.key || "");
    await nextTick();
    pickerTreeRef.value?.setCurrentKey(first.id);
    loadPickerFiles(true);
  } catch {
    pickerTree.value = [];
  } finally {
    pickerTreeLoading.value = false;
  }
}

async function loadPickerFiles(refresh = false) {
  if (pickerLoading.value || (!refresh && !pickerCursor.value)) return;
  const requestId = ++pickerRequestId;
  if (refresh) {
    pickerFiles.value = [];
    pickerCursor.value = "";
    pickerError.value = false;
  }

  pickerLoading.value = true;
  try {
    const { data } = await getUserCloudFileList({
      directory: pickerCurrentDir.value,
      cursor: refresh ? undefined : pickerCursor.value || undefined,
      limit: 40,
    });
    if (requestId !== pickerRequestId) return;
    const rows = Array.isArray(data?.result?.rows) ? data.result.rows : [];
    pickerBaseUrl.value = data?.result?.base_url || pickerBaseUrl.value;
    pickerCursor.value = data?.result?.cursor || "";
    rows.forEach((row: any) => pickerLoadedFiles.set(row.storage_key, row));
    const videos = rows.filter((row: any) => String(row?.mime_type || "").startsWith("video/"));
    pickerFiles.value = refresh ? videos : [...pickerFiles.value, ...videos];
  } catch {
    if (requestId !== pickerRequestId) return;
    pickerFiles.value = [];
    pickerCursor.value = "";
    pickerError.value = true;
  } finally {
    if (requestId === pickerRequestId) pickerLoading.value = false;
  }
}

onMounted(() => {
  if (props.modelValue && props.mediaRow) resetDialog();
});
</script>

<style lang="scss" scoped>
:global(.short-video-media-submission-dialog) {
  --short-video-accent: #fe2c55;
  --short-video-accent-hover: #e9234a;
  --short-video-soft: #fff0f3;
  --short-video-border: #ffc6d1;
  display: flex;
  flex-direction: column;
  max-height: calc(100vh - 60px);
}

:global(.short-video-media-submission-dialog .el-dialog__header),
:global(.short-video-media-submission-dialog .el-dialog__footer) {
  padding: 0;
  margin-right: 0;
}

:global(.short-video-media-submission-dialog .el-dialog__body) {
  flex: 1;
  min-height: 0;
  padding: 0;
  overflow: hidden;
}

:global(.short-video-picker-dialog) {
  --short-video-accent: #fe2c55;
  --short-video-accent-hover: #e9234a;
  --short-video-soft: #fff0f3;
  --short-video-border: #ffc6d1;
}

.short-video-media-submission-dialog {
  --short-video-accent: #fe2c55;
  --short-video-accent-hover: #e9234a;
  --short-video-soft: #fff0f3;
  --short-video-border: #ffc6d1;
  display: flex;
  flex-direction: column;
  max-height: calc(100vh - 60px);
  :deep(.el-dialog__header), :deep(.el-dialog__footer) {
    padding: 0;
    margin-right: 0;
  }
  :deep(.el-dialog__body) {
    flex: 1;
    min-height: 0;
    padding: 0;
    overflow: hidden;
  }
  .short-video-media-submission-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 18px 22px 16px;
    border-bottom: 1px solid var(--el-border-color-lighter);
    h2 {
      margin: 0;
      font-size: 17px;
      line-height: 24px;
    }
    p {
      margin: 3px 0 0;
      color: var(--el-text-color-secondary);
      font-size: 12px;
    }
  }
  .short-video-media-submission-shell {
    display: flex;
    flex-direction: column;
    height: min(62vh, 560px);
    min-height: 0;
    .short-video-media-submission-media-bar {
      display: flex;
      flex-shrink: 0;
      align-items: center;
      gap: 14px;
      padding: 11px 16px;
      border-bottom: 1px solid var(--el-border-color-lighter);
      background: linear-gradient(135deg, #fff0f3, #fff);
      .short-video-media-submission-media-main {
        display: flex;
        flex: 1;
        align-items: center;
        gap: 10px;
        min-width: 0;
        .short-video-media-submission-media-logo {
          display: flex;
          flex: 0 0 42px;
          align-items: center;
          justify-content: center;
          overflow: hidden;
          width: 42px;
          height: 42px;
          border-radius: 10px;
          background: linear-gradient(135deg, #ff879d, var(--short-video-accent));
          color: #fff;
          font-weight: 600;
        }
        .short-video-media-submission-media-info {
          min-width: 0;
          > div {
            display: flex;
            align-items: center;
            gap: 8px;
          }
          > div > span {
            padding: 1px 7px;
            border-radius: 5px;
            background: var(--short-video-accent);
            color: #fff;
            font-size: 10px;
            line-height: 16px;
          }
          strong {
            overflow: hidden;
            font-size: 14px;
            text-overflow: ellipsis;
            white-space: nowrap;
          }
          .short-video-media-submission-media-name-link {
            overflow: hidden;
            color: var(--short-video-accent);
            font-size: 14px;
            font-weight: 600;
            text-decoration: none;
            text-overflow: ellipsis;
            white-space: nowrap;

            &:hover {
              color: var(--short-video-accent-hover);
              text-decoration: underline;
            }
          }
          p {
            display: flex;
            flex-wrap: wrap;
            gap: 4px 12px;
            margin: 4px 0 0;
            color: var(--el-text-color-secondary);
            font-size: 11px;
          }
        }
      }
      .short-video-media-submission-price {
        display: grid;
        flex: 0 0 156px;
        grid-template-columns: 1fr auto;
        gap: 1px 8px;
        padding: 7px 11px;
        border-radius: 9px;
        background: var(--short-video-soft);
        > span {
          color: #c81d3e;
          font-size: 10px;
        }
        strong {
          color: var(--short-video-accent);
          font-size: 15px;
          text-align: right;
        }
        em {
          margin-left: 2px;
          font-size: 10px;
          font-style: normal;
        }
        small {
          grid-column: 1 / -1;
          color: var(--short-video-accent);
          font-size: 10px;
          text-align: right;
        }
      }
      .short-video-media-submission-price-notice {
        flex: 0 0 118px;
        color: var(--el-text-color-secondary);
        font-size: 10px;
        line-height: 16px;
      }
    }
    .short-video-media-submission-workspace {
      display: grid;
      flex: 1;
      grid-template-columns: 340px minmax(0, 1fr) 280px;
      gap: 12px;
      min-width: 0;
      min-height: 0;
      padding: 8px 12px 0;
      .short-video-media-submission-browser, .short-video-media-submission-detail, .short-video-media-submission-video {
        display: flex;
        flex-direction: column;
        min-width: 0;
        min-height: 0;
        overflow: hidden;
        border-radius: 10px;
        background: var(--el-bg-color);
        box-shadow: 0 1px 3px rgb(31 41 55 / 6%);
      }
      .short-video-media-submission-detail, .short-video-media-submission-video {
        display: grid;
        grid-template-rows: auto minmax(0, 1fr) auto;
      }
      .short-video-media-submission-panel-head {
        display: flex;
        flex-shrink: 0;
        align-items: center;
        justify-content: space-between;
        gap: 8px;
        min-height: 48px;
        padding: 0 14px;
        border-bottom: 1px solid var(--el-border-color-lighter);
        > div {
          display: flex;
          align-items: center;
          gap: 8px;
          min-width: 0;
        }
        strong {
          font-size: 14px;
        }
        em {
          color: var(--short-video-accent);
          font-style: normal;
        }
        > div > span {
          color: var(--el-text-color-secondary);
          font-size: 11px;
        }
        .short-video-media-submission-edit-actions {
          margin-left: auto;
          .short-video-media-submission-edit {
            display: inline-flex;
            align-items: center;
            gap: 3px;
            color: var(--el-color-primary);
            cursor: pointer;
            font-size: 12px;
            font-weight: 600;
            white-space: nowrap;
            &:hover {
              color: var(--el-color-primary-dark-2);
            }
            &.is-title {
              color: var(--el-color-success);
            }
            &.is-title:hover {
              color: var(--el-color-success-dark-2);
            }
          }
        }
        .short-video-media-submission-count {
          flex-shrink: 0;
          color: var(--el-text-color-secondary);
          font-size: 11px;
          white-space: nowrap;
        }
        .short-video-media-submission-count.is-over {
          color: var(--el-color-danger);
          font-weight: 600;
        }
      }
      .short-video-media-submission-browser {
        .short-video-media-submission-browser-filters {
          display: grid;
          grid-template-columns: minmax(0, 1fr) 110px;
          gap: 8px;
          padding: 12px;
          background: var(--el-fill-color-extra-light);
        }
        .short-video-media-submission-resource-list {
          flex: 1;
          min-height: 0;
          padding: 8px;
          overflow: auto;
          > :deep(.el-empty) {
            height: 100%;
            min-height: 220px;
          }
        }
        .short-video-media-submission-resource-card {
          display: flex;
          gap: 10px;
          width: 100%;
          padding: 8px 10px;
          border: 1px solid transparent;
          border-radius: 8px;
          background: transparent;
          color: inherit;
          cursor: pointer;
          text-align: left;
          &:hover {
            background: var(--el-fill-color-light);
          }
          &.is-selected {
            border-color: var(--short-video-border);
            background: var(--short-video-soft);
          }
          &.is-selected .short-video-media-submission-select-indicator {
            border-color: var(--short-video-accent);
            background: var(--short-video-accent);
            box-shadow: 0 0 0 3px rgb(254 44 85 / 12%);
          }
          &.is-selected .short-video-media-submission-select-indicator :deep(.el-icon) {
            opacity: 1;
            transform: scale(1);
          }
          &.is-selected .short-video-media-submission-resource-content > strong {
            color: var(--short-video-accent);
          }
          .short-video-media-submission-select-indicator {
            display: flex;
            flex: 0 0 18px;
            align-items: center;
            justify-content: center;
            width: 18px;
            height: 18px;
            margin-top: 2px;
            border: 1px solid var(--el-border-color);
            border-radius: 50%;
            color: #fff;
            font-size: 10px;
            transition: 0.18s;
            :deep(.el-icon) {
              opacity: 0;
              transform: scale(0);
              transition: 0.18s;
            }
          }
          .short-video-media-submission-resource-content {
            display: flex;
            flex: 1;
            flex-direction: column;
            gap: 3px;
            min-width: 0;
            > strong {
              display: -webkit-box;
              overflow: hidden;
              font-size: 13px;
              line-height: 20px;
              -webkit-box-orient: vertical;
              -webkit-line-clamp: 2;
            }
            > span {
              display: flex;
              flex-wrap: wrap;
              gap: 4px;
            }
            small {
              padding: 1px 5px;
              border-radius: 4px;
              background: var(--el-fill-color-light);
              color: var(--el-text-color-secondary);
              font-size: 10px;
              font-style: normal;
            }
            small:first-child {
              background: var(--short-video-soft);
              color: var(--short-video-accent);
            }
            em {
              overflow: hidden;
              color: var(--el-text-color-secondary);
              font-size: 11px;
              font-style: normal;
              text-overflow: ellipsis;
              white-space: nowrap;
            }
          }
        }
        .short-video-media-submission-pagination {
          display: flex;
          flex-shrink: 0;
          align-items: center;
          justify-content: center;
          min-height: 48px;
          border-top: 1px solid var(--el-border-color-lighter);
        }
      }
      .short-video-media-submission-detail {
        .short-video-media-submission-detail-body {
          display: flex;
          min-height: 0;
          overflow: hidden;
          > :deep(.el-empty), .short-video-media-submission-loading {
            display: flex;
            align-items: center;
            justify-content: center;
            width: 100%;
          }
        }
        .short-video-media-submission-article-preview {
          width: 100%;
          padding: 22px 26px;
          overflow: auto;
          h1 {
            margin: 0;
            font-size: 23px;
            line-height: 34px;
          }
          > div {
            display: flex;
            flex-wrap: wrap;
            gap: 6px;
            margin: 11px 0 18px;
          }
          > div > span, > div > time {
            padding: 2px 7px;
            border-radius: 4px;
            background: var(--el-fill-color-light);
            color: var(--el-text-color-secondary);
            font-size: 11px;
          }
          :deep(.md-editor-preview-wrapper) {
            padding: 0;
          }
        }
        .short-video-media-submission-remark {
          display: flex;
          align-items: center;
          gap: 8px;
          padding: 6px 12px;
          border-top: 1px solid var(--el-border-color-lighter);
          background: var(--el-fill-color-extra-light);
          label {
            flex-shrink: 0;
            font-size: 13px;
            font-weight: 600;
          }
          label > span {
            margin-left: 5px;
            color: var(--el-text-color-secondary);
            font-size: 10px;
            font-weight: 400;
          }
          :deep(.el-input) {
            --el-input-height: 28px;
            flex: 1;
            min-width: 0;
          }
        }
      }
      .short-video-media-submission-video {
        .short-video-media-submission-video-body {
          display: flex;
          flex: 1;
          flex-direction: column;
          gap: 10px;
          min-height: 0;
          padding: 12px;
          overflow: auto;
          > video {
            width: 100%;
            max-height: 310px;
            border-radius: 8px;
            background: #1d1d1f;
            object-fit: contain;
          }
          > strong {
            overflow: hidden;
            font-size: 13px;
            line-height: 20px;
            text-overflow: ellipsis;
            white-space: nowrap;
          }
          > span {
            color: var(--el-text-color-secondary);
            font-size: 11px;
          }
        }
        .short-video-media-submission-video-empty {
          display: flex;
          flex: 1;
          flex-direction: column;
          align-items: center;
          justify-content: center;
          gap: 8px;
          min-height: 200px;
          padding: 24px 12px;
          border: 1px dashed var(--short-video-border);
          border-radius: 8px;
          background: var(--short-video-soft);
          text-align: center;
          :deep(.el-icon) {
            color: var(--short-video-accent);
            font-size: 42px;
          }
          strong {
            font-size: 13px;
          }
          span {
            color: var(--el-text-color-secondary);
            font-size: 11px;
          }
          :deep(.el-button--primary) {
            --el-button-bg-color: var(--short-video-accent);
            --el-button-border-color: var(--short-video-accent);
            --el-button-hover-bg-color: var(--short-video-accent-hover);
            --el-button-hover-border-color: var(--short-video-accent-hover);
            color: #fff;
          }
        }
        .short-video-media-submission-video-actions {
          display: flex;
          gap: 8px;
          padding: 10px 12px 12px;
          border-top: 1px solid var(--el-border-color-lighter);
        }
      }
    }
  }
  .short-video-media-submission-footer {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    min-height: 60px;
    padding: 0 22px;

    .short-video-media-submission-power-summary {
      display: flex;
      align-items: baseline;
      gap: 8px;
      min-width: 0;

      > span,
      small {
        color: var(--el-text-color-secondary);
        font-size: 11px;
      }

      strong {
        color: var(--short-video-accent);
        font-size: 17px;
        line-height: 24px;
      }
    }

    .short-video-media-submission-footer-actions {
      display: flex;
      flex-shrink: 0;
      gap: 8px;

      > span {
        display: inline-flex;
      }

      .short-video-media-submission-cancel-button {
        --el-button-bg-color: var(--short-video-soft);
        --el-button-border-color: var(--short-video-border);
        --el-button-hover-bg-color: #ffe0e7;
        --el-button-hover-border-color: var(--short-video-accent);
        --el-button-hover-text-color: var(--short-video-accent-hover);
        --el-button-text-color: var(--short-video-accent);
      }

      .short-video-media-submission-submit-button {
        --el-button-bg-color: var(--short-video-accent);
        --el-button-border-color: var(--short-video-accent);
        --el-button-hover-bg-color: var(--short-video-accent-hover);
        --el-button-hover-border-color: var(--short-video-accent-hover);
        --el-button-active-bg-color: var(--short-video-accent-hover);
        --el-button-active-border-color: var(--short-video-accent-hover);
        --el-button-disabled-bg-color: var(--short-video-border);
        --el-button-disabled-border-color: var(--short-video-border);
      }
    }
  }
}
.short-video-picker-dialog {
  --short-video-accent: #fe2c55;
  --short-video-soft: #fff0f3;
  .short-video-picker {
    display: grid;
    grid-template-columns: 230px minmax(0, 1fr);
    gap: 12px;
    height: min(58vh, 480px);
    > aside, > main {
      display: flex;
      flex-direction: column;
      min-height: 0;
      overflow: hidden;
      border: 1px solid var(--el-border-color-lighter);
      border-radius: 8px;
    }
    > aside > div:first-child {
      padding: 10px 12px;
      border-bottom: 1px solid var(--el-border-color-lighter);
      background: var(--el-fill-color-extra-light);
      font-size: 13px;
      font-weight: 600;
    }
    .short-video-picker-tree {
      flex: 1;
      overflow: auto;
      :deep(.el-tree) {
        --el-tree-node-hover-bg-color: var(--short-video-soft);
        padding: 6px;
        background: transparent;
      }
      :deep(.el-tree-node.is-current > .el-tree-node__content) {
        background: var(--short-video-soft);
        color: var(--short-video-accent);
      }
    }
    .short-video-picker-scroll {
      flex: 1;
      min-height: 0;
    }
    .short-video-picker-grid {
      display: grid;
      grid-template-columns: repeat(auto-fill, minmax(118px, 1fr));
      gap: 10px;
      min-height: 100%;
      padding: 12px;
      .short-video-picker-card {
        position: relative;
        overflow: hidden;
        min-height: 150px;
        border: 2px solid transparent;
        border-radius: 8px;
        background: var(--el-fill-color-light);
        cursor: pointer;
        transition: 0.18s;
        :deep(.el-image) {
          display: block;
          width: 100%;
          height: 150px;
        }
        &.is-checked {
          border-color: var(--short-video-accent);
          box-shadow: 0 0 0 3px rgb(254 44 85 / 12%);
        }
        &.is-checked .short-video-picker-check {
          opacity: 1;
          transform: scale(1);
        }
        .short-video-picker-check {
          position: absolute;
          top: 5px;
          right: 5px;
          display: flex;
          align-items: center;
          justify-content: center;
          width: 20px;
          height: 20px;
          border-radius: 50%;
          background: var(--short-video-accent);
          color: #fff;
          font-size: 12px;
          opacity: 0;
          transform: scale(0);
          transition: 0.18s;
        }
        > small {
          position: absolute;
          top: 5px;
          left: 5px;
          padding: 1px 5px;
          border-radius: 4px;
          background: rgb(0 0 0 / 62%);
          color: #fff;
          font-size: 10px;
        }
        > strong {
          position: absolute;
          right: 0;
          bottom: 0;
          left: 0;
          overflow: hidden;
          padding: 14px 6px 5px;
          background: linear-gradient(to bottom, transparent, rgb(0 0 0 / 78%));
          color: #fff;
          font-size: 10px;
          text-overflow: ellipsis;
          white-space: nowrap;
        }
      }
      .short-video-picker-placeholder {
        display: flex;
        flex-direction: column;
        align-items: center;
        justify-content: center;
        gap: 4px;
        height: 150px;
        color: var(--short-video-accent);
        :deep(.el-icon) {
          font-size: 28px;
        }
        span {
          font-size: 11px;
        }
      }
    }
  }
  .short-video-picker-footer {
    display: flex;
    align-items: center;
    justify-content: space-between;
    > span {
      color: var(--el-text-color-secondary);
      font-size: 12px;
    }
    > div {
      display: flex;
      gap: 8px;
    }
    :deep(.el-button--primary) {
      --el-button-bg-color: var(--short-video-accent);
      --el-button-border-color: var(--short-video-accent);
    }
  }
}
.short-video-title-editor {
  > div {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-top: 8px;
    color: var(--el-text-color-secondary);
    font-size: 12px;
    .is-over {
      color: var(--el-color-danger);
      font-weight: 600;
    }
  }
}
@media (max-width: 1080px) {
  .short-video-media-submission-dialog {
    width: calc(100vw - 24px) !important;
    .short-video-media-submission-shell .short-video-media-submission-workspace {
      grid-template-columns: 300px minmax(0, 1fr) 240px;
    }
    .short-video-media-submission-shell .short-video-media-submission-media-bar .short-video-media-submission-price-notice {
      display: none;
    }
  }
}
@media (max-width: 820px) {
  .short-video-media-submission-dialog {
    width: calc(100vw - 24px) !important;
    height: calc(100vh - 28px);
    :deep(.el-dialog__body) {
      overflow: auto;
    }
    .short-video-media-submission-shell {
      height: auto;
      .short-video-media-submission-media-bar {
        align-items: flex-start;
        .short-video-media-submission-price {
          display: none;
        }
      }
      .short-video-media-submission-workspace {
        grid-template-columns: 1fr;
        .short-video-media-submission-browser {
          min-height: 420px;
        }
        .short-video-media-submission-video {
          min-height: 300px;
        }
        .short-video-media-submission-detail .short-video-media-submission-remark {
          flex-direction: column;
          align-items: stretch;
        }
      }
    }
    .short-video-media-submission-footer {
      flex-direction: column;
      align-items: stretch;
      padding: 10px 16px;
      > div {
        justify-content: flex-end;
      }
    }
  }
  :global(.short-video-picker-dialog) .short-video-picker {
    grid-template-columns: 1fr;
    height: auto;
    > aside {
      max-height: 200px;
    }
    > main {
      height: 320px;
    }
  }
}
</style>

<style lang="scss">
/* 确认投稿弹窗由 ElMessageBox 渲染并 teleport 到 body，scoped 样式无法命中，需全局声明 */
.short-video-submit-confirm {
  display: flex;
  flex-direction: column;
  gap: 8px;

  .el-message-box__message & {
    padding-top: 3px;
  }

  div {
    display: grid;
    grid-template-columns: 70px minmax(0, 1fr);
    gap: 8px;
  }

  span {
    color: var(--el-text-color-secondary);
    font-size: 12px;
  }

  strong {
    overflow: hidden;
    font-size: 12px;
    font-weight: 500;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
}
</style>
