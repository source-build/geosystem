<template>
  <el-dialog
    :model-value="modelValue"
    width="1320px"
    align-center
    append-to-body
    destroy-on-close
    :show-close="false"
    class="provider-media-submission-dialog"
    @update:model-value="emit('update:modelValue', $event)"
    @closed="emit('close')"
  >
    <template #header>
      <div class="provider-media-submission-dialog-header">
        <div>
          <h2>网媒投稿</h2>
          <p>选择投稿内容并确认发布要求</p>
        </div>
        <el-button text circle aria-label="关闭投稿弹层" @click="emit('update:modelValue', false)">
          <el-icon><Close /></el-icon>
        </el-button>
      </div>
    </template>

    <div class="provider-media-submission-shell">
      <section
        v-if="mediaRow"
        class="provider-media-submission-media-bar"
        :class="getMediaThemeClass(mediaTypeLabel)"
      >
        <div class="provider-media-submission-media-main">
          <div class="provider-media-submission-media-logo">
            <img v-if="getMediaLogo(mediaRow)" :src="getMediaLogo(mediaRow)" :alt="getMediaName(mediaRow)" />
            <span v-else>{{ getMediaInitial(getMediaName(mediaRow)) }}</span>
          </div>
          <div class="provider-media-submission-media-info">
            <div>
              <span class="provider-media-submission-media-type">{{ mediaTypeLabel || "媒体" }}</span>
              <strong :title="getMediaName(mediaRow)">{{ getMediaName(mediaRow) }}</strong>
            </div>
            <div v-if="hasValue(getMediaReleaseRate(mediaRow))" class="provider-media-submission-release-rate">
              <svg viewBox="0 0 1024 1024" aria-hidden="true">
                <path d="M510.293333 119.466667C750.933333 119.466667 945.493333 314.026667 945.493333 554.666667S750.933333 989.866667 510.293333 989.866667 75.093333 795.306667 75.093333 554.666667 269.653333 119.466667 510.293333 119.466667z m0 95.573333c-187.733333 0-337.92 151.893333-337.92 337.92 0 187.733333 151.893333 337.92 337.92 337.92 187.733333 0 337.92-151.893333 337.92-337.92s-150.186667-337.92-337.92-337.92z m40.96 114.346667c5.12 3.413333 6.826667 8.533333 6.826667 15.36v160.426666h105.813333c6.826667 0 13.653333 3.413333 17.066667 10.24 3.413333 6.826667 1.706667 15.36-1.706667 20.48l-182.613333 238.933334c-5.12 6.826667-13.653333 8.533333-22.186667 6.826666-8.533333-3.413333-13.653333-10.24-13.653333-18.773333v-160.426667h-105.813333c-6.826667 0-13.653333-3.413333-17.066667-10.24-3.413333-6.826667-1.706667-15.36 1.706667-20.48l182.613333-238.933333c8.533333-8.533333 20.48-10.24 29.013333-3.413333z" fill="currentColor" />
              </svg>
              <span>平均出稿速度</span>
              <strong>{{ formatMediaReleaseRate(mediaRow) }}</strong>
            </div>
          </div>
        </div>

        <div class="provider-media-submission-price-list">
          <div v-for="item in mediaPriceItems" :key="item.label" class="provider-media-submission-price-item">
            <span>{{ item.label }}</span>
            <strong>{{ formatPrice(item.value) }}<em v-if="hasValue(item.value)">元</em></strong>
            <small v-if="formatPower(item.value) !== '-'">约 {{ formatPower(item.value) }} 算力</small>
          </div>
        </div>

        <div class="provider-media-submission-mode-control">
          <span>投稿方式</span>
          <el-radio-group
              v-model="submissionMode"
              size="small"
              fill="var(--submission-accent)"
              text-color="#fff"
              class="provider-media-submission-mode-switch"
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

      <section class="provider-media-submission-workspace" :class="`is-${submissionMode}`">
        <aside v-if="submissionMode === 'article'" class="provider-media-submission-browser">
          <div class="provider-media-submission-panel-head">
            <div>
              <strong>文章库</strong>
              <span>共 {{ articleListTotal }} 篇</span>
            </div>
          </div>

          <div class="provider-media-submission-browser-filters is-article">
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
              <el-option v-for="item in articleClassOptions" :key="item.id" :label="item.label" :value="item.id" />
            </el-select>
          </div>

          <div v-loading="articleListLoading" class="provider-media-submission-resource-list">
            <el-empty v-if="articleListError" description="文章列表加载失败" :image-size="54">
              <el-button type="primary" size="small" @click="loadArticleList">重新加载</el-button>
            </el-empty>
            <el-empty v-else-if="!articleListLoading && !articleList.length" description="暂无可选择的文章" :image-size="54" />
            <template v-else>
              <button
                v-for="article in articleList"
                :key="article.id"
                type="button"
                class="provider-media-submission-resource-card"
                :class="{ 'is-selected': isSameId(selectedArticle?.id, article.id) }"
                :aria-pressed="isSameId(selectedArticle?.id, article.id)"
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

          <div class="provider-media-submission-pagination">
            <el-pagination
              v-model:current-page="articleQuery.page"
              size="small"
              background
              layout="prev, pager, next"
              :page-size="articleQuery.pageSize"
              :total="articleListTotal"
              @current-change="handleArticlePageChange"
            />
          </div>
        </aside>

        <aside v-else class="provider-media-submission-browser">
          <div class="provider-media-submission-panel-head">
            <div>
              <strong>选题库</strong>
              <span>{{ reprintForm.keywordId ? `共 ${topicListTotal} 条` : "请先选择关键词" }}</span>
            </div>
          </div>

          <div class="provider-media-submission-browser-filters is-topic">
            <el-select
              v-model="reprintForm.keywordId"
              clearable
              filterable
              placeholder="选择所属关键词"
              :loading="keywordOptionsLoading"
              @change="handleKeywordChange"
            >
              <el-option v-for="item in keywordOptions" :key="item.id" :label="item.label" :value="item.id" />
            </el-select>
            <el-input
              v-model="topicQuery.keyword"
              clearable
              :disabled="!reprintForm.keywordId"
              placeholder="搜索选题内容"
              @clear="handleTopicSearch"
              @keyup.enter="handleTopicSearch"
            >
              <template #prefix><el-icon><Search /></el-icon></template>
            </el-input>
            <el-button
              type="primary"
              plain
              :loading="topicCreating"
              :disabled="!reprintForm.keywordId"
              @click="handleQuickCreateTopic"
            >
              新增选题
            </el-button>
          </div>

          <div v-loading="topicListLoading" class="provider-media-submission-resource-list is-topic-list">
            <div v-if="!reprintForm.keywordId" class="provider-media-submission-guide">
              <el-icon><Collection /></el-icon>
              <strong>先选择一个关键词</strong>
              <span>选题会按照所属关键词分页展示，可继续按内容搜索。</span>
            </div>
            <el-empty v-else-if="topicListError" description="选题列表加载失败" :image-size="54">
              <el-button type="primary" size="small" @click="loadTopicList">重新加载</el-button>
            </el-empty>
            <el-empty v-else-if="!topicListLoading && !topicList.length" description="没有找到匹配的选题" :image-size="54" />
            <template v-else>
              <button
                v-for="topic in topicList"
                :key="topic.id"
                type="button"
                class="provider-media-submission-resource-card is-topic-card"
                :class="{ 'is-selected': isSameId(selectedTopic?.id, topic.id) }"
                :aria-pressed="isSameId(selectedTopic?.id, topic.id)"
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

          <div v-if="reprintForm.keywordId" class="provider-media-submission-pagination is-topic-pagination">
            <span>第 {{ topicQuery.page }} 页</span>
            <el-pagination
              v-model:current-page="topicQuery.page"
              v-model:page-size="topicQuery.pageSize"
              size="small"
              background
              layout="sizes, prev, pager, next"
              :page-sizes="[10, 20, 30]"
              :total="topicListTotal"
              @size-change="handleTopicPageSizeChange"
              @current-change="handleTopicPageChange"
            />
          </div>
        </aside>

        <main v-if="submissionMode === 'article'" class="provider-media-submission-detail">
          <div class="provider-media-submission-panel-head">
            <div>
              <strong>文章预览</strong>
              <span v-if="selectedArticle">已选择</span>
            </div>
            <el-button
              v-if="selectedArticle && !articleDetailLoading && !articleDetailError"
              class="provider-media-submission-content-edit"
              type="primary"
              text
              size="small"
              @click="isEditingArticleContent = true"
            >
              <el-icon><EditPen /></el-icon>
              修改正文
            </el-button>
          </div>

          <div class="provider-media-submission-detail-body">
            <el-empty v-if="!selectedArticle" description="从左侧文章库选择一篇文章进行预览" :image-size="86" />
            <div v-else-if="articleDetailLoading" v-loading="articleDetailLoading" class="provider-media-submission-loading"></div>
            <el-empty v-else-if="articleDetailError" description="文章详情加载失败" :image-size="64">
              <el-button type="primary" size="small" @click="handleSelectArticle(selectedArticle)">重新加载</el-button>
            </el-empty>
            <div v-else class="provider-media-submission-article-preview">
              <article>
                <h1>{{ articleDetail.title || selectedArticle.title || "未命名文章" }}</h1>
                <div class="provider-media-submission-article-meta">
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

          <div class="provider-media-submission-remark">
            <div>
              <strong>投稿备注</strong>
              <span>选填，可填写发布要求或其他说明</span>
            </div>
            <el-input
              v-model="remark"
              maxlength="1000"
              show-word-limit
              placeholder="请输入备注"
            />
          </div>
        </main>

        <main v-else class="provider-media-submission-detail is-reprint-detail">
          <div class="provider-media-submission-panel-head">
            <div>
              <strong>转载投稿信息</strong>
              <span>选题与链接确认后即可投稿</span>
            </div>
          </div>

          <div class="provider-media-submission-reprint-form">
            <div class="provider-media-submission-reprint-tip">
              <el-icon><WarningFilled /></el-icon>
              <div>
                <strong>转载选题标题需与原文标题保持一致</strong>
                <p>例如将新浪文章链接提交给腾讯转载时，腾讯编辑会以该链接为原文复制内容；标题不一致可能被渠道退稿，请选用同名选题或快速新增一个一致的选题。</p>
              </div>
            </div>

            <section class="provider-media-submission-selected-topic">
              <div class="provider-media-submission-form-title">
                <span>已选选题</span>
                <small>必选</small>
              </div>
              <div v-if="selectedTopic" class="provider-media-submission-selected-topic-card">
                <span class="provider-media-submission-topic-icon"><el-icon><Collection /></el-icon></span>
                <div>
                  <small>{{ selectedKeyword?.label || "所属关键词" }}</small>
                  <strong>{{ getTopicLabel(selectedTopic) }}</strong>
                  <span>选题 ID：{{ selectedTopic.id }}</span>
                </div>
              </div>
              <div v-else class="provider-media-submission-selected-topic-empty">
                <el-icon><Back /></el-icon>
                <div>
                  <strong>尚未选择选题</strong>
                  <span>请在左侧选题库中浏览并选择本次转载投稿使用的选题。</span>
                </div>
              </div>
            </section>

            <section class="provider-media-submission-form-field">
              <div class="provider-media-submission-form-title">
                <span>转载链接</span>
                <small>必填</small>
              </div>
              <el-input
                v-model="reprintForm.reprintUrl"
                size="large"
                clearable
                maxlength="1000"
                placeholder="请输入以 http:// 或 https:// 开头的转载链接"
              >
                <template #prefix><el-icon><Link /></el-icon></template>
              </el-input>
              <p :class="{ 'is-error': reprintForm.reprintUrl.trim() && !isValidReprintUrl }">
                {{ reprintForm.reprintUrl.trim() && !isValidReprintUrl ? "链接格式不正确，请输入完整有效地址" : "请填写可公开访问的完整文章链接" }}
              </p>
            </section>

            <section class="provider-media-submission-form-field is-remark-field">
              <div class="provider-media-submission-form-title">
                <span>投稿备注</span>
                <small>选填</small>
              </div>
              <el-input
                v-model="remark"
                maxlength="1000"
                show-word-limit
                placeholder="可填写转载说明、发布要求或其他备注"
              />
            </section>
          </div>
        </main>
      </section>
    </div>

    <template #footer>
      <div class="provider-media-submission-dialog-footer">
        <div class="provider-media-submission-power-summary">
          <span>预计消耗</span>
          <strong>{{ submissionPower === null ? "-" : `${formatPowerAmount(submissionPower)} 算力` }}</strong>
          <small>账户可用 {{ accountBalanceLoaded ? `${formatPowerAmount(accountBalance)} 算力` : accountBalanceLoading ? "算力加载中" : "暂无法获取算力" }}</small>
        </div>
        <div class="provider-media-submission-dialog-actions">
          <el-button @click="emit('update:modelValue', false)">取消</el-button>
          <el-tooltip :disabled="!submissionDisabledReason" :content="submissionDisabledReason" placement="top">
            <span>
              <el-button
                type="primary"
                :loading="submissionLoading"
                :disabled="Boolean(submissionDisabledReason)"
                @click="handleConfirmSubmission"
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
import { Back, Check, Close, Collection, Document, EditPen, Link, Search, WarningFilled } from "@element-plus/icons-vue";
import { ElMessageBox } from "element-plus";
import { MdPreview } from "md-editor-v3";
import { computed, h, reactive, ref, watch, type PropType } from "vue";
import { getArticleDetail, queryArticleList } from "@/api/biz/article";
import { queryArticleClassOptions } from "@/api/biz/articleClass";
import { queryCemaMarketingSubmissionAccount, submitCemaMarketingMedia, type CemaMarketingMediaSubmissionPayload } from "@/api/biz/providerMediaResources";
import { queryKeywordOptions } from "@/api/biz/keyword";
import { createTopic, queryTopicOptions } from "@/api/biz/topic";
import { showLoading, showToastFail, showToastOk } from "@/components/f-toast";
import MdEditor from "@/components/MdEditor/index.vue";
import bus from "@/utils/bus";

const props = defineProps({
  modelValue: Boolean,
  mediaRow: { type: Object as PropType<Record<string, any> | null>, default: null },
  mediaTypeLabel: { type: String, default: "" },
});

const emit = defineEmits(["update:modelValue", "close"]);

type SubmissionMode = "article" | "reprint";

const submissionMode = ref<SubmissionMode>("article");
const remark = ref("");
const reprintForm = reactive({
  keywordId: undefined as number | string | undefined,
  topicId: undefined as number | string | undefined,
  reprintUrl: "",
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

const articleClassOptions = ref<any[]>([]);
const articleClassLoading = ref(false);
const articleList = ref<any[]>([]);
const articleListTotal = ref(0);
const articleListLoading = ref(false);
const articleListError = ref(false);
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
const keywordOptionsLoading = ref(false);
const topicList = ref<any[]>([]);
const topicListTotal = ref(0);
const topicListLoading = ref(false);
const topicListError = ref(false);
const selectedTopicData = ref<any>(null);
const topicCreating = ref(false);

const accountBalance = ref(0);
const accountBalanceLoading = ref(false);
const accountBalanceLoaded = ref(false);
const submissionLoading = ref(false);

let articleListRequestId = 0;
let articleDetailRequestId = 0;
let keywordOptionsRequestId = 0;
let topicListRequestId = 0;
let accountBalanceRequestId = 0;

const mediaPriceItems = computed(() => {
  const row = props.mediaRow;
  if (!row) return [];

  switch (props.mediaTypeLabel) {
    case "公众号":
      return [
        { label: "头条价格", value: getValue(row, ["price0", "price_0"]) },
        { label: "次条价格", value: getValue(row, ["price02", "price0_2", "price_0_2"]) },
      ];
    case "微博":
      return [
        { label: "直发价格", value: getValue(row, ["price0", "price_0"]) },
        { label: "转发价格", value: getValue(row, ["price02", "price0_2", "price_0_2"]) },
        { label: "任务价格", value: getValue(row, ["price03", "price0_3", "price_0_3"]) },
      ];
    default:
      return [{ label: "投稿报价", value: getValue(row, ["price0", "price_0", "price", "quote", "quotation"]) }];
  }
});

const selectedKeyword = computed(() =>
  keywordOptions.value.find((item) => isSameId(item.id, reprintForm.keywordId)),
);
const selectedTopic = computed(() =>
  topicList.value.find((item) => isSameId(item.id, reprintForm.topicId)) ||
  (isSameId(selectedTopicData.value?.id, reprintForm.topicId) ? selectedTopicData.value : null),
);
const isValidReprintUrl = computed(() => {
  const value = reprintForm.reprintUrl.trim();
  if (!value) return false;
  try {
    const url = new URL(value);
    return url.protocol === "http:" || url.protocol === "https:";
  } catch {
    return false;
  }
});
const submissionPrice = computed(() => mediaPriceItems.value[0]?.value);
const submissionPower = computed<number | null>(() => {
  const price = Number(submissionPrice.value);
  return hasValue(submissionPrice.value) && Number.isFinite(price) && price > 0 ? price * 100 : null;
});
const submissionDisabledReason = computed(() => {
  if (submissionLoading.value) return "投稿正在提交中";
  if (topicCreating.value) return "选题正在新增中";
  if (!hasValue(getMediaSubmissionId(props.mediaRow))) return "投稿媒体信息不完整";
  if (submissionMode.value === "article" && !selectedArticle.value) return "请先选择一篇文章";
  if (submissionMode.value === "reprint") {
    if (!reprintForm.keywordId) return "请先选择所属关键词";
    if (!reprintForm.topicId) return "请先选择投稿选题";
    if (!reprintForm.reprintUrl.trim()) return "请填写转载链接";
    if (!isValidReprintUrl.value) return "请输入有效的转载链接";
  }
  if (submissionPower.value === null) return "当前媒体暂无可用报价";
  if (accountBalanceLoading.value) return "正在获取媒体资源账户可用算力";
  if (!accountBalanceLoaded.value) return "无法获取媒体资源账户算力，请重新打开投稿窗口后重试";
  if (accountBalance.value < submissionPower.value) return "媒体资源账户可用算力不足，暂无法投稿。请联系平台管理员充值。";
  return "";
});

watch(
  [() => props.modelValue, () => props.mediaRow],
  ([visible, mediaRow], [previousVisible, previousMediaRow]) => {
    if (visible && mediaRow && (!previousVisible || mediaRow !== previousMediaRow)) resetSubmissionData();
  },
  { immediate: true },
);

function hasValue(value: any) {
  return value !== undefined && value !== null && String(value).trim() !== "";
}

function isSameId(left: any, right: any) {
  return hasValue(left) && hasValue(right) && String(left) === String(right);
}

function getValue(row: any, keys: string[]) {
  return keys.map((key) => row?.[key]).find((value) => hasValue(value));
}

function getMediaSubmissionId(row: any) {
  return getValue(row, ["provider_media_id", "providerMediaId", "media_id"]);
}

function getMediaName(row: any) {
  return String(getValue(row, ["name", "account_name", "accountName", "media_name", "mediaName", "nickname"]) || "未命名媒体").trim();
}

function getMediaLogo(row: any) {
  return getValue(row, ["logo_url", "logoUrl"]);
}

function getMediaReleaseRate(row: any) {
  return getValue(row, ["release_rate", "releaseRate"]);
}

function formatMediaReleaseRate(row: any) {
  const minutes = Number(getMediaReleaseRate(row));
  if (!Number.isFinite(minutes) || minutes < 0) return "-";
  if (minutes < 60) return `${minutes} 分钟`;
  const hours = Math.floor(minutes / 60);
  const remainingMinutes = minutes % 60;
  if (hours < 24) return remainingMinutes ? `${hours} 小时 ${remainingMinutes} 分` : `${hours} 小时`;
  const days = Math.floor(hours / 24);
  const remainingHours = hours % 24;
  return remainingHours ? `${days} 天 ${remainingHours} 小时` : `${days} 天`;
}

function getMediaInitial(name: string) {
  return name ? name.slice(0, 1).toUpperCase() : "媒";
}

function getMediaThemeClass(mediaTypeLabel: string) {
  const themeMap: Record<string, string> = {
    网媒: "is-news",
    自媒体: "is-self",
    公众号: "is-wechat",
    微博: "is-weibo",
  };
  return themeMap[mediaTypeLabel] || "is-news";
}

function formatPrice(value: any) {
  const price = Number(value);
  return hasValue(value) && Number.isFinite(price)
    ? new Intl.NumberFormat("zh-CN", { maximumFractionDigits: 2 }).format(price)
    : "-";
}

function formatPower(value: any) {
  const price = Number(value);
  return hasValue(value) && Number.isFinite(price)
    ? new Intl.NumberFormat("zh-CN", { maximumFractionDigits: 2 }).format(price * 100)
    : "-";
}

function formatPowerAmount(value: any) {
  const power = Number(value);
  return Number.isFinite(power)
    ? new Intl.NumberFormat("zh-CN", { maximumFractionDigits: 2 }).format(power)
    : "-";
}

function formatDate(value: any) {
  return hasValue(value) ? String(value).slice(0, 10) : "";
}

function formatArticleSource(source: any) {
  return Number(source) === 1 ? "手动创作" : "AI创作";
}

function getArticleMeta(article: any) {
  return [article?.keyword_text, article?.created_at ? formatDate(article.created_at) : ""]
    .filter((item) => hasValue(item))
    .join(" · ") || "暂无文章信息";
}

function getTopicLabel(topic: any) {
  return String(getValue(topic, ["label", "content", "name"]) || "").trim();
}

async function loadKeywordOptions() {
  const requestId = ++keywordOptionsRequestId;
  keywordOptionsLoading.value = true;
  try {
    const { data: response } = await queryKeywordOptions();
    if (requestId !== keywordOptionsRequestId) return;
    const result = response?.result;
    const rows = Array.isArray(result) ? result : result?.rows || [];
    keywordOptions.value = rows.map((item: any) => ({
      ...item,
      label: String(getValue(item, ["label", "main_keyword", "mainKeyword", "name"]) || "未命名关键词"),
    }));
  } catch {
    if (requestId === keywordOptionsRequestId) keywordOptions.value = [];
  } finally {
    if (requestId === keywordOptionsRequestId) keywordOptionsLoading.value = false;
  }
}

async function loadTopicList() {
  if (!reprintForm.keywordId) {
    topicList.value = [];
    topicListTotal.value = 0;
    topicListError.value = false;
    return;
  }

  const requestId = ++topicListRequestId;
  topicListLoading.value = true;
  topicListError.value = false;
  try {
    const params: any = {
      page: topicQuery.page,
      page_size: topicQuery.pageSize,
      keyword_id: reprintForm.keywordId,
    };
    if (topicQuery.keyword.trim()) params.keyword = topicQuery.keyword.trim();
    const { data: response } = await queryTopicOptions(params);
    if (requestId !== topicListRequestId) return;
    const result = response?.result || {};
    topicList.value = Array.isArray(result.rows) ? result.rows : [];
    topicListTotal.value = Number(result.total) || 0;
  } catch {
    if (requestId !== topicListRequestId) return;
    topicList.value = [];
    topicListTotal.value = 0;
    topicListError.value = true;
  } finally {
    if (requestId === topicListRequestId) topicListLoading.value = false;
  }
}

function handleKeywordChange() {
  topicQuery.page = 1;
  topicQuery.keyword = "";
  reprintForm.topicId = undefined;
  selectedTopicData.value = null;
  topicList.value = [];
  topicListTotal.value = 0;
  topicListRequestId += 1;
  loadTopicList();
}

function handleTopicSearch() {
  topicQuery.page = 1;
  reprintForm.topicId = undefined;
  selectedTopicData.value = null;
  loadTopicList();
}

function handleTopicPageChange() {
  loadTopicList();
}

function handleTopicPageSizeChange() {
  topicQuery.page = 1;
  loadTopicList();
}

function handleSelectTopic(topic: any) {
  if (!hasValue(topic?.id)) return;
  reprintForm.topicId = topic.id;
  selectedTopicData.value = topic;
}

async function handleQuickCreateTopic() {
  if (!reprintForm.keywordId || topicCreating.value) return;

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
      keyword_id: reprintForm.keywordId,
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
    if (!hasValue(topicId)) {
      await loadTopicList();
      const matchedTopics = topicList.value.filter((item) => getTopicLabel(item) === content);
      if (matchedTopics.length === 1) topicId = matchedTopics[0].id;
    } else {
      loadTopicList();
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
    reprintForm.topicId = topicId;
    selectedTopicData.value = createdTopic;
    showToastOk("选题已新增并选中");
  } catch (error: any) {
    showToastFail(error?.err_msg || "新增选题失败");
  } finally {
    topicCreating.value = false;
  }
}

async function loadAccountBalance() {
  const requestId = ++accountBalanceRequestId;
  accountBalanceLoading.value = true;
  accountBalanceLoaded.value = false;
  try {
    const { data: response } = await queryCemaMarketingSubmissionAccount();
    if (requestId !== accountBalanceRequestId) return;
    accountBalance.value = Number(response?.result?.balance) || 0;
    accountBalanceLoaded.value = response?.result?.balance !== undefined;
  } catch {
    if (requestId !== accountBalanceRequestId) return;
    accountBalance.value = 0;
    accountBalanceLoaded.value = false;
  } finally {
    if (requestId === accountBalanceRequestId) accountBalanceLoading.value = false;
  }
}

async function handleConfirmSubmission() {
  if (submissionDisabledReason.value) {
    showToastFail(submissionDisabledReason.value);
    return;
  }

  const mediaId = getMediaSubmissionId(props.mediaRow);
  const trimmedRemark = remark.value.trim();
  let payload: CemaMarketingMediaSubmissionPayload;
  const confirmationRows: Array<[string, string]> = [
    ["投稿媒体", getMediaName(props.mediaRow)],
    ["投稿方式", submissionMode.value === "article" ? "选择文章" : "转载投稿"],
  ];

  if (submissionMode.value === "article") {
    payload = {
      media_id: mediaId,
      article_id: selectedArticle.value.id,
      ...(hasArticleContentOverride.value ? { content: editableArticleContent.value } : {}),
      ...(trimmedRemark ? { remark: trimmedRemark } : {}),
    };
    confirmationRows.push(["投稿文章", selectedArticle.value.title || "未命名文章"]);
  } else {
    payload = {
      media_id: mediaId,
      topic_id: reprintForm.topicId!,
      reprint_url: reprintForm.reprintUrl.trim(),
      ...(trimmedRemark ? { remark: trimmedRemark } : {}),
    };
    confirmationRows.push(
      ["所属关键词", selectedKeyword.value?.label || "-"],
      ["投稿选题", getTopicLabel(selectedTopic.value) || `选题 #${reprintForm.topicId}`],
      ["转载链接", reprintForm.reprintUrl.trim()],
    );
  }

  if (trimmedRemark) confirmationRows.push(["备注", trimmedRemark]);
  confirmationRows.push(["预计消耗", `${formatPowerAmount(submissionPower.value)} 算力`]);

  try {
    await ElMessageBox.confirm(
      h(
        "div",
        { class: "provider-media-submission-confirm" },
        confirmationRows.map(([label, value]) =>
          h("div", { class: "provider-media-submission-confirm-row" }, [
            h("span", label),
            h("strong", { title: value }, value),
          ]),
        ),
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

  submissionLoading.value = true;
  showLoading("投稿提交中...");
  try {
    await submitCemaMarketingMedia(payload, submissionPower.value, { category: 1, mediaName: getMediaName(props.mediaRow) });
    bus.emit("refresh-account-balance");
    bus.emit("refresh-submission-orders");
    showToastOk("投稿已提交，请在投稿订单中查看进度");
    emit("update:modelValue", false);
  } catch (error: any) {
    showToastFail(error?.err_msg || "投稿失败");
  } finally {
    submissionLoading.value = false;
  }
}

function resetSubmissionData() {
  submissionMode.value = "article";
  remark.value = "";
  reprintForm.keywordId = undefined;
  reprintForm.topicId = undefined;
  reprintForm.reprintUrl = "";
  topicQuery.page = 1;
  topicQuery.pageSize = 10;
  topicQuery.keyword = "";
  topicList.value = [];
  topicListTotal.value = 0;
  topicListError.value = false;
  selectedTopicData.value = null;
  topicCreating.value = false;
  topicListRequestId += 1;

  articleQuery.page = 1;
  articleQuery.title = "";
  articleQuery.articleClassId = undefined;
  articleList.value = [];
  articleListTotal.value = 0;
  articleListError.value = false;
  clearSelectedArticle();

  loadAccountBalance();
  loadKeywordOptions();
  loadArticleClassOptions();
  loadArticleList();
}

function clearSelectedArticle() {
  articleDetailRequestId += 1;
  selectedArticle.value = null;
  articleDetail.value = {};
  originalArticleContent.value = "";
  editableArticleContent.value = "";
  isEditingArticleContent.value = false;
  articleDetailLoading.value = false;
  articleDetailError.value = false;
}

async function loadArticleClassOptions() {
  articleClassLoading.value = true;
  try {
    const { data: response } = await queryArticleClassOptions();
    articleClassOptions.value = Array.isArray(response?.result) ? response.result : [];
  } catch {
    articleClassOptions.value = [];
  } finally {
    articleClassLoading.value = false;
  }
}

async function loadArticleList() {
  const requestId = ++articleListRequestId;
  articleListLoading.value = true;
  articleListError.value = false;
  try {
    const params: any = { page: articleQuery.page, page_size: articleQuery.pageSize };
    if (articleQuery.title.trim()) params.title = articleQuery.title.trim();
    if (hasValue(articleQuery.articleClassId)) params.article_class_id = articleQuery.articleClassId;
    const { data: response } = await queryArticleList(params);
    if (requestId !== articleListRequestId) return;
    const result = response?.result || {};
    articleList.value = Array.isArray(result.rows) ? result.rows : [];
    articleListTotal.value = Number(result.total) || 0;
  } catch {
    if (requestId !== articleListRequestId) return;
    articleList.value = [];
    articleListTotal.value = 0;
    articleListError.value = true;
  } finally {
    if (requestId === articleListRequestId) articleListLoading.value = false;
  }
}

function handleArticleSearch() {
  articleQuery.page = 1;
  clearSelectedArticle();
  loadArticleList();
}

function handleArticlePageChange() {
  clearSelectedArticle();
  loadArticleList();
}

async function handleSelectArticle(article: any) {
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
    const { data: response } = await getArticleDetail(article.id);
    if (requestId !== articleDetailRequestId || !isSameId(selectedArticle.value?.id, article.id)) return;
    articleDetail.value = { ...article, ...(response?.result || {}) };
    originalArticleContent.value = String(articleDetail.value.content ?? "");
    editableArticleContent.value = originalArticleContent.value;
    isEditingArticleContent.value = false;
  } catch {
    if (requestId !== articleDetailRequestId || !isSameId(selectedArticle.value?.id, article.id)) return;
    articleDetailError.value = true;
  } finally {
    if (requestId === articleDetailRequestId && isSameId(selectedArticle.value?.id, article.id)) {
      articleDetailLoading.value = false;
    }
  }
}
</script>

<style lang="scss">
.provider-media-submission-dialog {
  --submission-accent: #f0820a;
  --submission-accent-soft: #fff7e8;
  --submission-accent-border: #f7bd7b;

  display: flex;
  width: min(1320px, calc(100vw - 32px)) !important;
  height: min(840px, calc(100vh - 40px));
  max-width: calc(100vw - 32px);
  max-height: calc(100vh - 40px);
  margin: 0;
  flex-direction: column;
  overflow: hidden;
  border-radius: 14px;
  background: var(--el-bg-color);
  box-shadow: 0 18px 54px rgb(0 0 0 / 18%);

  .el-dialog__header {
    flex-shrink: 0;
    margin: 0;
    padding: 0;
    border-bottom: 1px solid var(--el-border-color-lighter);
  }

  .el-dialog__body {
    display: flex;
    min-height: 0;
    flex: 1;
    padding: 0;
    overflow: hidden;
  }

  .el-dialog__footer {
    flex-shrink: 0;
    padding: 0;
    border-top: 1px solid var(--el-border-color-lighter);
  }

  .provider-media-submission-dialog-header {
    display: flex;
    min-height: 62px;
    align-items: center;
    justify-content: space-between;
    padding: 0 22px;

    > div {
      min-width: 0;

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

  .provider-media-submission-shell {
    display: flex;
    width: 100%;
    min-width: 0;
    min-height: 0;
    flex: 1;
    flex-direction: column;
    background: #f6f8fb;
  }

  .provider-media-submission-media-bar {
    --media-accent: var(--submission-accent);
    --media-soft: var(--submission-accent-soft);

    display: flex;
    min-width: 0;
    flex-shrink: 0;
    align-items: center;
    justify-content: space-between;
    gap: 24px;
    padding: 14px 22px;
    background: var(--el-bg-color);

    &.is-self {
      --media-accent: #4cad2e;
      --media-soft: #eef9ec;
    }

    &.is-wechat {
      --media-accent: #2789b8;
      --media-soft: #eef8fd;
    }

    &.is-weibo {
      --media-accent: #df4848;
      --media-soft: #fff1f1;
    }

    .provider-media-submission-media-main {
      display: flex;
      min-width: 0;
      flex: 1;
      align-items: center;
      gap: 12px;

      .provider-media-submission-media-logo {
        display: flex;
        width: 46px;
        height: 46px;
        flex: 0 0 46px;
        align-items: center;
        justify-content: center;
        overflow: hidden;
        border-radius: 12px;
        background: var(--media-soft);
        color: var(--media-accent);
        font-size: 18px;
        font-weight: 700;

        img {
          width: 100%;
          height: 100%;
          object-fit: cover;
        }
      }

      .provider-media-submission-media-info {
        display: flex;
        min-width: 0;
        flex-direction: column;
        gap: 5px;

        > div {
          display: flex;
          min-width: 0;
          align-items: center;
          gap: 8px;

          .provider-media-submission-media-type {
            flex-shrink: 0;
            padding: 2px 7px;
            border-radius: 5px;
            background: var(--media-soft);
            color: var(--media-accent);
            font-size: 11px;
            line-height: 17px;
          }

          > strong {
            overflow: hidden;
            color: var(--el-text-color-primary);
            font-size: 15px;
            line-height: 22px;
            text-overflow: ellipsis;
            white-space: nowrap;
          }
        }

        .provider-media-submission-release-rate {
          color: var(--el-color-success);
          font-size: 11px;
          line-height: 18px;

          svg {
            width: 14px;
            height: 14px;
            flex: 0 0 14px;
          }

          strong {
            color: inherit;
            font-size: 11px;
            font-weight: 600;
          }
        }
      }
    }

    .provider-media-submission-price-list {
      display: flex;
      flex-shrink: 0;
      align-items: center;
      gap: 10px;

      .provider-media-submission-price-item {
        display: grid;
        min-width: 178px;
        grid-template-columns: 1fr auto;
        gap: 1px 12px;
        align-items: center;
        padding: 8px 12px;
        border-radius: 9px;
        background: var(--media-soft);

        > span {
          grid-row: 1 / 3;
          align-self: center;
          color: var(--media-accent);
          font-size: 11px;
          opacity: 0.8;
        }

        strong {
          color: var(--media-accent);
          font-size: 16px;
          line-height: 20px;
          text-align: right;

          em {
            margin-left: 2px;
            font-size: 10px;
            font-style: normal;
          }
        }

        small {
          color: var(--media-accent);
          font-size: 10px;
          line-height: 15px;
          opacity: 0.78;
          text-align: right;
        }
      }
    }
  }

  .provider-media-submission-mode-control {
    display: flex;
    min-width: 0;
    flex-shrink: 0;
    flex-direction: column;
    gap: 4px;
    padding: 7px 9px 8px;
    border-radius: 9px;
    background: var(--el-fill-color-light);

    > span {
      color: var(--el-text-color-secondary);
      font-size: 10px;
      line-height: 14px;
    }

    .provider-media-submission-mode-switch {
      --el-radio-button-checked-bg-color: var(--submission-accent);
      --el-radio-button-checked-border-color: var(--submission-accent);
      --el-radio-button-checked-text-color: #fff;
      --el-radio-button-checked-box-shadow: -1px 0 0 0 var(--submission-accent);

      display: flex;
      flex-shrink: 0;

      .el-radio-button {
        flex: 1;
      }

      .el-radio-button__inner {
        --el-button-bg-color: #fff;
        --el-button-border-color: var(--submission-accent-border);
        --el-button-hover-text-color: var(--submission-accent);
        --el-button-text-color: var(--submission-accent);

        display: inline-flex;
        min-width: 74px;
        align-items: center;
        justify-content: center;
        gap: 4px;
        padding-right: 8px;
        padding-left: 8px;
        font-size: 11px;

        &:hover {
          color: var(--submission-accent);
        }
      }
    }
  }

  .provider-media-submission-workspace {
    display: grid;
    min-width: 0;
    min-height: 0;
    flex: 1;
    grid-template-columns: 420px minmax(0, 1fr);
    gap: 12px;
    padding: 12px;

    &.is-reprint {
      grid-template-columns: minmax(0, 1.15fr) minmax(380px, 0.85fr);
    }

    .provider-media-submission-browser,
    .provider-media-submission-detail {
      display: flex;
      min-width: 0;
      min-height: 0;
      flex-direction: column;
      overflow: hidden;
      border-radius: 10px;
      background: var(--el-bg-color);
      box-shadow: 0 1px 3px rgb(31 41 55 / 6%);
    }

    .provider-media-submission-panel-head {
      display: flex;
      min-height: 48px;
      flex-shrink: 0;
      align-items: center;
      justify-content: space-between;
      padding: 0 16px;
      border-bottom: 1px solid var(--el-border-color-lighter);

      > div {
        display: flex;
        min-width: 0;
        align-items: baseline;
        gap: 8px;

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
    }

    .provider-media-submission-browser-filters {
      display: grid;
      flex-shrink: 0;
      gap: 8px;
      padding: 12px 14px;
      background: var(--el-fill-color-extra-light);

      &.is-article {
        grid-template-columns: minmax(0, 1fr) 126px;
      }

      &.is-topic {
        grid-template-columns: minmax(210px, 0.85fr) minmax(0, 1fr) auto;

        .el-button {
          min-width: 84px;
        }
      }

      .el-input,
      .el-select {
        width: 100%;
      }
    }

    .provider-media-submission-resource-list {
      min-height: 0;
      flex: 1;
      overflow: auto;
      padding: 8px;
      scrollbar-width: none;

      &::-webkit-scrollbar {
        display: none;
      }

      > .el-empty,
      .provider-media-submission-guide {
        height: 100%;
        min-height: 220px;
      }

      .provider-media-submission-guide {
        display: flex;
        align-items: center;
        justify-content: center;
        flex-direction: column;
        gap: 8px;
        padding: 24px;
        color: var(--el-text-color-secondary);
        text-align: center;

        > .el-icon {
          color: var(--submission-accent);
          font-size: 34px;
        }

        strong {
          color: var(--el-text-color-primary);
          font-size: 14px;
        }

        span {
          max-width: 250px;
          font-size: 12px;
          line-height: 19px;
        }
      }

      &.is-topic-list {
        padding: 5px 7px;

        .provider-media-submission-resource-card + .provider-media-submission-resource-card {
          margin-top: 1px;
        }

        .provider-media-submission-resource-card.is-topic-card {
          padding: 8px 9px;

          .provider-media-submission-resource-content {
            gap: 3px;

            > strong {
              font-size: 12px;
              line-height: 18px;
            }

            .provider-media-submission-resource-meta {
              line-height: 15px;
            }
          }
        }
      }

      .provider-media-submission-resource-card {
        display: flex;
        width: 100%;
        min-width: 0;
        align-items: flex-start;
        gap: 10px;
        padding: 8px 10px;
        border: 1px solid transparent;
        border-radius: 8px;
        background: transparent;
        color: inherit;
        cursor: pointer;
        text-align: left;
        transition: background-color 0.18s ease, border-color 0.18s ease;

        & + .provider-media-submission-resource-card {
          margin-top: 1px;
        }

        &:hover {
          background: var(--el-fill-color-light);
        }

        &:focus-visible {
          outline: 2px solid var(--el-color-primary-light-5);
          outline-offset: 1px;
        }

        &.is-selected {
          border-color: #f7bd7b;
          background: var(--submission-accent-soft);

          .provider-media-submission-select-indicator {
            border-color: var(--submission-accent);
            background: var(--submission-accent);
            box-shadow: 0 0 0 3px rgb(235 139 47 / 14%);
            color: #fff;

            .el-icon {
              opacity: 1;
              transform: scale(1);
            }
          }

          .provider-media-submission-resource-content > strong {
            color: #b85f00;
          }
        }

        .provider-media-submission-select-indicator {
          display: flex;
          width: 18px;
          height: 18px;
          flex: 0 0 18px;
          align-items: center;
          justify-content: center;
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
          min-width: 0;
          flex: 1;
          flex-direction: column;
          gap: 3px;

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
                background: var(--submission-accent-soft);
                color: var(--submission-accent);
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

        &.is-topic-card {
          padding-top: 13px;
          padding-bottom: 13px;
        }
      }
    }

    .provider-media-submission-pagination {
      display: flex;
      min-height: 48px;
      flex-shrink: 0;
      align-items: center;
      justify-content: center;
      padding: 0 10px;
      border-top: 1px solid var(--el-border-color-lighter);

      &.is-topic-pagination {
        justify-content: space-between;
        gap: 8px;

        > span {
          flex-shrink: 0;
          color: var(--el-text-color-secondary);
          font-size: 10px;
        }
      }
    }

    .provider-media-submission-detail-body {
      display: flex;
      min-height: 0;
      flex: 1;
      overflow: hidden;

      > .el-empty,
      .provider-media-submission-loading {
        display: flex;
        width: 100%;
        min-height: 0;
        align-items: center;
        justify-content: center;
      }

      .provider-media-submission-article-preview {
        width: 100%;
        min-width: 0;
        overflow: auto;
        padding: 24px 28px;

        article {
          max-width: 760px;
          margin: 0 auto;

          h1 {
            margin: 0;
            color: var(--el-text-color-primary);
            font-size: 24px;
            line-height: 36px;
          }

          .provider-media-submission-article-meta {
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

          .md-editor-preview-wrapper {
            padding: 0;
          }
        }
      }
    }

    .provider-media-submission-remark {
      display: grid;
      flex-shrink: 0;
      grid-template-columns: 180px minmax(0, 1fr);
      gap: 12px;
      align-items: center;
      padding: 8px 16px;
      border-top: 1px solid var(--el-border-color-lighter);
      background: var(--el-fill-color-extra-light);

      > div {
        display: flex;
        flex-direction: column;
        gap: 1px;

        strong {
          color: var(--el-text-color-primary);
          font-size: 13px;
          line-height: 18px;
        }

        span {
          color: var(--el-text-color-secondary);
          font-size: 10px;
          line-height: 15px;
        }
      }
    }

    .provider-media-submission-reprint-form {
      min-height: 0;
      flex: 1;
      overflow: auto;
      padding: 24px;

      .provider-media-submission-reprint-tip {
        display: flex;
        align-items: flex-start;
        gap: 9px;
        padding: 10px 12px;
        border-radius: 8px;
        background: var(--submission-accent-soft);
        color: var(--submission-accent);

        > .el-icon {
          flex: 0 0 auto;
          margin-top: 2px;
          font-size: 15px;
        }

        > div {
          min-width: 0;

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
      }

      > section {
        & + section {
          margin-top: 20px;
        }
      }

      .provider-media-submission-reprint-tip + section {
        margin-top: 20px;
      }

      .provider-media-submission-form-title {
        display: flex;
        align-items: center;
        gap: 6px;
        margin-bottom: 10px;

        span {
          color: var(--el-text-color-primary);
          font-size: 14px;
          font-weight: 600;
          line-height: 20px;
        }

        small {
          padding: 1px 5px;
          border-radius: 4px;
          background: var(--submission-accent-soft);
          color: var(--submission-accent);
          font-size: 10px;
          line-height: 15px;
        }
      }

      .provider-media-submission-selected-topic-card,
      .provider-media-submission-selected-topic-empty {
        display: flex;
        min-height: 78px;
        align-items: center;
        gap: 10px;
        padding: 12px;
        border-radius: 8px;
      }

      .provider-media-submission-selected-topic-card {
        border: 1px solid #f7bd7b;
        background: var(--el-bg-color);

        .provider-media-submission-topic-icon {
          display: flex;
          width: 36px;
          height: 36px;
          flex: 0 0 36px;
          align-items: center;
          justify-content: center;
          border-radius: 8px;
          background: var(--el-fill-color-light);
          color: var(--submission-accent);
          font-size: 17px;
        }

        > div {
          display: flex;
          min-width: 0;
          flex-direction: column;
          gap: 2px;

          small,
          span {
            color: var(--el-text-color-secondary);
            font-size: 11px;
            line-height: 16px;
          }

          strong {
            color: var(--submission-accent);
            font-size: 14px;
            line-height: 20px;
            overflow-wrap: anywhere;
          }
        }
      }

      .provider-media-submission-selected-topic-empty {
        border: 1px dashed #f7bd7b;
        background: var(--el-bg-color);
        color: var(--el-text-color-secondary);

        > .el-icon {
          flex: 0 0 auto;
          color: var(--submission-accent);
          font-size: 25px;
        }

        > div {
          display: flex;
          flex-direction: column;
          gap: 4px;

          strong {
            color: var(--el-text-color-primary);
            font-size: 13px;
          }

          span {
            font-size: 11px;
            line-height: 18px;
          }
        }
      }

      .provider-media-submission-form-field {
        > p {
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
  }

  .provider-media-submission-dialog-footer {
    display: flex;
    min-height: 60px;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    padding: 0 22px;

    .provider-media-submission-power-summary {
      display: flex;
      min-width: 0;
      align-items: baseline;
      gap: 8px;

      > span,
      small {
        color: var(--el-text-color-secondary);
        font-size: 11px;
      }

      strong {
        color: var(--submission-accent);
        font-size: 17px;
        line-height: 24px;
      }
    }

    .provider-media-submission-dialog-actions {
      display: flex;
      flex-shrink: 0;
      align-items: center;
      gap: 8px;

      > span {
        display: inline-flex;
      }
    }
  }
}

.provider-media-submission-confirm {
  display: flex;
  flex-direction: column;
  gap: 9px;
  padding-top: 4px;

  .provider-media-submission-confirm-row {
    display: grid;
    min-width: 0;
    grid-template-columns: 72px minmax(0, 1fr);
    gap: 10px;
    align-items: start;

    span {
      color: var(--el-text-color-secondary);
      font-size: 12px;
      line-height: 20px;
    }

    strong {
      max-height: 60px;
      overflow: auto;
      color: var(--el-text-color-primary);
      font-size: 13px;
      font-weight: 500;
      line-height: 20px;
      overflow-wrap: anywhere;
      white-space: pre-wrap;
    }
  }
}

@media screen and (max-width: 1080px) {
  .provider-media-submission-dialog {
    .provider-media-submission-workspace {
      grid-template-columns: 360px minmax(0, 1fr);

      &.is-reprint {
        grid-template-columns: minmax(0, 1.08fr) minmax(360px, 0.92fr);
      }
    }

    .provider-media-submission-media-bar {
      .provider-media-submission-price-list {
        .provider-media-submission-price-item {
          min-width: 158px;
        }
      }
    }
  }
}

@media screen and (max-width: 760px) {
  .provider-media-submission-dialog {
    width: calc(100vw - 24px) !important;
    height: calc(100vh - 28px);
    max-width: calc(100vw - 24px);
    max-height: calc(100vh - 28px);

    .el-dialog__body {
      overflow: auto;
    }

    .provider-media-submission-shell {
      min-height: auto;
      overflow: visible;
    }

    .provider-media-submission-media-bar {
      align-items: stretch;
      flex-direction: column;
      gap: 10px;
    }

    .provider-media-submission-media-bar {
      .provider-media-submission-price-list {
        width: 100%;

        .provider-media-submission-price-item {
          width: 100%;
          min-width: 0;
        }
      }
    }

    .provider-media-submission-mode-control {
      justify-content: space-between;

      .provider-media-submission-mode-switch {
        display: flex;
        flex: 1;

        .el-radio-button {
          flex: 1;

          .el-radio-button__inner {
            width: 100%;
            min-width: 0;
          }
        }
      }
    }

    .provider-media-submission-workspace {
      min-height: auto;
      grid-template-columns: minmax(0, 1fr);

      &.is-reprint {
        grid-template-columns: minmax(0, 1fr);
      }

      .provider-media-submission-browser {
        min-height: 500px;
      }

      .provider-media-submission-detail {
        min-height: 560px;
      }

      .provider-media-submission-browser-filters {
        &.is-article,
        &.is-topic {
          grid-template-columns: minmax(0, 1fr);
        }
      }

      .provider-media-submission-remark {
        grid-template-columns: minmax(0, 1fr);
        gap: 8px;
      }

      .provider-media-submission-reprint-form {
        padding: 18px 16px;
      }
    }

    .provider-media-submission-dialog-footer {
      min-height: 0;
      align-items: stretch;
      flex-direction: column;
      gap: 8px;
      padding: 10px 16px;

      .provider-media-submission-power-summary {
        justify-content: space-between;
      }

      .provider-media-submission-dialog-actions {
        justify-content: flex-end;
      }
    }
  }
}
</style>
