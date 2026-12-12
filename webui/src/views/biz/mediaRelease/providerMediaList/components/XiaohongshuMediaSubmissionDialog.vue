<template>
  <el-dialog
    :model-value="modelValue"
    width="1320px"
    align-center
    append-to-body
    destroy-on-close
    :show-close="false"
    class="xiaohongshu-media-submission-dialog"
    @update:model-value="emit('update:modelValue', $event)"
    @closed="emit('close')"
  >
    <template #header>
      <div class="xiaohongshu-media-submission-dialog-header">
        <div>
          <h2>小红书投稿</h2>
          <p>选择笔记内容并确认发布要求</p>
        </div>
        <el-button text circle aria-label="关闭投稿弹层" @click="emit('update:modelValue', false)">
          <el-icon><Close /></el-icon>
        </el-button>
      </div>
    </template>

    <div class="xiaohongshu-media-submission-shell">
      <section v-if="mediaRow" class="xiaohongshu-media-submission-media-bar">
        <div class="xiaohongshu-media-submission-media-main">
          <div class="xiaohongshu-media-submission-media-logo">
            <span>{{ mediaInitial }}</span>
          </div>
          <div class="xiaohongshu-media-submission-media-info">
            <div>
              <span class="xiaohongshu-media-submission-media-type">小红书</span>
              <strong :title="mediaName">{{ mediaName }}</strong>
            </div>
            <div v-if="mediaMetaList.length" class="xiaohongshu-media-submission-media-meta">
              <span v-for="item in mediaMetaList" :key="item.label">
                <i>{{ item.label }}</i>{{ item.value }}
              </span>
            </div>
          </div>
        </div>

        <div class="xiaohongshu-media-submission-price-list">
          <div class="xiaohongshu-media-submission-price-item">
            <span>{{ publishMode === "image-text" ? "图文报价" : "视频报价" }}</span>
            <strong>{{ formatPrice(submissionPrice) }}<em v-if="hasValue(submissionPrice)">元</em></strong>
            <small v-if="submissionPower !== null">约 {{ formatPowerAmount(submissionPower) }} 算力</small>
          </div>
        </div>

        <div class="xiaohongshu-media-submission-mode-control">
          <span>投稿形态</span>
          <el-radio-group
            v-model="publishMode"
            size="small"
            fill="var(--xiaohongshu-media-accent)"
            text-color="#fff"
            class="xiaohongshu-media-submission-mode-switch"
          >
            <el-radio-button value="image-text">
              <el-icon><Picture /></el-icon>
              图文发布
            </el-radio-button>
            <el-radio-button value="video">
              <el-icon><VideoCamera /></el-icon>
              视频发布
            </el-radio-button>
          </el-radio-group>
        </div>
      </section>

      <section class="xiaohongshu-media-submission-workspace">
        <aside class="xiaohongshu-media-submission-browser">
          <div class="xiaohongshu-media-submission-panel-head">
            <div>
              <strong>文章库</strong>
              <span>共 {{ articleTotal }} 篇</span>
              <span
                class="xiaohongshu-media-submission-word-count"
                :class="{ 'is-over': isTitleOverLimit }"
              >
                <template v-if="isTitleOverLimit">当前选择文章标题超字，可能被退回</template>
                <template v-else-if="selectedArticle">标题字数 {{ noteTitleLength }}/{{ maxTitleLength }}</template>
                <template v-else>标题上限 {{ maxTitleLength }} 字</template>
              </span>
            </div>
          </div>

          <div class="xiaohongshu-media-submission-browser-filters">
            <el-input
              v-model="articleQuery.title"
              size="small"
              clearable
              placeholder="搜索文章标题"
              @clear="handleArticleSearch"
              @keyup.enter="handleArticleSearch"
            >
              <template #prefix><el-icon><Search /></el-icon></template>
            </el-input>
            <el-select
              v-model="articleQuery.articleClassId"
              size="small"
              clearable
              filterable
              placeholder="全部分类"
              :loading="articleClassLoading"
              @change="handleArticleSearch"
            >
              <el-option
                v-for="item in articleClassOptions"
                :key="item.id"
                :label="item.label"
                :value="item.id"
              />
            </el-select>
          </div>

          <div v-loading="articleLoading" class="xiaohongshu-media-submission-resource-list">
            <el-empty v-if="articleError" description="文章列表加载失败" :image-size="54">
              <el-button type="primary" size="small" @click="loadArticles">重新加载</el-button>
            </el-empty>
            <el-empty v-else-if="!articleLoading && !articleList.length" description="暂无可选择的文章" :image-size="54" />
            <template v-else>
              <button
                v-for="article in articleList"
                :key="article.id"
                type="button"
                class="provider-media-submission-resource-card"
                :class="{ 'is-selected': sameId(selectedArticle?.id, article.id) }"
                :aria-pressed="sameId(selectedArticle?.id, article.id)"
                @click="handleSelectArticle(article)"
              >
                <span class="provider-media-submission-select-indicator">
                  <el-icon><Check /></el-icon>
                </span>
                <span class="provider-media-submission-resource-content">
                  <strong>{{ article.title || "未命名文章" }}</strong>
                  <span class="provider-media-submission-resource-tags">
                    <small v-if="article.article_class_name" class="is-category">{{ article.article_class_name }}</small>
                    <small class="is-source">{{ formatArticleSource(article.source) }}</small>
                    <small class="is-submission">已投 {{ article.total_submission_count || 0 }} 次</small>
                  </span>
                  <span class="provider-media-submission-resource-meta">{{ getArticleMeta(article) }}</span>
                </span>
              </button>
            </template>
          </div>

          <div class="xiaohongshu-media-submission-pagination">
            <el-pagination
              v-model:current-page="articleQuery.page"
              size="small"
              background
              layout="prev, pager, next"
              :page-size="articleQuery.pageSize"
              :total="articleTotal"
              @current-change="handleArticlePageChange"
            />
          </div>
        </aside>

        <main class="xiaohongshu-media-submission-detail">
          <div class="xiaohongshu-media-submission-panel-head">
            <div>
              <strong>笔记预览</strong>
              <span v-if="selectedArticle">已选择</span>
            </div>
            <div
              v-if="selectedArticle && !articleDetailLoading && !articleDetailError"
              class="xiaohongshu-media-submission-edit-actions"
            >
              <span
                class="xiaohongshu-media-submission-content-edit is-title-edit"
                role="button"
                tabindex="0"
                @click="openNoteTitleEditor"
                @keydown.enter="openNoteTitleEditor"
                @keydown.space.prevent="openNoteTitleEditor"
              >
                <el-icon><EditPen /></el-icon>
                <span>修改标题</span>
              </span>
              <span
                class="xiaohongshu-media-submission-content-edit"
                role="button"
                tabindex="0"
                @click="isEditingArticleContent = true"
                @keydown.enter="isEditingArticleContent = true"
                @keydown.space.prevent="isEditingArticleContent = true"
              >
                <el-icon><EditPen /></el-icon>
                <span>修改正文</span>
              </span>
            </div>
            <span
              v-if="selectedArticle && !articleDetailLoading && !articleDetailError"
              class="xiaohongshu-media-submission-word-count"
              :class="{ 'is-over': isContentOverLimit }"
            >
              <template v-if="isContentOverLimit">当前选择文章正文超字，可能被退回</template>
              正文字数 {{ articleContentLength }}/{{ maxContentLength }}
            </span>
          </div>

          <div class="xiaohongshu-media-submission-detail-body">
            <el-empty v-if="!selectedArticle" description="从左侧文章库选择一篇文章，标题作为笔记标题、正文作为笔记文案" :image-size="86" />
            <div v-else-if="articleDetailLoading" v-loading="articleDetailLoading" class="xiaohongshu-media-submission-loading" />
            <el-empty v-else-if="articleDetailError" description="文章详情加载失败" :image-size="64">
              <el-button type="primary" size="small" @click="handleSelectArticle(selectedArticle)">重新加载</el-button>
            </el-empty>
            <div v-else class="xiaohongshu-media-submission-article-preview">
              <article>
                <h1>{{ noteTitle }}</h1>
                <div class="xiaohongshu-media-submission-article-meta">
                  <span v-if="articleDetail.article_class_name">{{ articleDetail.article_class_name }}</span>
                  <span v-if="articleDetail.keyword_text">{{ articleDetail.keyword_text }}</span>
                  <time v-if="articleDetail.created_at">{{ formatDate(articleDetail.created_at) }}</time>
                </div>
                <MdPreview
                  :model-value="effectiveArticleContent"
                  language="zh-CN"
                  preview-theme="default"
                  code-theme="github"
                />
              </article>
            </div>
          </div>

          <section class="xiaohongshu-media-submission-remark">
            <label>投稿备注 <span>选填，最多 1000 字</span></label>
            <el-input
              v-model="remark"
              maxlength="1000"
              show-word-limit
              placeholder="可填写发布要求或其他说明"
            />
          </section>
        </main>

        <aside v-if="publishMode === 'image-text'" class="xiaohongshu-media-submission-images">
          <div class="xiaohongshu-media-submission-panel-head">
            <div>
              <strong>笔记配图（<em>必选</em>）</strong>
              <span>{{ selectedImages.length }}/{{ maxImageCount }}</span>
            </div>
          </div>

          <div class="xiaohongshu-media-submission-images-body">
            <p class="xiaohongshu-media-submission-images-tip">必选 {{ `1-${maxImageCount}` }} 张配图。</p>

            <div class="xiaohongshu-media-submission-image-grid">
              <div
                v-for="(image, index) in selectedImages"
                :key="image.storage_key"
                class="xiaohongshu-media-submission-image-card"
              >
                <el-image :src="image.url" fit="cover" lazy @click="openSelectedImagePreview(image.url)" />
                <span class="xiaohongshu-media-submission-image-order">{{ index + 1 }}</span>
                <div class="xiaohongshu-media-submission-image-actions">
                  <button type="button" aria-label="上移图片" :disabled="index === 0" @click.stop="moveSelectedImage(index, -1)">
                    <el-icon><ArrowUp /></el-icon>
                  </button>
                  <button type="button" aria-label="下移图片" :disabled="index === selectedImages.length - 1" @click.stop="moveSelectedImage(index, 1)">
                    <el-icon><ArrowDown /></el-icon>
                  </button>
                  <button type="button" aria-label="移除图片" @click.stop="removeSelectedImage(index)">
                    <el-icon><Delete /></el-icon>
                  </button>
                </div>
              </div>

              <button v-if="selectedImages.length < maxImageCount" type="button" class="xiaohongshu-media-submission-image-add" @click="openImagePicker">
                <el-icon><Plus /></el-icon>
                <span>从云空间选择</span>
              </button>
            </div>
          </div>
        </aside>

        <aside v-else class="xiaohongshu-media-submission-video">
          <div class="xiaohongshu-media-submission-panel-head">
            <div>
              <strong>投稿视频（<em>必选</em>）</strong>
              <span>{{ selectedVideo ? "已选择 1 个" : "请选择 1 个" }}</span>
            </div>
          </div>

          <div class="xiaohongshu-media-submission-video-body">
            <template v-if="selectedVideo">
              <video
                :src="selectedVideo.url"
                :poster="selectedVideo.coverUrl"
                controls
                controlslist="nodownload"
                disablepictureinpicture
                preload="metadata"
              />
              <strong :title="selectedVideo.name">{{ selectedVideo.name || "未命名视频" }}</strong>
              <span>视频将以云空间文件投稿</span>
            </template>
            <div v-else class="xiaohongshu-media-submission-video-empty">
              <el-icon><VideoCameraFilled /></el-icon>
              <strong>请选择一个云空间视频</strong>
              <span>仅支持已上传到云空间的视频文件</span>
              <el-button type="primary" @click="openVideoPicker">从云空间选择视频</el-button>
            </div>
          </div>
          <div v-if="selectedVideo" class="xiaohongshu-media-submission-video-actions">
            <el-button size="small" @click="openVideoPicker">更换视频</el-button>
            <el-button size="small" type="danger" plain @click="removeSelectedVideo">移除</el-button>
          </div>
        </aside>
      </section>
    </div>

    <template #footer>
      <div class="xiaohongshu-media-submission-footer">
        <div class="xiaohongshu-media-submission-power-summary">
          <span>预计消耗</span>
          <strong>{{ submissionPower === null ? "-" : `${formatPowerAmount(submissionPower)} 算力` }}</strong>
          <small>账户可用 {{ accountBalanceLoaded ? `${formatPowerAmount(accountBalance)} 算力` : accountBalanceLoading ? "算力加载中" : "暂无法获取算力" }}</small>
        </div>
        <div class="xiaohongshu-media-submission-actions">
          <el-button @click="emit('update:modelValue', false)">取消</el-button>
          <el-tooltip :disabled="!disabledReason" :content="disabledReason">
            <span>
              <el-button
                type="primary"
                :loading="submitting"
                :disabled="Boolean(disabledReason)"
                @click="handleConfirmSubmit"
              >
                确认投稿
              </el-button>
            </span>
          </el-tooltip>
        </div>
      </div>
    </template>

    <el-dialog
      v-model="pickerShow"
      :title="pickerType === 'image' ? '选择云空间图片' : '选择云空间视频'"
      width="980px"
      align-center
      append-to-body
      destroy-on-close
      class="xhs-image-picker-dialog"
    >
      <div class="xhs-image-picker">
        <aside class="xhs-image-picker-aside">
          <div class="xhs-image-picker-aside-head">云空间目录</div>
          <div v-loading="pickerTreeLoading" class="xhs-image-picker-tree">
            <el-tree
              v-if="pickerTree.length"
              ref="pickerTreeRef"
              :data="pickerTree"
              node-key="id"
              :props="{ label: 'label', children: 'children' }"
              highlight-current
              default-expand-all
              @node-click="handlePickerNodeClick"
            />
            <el-empty v-else-if="!pickerTreeLoading" description="暂无云空间目录" :image-size="54">
              <p class="xhs-image-picker-aside-tip">请先在云空间中整理目录并上传素材</p>
            </el-empty>
          </div>
        </aside>

        <div class="xhs-image-picker-main">
          <el-scrollbar
            v-loading="pickerLoading"
            class="xhs-image-picker-scroll"
            @end-reached="handlePickerEndReached"
          >
            <div class="xhs-image-picker-grid">
              <el-empty v-if="pickerError" :description="pickerType === 'image' ? '图片加载失败' : '视频加载失败'" :image-size="54">
                <el-button type="primary" size="small" @click="loadPickerFiles(true)">重新加载</el-button>
              </el-empty>
              <el-empty
                v-else-if="!pickerLoading && !pickerFiles.length"
                :description="pickerType === 'image' ? '当前目录暂无图片' : '当前目录暂无视频'"
                :image-size="54"
              />
              <template v-else>
                <div
                  v-for="file in pickerFiles"
                  :key="file.storage_key"
                  role="button"
                  tabindex="0"
                  class="xhs-image-picker-card"
                  :class="{ 'is-checked': isPickerFileChecked(file) }"
                  :aria-pressed="isPickerFileChecked(file)"
                  @click="togglePickerFile(file)"
                  @keydown.enter="togglePickerFile(file)"
                  @keydown.space.prevent="togglePickerFile(file)"
                >
                  <el-image v-if="pickerType === 'image'" :src="getPickerPreviewUrl(file)" fit="cover" lazy />
                  <el-image v-else-if="getPickerCoverUrl(file)" :src="getPickerCoverUrl(file)" fit="cover" lazy />
                  <div v-else class="xhs-video-picker-cover">
                    <el-icon><VideoCameraFilled /></el-icon>
                    <span>视频</span>
                  </div>
                  <button
                    v-if="pickerType === 'video'"
                    type="button"
                    class="xhs-video-picker-preview"
                    aria-label="预览视频"
                    @click.stop="openPickerVideoPreview(file)"
                  >
                    <el-icon><CaretRight /></el-icon>
                  </button>
                  <span v-if="formatPickerFileSize(file.file_size)" class="xhs-image-picker-size">
                    {{ formatPickerFileSize(file.file_size) }}
                  </span>
                  <span class="xhs-image-picker-check">
                    <el-icon v-if="!isPickerFileChecked(file)"><Plus /></el-icon>
                    <template v-else>{{ pickerType === 'image' ? getPickerFileOrder(file) : "✓" }}</template>
                  </span>
                  <span class="xhs-image-picker-name" :title="file.file_name">{{ file.file_name }}</span>
                </div>
              </template>
            </div>
          </el-scrollbar>
        </div>
      </div>

      <template #footer>
        <div class="xhs-image-picker-footer">
          <span v-if="pickerType === 'image'">已选 {{ selectedImages.length + pickerCheckedKeys.length }}/{{ maxImageCount }} 张，还可选择 {{ remainingImageCount }} 张</span>
          <span v-else>请选择 1 个视频</span>
          <div>
            <el-button @click="pickerShow = false">取消</el-button>
            <el-button type="primary" :disabled="!pickerCheckedKeys.length" @click="handlePickerConfirm">
              {{ pickerType === "image" ? "确认添加" : "确认选择" }}
            </el-button>
          </div>
        </div>
      </template>
    </el-dialog>
    <el-dialog
      v-model="pickerVideoPreviewVisible"
      title="预览云空间视频"
      width="860px"
      align-center
      append-to-body
      destroy-on-close
      class="xhs-video-preview-dialog"
      @closed="pickerVideoPreview = null"
    >
      <video
        v-if="pickerVideoPreview"
        :src="pickerVideoPreview.url"
        :poster="pickerVideoPreview.coverUrl"
        controls
        autoplay
        class="xhs-video-preview-player"
      />
    </el-dialog>
    <el-dialog
      v-model="isEditingArticleContent"
      title="修改笔记正文"
      width="920px"
      align-center
      append-to-body
      destroy-on-close
    >
      <MdEditor v-model="editableArticleContent" height="560px" />
      <template #footer>
        <el-button @click="isEditingArticleContent = false">完成修改</el-button>
      </template>
    </el-dialog>
    <el-dialog
      v-model="isEditingNoteTitle"
      title="修改笔记标题"
      width="520px"
      align-center
      append-to-body
      destroy-on-close
      class="xiaohongshu-note-title-editor"
    >
      <div class="xiaohongshu-note-title-editor-body">
        <el-input v-model="noteTitleDraft" placeholder="请输入笔记标题" />
        <div class="xiaohongshu-note-title-editor-status">
          <span :class="{ 'is-over': isNoteTitleDraftOverLimit }">
            当前字数 {{ noteTitleDraftLength }}/{{ maxTitleLength }}
          </span>
          <span v-if="isNoteTitleDraftOverLimit" class="is-over">标题超字，可能会被退单</span>
        </div>
      </div>
      <template #footer>
        <el-button @click="isEditingNoteTitle = false">取消</el-button>
        <el-button type="primary" :disabled="isNoteTitleDraftOverLimit" @click="handleNoteTitleConfirm">
          确认修改
        </el-button>
      </template>
    </el-dialog>
    <el-image-viewer
      v-if="selectedImagePreviewVisible"
      :url-list="[selectedImagePreviewUrl]"
      :initial-index="0"
      hide-on-click-modal
      teleported
      @close="selectedImagePreviewVisible = false"
    />
  </el-dialog>
</template>

<script setup lang="ts">
import {
  ArrowDown,
  ArrowUp,
  CaretRight,
  Check,
  Close,
  Delete,
  EditPen,
  Picture,
  Plus,
  Search,
  VideoCamera,
  VideoCameraFilled,
} from "@element-plus/icons-vue";
import { ElMessageBox } from "element-plus";
import { MdPreview } from "md-editor-v3";
import { computed, h, nextTick, onMounted, reactive, ref, watch, type PropType } from "vue";
import { getArticleDetail, queryArticleList } from "@/api/biz/article";
import { queryArticleClassOptions } from "@/api/biz/articleClass";
import {
  queryCemaMarketingSubmissionAccount,
  submitCemaMarketingXiaohongshuMedia,
  type CemaMarketingXiaohongshuMediaSubmissionPayload,
} from "@/api/biz/providerMediaResources";
import { getUserCloudFileList } from "@/api/biz/userCloudFile";
import { getUserCloudFolderTree } from "@/api/biz/userCloudFolder";
import { showLoading, showToastFail, showToastOk } from "@/components/f-toast";
import MdEditor from "@/components/MdEditor/index.vue";
import bus from "@/utils/bus";
import { listToTreeOptimized } from "@/utils/array";

type XhsPublishMode = "image-text" | "video";

type MediaMetaItem = {
  label: string;
  value: string;
};

type SelectedImage = {
  storage_key: string;
  url: string;
  name: string;
};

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
  industryNames: {
    type: Object as PropType<Record<string, string>>,
    default: () => ({}),
  },
});

const emit = defineEmits(["update:modelValue", "close"]);

const maxImageCount = 18;

const maxTitleLength = 20;

const maxContentLength = 1000;

const publishMode = ref<XhsPublishMode>("image-text");
const remark = ref("");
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
const originalNoteTitle = ref("");
const editableNoteTitle = ref("");
const noteTitleDraft = ref("");
const isEditingNoteTitle = ref(false);
const hasNoteTitleOverride = computed(() => editableNoteTitle.value !== originalNoteTitle.value);
const effectiveNoteTitle = computed(() =>
  hasNoteTitleOverride.value ? editableNoteTitle.value : originalNoteTitle.value,
);
const originalArticleContent = ref("");
const editableArticleContent = ref("");
const isEditingArticleContent = ref(false);
const hasArticleContentOverride = computed(() => editableArticleContent.value !== originalArticleContent.value);
const effectiveArticleContent = computed(() =>
  hasArticleContentOverride.value ? editableArticleContent.value : originalArticleContent.value,
);
const selectedImages = ref<SelectedImage[]>([]);
const selectedVideo = ref<SelectedVideo | null>(null);
const pickerVideoPreview = ref<SelectedVideo | null>(null);
const pickerVideoPreviewVisible = ref(false);
const selectedImagePreviewUrl = ref("");
const selectedImagePreviewVisible = ref(false);
const submitting = ref(false);
const accountBalance = ref(0);
const accountBalanceLoading = ref(false);
const accountBalanceLoaded = ref(false);
let articleRequestId = 0;
let articleDetailRequestId = 0;
let accountBalanceRequestId = 0;

const pickerShow = ref(false);
const pickerType = ref<"image" | "video">("image");
const pickerTree = ref<any[]>([]);
const pickerTreeLoading = ref(false);
const pickerTreeRef = ref<any>(null);
const pickerCurrentDir = ref("");
const pickerFiles = ref<any[]>([]);
const pickerCursor = ref("");
const pickerBaseUrl = ref("");
const pickerLoading = ref(false);
const pickerError = ref(false);
const pickerCheckedKeys = ref<string[]>([]);
const pickerLoadedFiles = new Map<string, any>();
let pickerRequestId = 0;

const mediaName = computed(() => {
  return String(getValue(props.mediaRow, ["account_name", "name", "media_name", "nickname"]) || "未命名媒体").trim();
});

const mediaInitial = computed(() => mediaName.value.slice(0, 1) || "小");

const mediaMetaList = computed<MediaMetaItem[]>(() => {
  const metaItems = [
    { label: "地区", keys: ["city", "province", "area"] },
    { label: "行业", keys: ["industry", "industry_type"], format: formatIndustryValue },
    {
      label: "粉丝",
      keys: ["followers_count", "followersCount", "fans"],
      format: (value: any) => formatCount(value),
    },
    {
      label: "图文均阅读",
      keys: ["note_art_avg_read", "noteArtAvgRead"],
      format: (value: any) => formatCount(value),
    },
  ];

  return metaItems
    .map((item) => ({
      label: item.label,
      value: String(
        item.format
          ? item.format(getValue(props.mediaRow, item.keys))
          : getValue(props.mediaRow, item.keys) || "",
      ).trim(),
    }))
    .filter((item) => Boolean(item.value) && item.value !== "undefined" && item.value !== "NaN");
});

const submissionPrice = computed(() => {
  return publishMode.value === "image-text"
    ? getValue(props.mediaRow, ["note_art_price", "noteArtPrice"])
    : getValue(props.mediaRow, ["note_video_price", "noteVideoPrice"]);
});

const submissionPower = computed<number | null>(() => {
  const price = Number(submissionPrice.value);
  return hasValue(submissionPrice.value) && Number.isFinite(price) && price > 0 ? price * 100 : null;
});

const remainingImageCount = computed(() => {
  return Math.max(0, maxImageCount - selectedImages.value.length - pickerCheckedKeys.value.length);
});

const articleNoteTitle = computed(() => {
  return String(articleDetail.value.title || selectedArticle.value?.title || "未命名文章").trim();
});

const noteTitle = computed(() => effectiveNoteTitle.value);

const noteTitleLength = computed(() => noteTitle.value.length);

const noteTitleDraftLength = computed(() => noteTitleDraft.value.length);

const isNoteTitleDraftOverLimit = computed(() => noteTitleDraftLength.value > maxTitleLength);

const isTitleOverLimit = computed(() => {
  return Boolean(selectedArticle.value) && noteTitleLength.value > maxTitleLength;
});

const articleContentLength = computed(() => {
  return effectiveArticleContent.value.trim().length;
});

const isContentOverLimit = computed(() => {
  return Boolean(selectedArticle.value) && articleContentLength.value > maxContentLength;
});

const disabledReason = computed(() => {
  if (submitting.value) return "投稿正在提交中";
  if (!hasValue(getMediaId(props.mediaRow))) return "投稿媒体信息不完整";
  if (!selectedArticle.value?.id) return "请先选择一篇文章";
  if (isContentOverLimit.value) {
    return `正文字数 ${articleContentLength.value} 字，超过 ${maxContentLength} 字上限，可能被渠道退回`;
  }
  if (
    publishMode.value === "image-text" &&
    (selectedImages.value.length < 1 || selectedImages.value.length > maxImageCount)
  ) {
    return `请从云空间选择 1-${maxImageCount} 张配图`;
  }
  if (publishMode.value === "video" && !selectedVideo.value?.storage_key) return "请从云空间选择一个投稿视频";
  if (submissionPower.value === null) return "当前媒体暂无可用报价";
  if (accountBalanceLoading.value) return "正在获取媒体资源账户可用算力";
  if (!accountBalanceLoaded.value) return "无法获取媒体资源账户算力，请重新打开投稿窗口后重试";
  if (accountBalance.value < submissionPower.value) return "媒体资源账户可用算力不足，暂无法投稿。请联系平台管理员充值。";
  return "";
});

const hasValue = (value: any) => {
  return value !== undefined && value !== null && String(value).trim() !== "";
};

const sameId = (left: any, right: any) => {
  return hasValue(left) && hasValue(right) && String(left) === String(right);
};

const getValue = (row: any, keys: string[]) => {
  return keys.map((key) => row?.[key]).find(hasValue);
};

const getMediaId = (row: any) => {
  return getValue(row, ["provider_media_id", "providerMediaId", "media_id"]);
};

function formatIndustryValue(value: any) {
  if (!hasValue(value)) return "";
  return String(value)
    .split(/[\/,，|]/)
    .map((item) => item.trim())
    .filter(Boolean)
    .map((item) => props.industryNames[item] || item)
    .join("/");
}

function formatCount(value: any) {
  if (!hasValue(value)) return "";
  const count = Number(value);
  if (!Number.isFinite(count)) return "";
  return count >= 10000
    ? `${new Intl.NumberFormat("zh-CN", { maximumFractionDigits: 1 }).format(count / 10000)}万`
    : new Intl.NumberFormat("zh-CN").format(count);
}

const formatArticleSource = (source: any) => {
  return Number(source) === 1 ? "手动创作" : "AI创作";
};

const getArticleMeta = (article: any) => {
  return [article?.keyword_text, article?.created_at ? String(article.created_at).slice(0, 10) : ""]
    .filter(hasValue)
    .join(" · ") || "暂无文章信息";
};

const formatDate = (value: any) => {
  return hasValue(value) ? String(value).slice(0, 10) : "";
};

const formatPrice = (value: any) => {
  const price = Number(value);
  return hasValue(value) && Number.isFinite(price)
    ? new Intl.NumberFormat("zh-CN", { maximumFractionDigits: 2 }).format(price)
    : "-";
};

const formatPowerAmount = (value: any) => {
  const power = Number(value);
  return Number.isFinite(power)
    ? new Intl.NumberFormat("zh-CN", { maximumFractionDigits: 2 }).format(power)
    : "-";
};

const formatPickerFileSize = (value: any) => {
  const bytes = Number(value);
  if (!Number.isFinite(bytes) || bytes < 0) return "";
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 ** 2) return `${(bytes / 1024).toFixed(1)} KB`;
  if (bytes < 1024 ** 3) return `${(bytes / 1024 ** 2).toFixed(1)} MB`;
  return `${(bytes / 1024 ** 3).toFixed(1)} GB`;
};

const clearSelectedArticle = () => {
  articleDetailRequestId += 1;
  selectedArticle.value = null;
  articleDetail.value = {};
  originalNoteTitle.value = "";
  editableNoteTitle.value = "";
  noteTitleDraft.value = "";
  isEditingNoteTitle.value = false;
  originalArticleContent.value = "";
  editableArticleContent.value = "";
  isEditingArticleContent.value = false;
  articleDetailLoading.value = false;
  articleDetailError.value = false;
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

const handleSelectArticle = async (article: any) => {
  if (!hasValue(article?.id)) return;

  originalNoteTitle.value = "";
  editableNoteTitle.value = "";
  noteTitleDraft.value = "";
  isEditingNoteTitle.value = false;
  originalArticleContent.value = "";
  editableArticleContent.value = "";
  isEditingArticleContent.value = false;
  selectedArticle.value = article;
  articleDetail.value = { ...article };
  articleDetailLoading.value = true;
  articleDetailError.value = false;
  const requestId = ++articleDetailRequestId;

  try {
    const { data } = await getArticleDetail(article.id);
    if (requestId !== articleDetailRequestId || !sameId(selectedArticle.value?.id, article.id)) return;
    articleDetail.value = { ...article, ...(data?.result || {}) };
    originalNoteTitle.value = articleNoteTitle.value;
    editableNoteTitle.value = originalNoteTitle.value;
    noteTitleDraft.value = originalNoteTitle.value;
    isEditingNoteTitle.value = false;
    originalArticleContent.value = String(articleDetail.value.content ?? "");
    editableArticleContent.value = originalArticleContent.value;
    isEditingArticleContent.value = false;
  } catch {
    if (requestId === articleDetailRequestId && sameId(selectedArticle.value?.id, article.id)) {
      articleDetailError.value = true;
    }
  } finally {
    if (requestId === articleDetailRequestId && sameId(selectedArticle.value?.id, article.id)) {
      articleDetailLoading.value = false;
    }
  }
};

const openNoteTitleEditor = () => {
  noteTitleDraft.value = noteTitle.value;
  isEditingNoteTitle.value = true;
};

const handleNoteTitleConfirm = () => {
  if (isNoteTitleDraftOverLimit.value) return;
  editableNoteTitle.value = noteTitleDraft.value;
  isEditingNoteTitle.value = false;
};

const openSelectedImagePreview = (url: string) => {
  if (!url) return;
  selectedImagePreviewUrl.value = url;
  selectedImagePreviewVisible.value = true;
};

const moveSelectedImage = (index: number, offset: number) => {
  const target = index + offset;
  if (target < 0 || target >= selectedImages.value.length) return;
  const images = selectedImages.value;
  [images[index], images[target]] = [images[target], images[index]];
};

const removeSelectedImage = (index: number) => {
  selectedImages.value.splice(index, 1);
};

const openImagePicker = () => {
  pickerType.value = "image";
  pickerCheckedKeys.value = [];
  pickerShow.value = true;
  if (!pickerTree.value.length) {
    loadPickerTree();
  } else {
    loadPickerFiles(true);
  }
};

const openVideoPicker = () => {
  pickerType.value = "video";
  pickerCheckedKeys.value = [];
  pickerShow.value = true;
  if (!pickerTree.value.length) {
    loadPickerTree();
  } else {
    loadPickerFiles(true);
  }
};

const removeSelectedVideo = () => {
  selectedVideo.value = null;
};

const openPickerVideoPreview = (file: any) => {
  const storageKey = String(file?.storage_key || "").trim();
  if (!storageKey) return;
  pickerVideoPreview.value = {
    storage_key: storageKey,
    url: getPickerPreviewUrl(file),
    coverUrl: getPickerCoverUrl(file),
    name: file.file_name || "",
  };
  pickerVideoPreviewVisible.value = true;
};

async function loadPickerTree() {
  pickerTreeLoading.value = true;

  try {
    const { data } = await getUserCloudFolderTree();
    const list = Array.isArray(data?.result) ? data.result : [];
    if (list.length > 0) {

      list.push(
        {
          created_at: new Date().toISOString(),
          dir_path: "auraAI",
          id: -1,
          key: "auraAI",
          label: "意境AI",
          parent_id: 0,
          sort: 0,
        },
        {
          created_at: new Date().toISOString(),
          dir_path: "auraAI/suite",
          id: -2,
          key: "suite",
          label: "电商专区",
          parent_id: -1,
          sort: 0,
        },
      );
    }
    const tree = listToTreeOptimized(list) as any[];
    pickerTree.value = tree;

    if (tree.length) {
      pickerCurrentDir.value = String(tree[0].dir_path || tree[0].key || "");
      await nextTick();
      pickerTreeRef.value?.setCurrentKey(tree[0].id);
      loadPickerFiles(true);
    } else {
      pickerFiles.value = [];
      pickerCursor.value = "";
    }
  } catch {
    pickerTree.value = [];
  } finally {
    pickerTreeLoading.value = false;
  }
}

const handlePickerNodeClick = (data: any) => {
  const directory = String(data?.dir_path || data?.key || "").trim();
  if (!directory || directory === pickerCurrentDir.value) return;
  pickerCurrentDir.value = directory;
  loadPickerFiles(true);
};

const getPickerPreviewUrl = (file: any) => {
  return file.presigned_url || pickerBaseUrl.value + file.storage_key;
};

const getPickerCoverUrl = (file: any) => {
  return file.cover_preview_url || file.cover_presigned_url || (file.cover_url ? pickerBaseUrl.value + file.cover_url : "");
};

const handlePickerEndReached = (direction: string) => {
  if (direction === "bottom") loadPickerFiles(false);
};

async function loadPickerFiles(refresh = false) {
  if (pickerLoading.value) return;
  if (!refresh && !pickerCursor.value) return;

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
    const materialPrefix = pickerType.value === "image" ? "image/" : "video/";
    const files = rows.filter((row: any) => String(row?.mime_type || "").startsWith(materialPrefix));
    pickerFiles.value = refresh ? files : [...pickerFiles.value, ...files];
  } catch {
    if (requestId === pickerRequestId) {
      pickerFiles.value = [];
      pickerCursor.value = "";
      pickerError.value = true;
    }
  } finally {
    if (requestId === pickerRequestId) pickerLoading.value = false;
  }
}

const isPickerFileChecked = (file: any) => {
  return pickerCheckedKeys.value.includes(file.storage_key);
};

const getPickerFileOrder = (file: any) => {
  return pickerCheckedKeys.value.indexOf(file.storage_key) + 1;
};

const togglePickerFile = (file: any) => {
  const key = String(file?.storage_key || "").trim();
  if (!key) return;

  const index = pickerCheckedKeys.value.indexOf(key);
  if (index !== -1) {
    pickerCheckedKeys.value.splice(index, 1);
    return;
  }

  if (pickerType.value === "video") {
    pickerCheckedKeys.value = [key];
    return;
  }

  if (selectedImages.value.some((image) => image.storage_key === key)) {
    showToastFail("该图片已在配图列表中");
    return;
  }
  if (remainingImageCount.value <= 0) {
    showToastFail(`最多选择 ${maxImageCount} 张图片`);
    return;
  }
  pickerCheckedKeys.value.push(key);
};

const handlePickerConfirm = () => {
  if (pickerType.value === "video") {
    const key = pickerCheckedKeys.value[0];
    const file = pickerLoadedFiles.get(key);
    if (!key || !file) return;
    selectedVideo.value = {
      storage_key: key,
      url: getPickerPreviewUrl(file),
      coverUrl: getPickerCoverUrl(file),
      name: file.file_name || "",
    };
    pickerShow.value = false;
    return;
  }

  const existingKeys = new Set(selectedImages.value.map((image) => image.storage_key));
  pickerCheckedKeys.value.forEach((key) => {
    if (existingKeys.has(key)) return;
    const file = pickerLoadedFiles.get(key);
    selectedImages.value.push({
      storage_key: key,
      url: file ? getPickerPreviewUrl(file) : "",
      name: file?.file_name || "",
    });
  });
  pickerShow.value = false;
};

const handleConfirmSubmit = async () => {
  if (disabledReason.value) {
    showToastFail(disabledReason.value);
    return;
  }

  const trimmedRemark = remark.value.trim();
  const imageKeys = selectedImages.value.map((image) => image.storage_key);
  const optionalPayload = {
    ...(hasNoteTitleOverride.value ? { title: editableNoteTitle.value } : {}),
    ...(hasArticleContentOverride.value ? { content: editableArticleContent.value } : {}),
    ...(trimmedRemark ? { remark: trimmedRemark } : {}),
  };
  const payload: CemaMarketingXiaohongshuMediaSubmissionPayload =
    publishMode.value === "image-text"
      ? {
          media_id: getMediaId(props.mediaRow),
          article_id: selectedArticle.value.id,
          media_types: "图文笔记",
          images: imageKeys,
          ...optionalPayload,
        }
      : {
          media_id: getMediaId(props.mediaRow),
          article_id: selectedArticle.value.id,
          media_types: "视频笔记",
          video: selectedVideo.value!.storage_key,
          ...optionalPayload,
        };
  const confirmRows: Array<[string, string]> = [
    ["投稿媒体", mediaName.value],
    ["投稿类型", publishMode.value === "image-text" ? "图文笔记" : "视频笔记"],
    ["投稿文章", selectedArticle.value.title || "未命名文章"],
    ["笔记标题", noteTitle.value],
    ...(publishMode.value === "image-text"
      ? [["笔记配图", `${imageKeys.length} 张（按展示顺序附到正文底部）`] as [string, string]]
      : [["投稿视频", selectedVideo.value?.name || "未命名视频"] as [string, string]]),
    ...(trimmedRemark ? [["备注", trimmedRemark] as [string, string]] : []),
    ["预计消耗", `${formatPowerAmount(submissionPower.value)} 算力`],
  ];

  try {
    await ElMessageBox.confirm(
      h(
        "div",
        { class: "xiaohongshu-media-submit-confirm" },
        confirmRows.map(([label, value]) => h("div", [h("span", label), h("strong", value)])),
      ),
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
  showLoading("投稿提交中...");

  try {
    await submitCemaMarketingXiaohongshuMedia(payload, submissionPower.value, { category: 5, mediaName: mediaName.value });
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

const resetDialog = () => {
  publishMode.value = "image-text";
  remark.value = "";
  selectedImages.value = [];
  selectedVideo.value = null;
  pickerVideoPreview.value = null;
  pickerVideoPreviewVisible.value = false;
  selectedImagePreviewUrl.value = "";
  selectedImagePreviewVisible.value = false;
  Object.assign(articleQuery, {
    page: 1,
    title: "",
    articleClassId: undefined,
  });
  clearSelectedArticle();
  pickerShow.value = false;
  pickerType.value = "image";
  pickerTree.value = [];
  pickerCurrentDir.value = "";
  pickerFiles.value = [];
  pickerCursor.value = "";
  pickerBaseUrl.value = "";
  pickerError.value = false;
  pickerCheckedKeys.value = [];
  pickerLoadedFiles.clear();
  pickerRequestId += 1;
  loadAccountBalance();
  loadArticleClasses();
  loadArticles();
};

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
    const params: any = {
      page: articleQuery.page,
      page_size: articleQuery.pageSize,
    };
    if (articleQuery.title.trim()) params.title = articleQuery.title.trim();
    if (hasValue(articleQuery.articleClassId)) params.article_class_id = articleQuery.articleClassId;

    const { data } = await queryArticleList(params);
    if (requestId !== articleRequestId) return;
    articleList.value = Array.isArray(data?.result?.rows) ? data.result.rows : [];
    articleTotal.value = Number(data?.result?.total) || 0;
  } catch {
    if (requestId === articleRequestId) {
      articleList.value = [];
      articleTotal.value = 0;
      articleError.value = true;
    }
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
    if (requestId === accountBalanceRequestId) {
      accountBalance.value = 0;
      accountBalanceLoaded.value = false;
    }
  } finally {
    if (requestId === accountBalanceRequestId) accountBalanceLoading.value = false;
  }
}

watch([() => props.modelValue, () => props.mediaRow], ([visible, row], [oldVisible, oldRow]) => {
  if (visible && row && (!oldVisible || row !== oldRow)) resetDialog();
});

onMounted(() => {
  if (props.modelValue && props.mediaRow) resetDialog();
});
</script>

<style lang="scss">
.xiaohongshu-media-submission-dialog {
  --xiaohongshu-media-accent: #ff2442;
  --xiaohongshu-media-accent-hover: #e61e3a;
  --xiaohongshu-media-accent-soft: #fff0f2;
  --xiaohongshu-media-accent-border: #ffd6dd;

  display: flex;
  flex-direction: column;
  max-height: calc(100vh - 60px);

  .el-dialog__header {
    padding: 0;
    margin-right: 0;
  }

  .el-dialog__body {
    flex: 1;
    min-height: 0;
    padding: 0;
    overflow: hidden;
  }

  .el-dialog__footer {
    padding: 0;
  }

  .xiaohongshu-media-submission-dialog-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 18px 22px 16px;
    border-bottom: 1px solid var(--el-border-color-lighter);

    h2 {
      margin: 0;
      color: var(--el-text-color-primary);
      font-size: 17px;
      font-weight: 600;
      line-height: 24px;
    }

    p {
      margin: 3px 0 0;
      color: var(--el-text-color-secondary);
      font-size: 12px;
      line-height: 17px;
    }
  }

  .xiaohongshu-media-submission-shell {
    display: flex;
    flex-direction: column;
    box-sizing: border-box;
    height: min(72vh, 660px);
    min-height: 0;
  }

  .xiaohongshu-media-submission-media-bar {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    padding: 12px 16px;
    border-bottom: 1px solid var(--el-border-color-lighter);
    background: linear-gradient(135deg, #fff5f6 0%, #fffafb 55%, #fff 100%);
  }

  .xiaohongshu-media-submission-media-main {
    display: flex;
    flex: 1;
    align-items: center;
    gap: 10px;
    min-width: 0;
  }

  .xiaohongshu-media-submission-media-logo {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    justify-content: center;
    overflow: hidden;
    width: 42px;
    height: 42px;
    border-radius: 10px;
    background: linear-gradient(135deg, #ff879b, #ff2442);
    color: #fff;
    font-size: 16px;
    font-weight: 600;

    img {
      width: 100%;
      height: 100%;
      object-fit: cover;
    }
  }

  .xiaohongshu-media-submission-media-info {
    min-width: 0;

    > div {
      display: flex;
      align-items: center;
      gap: 8px;
      min-width: 0;
    }

    strong {
      overflow: hidden;
      color: var(--el-text-color-primary);
      font-size: 14px;
      line-height: 20px;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
  }

  .xiaohongshu-media-submission-media-type {
    flex-shrink: 0;
    padding: 1px 7px;
    border-radius: 5px;
    background: linear-gradient(135deg, #ff5b75, #ff2442);
    color: #fff;
    font-size: 10px;
    line-height: 16px;
  }

  .xiaohongshu-media-submission-media-meta {
    display: flex;
    flex-wrap: wrap;
    gap: 4px 12px;
    margin-top: 4px;

    span {
      overflow: hidden;
      color: var(--el-text-color-secondary);
      font-size: 11px;
      line-height: 16px;
      text-overflow: ellipsis;
      white-space: nowrap;
    }

    i {
      margin-right: 4px;
      font-style: normal;
      opacity: 0.72;
    }
  }

  .xiaohongshu-media-submission-price-list {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    gap: 10px;
  }

  .xiaohongshu-media-submission-price-item {
    display: grid;
    grid-template-columns: 1fr auto;
    gap: 1px 12px;
    min-width: 178px;
    padding: 7px 12px 8px;
    border-radius: 9px;
    background: var(--xiaohongshu-media-accent-soft);

    span {
      color: #a74959;
      font-size: 10px;
      line-height: 14px;
    }

    strong {
      color: var(--xiaohongshu-media-accent);
      font-size: 15px;
      line-height: 18px;
      text-align: right;

      em {
        margin-left: 2px;
        font-size: 10px;
        font-style: normal;
      }
    }

    small {
      grid-column: 1 / -1;
      color: var(--xiaohongshu-media-accent);
      font-size: 10px;
      font-weight: 600;
      line-height: 15px;
      opacity: 0.78;
      text-align: right;
    }
  }

  .xiaohongshu-media-submission-mode-control {
    display: flex;
    flex-shrink: 0;
    flex-direction: column;
    gap: 4px;
    min-width: 0;
    padding: 7px 9px 8px;
    border-radius: 9px;
    background: var(--xiaohongshu-media-accent-soft);

    > span {
      color: #a74959;
      font-size: 10px;
      line-height: 14px;
    }
  }

  .xiaohongshu-media-submission-mode-switch {
    --el-radio-button-checked-bg-color: var(--xiaohongshu-media-accent);
    --el-radio-button-checked-border-color: var(--xiaohongshu-media-accent);
    --el-radio-button-checked-text-color: #fff;
    --el-radio-button-checked-box-shadow: -1px 0 0 0 var(--xiaohongshu-media-accent);

    display: flex;
    flex-shrink: 0;

    .el-radio-button {
      flex: 1;
    }

    .el-radio-button__inner {
      --el-button-bg-color: #fff;
      --el-button-border-color: var(--xiaohongshu-media-accent-border);
      --el-button-hover-text-color: var(--xiaohongshu-media-accent);
      --el-button-text-color: var(--xiaohongshu-media-accent);

      display: inline-flex;
      align-items: center;
      justify-content: center;
      gap: 4px;
      min-width: 82px;
      padding-right: 8px;
      padding-left: 8px;
      font-size: 11px;

      &:hover {
        color: var(--xiaohongshu-media-accent);
      }
    }
  }

  .xiaohongshu-media-submission-workspace {
    display: grid;
    flex: 1;
    grid-template-columns: 380px minmax(0, 1fr) 288px;
    gap: 12px;
    min-width: 0;
    min-height: 0;
    padding: 8px 12px 18px;
  }

  .xiaohongshu-media-submission-browser,
  .xiaohongshu-media-submission-detail,
  .xiaohongshu-media-submission-images,
  .xiaohongshu-media-submission-video {
    display: flex;
    flex-direction: column;
    min-width: 0;
    min-height: 0;
    overflow: hidden;
    border-radius: 10px;
    background: var(--el-bg-color);
    box-shadow: 0 1px 3px rgb(31 41 55 / 6%);
  }

  .xiaohongshu-media-submission-detail,
  .xiaohongshu-media-submission-video {
    display: grid;
    grid-template-rows: auto minmax(0, 1fr) auto;
  }

  .xiaohongshu-media-submission-detail-body,
  .xiaohongshu-media-submission-video-body {
    min-height: 0;
  }

  .xiaohongshu-media-submission-panel-head {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    min-height: 48px;
    padding: 0 16px;
    border-bottom: 1px solid var(--el-border-color-lighter);

    > div {
      display: flex;
      align-items: center;
      gap: 8px;
    }

    strong {
      color: var(--el-text-color-primary);
      font-size: 14px;
      font-weight: 600;
      line-height: 20px;

      em {
        color: var(--xiaohongshu-media-accent);
        font-style: normal;
      }
    }

    > div > span {
      color: var(--el-text-color-secondary);
      font-size: 11px;
      line-height: 16px;
    }

    .el-button {
      flex-shrink: 0;
      margin-left: auto;
    }

    .xiaohongshu-media-submission-edit-actions {
      display: flex;
      flex-shrink: 0;
      align-items: center;
      gap: 12px;
      margin-left: auto;
    }

    .xiaohongshu-media-submission-content-edit {
      display: inline-flex;
      align-items: center;
      gap: 3px;
      color: var(--el-color-primary);
      cursor: pointer;
      font-size: 12px;
      font-weight: 600;
      line-height: 18px;
      transition: color 0.18s ease;
      user-select: none;
      white-space: nowrap;

      .el-icon {
        font-size: 13px;
      }

      &:hover,
      &:focus-visible,
      &:active {
        color: var(--el-color-primary-dark-2);
      }

      &:focus-visible {
        outline: 2px solid var(--el-color-primary-light-7);
        outline-offset: 3px;
        border-radius: 2px;
      }

      &.is-title-edit {
        color: var(--el-color-success);

        &:hover,
        &:focus-visible,
        &:active {
          color: var(--el-color-success-dark-2);
        }

        &:focus-visible {
          outline-color: var(--el-color-success-light-7);
        }
      }
    }

    .xiaohongshu-media-submission-word-count {
      flex-shrink: 0;
      color: var(--el-text-color-secondary);
      font-size: 11px;
      line-height: 16px;
      white-space: nowrap;

      &.is-over {
        color: var(--el-color-danger);
        font-weight: 600;
      }
    }
  }

  .xiaohongshu-media-submission-browser-filters {
    display: grid;
    flex-shrink: 0;
    grid-template-columns: minmax(0, 1fr) 118px;
    gap: 8px;
    padding: 12px 14px;
    background: var(--el-fill-color-extra-light);

    .el-input,
    .el-select {
      width: 100%;
    }
  }

  .xiaohongshu-media-submission-resource-list {
    flex: 1;
    min-height: 0;
    padding: 8px;
    overflow: auto;
    scrollbar-width: none;

    &::-webkit-scrollbar {
      display: none;
    }

    > .el-empty {
      height: 100%;
      min-height: 220px;
    }

    .provider-media-submission-resource-card {
      display: flex;
      align-items: flex-start;
      gap: 10px;
      width: 100%;
      min-width: 0;
      padding: 8px 10px;
      border: 1px solid transparent;
      border-radius: 8px;
      background: transparent;
      color: inherit;
      cursor: pointer;
      text-align: left;
      transition: background-color 0.18s ease, border-color 0.18s ease;

      + .provider-media-submission-resource-card {
        margin-top: 1px;
      }

      &:hover {
        background: var(--el-fill-color-light);
      }

      &:focus-visible {
        outline: 2px solid var(--xiaohongshu-media-accent-border);
        outline-offset: 1px;
      }

      &.is-selected {
        border-color: var(--xiaohongshu-media-accent-border);
        background: var(--xiaohongshu-media-accent-soft);

        .provider-media-submission-select-indicator {
          border-color: var(--xiaohongshu-media-accent);
          background: var(--xiaohongshu-media-accent);
          box-shadow: 0 0 0 3px rgb(255 36 66 / 12%);
          color: #fff;

          .el-icon {
            opacity: 1;
            transform: scale(1);
          }
        }

        .provider-media-submission-resource-content > strong {
          color: var(--xiaohongshu-media-accent);
        }
      }
    }

    .provider-media-submission-select-indicator {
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
      transition: border-color 0.18s ease, background-color 0.18s ease, box-shadow 0.18s ease;

      .el-icon {
        opacity: 0;
        transform: scale(0);
        transition: opacity 0.18s ease, transform 0.18s ease;
      }
    }

    .provider-media-submission-resource-content {
      display: flex;
      flex: 1;
      flex-direction: column;
      gap: 3px;
      min-width: 0;

      > strong {
        display: -webkit-box;
        overflow: hidden;
        color: var(--el-text-color-primary);
        font-size: 13px;
        font-weight: 600;
        line-height: 20px;
        -webkit-box-orient: vertical;
        -webkit-line-clamp: 2;
      }
    }

    .provider-media-submission-resource-tags {
      display: flex;
      flex-wrap: wrap;
      gap: 4px;

      small {
        padding: 1px 5px;
        border-radius: 4px;
        font-size: 10px;
        line-height: 15px;

        &.is-category {
          background: var(--xiaohongshu-media-accent-soft);
          color: var(--xiaohongshu-media-accent);
        }

        &.is-source {
          background: var(--el-fill-color-light);
          color: var(--el-text-color-secondary);
        }

        &.is-submission {
          background: var(--el-color-warning-light-9);
          color: var(--el-color-warning);
        }
      }
    }

    .provider-media-submission-resource-meta {
      overflow: hidden;
      color: var(--el-text-color-secondary);
      font-size: 11px;
      line-height: 16px;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
  }

  .xiaohongshu-media-submission-pagination {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    justify-content: center;
    min-height: 48px;
    padding: 0 10px;
    border-top: 1px solid var(--el-border-color-lighter);
  }

  .xiaohongshu-media-submission-detail-body {
    display: flex;
    flex: 1;
    min-height: 0;
    overflow: hidden;

    > .el-empty,
    .xiaohongshu-media-submission-loading {
      display: flex;
      align-items: center;
      justify-content: center;
      width: 100%;
      min-height: 0;
    }
  }

  .xiaohongshu-media-submission-article-preview {
    width: 100%;
    min-width: 0;
    padding: 24px 28px;
    overflow: auto;

    article {
      max-width: 720px;
      margin: 0 auto;

      h1 {
        margin: 0;
        color: var(--el-text-color-primary);
        font-size: 24px;
        font-weight: 700;
        line-height: 36px;
      }

      .xiaohongshu-media-submission-article-meta {
        display: flex;
        flex-wrap: wrap;
        gap: 6px;
        margin: 12px 0 20px;

        span,
        time {
          padding: 2px 7px;
          border-radius: 4px;
          background: var(--el-fill-color-light);
          color: var(--el-text-color-secondary);
          font-size: 11px;
          line-height: 18px;
        }
      }

      :deep(.md-editor-preview-wrapper) {
        padding: 0;
      }
    }
  }

  .xiaohongshu-media-submission-remark {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    gap: 8px;
    padding: 6px 12px;
    border-top: 1px solid var(--el-border-color-lighter);
    background: var(--el-fill-color-extra-light);

    label {
      flex-shrink: 0;
      color: var(--el-text-color-primary);
      font-size: 13px;
      font-weight: 600;
      line-height: 20px;
    }

    span {
      margin-left: 6px;
      color: var(--el-text-color-secondary);
      font-size: 10px;
      font-weight: 400;
    }

    .el-input {
      --el-input-height: 28px;

      min-width: 0;
      flex: 1;

      .el-input__wrapper {
        min-height: 28px;
      }
    }
  }

  .xiaohongshu-media-submission-images-body {
    flex: 1;
    min-height: 0;
    padding: 12px;
    overflow: auto;
    scrollbar-width: none;

    &::-webkit-scrollbar {
      display: none;
    }
  }

  .xiaohongshu-media-submission-images-tip {
    margin: 0 0 10px;
    padding: 8px 10px;
    border-radius: 8px;
    background: var(--xiaohongshu-media-accent-soft);
    color: var(--xiaohongshu-media-accent);
    font-size: 11px;
    line-height: 17px;
  }

  .xiaohongshu-media-submission-image-grid {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 8px;
  }

  .xiaohongshu-media-submission-image-card {
    position: relative;
    overflow: hidden;
    border: none;
    border-radius: 8px;
    background: transparent;

    .el-image {
      display: block;
      width: 100%;
      height: 96px;
      cursor: zoom-in;

      :deep(img) {
        width: 100%;
        height: 100%;
      }
    }
  }

  .xiaohongshu-media-submission-image-order {
    position: absolute;
    top: 5px;
    left: 5px;
    z-index: 2;
    min-width: 17px;
    border-radius: 9px;
    background: rgb(31 41 55 / 78%);
    color: #fff;
    font-size: 10px;
    line-height: 17px;
    text-align: center;
  }

  .xiaohongshu-media-submission-image-actions {
    position: absolute;
    top: 5px;
    right: 5px;
    z-index: 2;
    display: flex;
    gap: 3px;

    button {
      display: flex;
      align-items: center;
      justify-content: center;
      width: 19px;
      height: 19px;
      padding: 0;
      border: none;
      border-radius: 5px;
      background: rgb(31 41 55 / 68%);
      color: #fff;
      cursor: pointer;
      font-size: 11px;

      &:hover:not(:disabled) {
        background: var(--xiaohongshu-media-accent);
      }

      &:disabled {
        cursor: not-allowed;
        opacity: 0.4;
      }
    }
  }

  .xiaohongshu-media-submission-image-add {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 4px;
    min-height: 96px;
    border: 1px dashed var(--xiaohongshu-media-accent-border);
    border-radius: 8px;
    background: var(--xiaohongshu-media-accent-soft);
    color: var(--xiaohongshu-media-accent);
    cursor: pointer;
    font-size: 11px;
    transition: border-color 0.18s ease, background-color 0.18s ease;

    .el-icon {
      font-size: 18px;
    }

    &:hover {
      border-color: var(--xiaohongshu-media-accent);
      background: #ffe6ea;
    }
  }

  .xiaohongshu-media-submission-video-body {
    display: flex;
    flex: 1;
    flex-direction: column;
    gap: 10px;
    min-height: 0;
    padding: 12px;
    overflow-y: auto;

    > video {
      width: 100%;
      max-height: 310px;
      border-radius: 8px;
      background: #1d1d1f;
      object-fit: contain;
    }

    > strong {
      overflow: hidden;
      color: var(--el-text-color-primary);
      font-size: 13px;
      font-weight: 600;
      line-height: 20px;
      text-overflow: ellipsis;
      white-space: nowrap;
    }

    > span {
      color: var(--el-text-color-secondary);
      font-size: 11px;
      line-height: 16px;
    }
  }

  .xiaohongshu-media-submission-video-empty {
    display: flex;
    flex: 1;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 8px;
    min-height: 200px;
    padding: 24px 12px;
    border: 1px dashed var(--xiaohongshu-media-accent-border);
    border-radius: 8px;
    background: var(--xiaohongshu-media-accent-soft);
    text-align: center;

    .el-icon {
      color: var(--xiaohongshu-media-accent);
      font-size: 42px;
    }

    strong {
      color: var(--el-text-color-primary);
      font-size: 13px;
      line-height: 20px;
    }

    span {
      color: var(--el-text-color-secondary);
      font-size: 11px;
      line-height: 16px;
    }

    .el-button {
      margin-top: 4px;
    }

    .el-button--primary {
      --el-button-text-color: #fff;
      --el-button-hover-text-color: #fff;
      --el-button-active-text-color: #fff;
      --el-button-bg-color: var(--xiaohongshu-media-accent);
      --el-button-border-color: var(--xiaohongshu-media-accent);
      --el-button-hover-bg-color: var(--xiaohongshu-media-accent-hover);
      --el-button-hover-border-color: var(--xiaohongshu-media-accent-hover);
      --el-button-active-bg-color: var(--xiaohongshu-media-accent-hover);
      --el-button-active-border-color: var(--xiaohongshu-media-accent-hover);
      color: #fff !important;

      span {
        color: #fff !important;
      }
    }
  }

  .xiaohongshu-media-submission-video-actions {
    display: flex;
    flex-shrink: 0;
    gap: 8px;
    padding: 10px 12px 12px;
    border-top: 1px solid var(--el-border-color-lighter);
    background: var(--el-bg-color);
  }

  .xiaohongshu-media-submission-footer {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    min-height: 60px;
    padding: 0 22px;
  }

  .xiaohongshu-media-submission-power-summary {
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
      color: var(--xiaohongshu-media-accent);
      font-size: 17px;
      line-height: 24px;
    }
  }

  .xiaohongshu-media-submission-actions {
    display: flex;
    flex-shrink: 0;
    gap: 8px;

    > span {
      display: inline-flex;
    }

    :deep(.el-button--primary) {
      --el-button-bg-color: var(--xiaohongshu-media-accent);
      --el-button-border-color: var(--xiaohongshu-media-accent);
      --el-button-hover-bg-color: var(--xiaohongshu-media-accent-hover);
      --el-button-hover-border-color: var(--xiaohongshu-media-accent-hover);
      --el-button-active-bg-color: var(--xiaohongshu-media-accent-hover);
      --el-button-active-border-color: var(--xiaohongshu-media-accent-hover);
      --el-button-disabled-bg-color: var(--xiaohongshu-media-accent-border);
      --el-button-disabled-border-color: var(--xiaohongshu-media-accent-border);
    }
  }
}

.xiaohongshu-note-title-editor {
  .xiaohongshu-note-title-editor-body {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .xiaohongshu-note-title-editor-status {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    min-height: 18px;
    color: var(--el-text-color-secondary);
    font-size: 12px;
    line-height: 18px;

    .is-over {
      color: var(--el-color-danger);
      font-weight: 600;
    }
  }
}

.xiaohongshu-media-submit-confirm {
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
    color: var(--el-text-color-primary);
    font-size: 12px;
    font-weight: 500;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
}

.xhs-image-picker-dialog {
  .xhs-image-picker {
    display: grid;
    grid-template-columns: 230px minmax(0, 1fr);
    gap: 12px;
    height: min(58vh, 480px);
  }

  .xhs-image-picker-aside {
    display: flex;
    flex-direction: column;
    min-height: 0;
    overflow: hidden;
    border: 1px solid var(--el-border-color-lighter);
    border-radius: 8px;
    background: var(--el-bg-color);
  }

  .xhs-image-picker-aside-head {
    flex-shrink: 0;
    padding: 10px 12px;
    border-bottom: 1px solid var(--el-border-color-lighter);
    background: var(--el-fill-color-extra-light);
    color: var(--el-text-color-primary);
    font-size: 13px;
    font-weight: 600;
  }

  .xhs-image-picker-aside-tip {
    margin: 4px 0 0;
    color: var(--el-text-color-secondary);
    font-size: 11px;
    line-height: 16px;
  }

  .xhs-image-picker-tree {
    flex: 1;
    min-height: 0;
    overflow: auto;

    :deep(.el-tree) {
      --el-tree-node-hover-bg-color: #fff0f2;
      background: transparent;
      padding: 6px;

      .el-tree-node.is-current > .el-tree-node__content {
        background: #fff0f2;
        color: #ff2442;
      }
    }
  }

  .xhs-image-picker-main {
    display: flex;
    flex-direction: column;
    min-width: 0;
    min-height: 0;
    overflow: hidden;
    border: 1px solid var(--el-border-color-lighter);
    border-radius: 8px;
    background: var(--el-bg-color);
  }

  .xhs-image-picker-scroll {
    flex: 1;
    min-height: 0;

    :deep(.el-scrollbar__wrap) {
      overflow-x: hidden;
    }
  }

  .xhs-image-picker-grid {
    display: grid;
    align-content: start;
    grid-template-columns: repeat(auto-fill, minmax(96px, 1fr));
    gap: 10px;
    min-width: 0;
    min-height: 100%;
    padding: 12px;

    > .el-empty {
      grid-column: 1 / -1;
      align-self: center;
      justify-self: center;
      margin: auto;
    }
  }

  .xhs-image-picker-card {
    position: relative;
    overflow: hidden;
    border: 2px solid transparent;
    border-radius: 8px;
    background: var(--el-fill-color-light);
    min-height: 150px;
    cursor: pointer;
    padding: 0;
    transition: border-color 0.18s ease, box-shadow 0.18s ease, transform 0.18s ease;

    .el-image {
      display: block;
      width: 100%;
      height: 150px;

      :deep(img) {
        width: 100%;
        height: 100%;
        transition: transform 0.18s ease;
      }
    }

    &:hover {
      border-color: #ffd6dd;

      :deep(img) {
        transform: scale(1.04);
      }
    }

    &.is-checked {
      border-color: #ff2442;
      box-shadow: 0 0 0 3px rgb(255 36 66 / 12%);

      .xhs-image-picker-check {
        background: #ff2442;
        color: #fff;
        transform: scale(1);
      }
    }
  }

  .xhs-video-picker-cover {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 4px;
    height: 120px;
    background: linear-gradient(135deg, #fff0f2, #ffe2e7);
    color: #ff2442;

    .el-icon {
      font-size: 24px;
    }

    span {
      font-size: 10px;
      line-height: 14px;
    }
  }

  .xhs-image-picker-size {
    position: absolute;
    top: 5px;
    left: 5px;
    z-index: 2;
    max-width: calc(100% - 34px);
    padding: 1px 5px;
    border-radius: 4px;
    background: rgb(0 0 0 / 62%);
    color: #fff;
    font-size: 10px;
    line-height: 15px;
    pointer-events: none;
    white-space: nowrap;
  }

  .xhs-image-picker-check {
    position: absolute;
    top: 5px;
    right: 5px;
    display: flex;
    align-items: center;
    justify-content: center;
    width: 19px;
    height: 19px;
    border-radius: 50%;
    background: rgb(31 41 55 / 55%);
    color: #fff;
    font-size: 11px;
    line-height: 19px;
    transform: scale(0);
    transition: background-color 0.18s ease, transform 0.18s ease;
  }

  .xhs-video-picker-preview {
    position: absolute;
    top: 50%;
    left: 50%;
    z-index: 3;
    display: flex;
    align-items: center;
    justify-content: center;
    width: 28px;
    height: 28px;
    padding: 0;
    border: 1px solid rgb(255 255 255 / 72%);
    border-radius: 50%;
    background: rgb(0 0 0 / 52%);
    color: #fff;
    cursor: pointer;
    transform: translate(-50%, -50%);
    transition: background-color 0.18s ease, transform 0.18s ease;

    .el-icon {
      margin-left: -1px;
      font-size: 20px;
    }

    &:hover {
      background: var(--xiaohongshu-media-accent);
      transform: translate(-50%, -50%) scale(1.06);
    }
  }

  .xhs-image-picker-name {
    position: absolute;
    right: 0;
    bottom: 0;
    left: 0;
    z-index: 2;
    display: block;
    overflow: hidden;
    padding: 14px 6px 5px;
    background: linear-gradient(to bottom, transparent, rgb(0 0 0 / 78%));
    color: #fff;
    font-size: 10px;
    line-height: 14px;
    pointer-events: none;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .xhs-image-picker-footer {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;

    > span {
      color: var(--el-text-color-secondary);
      font-size: 12px;
    }

    > div {
      display: flex;
      gap: 8px;
    }

    :deep(.el-button--primary) {
      --el-button-bg-color: #ff2442;
      --el-button-border-color: #ff2442;
      --el-button-hover-bg-color: #e61e3a;
      --el-button-hover-border-color: #e61e3a;
    }
  }
}

.xhs-video-preview-dialog {
  .el-dialog__body {
    padding: 12px;
  }

  .xhs-video-preview-player {
    display: block;
    width: 100%;
    max-height: min(68vh, 620px);
    border-radius: 8px;
    background: #1d1d1f;
  }
}

@media screen and (max-width: 1180px) {
  .xiaohongshu-media-submission-dialog {
    width: calc(100vw - 24px) !important;

    .xiaohongshu-media-submission-workspace {
      grid-template-columns: 340px minmax(0, 1fr) 250px;
    }
  }
}

@media (max-width: 900px) {
  .xiaohongshu-media-submission-dialog {
    width: calc(100vw - 24px) !important;
    height: calc(100vh - 28px);

    .el-dialog__body {
      overflow: auto;
    }

    .xiaohongshu-media-submission-shell {
      height: auto;
      min-height: auto;
    }

    .xiaohongshu-media-submission-media-bar {
      align-items: flex-start;
      gap: 12px;
      padding: 12px 16px;
    }

    .xiaohongshu-media-submission-media-logo {
      flex-basis: 38px;
      width: 38px;
      height: 38px;
      border-radius: 10px;
    }

    .xiaohongshu-media-submission-price-list {
      display: none;
    }

    .xiaohongshu-media-submission-workspace {
      flex: 0 0 auto;
      grid-template-columns: 1fr;
      min-height: auto;
    }

    .xiaohongshu-media-submission-browser {
      min-height: 420px;
    }

    .xiaohongshu-media-submission-remark {
      gap: 2px;
      padding: 6px 12px;

      .el-input {
        --el-input-height: 28px;
      }
    }

    .xiaohongshu-media-submission-images {
      min-height: 280px;
    }

    .xiaohongshu-media-submission-video {
      min-height: 0;
    }

    .xiaohongshu-media-submission-remark {
      align-items: stretch;
      flex-direction: column;
      gap: 4px;
    }

    .xiaohongshu-media-submission-footer {
      flex-direction: column;
      align-items: stretch;
      gap: 8px;
      padding: 10px 16px;
    }

    .xiaohongshu-media-submission-actions {
      justify-content: flex-end;
    }
  }

  .xhs-image-picker-dialog {
    .xhs-image-picker {
      grid-template-columns: 1fr;
      height: auto;
    }

    .xhs-image-picker-aside {
      max-height: 200px;
    }

    .xhs-image-picker-main {
      height: 320px;
    }
  }
}
</style>
