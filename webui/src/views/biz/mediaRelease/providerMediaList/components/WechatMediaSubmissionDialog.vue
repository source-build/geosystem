<template>
  <el-dialog
    :model-value="modelValue"
    width="1320px"
    align-center
    append-to-body
    destroy-on-close
    :show-close="false"
    class="wechat-media-submission-dialog"
    @update:model-value="emit('update:modelValue', $event)"
    @closed="emit('close')"
  >
    <template #header>
      <div class="wechat-media-submission-dialog-header">
        <div>
          <h2>公众号投稿</h2>
          <p>选择投稿内容并确认发布要求</p>
        </div>
        <el-button text circle aria-label="关闭投稿弹层" @click="emit('update:modelValue', false)">
          <el-icon><Close /></el-icon>
        </el-button>
      </div>
    </template>

    <div class="wechat-media-submission-shell">
      <section v-if="mediaRow" class="wechat-media-submission-media-bar">
        <div class="wechat-media-submission-media-main">
          <div class="wechat-media-submission-media-logo">
            <img v-if="mediaLogo" :src="mediaLogo" :alt="mediaName" />
            <span v-else>{{ mediaInitial }}</span>
          </div>
          <div class="wechat-media-submission-media-info">
            <div>
              <span class="wechat-media-submission-media-type">公众号</span>
              <strong :title="mediaName">{{ mediaName }}</strong>
            </div>
            <div v-if="mediaMetaList.length" class="wechat-media-submission-media-meta">
              <span v-for="item in mediaMetaList" :key="item.label">
                <i>{{ item.label }}</i>{{ item.value }}
              </span>
            </div>
          </div>
        </div>

        <div class="wechat-media-submission-price-list">
          <div class="wechat-media-submission-price-item">
            <span>{{ mediaTypes }}报价</span>
            <strong>{{ formatPrice(submissionPrice) }}<em v-if="hasValue(submissionPrice)">元</em></strong>
            <small v-if="submissionPower !== null">约 {{ formatPowerAmount(submissionPower) }} 算力</small>
          </div>
        </div>

        <div class="wechat-media-submission-position-control">
          <span>投稿位置</span>
          <el-radio-group
              v-model="mediaTypes"
              size="small"
              fill="var(--wechat-media-accent)"
              text-color="#fff"
              class="wechat-media-submission-position-switch"
            >
            <el-radio-button value="头条">头条</el-radio-button>
            <el-radio-button value="普条">普条</el-radio-button>
          </el-radio-group>
        </div>

        <div class="wechat-media-submission-mode-control">
          <span>投稿方式</span>
          <el-radio-group
              v-model="submissionMode"
              size="small"
              fill="var(--wechat-media-accent)"
              text-color="#fff"
              class="wechat-media-submission-mode-switch"
            >
            <el-radio-button value="article">
              <el-icon><Document /></el-icon>
              选择文章
            </el-radio-button>
            <el-radio-button value="reprint">
              <el-icon><Link /></el-icon>
              转载投稿
            </el-radio-button>
          </el-radio-group>
        </div>
      </section>

      <section class="wechat-media-submission-workspace" :class="`is-${submissionMode}`">
        <aside class="wechat-media-submission-browser">
          <template v-if="submissionMode === 'article'">
            <div class="wechat-media-submission-panel-head">
              <div>
                <strong>文章库</strong>
                <span>共 {{ articleTotal }} 篇</span>
              </div>
            </div>

            <div class="wechat-media-submission-browser-filters is-article">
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

            <div v-loading="articleLoading" class="wechat-media-submission-resource-list">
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

            <div class="wechat-media-submission-pagination">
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
          </template>

          <template v-else>
            <div class="wechat-media-submission-panel-head">
              <div>
                <strong>选题库</strong>
                <span>{{ reprint.keywordId ? `共 ${topicTotal} 条` : "请先选择关键词" }}</span>
              </div>
            </div>

            <div class="wechat-media-submission-browser-filters is-topic">
              <el-select
                v-model="reprint.keywordId"
                size="small"
                clearable
                filterable
                placeholder="选择所属关键词"
                :loading="keywordLoading"
                @change="handleKeywordChange"
              >
                <el-option
                  v-for="item in keywordOptions"
                  :key="item.id"
                  :label="item.label"
                  :value="item.id"
                />
              </el-select>
              <el-input
                v-model="topicQuery.keyword"
                size="small"
                clearable
                :disabled="!reprint.keywordId"
                placeholder="搜索选题内容"
                @clear="handleTopicSearch"
                @keyup.enter="handleTopicSearch"
              >
                <template #prefix><el-icon><Search /></el-icon></template>
              </el-input>
              <el-button
                type="primary"
                plain
                size="small"
                :loading="topicCreating"
                :disabled="!reprint.keywordId"
                @click="handleQuickCreateTopic"
              >
                新增选题
              </el-button>
            </div>

            <div v-loading="topicLoading" class="wechat-media-submission-resource-list is-topic-list">
              <el-empty v-if="!reprint.keywordId" description="请先选择所属关键词" :image-size="54" />
              <el-empty v-else-if="topicError" description="选题列表加载失败" :image-size="54">
                <el-button type="primary" size="small" @click="loadTopics">重新加载</el-button>
              </el-empty>
              <el-empty v-else-if="!topicLoading && !topicList.length" description="没有匹配的选题" :image-size="54" />
              <template v-else>
                <button
                  v-for="topic in topicList"
                  :key="topic.id"
                  type="button"
                  class="provider-media-submission-resource-card is-topic-card"
                  :class="{ 'is-selected': sameId(reprint.topicId, topic.id) }"
                  :aria-pressed="sameId(reprint.topicId, topic.id)"
                  @click="handleSelectTopic(topic)"
                >
                  <span class="provider-media-submission-select-indicator">
                    <el-icon><Check /></el-icon>
                  </span>
                  <span class="provider-media-submission-resource-content">
                    <strong>{{ getTopicLabel(topic) || "未命名选题" }}</strong>
                    <span class="provider-media-submission-resource-meta">选题 ID：{{ topic.id }}</span>
                  </span>
                </button>
              </template>
            </div>

            <div class="wechat-media-submission-pagination">
              <el-pagination
                v-if="reprint.keywordId"
                v-model:current-page="topicQuery.page"
                size="small"
                background
                layout="prev, pager, next"
                :page-size="topicQuery.pageSize"
                :total="topicTotal"
                @current-change="loadTopics"
              />
            </div>
          </template>
        </aside>

        <main class="wechat-media-submission-detail">
          <div class="wechat-media-submission-panel-head">
            <div v-if="submissionMode === 'article'">
              <strong>文章预览</strong>
              <span v-if="selectedArticle">已选择</span>
            </div>
            <div v-else>
              <strong>转载投稿信息</strong>
              <span>选题与链接确认后即可投稿</span>
            </div>
            <el-button
              v-if="submissionMode === 'article' && selectedArticle && !articleDetailLoading && !articleDetailError"
              class="wechat-media-submission-content-edit"
              type="primary"
              text
              size="small"
              @click="isEditingArticleContent = true"
            >
              <el-icon><EditPen /></el-icon>
              修改正文
            </el-button>
          </div>

          <div v-if="submissionMode === 'article'" class="wechat-media-submission-detail-body">
            <el-empty v-if="!selectedArticle" description="从左侧文章库选择一篇文章进行预览" :image-size="86" />
            <div v-else-if="articleDetailLoading" v-loading="articleDetailLoading" class="wechat-media-submission-loading" />
            <el-empty v-else-if="articleDetailError" description="文章详情加载失败" :image-size="64">
              <el-button type="primary" size="small" @click="handleSelectArticle(selectedArticle)">重新加载</el-button>
            </el-empty>
            <div v-else class="wechat-media-submission-article-preview">
              <article>
                <h1>{{ articleDetail.title || selectedArticle.title || "未命名文章" }}</h1>
                <div class="wechat-media-submission-article-meta">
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

          <div v-else class="wechat-media-submission-reprint-form">
            <div class="wechat-media-submission-reprint-tip">
              <el-icon><WarningFilled /></el-icon>
              <div>
                <strong>转载选题标题需与原文标题保持一致</strong>
                <p>媒体编辑会以转载链接为原文复制内容；标题不一致可能被渠道退稿，请选用同名选题或快速新增一个一致的选题。</p>
              </div>
            </div>
            <section>
              <label>已选选题 <em>必选</em></label>
              <div :class='["wechat-media-submission-topic-summary", { "is-empty": !selectedTopic }]'>
                {{ selectedTopic ? getTopicLabel(selectedTopic) : "请在左侧选题库选择本次投稿使用的选题" }}
              </div>
            </section>
            <section>
              <label>转载链接 <em>必填</em></label>
              <el-input
                v-model="reprint.url"
                size="large"
                clearable
                maxlength="1000"
                placeholder="请输入以 http:// 或 https:// 开头的公开文章链接"
              >
                <template #prefix><el-icon><Link /></el-icon></template>
              </el-input>
              <p :class='{ "is-error": reprint.url.trim() && !validReprintUrl }'>
                {{ reprint.url.trim() && !validReprintUrl ? "链接格式不正确，请输入完整有效地址" : "媒体编辑会根据此链接获取转载内容" }}
              </p>
            </section>
          </div>

          <section class="wechat-media-submission-remark">
            <label>投稿备注 <span>选填，最多 1000 字</span></label>
            <el-input
              v-model="remark"
              maxlength="1000"
              show-word-limit
              placeholder="可填写发布要求或其他说明"
            />
          </section>
        </main>
      </section>
    </div>

    <template #footer>
      <div class="wechat-media-submission-footer">
        <div class="wechat-media-submission-power-summary">
          <span>预计消耗</span>
          <strong>{{ submissionPower === null ? "-" : `${formatPowerAmount(submissionPower)} 算力` }}</strong>
          <small>账户可用 {{ accountBalanceLoaded ? `${formatPowerAmount(accountBalance)} 算力` : accountBalanceLoading ? "算力加载中" : "暂无法获取算力" }}</small>
        </div>
        <div class="wechat-media-submission-actions">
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
      v-model="isEditingArticleContent"
      title="修改文章正文"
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
  </el-dialog>
</template>

<script setup lang="ts">
import { Check, Close, Document, EditPen, Link, Search, WarningFilled } from "@element-plus/icons-vue";
import { ElMessageBox } from "element-plus";
import { MdPreview } from "md-editor-v3";
import { computed, h, onMounted, reactive, ref, watch, type PropType } from "vue";
import { getArticleDetail, queryArticleList } from "@/api/biz/article";
import { queryArticleClassOptions } from "@/api/biz/articleClass";
import {
  queryCemaMarketingSubmissionAccount,
  submitCemaMarketingMedia,
  type CemaMarketingWechatMediaSubmissionPayload,
} from "@/api/biz/providerMediaResources";
import { queryKeywordOptions } from "@/api/biz/keyword";
import { createTopic, queryTopicOptions } from "@/api/biz/topic";
import { showLoading, showToastFail, showToastOk } from "@/components/f-toast";
import MdEditor from "@/components/MdEditor/index.vue";
import bus from "@/utils/bus";

type SubmissionMode = "article" | "reprint";
type WechatMediaType = "头条" | "普条";

type MediaMetaItem = {
  label: string;
  value: string;
};

const props = defineProps({
  modelValue: Boolean,
  mediaRow: {
    type: Object as PropType<Record<string, any> | null>,
    default: null,
  },
});

const emit = defineEmits(["update:modelValue", "close"]);

const submissionMode = ref<SubmissionMode>("article");
const mediaTypes = ref<WechatMediaType>("头条");
const remark = ref("");
const reprint = reactive({
  keywordId: undefined as number | string | undefined,
  topicId: undefined as number | string | undefined,
  url: "",
});
const articleQuery = reactive({
  page: 1,
  pageSize: 20,
  title: "",
  articleClassId: undefined as number | string | undefined,
});
const topicQuery = reactive({
  page: 1,
  pageSize: 10,
  keyword: "",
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
const originalArticleContent = ref("");
const editableArticleContent = ref("");
const isEditingArticleContent = ref(false);
const hasArticleContentOverride = computed(() => editableArticleContent.value !== originalArticleContent.value);
const effectiveArticleContent = computed(() =>
  hasArticleContentOverride.value ? editableArticleContent.value : originalArticleContent.value,
);
const keywordOptions = ref<any[]>([]);
const keywordLoading = ref(false);
const topicList = ref<any[]>([]);
const topicTotal = ref(0);
const topicLoading = ref(false);
const topicError = ref(false);
const selectedTopic = ref<any>(null);
const topicCreating = ref(false);
const submitting = ref(false);
const accountBalance = ref(0);
const accountBalanceLoading = ref(false);
const accountBalanceLoaded = ref(false);
let articleRequestId = 0;
let articleDetailRequestId = 0;
let keywordRequestId = 0;
let topicRequestId = 0;
let accountBalanceRequestId = 0;

const mediaName = computed(() => {
  return String(getValue(props.mediaRow, ["name", "account_name", "media_name", "nickname"]) || "未命名媒体").trim();
});

const mediaLogo = computed(() => {
  return String(getValue(props.mediaRow, ["logo_url", "logo", "avatar", "avatar_url"]) || "").trim();
});

const mediaInitial = computed(() => mediaName.value.slice(0, 1));

const mediaMetaList = computed<MediaMetaItem[]>(() => {
  const metaKeys = [
    { label: "平台", keys: ["platform_name", "platform", "media_platform"] },
    { label: "领域", keys: ["industry_name", "industry", "category_name", "category"] },
    { label: "粉丝", keys: ["fans", "fans_count", "followers", "follower_count"] },
    { label: "阅读", keys: ["average_reads", "read_count", "average_reading"] },
    { label: "账号", keys: ["account", "account_id", "account_number", "wechat_id"] },
  ];

  return metaKeys
    .map((item) => ({
      label: item.label,
      value: String(getValue(props.mediaRow, item.keys) || "").trim(),
    }))
    .filter((item) => Boolean(item.value));
});

const submissionPrice = computed(() => {
  return mediaTypes.value === "头条"
    ? getValue(props.mediaRow, ["price_0", "price0"])
    : getValue(props.mediaRow, ["price_0_2", "price02", "price0_2"]);
});

const submissionPower = computed<number | null>(() => {
  const price = Number(submissionPrice.value);
  return hasValue(submissionPrice.value) && Number.isFinite(price) && price > 0 ? price * 100 : null;
});

const validReprintUrl = computed(() => {
  try {
    const url = new URL(reprint.url.trim());
    return ["http:", "https:"].includes(url.protocol);
  } catch {
    return false;
  }
});

const disabledReason = computed(() => {
  if (submitting.value) return "投稿正在提交中";
  if (topicCreating.value) return "选题正在新增中";
  if (!hasValue(getMediaId(props.mediaRow))) return "投稿媒体信息不完整";
  if (submissionMode.value === "article" && !selectedArticle.value?.id) return "请先选择一篇文章";

  if (submissionMode.value === "reprint") {
    if (!reprint.keywordId) return "请先选择所属关键词";
    if (!reprint.topicId) return "请先选择投稿选题";
    if (!reprint.url.trim()) return "请填写转载链接";
    if (!validReprintUrl.value) return "请输入有效的转载链接";
  }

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

const getTopicLabel = (topic: any) => {
  return String(getValue(topic, ["label", "content", "name"]) || "").trim();
};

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

const clearSelectedArticle = () => {
  articleDetailRequestId += 1;
  selectedArticle.value = null;
  articleDetail.value = {};
  originalArticleContent.value = "";
  editableArticleContent.value = "";
  isEditingArticleContent.value = false;
  articleDetailLoading.value = false;
  articleDetailError.value = false;
};

const resetTopicState = () => {
  topicQuery.page = 1;
  topicQuery.keyword = "";
  reprint.topicId = undefined;
  selectedTopic.value = null;
  topicList.value = [];
  topicTotal.value = 0;
  topicError.value = false;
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

const handleKeywordChange = () => {
  resetTopicState();
  loadTopics();
};

const handleTopicSearch = () => {
  topicQuery.page = 1;
  reprint.topicId = undefined;
  selectedTopic.value = null;
  loadTopics();
};

const handleSelectTopic = (topic: any) => {
  if (!hasValue(topic?.id)) return;
  reprint.topicId = topic.id;
  selectedTopic.value = topic;
};

const handleQuickCreateTopic = async () => {
  if (!reprint.keywordId || topicCreating.value) return;

  let content = "";
  try {
    const { value } = await ElMessageBox.prompt(
      "请填写与转载链接原文标题完全一致的选题，新增后会自动选中。",
      "新增转载选题",
      {
        confirmButtonText: "新增并选中",
        cancelButtonText: "取消",
        inputPlaceholder: "请输入原文文章标题",
        inputValidator: (value) => {
          const title = String(value || "").trim();
          if (!title) return "请输入选题标题";
          if (title.length > 255) return "选题标题最多 255 个字符";
          return true;
        },
      },
    );
    content = String(value || "").trim();
  } catch {
    return;
  }

  topicCreating.value = true;
  showLoading("新增选题中...");

  try {
    const { data: response } = await createTopic({
      keyword_id: reprint.keywordId,
      content,
    });
    const rawResult = response?.result;
    let result = rawResult;
    if (typeof rawResult === "string") {
      try {
        result = JSON.parse(rawResult);
      } catch {
        result = rawResult;
      }
    }

    const createdResult = result?.data && typeof result.data === "object" ? result.data : result;
    let topicId = getValue(createdResult, ["id", "topic_id", "topicId"]);
    topicQuery.page = 1;
    topicQuery.keyword = content;
    await loadTopics();

    if (!hasValue(topicId)) {
      const matchedTopics = topicList.value.filter((item) => getTopicLabel(item) === content);
      if (matchedTopics.length === 1) topicId = matchedTopics[0].id;
    }

    if (!hasValue(topicId)) {
      showToastFail("选题已新增，但未能定位选题，请在左侧手动选择");
      return;
    }

    const createdTopic = {
      ...(createdResult && typeof createdResult === "object" ? createdResult : {}),
      id: topicId,
      content: getTopicLabel(createdResult) || content,
    };
    reprint.topicId = topicId;
    selectedTopic.value = createdTopic;
    showToastOk("选题已新增并选中");
  } catch (error: any) {
    showToastFail(error?.err_msg || "新增选题失败");
  } finally {
    topicCreating.value = false;
  }
};

const handleConfirmSubmit = async () => {
  if (disabledReason.value) {
    showToastFail(disabledReason.value);
    return;
  }

  const trimmedRemark = remark.value.trim();
  const payload: CemaMarketingWechatMediaSubmissionPayload = submissionMode.value === "article"
    ? {
        media_id: getMediaId(props.mediaRow),
        media_types: mediaTypes.value,
        article_id: selectedArticle.value.id,
        ...(hasArticleContentOverride.value ? { content: editableArticleContent.value } : {}),
        ...(trimmedRemark ? { remark: trimmedRemark } : {}),
      }
    : {
        media_id: getMediaId(props.mediaRow),
        media_types: mediaTypes.value,
        topic_id: reprint.topicId!,
        reprint_url: reprint.url.trim(),
        ...(trimmedRemark ? { remark: trimmedRemark } : {}),
      };
  const confirmRows: Array<[string, string]> = [
    ["投稿媒体", mediaName.value],
    ["投稿位置", mediaTypes.value],
    ["投稿方式", submissionMode.value === "article" ? "文章投稿" : "转载链接"],
    [
      submissionMode.value === "article" ? "投稿文章" : "投稿选题",
      submissionMode.value === "article"
        ? selectedArticle.value.title || "未命名文章"
        : getTopicLabel(selectedTopic.value),
    ],
    ...(submissionMode.value === "reprint" ? [["转载链接", reprint.url.trim()] as [string, string]] : []),
    ...(trimmedRemark ? [["备注", trimmedRemark] as [string, string]] : []),
    ["预计消耗", `${formatPowerAmount(submissionPower.value)} 算力`],
  ];

  try {
    await ElMessageBox.confirm(
      h(
        "div",
        { class: "wechat-media-submit-confirm" },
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
    await submitCemaMarketingMedia(payload, submissionPower.value, { category: 3, mediaName: mediaName.value });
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
  submissionMode.value = "article";
  mediaTypes.value = "头条";
  remark.value = "";
  topicCreating.value = false;
  Object.assign(reprint, {
    keywordId: undefined,
    topicId: undefined,
    url: "",
  });
  Object.assign(articleQuery, {
    page: 1,
    title: "",
    articleClassId: undefined,
  });
  resetTopicState();
  clearSelectedArticle();
  topicRequestId += 1;
  loadAccountBalance();
  loadArticleClasses();
  loadArticles();
  loadKeywords();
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

async function loadKeywords() {
  const requestId = ++keywordRequestId;
  keywordLoading.value = true;

  try {
    const { data } = await queryKeywordOptions();
    if (requestId !== keywordRequestId) return;

    const result = data?.result;
    const rows = Array.isArray(result) ? result : result?.rows || [];
    keywordOptions.value = rows.map((item: any) => ({
      ...item,
      label: String(getValue(item, ["label", "main_keyword", "name"]) || "未命名关键词"),
    }));

    const firstKeyword = keywordOptions.value[0];
    if (!reprint.keywordId && hasValue(firstKeyword?.id)) {
      reprint.keywordId = firstKeyword.id;
      resetTopicState();
      loadTopics();
    }
  } catch {
    if (requestId === keywordRequestId) keywordOptions.value = [];
  } finally {
    if (requestId === keywordRequestId) keywordLoading.value = false;
  }
}

async function loadTopics() {
  if (!reprint.keywordId) {
    topicList.value = [];
    topicTotal.value = 0;
    return;
  }

  const requestId = ++topicRequestId;
  topicLoading.value = true;
  topicError.value = false;

  try {
    const params: any = {
      page: topicQuery.page,
      page_size: topicQuery.pageSize,
      keyword_id: reprint.keywordId,
    };
    if (topicQuery.keyword.trim()) params.keyword = topicQuery.keyword.trim();

    const { data } = await queryTopicOptions(params);
    if (requestId !== topicRequestId) return;
    topicList.value = Array.isArray(data?.result?.rows) ? data.result.rows : [];
    topicTotal.value = Number(data?.result?.total) || 0;
  } catch {
    if (requestId === topicRequestId) {
      topicList.value = [];
      topicTotal.value = 0;
      topicError.value = true;
    }
  } finally {
    if (requestId === topicRequestId) topicLoading.value = false;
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
.wechat-media-submission-dialog {
  --wechat-media-accent: #0f9f8e;
  --wechat-media-accent-soft: #edf9f7;
  --wechat-media-accent-border: #a9ddd5;

  display: flex;
  flex-direction: column;
  width: min(1320px, calc(100vw - 32px)) !important;
  height: min(840px, calc(100vh - 40px));
  max-width: calc(100vw - 32px);
  max-height: calc(100vh - 40px);
  margin: 0;
  overflow: hidden;
  border-radius: 14px;
  background: var(--el-bg-color);
  box-shadow: 0 18px 54px rgb(0 0 0 / 18%);

  .el-dialog__header,
  .el-dialog__footer {
    flex-shrink: 0;
    padding: 0;
    margin: 0;
  }

  .el-dialog__header {
    border-bottom: 1px solid var(--el-border-color-lighter);
  }

  .el-dialog__body {
    display: flex;
    flex: 1;
    min-height: 0;
    padding: 0;
    overflow: hidden;
  }

  .el-dialog__footer {
    border-top: 1px solid var(--el-border-color-lighter);
  }

  .wechat-media-submission-dialog-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    min-height: 62px;
    padding: 0 22px;

    h2 {
      margin: 0;
      color: var(--el-text-color-primary);
      font-size: 17px;
      font-weight: 650;
      line-height: 24px;
    }

    p {
      margin: 2px 0 0;
      color: var(--el-text-color-secondary);
      font-size: 11px;
      line-height: 16px;
    }

    .el-button {
      width: 34px;
      height: 34px;
      color: var(--el-text-color-secondary);

      &:hover {
        color: var(--el-text-color-primary);
      }
    }
  }

  .wechat-media-submission-shell {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-width: 0;
    min-height: 0;
    background: var(--el-fill-color-extra-light);
  }

  .wechat-media-submission-media-bar {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    justify-content: space-between;
    gap: 24px;
    min-width: 0;
    padding: 14px 22px;
    background: var(--el-bg-color);
  }

  .wechat-media-submission-media-main {
    display: flex;
    flex: 1;
    align-items: center;
    gap: 12px;
    min-width: 0;
  }

  .wechat-media-submission-media-logo {
    display: flex;
    flex: 0 0 46px;
    align-items: center;
    justify-content: center;
    width: 46px;
    height: 46px;
    overflow: hidden;
    border-radius: 12px;
    background: var(--wechat-media-accent-soft);
    color: var(--wechat-media-accent);
    font-size: 18px;
    font-weight: 700;

    img {
      width: 100%;
      height: 100%;
      object-fit: cover;
    }
  }

  .wechat-media-submission-media-info {
    display: flex;
    flex: 1;
    flex-direction: column;
    gap: 6px;
    min-width: 0;

    > div:first-child {
      display: flex;
      align-items: center;
      gap: 8px;
      min-width: 0;
    }

    strong {
      overflow: hidden;
      color: var(--el-text-color-primary);
      font-size: 15px;
      line-height: 22px;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
  }

  .wechat-media-submission-media-type {
    flex-shrink: 0;
    padding: 2px 7px;
    border-radius: 5px;
    background: var(--wechat-media-accent-soft);
    color: var(--wechat-media-accent);
    font-size: 11px;
    line-height: 17px;
  }

  .wechat-media-submission-media-meta {
    display: flex;
    flex-wrap: wrap;
    gap: 4px 12px;

    span {
      overflow: hidden;
      color: var(--el-text-color-regular);
      font-size: 11px;
      line-height: 16px;
      text-overflow: ellipsis;
      white-space: nowrap;
    }

    i {
      margin-right: 4px;
      color: var(--el-text-color-secondary);
      font-style: normal;
    }
  }

  .wechat-media-submission-price-list {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    gap: 10px;
  }

  .wechat-media-submission-price-item {
    display: grid;
    grid-template-columns: 1fr auto;
    gap: 1px 12px;
    align-items: center;
    min-width: 178px;
    padding: 8px 12px;
    border-radius: 9px;
    background: var(--wechat-media-accent-soft);

    > span {
      grid-row: 1 / 3;
      align-self: center;
      color: var(--wechat-media-accent);
      font-size: 11px;
      opacity: 0.8;
    }

    strong {
      color: var(--wechat-media-accent);
      font-size: 16px;
      line-height: 20px;
      text-align: right;
    }

    em {
      margin-left: 2px;
      font-size: 10px;
      font-style: normal;
    }

    small {
      color: var(--wechat-media-accent);
      font-size: 10px;
      line-height: 15px;
      opacity: 0.78;
      text-align: right;
    }
  }

  .wechat-media-submission-position-control,
  .wechat-media-submission-mode-control {
    display: flex;
    flex-shrink: 0;
    flex-direction: column;
    gap: 4px;
    min-width: 0;
    padding: 7px 9px 8px;
    border-radius: 9px;
    background: var(--el-fill-color-light);

    > span {
      color: var(--el-text-color-secondary);
      font-size: 10px;
      line-height: 14px;
    }
  }

  .wechat-media-submission-position-switch,
  .wechat-media-submission-mode-switch {
    --el-radio-button-checked-bg-color: var(--wechat-media-accent);
    --el-radio-button-checked-border-color: var(--wechat-media-accent);
    --el-radio-button-checked-text-color: #fff;
    --el-radio-button-checked-box-shadow: -1px 0 0 0 var(--wechat-media-accent);

    display: flex;
    flex-shrink: 0;

    .el-radio-button {
      flex: 1;
    }

    .el-radio-button__inner {
      --el-button-bg-color: #fff;
      --el-button-border-color: var(--wechat-media-accent-border);
      --el-button-hover-text-color: var(--wechat-media-accent);
      --el-button-text-color: var(--wechat-media-accent);

      display: inline-flex;
      align-items: center;
      justify-content: center;
      gap: 4px;
      min-width: 74px;
      padding-right: 8px;
      padding-left: 8px;
      font-size: 11px;

      &:hover {
        color: var(--wechat-media-accent);
      }
    }
  }

  .wechat-media-submission-workspace {
    display: grid;
    flex: 1;
    grid-template-columns: 420px minmax(0, 1fr);
    gap: 12px;
    min-width: 0;
    min-height: 0;
    padding: 12px;

    &.is-reprint {
      grid-template-columns: minmax(0, 1.15fr) minmax(380px, 0.85fr);
    }
  }

  .wechat-media-submission-browser,
  .wechat-media-submission-detail {
    display: flex;
    flex-direction: column;
    min-width: 0;
    min-height: 0;
    overflow: hidden;
    border-radius: 10px;
    background: var(--el-bg-color);
    box-shadow: 0 1px 3px rgb(31 41 55 / 6%);
  }

  .wechat-media-submission-panel-head {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    justify-content: space-between;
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
      line-height: 20px;
    }

    span {
      color: var(--el-text-color-secondary);
      font-size: 11px;
      line-height: 16px;
    }
  }

  .wechat-media-submission-browser-filters {
    display: grid;
    flex-shrink: 0;
    grid-template-columns: minmax(0, 1fr) 126px;
    gap: 8px;
    padding: 12px 14px;
    background: var(--el-fill-color-extra-light);

    &.is-topic {
      grid-template-columns: minmax(190px, 0.85fr) minmax(0, 1fr) auto;
    }

    .el-input,
    .el-select {
      width: 100%;
    }
  }

  .wechat-media-submission-resource-list {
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
        outline: 2px solid var(--wechat-media-accent-border);
        outline-offset: 1px;
      }

      &.is-selected {
        border-color: var(--wechat-media-accent-border);
        background: var(--wechat-media-accent-soft);

        .provider-media-submission-select-indicator {
          border-color: var(--wechat-media-accent);
          background: var(--wechat-media-accent);
          box-shadow: 0 0 0 3px rgb(7 193 96 / 12%);
          color: #fff;

          .el-icon {
            opacity: 1;
            transform: scale(1);
          }
        }

        .provider-media-submission-resource-content > strong {
          color: var(--wechat-media-accent);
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
          background: var(--wechat-media-accent-soft);
          color: var(--wechat-media-accent);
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

    &.is-topic-list {
      padding: 5px 7px;

      .provider-media-submission-resource-card.is-topic-card {
        padding: 8px 9px;

        .provider-media-submission-resource-content > strong {
          font-size: 12px;
          line-height: 18px;
        }

        .provider-media-submission-resource-meta {
          line-height: 15px;
        }
      }
    }
  }

  .wechat-media-submission-pagination {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    justify-content: center;
    min-height: 48px;
    padding: 0 10px;
    border-top: 1px solid var(--el-border-color-lighter);
  }

  .wechat-media-submission-detail-body {
    display: flex;
    flex: 1;
    min-height: 0;
    overflow: hidden;

    > .el-empty,
    .wechat-media-submission-loading {
      display: flex;
      align-items: center;
      justify-content: center;
      width: 100%;
      min-height: 0;
    }
  }

  .wechat-media-submission-article-preview {
    width: 100%;
    min-width: 0;
    padding: 24px 28px;
    overflow: auto;

    article {
      max-width: 760px;
      margin: 0 auto;

      h1 {
        margin: 0;
        color: var(--el-text-color-primary);
        font-size: 24px;
        line-height: 36px;
      }

      .wechat-media-submission-article-meta {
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

  .wechat-media-submission-reprint-form {
    display: flex;
    flex: 1;
    flex-direction: column;
    gap: 20px;
    min-height: 0;
    padding: 24px;
    overflow: auto;

    .wechat-media-submission-reprint-tip {
      display: flex;
      align-items: flex-start;
      gap: 9px;
      padding: 10px 12px;
      border-radius: 8px;
      background: var(--wechat-media-accent-soft);
      color: var(--wechat-media-accent);

      > .el-icon {
        flex: 0 0 auto;
        margin-top: 2px;
        font-size: 15px;
      }

      > div {
        min-width: 0;
      }

      strong {
        display: block;
        color: var(--el-text-color-primary);
        font-size: 12px;
        line-height: 18px;
      }

      p {
        margin: 2px 0 0;
        color: var(--el-text-color-regular);
        font-size: 11px;
        line-height: 17px;
      }
    }

    section {
      label {
        display: block;
        margin-bottom: 10px;
        color: var(--el-text-color-primary);
        font-size: 14px;
        font-weight: 600;
      }

      em {
        padding: 1px 5px;
        margin-left: 6px;
        border-radius: 4px;
        background: var(--wechat-media-accent-soft);
        color: var(--wechat-media-accent);
        font-size: 10px;
        font-style: normal;
        font-weight: 400;
      }

      p {
        margin: 7px 0 0;
        color: var(--el-text-color-secondary);
        font-size: 11px;
        line-height: 17px;

        &.is-error {
          color: var(--el-color-danger);
        }
      }
    }
  }

  .wechat-media-submission-topic-summary {
    display: flex;
    align-items: center;
    min-height: 78px;
    padding: 12px;
    border: 1px solid var(--wechat-media-accent-border);
    border-radius: 8px;
    color: var(--wechat-media-accent);
    font-size: 14px;
    line-height: 20px;

    &.is-empty {
      border-style: dashed;
      border-color: var(--el-border-color);
      color: var(--el-text-color-secondary);
    }
  }

  .wechat-media-submission-remark {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    gap: 12px;
    padding: 8px 16px;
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
      min-width: 0;
      flex: 1;
    }
  }

  .wechat-media-submission-footer {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    min-height: 60px;
    padding: 0 22px;
  }

  .wechat-media-submission-power-summary {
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
      color: var(--wechat-media-accent);
      font-size: 17px;
      line-height: 24px;
    }
  }

  .wechat-media-submission-actions {
    display: flex;
    flex-shrink: 0;
    gap: 8px;

    > span {
      display: inline-flex;
    }
  }
}

.wechat-media-submit-confirm {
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

@media screen and (max-width: 1080px) {
  .wechat-media-submission-dialog {
    .wechat-media-submission-workspace {
      grid-template-columns: 360px minmax(0, 1fr);

      &.is-reprint {
        grid-template-columns: minmax(0, 1fr) minmax(340px, 0.85fr);
      }
    }
  }
}

@media (max-width: 760px) {
  .wechat-media-submission-dialog {
    width: calc(100vw - 24px) !important;
    height: calc(100vh - 28px);

    .el-dialog__body {
      overflow: auto;
    }

    .wechat-media-submission-shell {
      min-height: auto;
    }

    .wechat-media-submission-media-bar {
      align-items: flex-start;
      gap: 12px;
      padding: 12px 16px;
    }

    .wechat-media-submission-media-logo {
      flex-basis: 38px;
      width: 38px;
      height: 38px;
      border-radius: 10px;
    }

    .wechat-media-submission-price-list {
      display: none;
    }

    .wechat-media-submission-mode-control {
      margin-left: auto;
    }

    .wechat-media-submission-mode-switch {
      :deep(.el-radio-button__inner) {
        min-width: 0;
        padding-right: 6px;
        padding-left: 6px;
        font-size: 10px;
      }
    }

    .wechat-media-submission-workspace {
      grid-template-columns: 1fr;
      min-height: auto;

      &.is-reprint {
        grid-template-columns: 1fr;
      }
    }

    .wechat-media-submission-browser {
      min-height: 420px;
    }

    .wechat-media-submission-detail {
      min-height: 480px;
    }

    .wechat-media-submission-browser-filters,
    .wechat-media-submission-browser-filters.is-topic {
      grid-template-columns: 1fr;
    }

    .wechat-media-submission-remark {
      align-items: stretch;
      flex-direction: column;
      gap: 4px;
    }

    .wechat-media-submission-footer {
      flex-direction: column;
      align-items: stretch;
      gap: 8px;
      padding: 10px 16px;
    }

    .wechat-media-submission-actions {
      justify-content: flex-end;
    }
  }
}
</style>
