<template>
  <div class="site-content-manager" :class="{ 'tabs-hidden': hideTabs }">
    <el-tabs v-model="activeTab" class="content-tabs">
      <el-tab-pane label="轮播内容" name="carousel">
        <div class="content-layout">
          <ContentGroups
            :project-id="projectId"
            kind="carousel"
            @close-blocked="groupBlocked.carousel = $event"
            :selected-id="selectedGroupId"
            @select="selectedGroupId = $event"
            @options="groups = $event"
          />
          <section class="content-main" v-loading="itemsLoading">
            <div class="section-toolbar"
              ><div
                ><h2>{{ selectedGroupName || "轮播内容" }}</h2
                ><p
                  >保存即更新该分组的公开内容。关闭启用后该项不再展示。</p
                ></div
              ><div class="toolbar-actions"
                ><el-button
                  icon="Picture"
                  :disabled="!selectedGroupId || !!busy"
                  @click="openBatchItems"
                  >批量添加素材</el-button
                ><el-button
                  type="primary"
                  icon="Plus"
                  :disabled="!selectedGroupId || !!busy"
                  @click="editItem()"
                  >添加轮播项</el-button
                ></div
              ></div
            >
            <div v-if="itemsError" class="load-error"
              ><el-alert
                :title="itemsError"
                type="error"
                :closable="false"
                show-icon
              /><el-button :disabled="!!busy || itemsLoading" @click="loadItems"
                >重新加载</el-button
              ></div
            >
            <el-empty
              v-if="!selectedGroupId"
              description="请先创建并选择轮播图组"
            />
            <div v-else-if="items.length">
              <p class="sort-hint">{{
                items.some((item) => mediaPending(item.media_state))
                  ? "素材处理中或待补偿时暂不能排序，请先完成素材处理。"
                  : "按住左侧手柄拖动调整当前页顺序，松开自动保存。"
              }}</p>
              <draggable
                v-model="items"
                item-key="id"
                handle=".carousel-drag-handle"
                :animation="200"
                :disabled="itemSortBlocked"
                class="carousel-list"
                ghost-class="carousel-sort-ghost"
                @start="startItemSort"
                @end="finishItemSort"
              >
                <template #item="{ element: item }">
                  <article class="carousel-card">
                    <button
                      type="button"
                      class="carousel-drag-handle"
                      title="按住拖动排序"
                      aria-label="按住拖动排序"
                      :disabled="itemSortBlocked"
                      ><el-icon><Rank /></el-icon
                    ></button>
                    <video
                      v-if="
                        activeTab === 'carousel' &&
                        item.media_type === 'video' &&
                        item.video_url
                      "
                      :src="item.video_url"
                      :aria-label="item.title || '轮播视频'"
                      controls
                      playsinline
                      preload="metadata"
                    />
                    <img
                      v-else-if="item.media_type !== 'video' && item.image_url"
                      :src="item.image_url"
                      :alt="item.title || '轮播图片'"
                      loading="lazy"
                    /><div v-else class="image-empty"
                      ><el-icon><Picture /></el-icon
                    ></div>
                    <div class="carousel-copy"
                      ><strong>{{ item.title || "未命名轮播项" }}</strong
                      ><p>{{ item.link_url || "无跳转链接" }}</p
                      ><div class="item-meta"
                        ><el-tag
                          size="small"
                          :type="item.enabled ? 'success' : 'info'"
                          >{{ item.enabled ? "已启用" : "已禁用" }}</el-tag
                        ><span>{{
                          item.media_type === "video" ? "视频" : "图片"
                        }}</span
                        ><span>排序 {{ item.sort_order }}</span
                        ><span v-if="mediaPending(item.media_state)">{{
                          mediaLabel(item.media_state)
                        }}</span></div
                      ></div
                    >
                    <div class="item-actions"
                      ><el-button
                        text
                        type="primary"
                        :disabled="!!busy"
                        @click="editItem(item)"
                        >编辑</el-button
                      ><el-button
                        v-if="mediaPending(item.media_state)"
                        text
                        type="warning"
                        :loading="busy === `item-media:${item.id}`"
                        :disabled="!!busy"
                        @click="reconcileMedia('item', Number(item.id))"
                        >补偿素材</el-button
                      ><el-button
                        text
                        type="danger"
                        :disabled="!!busy"
                        @click="removeItem(item)"
                        >删除</el-button
                      ></div
                    >
                  </article>
                </template>
              </draggable>
            </div>
            <el-empty
              v-else-if="!itemsLoading && !itemsError"
              description="该分组暂无轮播项"
            />
            <el-pagination
              v-if="itemsTotal > 20"
              v-model:current-page="itemsPage"
              :disabled="!!busy || itemsLoading"
              :page-size="20"
              :total="itemsTotal"
              layout="prev, pager, next, total"
              @current-change="loadItems"
            />
          </section>
        </div>
      </el-tab-pane>
      <el-tab-pane label="新闻 / 文章" name="article">
        <div class="content-layout">
          <ContentGroups
            :project-id="projectId"
            kind="article"
            @close-blocked="groupBlocked.article = $event"
            :selected-id="filters.category_id"
            @select="selectCategory"
            @options="categories = $event"
          />
          <section class="content-main">
            <div class="section-toolbar"
              ><div
                ><h2>文章管理</h2
                ><p
                  >草稿与发布内容独立。站点需已发布，访客才能访问文章。</p
                ></div
              ><div class="toolbar-actions"
                ><el-button
                  :disabled="!categories.length || !!busy"
                  @click="openArticle(undefined, true)"
                  >从文章管理选择</el-button
                ><el-button
                  type="primary"
                  icon="Plus"
                  :disabled="!categories.length || !!busy"
                  @click="openArticle()"
                  >新建文章</el-button
                ></div
              ></div
            >
            <div class="article-filters">
              <el-input
                v-model="filters.title"
                clearable
                placeholder="搜索文章标题"
                aria-label="搜索文章标题"
                @keyup.enter="searchArticles"
                @clear="searchArticles"
              />
              <el-select
                v-model="filters.status"
                clearable
                placeholder="全部状态"
                aria-label="筛选文章状态"
                @change="searchArticles"
                ><el-option label="草稿" value="draft" /><el-option
                  label="已发布"
                  value="published" /><el-option label="已下架" value="offline"
              /></el-select>
              <el-button icon="Search" @click="searchArticles">查询</el-button>
              <el-button
                icon="Refresh"
                :loading="articlesLoading"
                @click="loadArticles"
                >刷新</el-button
              >
            </div>
            <el-alert
              v-if="articlesError"
              :title="articlesError"
              type="error"
              :closable="false"
              show-icon
            />
            <div class="table-scroll">
              <el-table
                v-loading="articlesLoading"
                class="article-table"
                size="small"
                :data="articles"
                empty-text="暂无文章"
                style="min-width: 620px"
              >
                <el-table-column label="文章标题" min-width="210"
                  ><template #default="{ row }"
                    ><button
                      type="button"
                      class="article-title"
                      :title="row.title"
                      @click="openArticle(row.id)"
                      >{{ row.title }}</button
                    ><p
                      v-if="row.summary"
                      class="article-summary"
                      :title="row.summary"
                      >{{ row.summary }}</p
                    ></template
                  ></el-table-column
                >
                <el-table-column label="状态" width="100"
                  ><template #default="{ row }"
                    ><el-tag
                      size="small"
                      :type="row.status === 'published' ? 'success' : 'info'"
                      >{{ articleStatus[row.status] || row.status }}</el-tag
                    ></template
                  ></el-table-column
                >
                <el-table-column label="素材" width="110"
                  ><template #default="{ row }">{{
                    mediaLabel(row.media_state)
                  }}</template></el-table-column
                >
                <el-table-column
                  label="操作"
                  width="240"
                  align="center"
                  class-name="article-operation-column"
                  ><template #default="{ row }"
                    ><el-button
                      text
                      type="primary"
                      :disabled="!!busy"
                      @click="openArticle(row.id)"
                      >编辑</el-button
                    ><el-button
                      text
                      type="success"
                      :disabled="!!busy || mediaPending(row.media_state)"
                      @click="changePublication(row, true)"
                      >发布</el-button
                    ><el-button
                      v-if="row.status === 'published'"
                      text
                      type="danger"
                      :disabled="!!busy"
                      @click="changePublication(row, false)"
                      >下架</el-button
                    ><el-button
                      v-if="mediaPending(row.media_state)"
                      text
                      type="warning"
                      :disabled="!!busy"
                      @click="reconcileMedia('article', row.id)"
                      >补偿素材</el-button
                    ></template
                  ></el-table-column
                >
              </el-table>
            </div>
            <el-pagination
              v-if="total > 0"
              v-model:current-page="filters.page"
              :page-size="filters.page_size"
              :total="total"
              layout="prev, pager, next, total"
              @current-change="loadArticles"
            />
          </section>
        </div>
      </el-tab-pane>
    </el-tabs>
    <el-dialog
      v-model="itemDialogVisible"
      append-to-body
      :before-close="beforeCloseItem"
      :show-close="!busy && !itemMediaVisible"
      :title="itemForm.id ? '编辑轮播项' : '添加轮播项'"
      width="min(560px, 94vw)"
      :close-on-click-modal="!busy && !itemMediaVisible"
      :close-on-press-escape="!busy && !itemMediaVisible"
    >
      <el-form label-position="top" @submit.prevent="submitItem">
        <el-form-item label="素材类型"
          ><el-radio-group
            :model-value="itemForm.media_type"
            :disabled="!!busy || itemMediaVisible"
            @update:model-value="changeItemMediaType"
            ><el-radio-button value="image">图片</el-radio-button
            ><el-radio-button value="video"
              >视频</el-radio-button
            ></el-radio-group
          ></el-form-item
        >
        <el-form-item label="轮播素材" required>
          <div class="item-image">
            <video
              v-if="
                itemDialogVisible &&
                itemPreview &&
                itemForm.media_type === 'video'
              "
              :key="itemPreview"
              :src="itemPreview"
              controls
              playsinline
              preload="metadata"
              aria-label="轮播视频预览"
            />
            <img
              v-else-if="itemForm.media_type !== 'video' && itemPreview"
              :src="itemPreview"
              alt="轮播图片预览"
            />
            <el-button
              :icon="
                itemForm.media_type === 'video' ? 'VideoCamera' : 'Picture'
              "
              :disabled="!!busy"
              @click="openItemMedia"
              >{{
                itemForm.media_type === "video"
                  ? "选择云空间视频"
                  : "选择云空间图片"
              }}</el-button
            >
          </div>
          <p>{{
            itemForm.media_type === "video"
              ? "支持 MP4、WebM，最大 200MB；实际播放取决于浏览器对视频编码的支持。"
              : "支持 JPEG、PNG、GIF、WebP，最大 20MB。"
          }}</p>
        </el-form-item>
        <el-form-item label="标题"
          ><el-input
            v-model="itemForm.title"
            maxlength="150"
            placeholder="例如：品牌介绍、产品演示（选填）"
        /></el-form-item>
        <el-form-item label="跳转链接"
          ><el-input
            v-model="itemForm.link_url"
            maxlength="1000"
            placeholder="站内路径 /articles/1/ 或 https:// 地址"
        /></el-form-item>
        <div class="item-form-grid"
          ><el-form-item label="排序值"
            ><el-input-number
              v-model="itemForm.sort_order"
              :min="0"
              :max="99999" /></el-form-item
          ><el-form-item label="启用"
            ><el-switch v-model="itemForm.enabled" /></el-form-item
        ></div>
      </el-form>
      <template #footer
        ><el-button :disabled="!!busy" @click="itemDialogVisible = false"
          >取消</el-button
        ><el-button
          type="primary"
          :loading="busy === 'item-save'"
          :disabled="!!busy"
          @click="submitItem"
          >保存</el-button
        ></template
      >
    </el-dialog>
    <CloudMediaPicker
      :key="itemMediaSession"
      v-model="itemMediaVisible"
      :media-type="itemForm.media_type === 'video' ? 'video' : 'image'"
      :selected-keys="itemSelectedKey ? [itemSelectedKey] : []"
      @confirm="confirmItemMedia"
    />
    <el-dialog
      v-model="batchDialogVisible"
      title="批量添加素材"
      width="min(720px, 94vw)"
      align-center
      append-to-body
      :before-close="beforeCloseBatch"
      :show-close="!busy && !batchMediaVisible"
      :close-on-click-modal="!busy && !batchMediaVisible"
      :close-on-press-escape="!busy && !batchMediaVisible"
    >
      <div class="batch-content">
        <div class="batch-heading"
          ><div
            ><strong>{{ batchGroupName }}</strong
            ><p
              >图片、视频可混选，合计最多20项。图片支持
              JPEG、PNG、GIF、WebP，最大20MB；视频支持 MP4、WebM，最大200MB。</p
            ></div
          ><el-button
            v-if="!batchStarted"
            icon="Picture"
            :disabled="!!busy || batchMediaVisible"
            @click="openBatchMedia"
            >{{
              batchItems.length ? "重新选择素材" : "选择云空间素材"
            }}</el-button
          ></div
        >
        <el-alert
          title="素材默认启用，确认添加后立即更新该图组的公开内容。标题和跳转链接可添加后单独编辑。"
          type="info"
          :closable="false"
          show-icon
        />
        <p v-if="!batchStarted"
          >按选择顺序依次创建，默认排序值为0；图组仍按排序值、创建顺序展示。</p
        >
        <div v-if="batchStarted" class="batch-progress" aria-live="polite">
          <span
            >已处理 {{ batchProcessed }} / {{ batchItems.length }} 项 · 成功
            {{ batchSaved }} 项 · 待核对 {{ batchUncertain }} 项 · 未提交
            {{ batchRemaining }} 项</span
          >
          <el-progress
            :percentage="
              batchItems.length
                ? Math.round((batchProcessed / batchItems.length) * 100)
                : 0
            "
            :status="
              batchUncertain
                ? 'warning'
                : batchRemaining === 0 && busy !== 'items-batch-save'
                  ? 'success'
                  : undefined
            "
          />
        </div>
        <el-alert
          v-if="batchUncertain"
          title="异常素材可能已生成轮播记录，请先返回列表核对，必要时补偿素材或编辑；不要直接重复添加。继续添加只处理尚未提交的素材。"
          type="warning"
          :closable="false"
          show-icon
        />
        <div v-if="batchItems.length" class="batch-list">
          <div
            v-for="(item, index) in batchItems"
            :key="item.key"
            class="batch-row"
          >
            <video
              v-if="
                batchDialogVisible && item.mediaType === 'video' && item.url
              "
              :src="item.url"
              :poster="item.coverUrl"
              controls
              playsinline
              preload="metadata"
              :aria-label="`第${index + 1}项轮播视频`"
            /><img
              v-else-if="item.mediaType === 'image' && item.url"
              :src="item.url"
              :alt="`第${index + 1}项轮播图片`"
              loading="lazy"
            /><div v-else class="batch-image-empty"
              ><el-icon><Picture /></el-icon
            ></div>
            <div class="batch-copy"
              ><strong
                >{{ item.mediaType === "video" ? "视频" : "图片" }}
                {{ index + 1 }}</strong
              ><p class="batch-key">{{ item.key }}</p
              ><el-tag
                size="small"
                :type="
                  item.status === 'saved'
                    ? 'success'
                    : item.status === 'failed' || item.status === 'unknown'
                      ? 'warning'
                      : 'info'
                "
                >{{ batchStatusLabels[item.status] }}</el-tag
              ><p v-if="item.error" class="batch-error">{{
                item.error
              }}</p></div
            >
            <el-button
              v-if="!batchStarted"
              text
              type="danger"
              :disabled="!!busy || batchMediaVisible"
              @click="removeBatchItem(index)"
              >移除</el-button
            >
          </div>
        </div>
        <el-empty
          v-else
          description="从云空间选择图片或视频，支持混选后一次添加到当前图组"
          :image-size="72"
        />
      </div>
      <template #footer
        ><el-button
          :disabled="!!busy || batchMediaVisible"
          @click="batchDialogVisible = false"
          >{{ batchStarted ? "返回列表" : "取消" }}</el-button
        ><el-button
          v-if="batchRemaining"
          type="primary"
          :loading="busy === 'items-batch-save'"
          :disabled="!!busy || batchMediaVisible"
          @click="submitBatchItems"
          >{{
            batchStarted
              ? `继续添加剩余 ${batchRemaining} 项`
              : `确认添加 ${batchItems.length} 项`
          }}</el-button
        ></template
      >
    </el-dialog>
    <CloudMediaPicker
      :key="`batch:${batchPickerKey}`"
      v-model="batchMediaVisible"
      media-type="mixed"
      multiple
      :max="20"
      :selected-keys="batchItems.map((item) => item.key)"
      @confirm="confirmBatchMedia"
    />
    <ArticleLibraryPicker
      v-model="articleLibraryVisible"
      :project-id="projectId"
      @confirm="selectLibraryArticle"
    />
    <ArticleEditor
      v-model="articleVisible"
      :project-id="projectId"
      :article-id="editingArticleId"
      :categories="categories"
      :initial-article="initialArticle"
      :default-category-id="filters.category_id"
      @saved="loadArticles"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, reactive, ref, watch } from "vue";
import { ElMessageBox } from "element-plus";
import draggable from "vuedraggable";
import { ResponseErr } from "@/types/response";
import {
  deleteCarouselItem,
  listCarouselItems,
  listSiteArticles,
  publishSiteArticle,
  reconcileArticleMedia,
  reconcileCarouselMedia,
  saveCarouselItem,
  sortCarouselItems,
  unpublishSiteArticle,
  type SiteArticle,
  type SiteCarouselItem,
  type SiteContentOption,
} from "@/api/biz/siteContent";
import CloudMediaPicker, {
  type SelectedMedia,
} from "@/components/CloudMediaPicker/index.vue";
import ContentGroups from "../../content/components/ContentGroups.vue";
import ArticleEditor from "../../content/components/ArticleEditor.vue";
import ArticleLibraryPicker from "../../content/components/ArticleLibraryPicker.vue";
const props = defineProps<{
  projectId: number;
  initialTab?: "carousel" | "article";
  modelValue?: "carousel" | "article";
  hideTabs?: boolean;
}>();
const emit = defineEmits<{
  (event: "close-blocked", blocked: boolean): void;
  (event: "update:modelValue", tab: "carousel" | "article"): void;
}>();
const projectId = computed(() => props.projectId);
const localActiveTab = ref<"carousel" | "article">(
  props.initialTab || "carousel",
);
const activeTab = computed({
  get: () => props.modelValue ?? localActiveTab.value,
  set: (tab: "carousel" | "article") => {
    localActiveTab.value = tab;
    emit("update:modelValue", tab);
  },
});
const groupBlocked = reactive({ carousel: false, article: false });
const groups = ref<SiteContentOption[]>([]);
const categories = ref<SiteContentOption[]>([]);
const selectedGroupId = ref(0);
const selectedGroupName = computed(
  () => groups.value.find((group) => group.id === selectedGroupId.value)?.name,
);
const items = ref<SiteCarouselItem[]>([]);
const itemsPage = ref(1);
const itemsTotal = ref(0);
const itemsLoading = ref(false);
const itemsError = ref("");
const articles = ref<SiteArticle[]>([]);
const articlesLoading = ref(false);
const articlesError = ref("");
const total = ref(0);
const filters = reactive({
  page: 1,
  page_size: 20,
  title: "",
  category_id: 0,
  status: "",
});
const articleStatus: Record<string, string> = {
  draft: "草稿",
  published: "已发布",
  offline: "已下架",
};
const busy = ref("");
const itemSortBlocked = computed(
  () =>
    (!!busy.value && busy.value !== "item-drag") ||
    itemsLoading.value ||
    !!itemsError.value ||
    items.value.length < 2 ||
    items.value.some((item) => mediaPending(item.media_state)),
);
const itemDialogVisible = ref(false);
const itemMediaVisible = ref(false);
const itemPreview = ref("");
const emptyItem = (): SiteCarouselItem => ({
  title: "",
  media_type: "image",
  image_key: "",
  video_key: "",
  link_url: "",
  sort_order: 0,
  enabled: true,
});
const itemForm = reactive<SiteCarouselItem>(emptyItem());
const itemSelectedKey = computed(() =>
  itemForm.media_type === "video" ? itemForm.video_key : itemForm.image_key,
);
const itemMediaSession = ref(0);
const confirmItemMedia = ref<(records: SelectedMedia[]) => void>(() => {});
type BatchStatus = "pending" | "saving" | "saved" | "failed" | "unknown";
type BatchItem = SelectedMedia & {
  mediaType: "image" | "video";
  status: BatchStatus;
  error: string;
};
const batchDialogVisible = ref(false);
const batchMediaVisible = ref(false);
const batchMediaSession = ref(0);
const batchPickerKey = ref(0);
let sortSession = 0;
let itemSortSnapshot:
  | {
      session: number;
      generation: number;
      projectId: number;
      groupId: number;
      page: number;
      rows: SiteCarouselItem[];
    }
  | undefined;
const batchGroupName = ref("");
const batchStarted = ref(false);
const batchItems = ref<BatchItem[]>([]);
const confirmBatchMedia = ref<(records: SelectedMedia[]) => void>(() => {});
const batchStatusLabels: Record<BatchStatus, string> = {
  pending: "未提交",
  saving: "添加中",
  saved: "已添加",
  failed: "保存异常，待核对",
  unknown: "结果未知，待核对",
};
const batchRemaining = computed(
  () => batchItems.value.filter((item) => item.status === "pending").length,
);
const batchSaved = computed(
  () => batchItems.value.filter((item) => item.status === "saved").length,
);
const batchUncertain = computed(
  () =>
    batchItems.value.filter(
      (item) => item.status === "failed" || item.status === "unknown",
    ).length,
);
const batchProcessed = computed(() => batchSaved.value + batchUncertain.value);
let batchSession = 0;
let batchTarget = { projectId: 0, groupId: 0, generation: 0 };
const articleVisible = ref(false);
const articleLibraryVisible = ref(false);
const initialArticle = ref<{ title: string; content: string }>();
const editingArticleId = ref<number>();
let generation = 0;
let itemsRequest = 0;
let articlesRequest = 0;
let itemTargetGroup = 0;

function beforeCloseItem(done: () => void) {
  if (!busy.value && !itemMediaVisible.value) done();
}

function mediaPending(state?: string) {
  return !!state && state !== "ready" && state !== "idle";
}
function mediaLabel(state?: string) {
  return state === "preparing"
    ? "素材处理中"
    : state === "cleanup_pending"
      ? "待补偿"
      : mediaPending(state)
        ? "待处理"
        : "正常";
}

async function loadItems() {
  const request = ++itemsRequest;
  const current = generation;
  const groupId = selectedGroupId.value;
  if (!groupId) {
    items.value = [];
    itemsLoading.value = false;
    return;
  }
  itemsLoading.value = true;
  itemsError.value = "";
  try {
    const { data } = await listCarouselItems(groupId, itemsPage.value);
    if (
      current !== generation ||
      request !== itemsRequest ||
      groupId !== selectedGroupId.value
    )
      return;
    if (data.code !== 0) throw data;
    items.value = data.result?.rows || [];
    itemsTotal.value = Number(data.result?.total) || 0;
  } catch (error: any) {
    if (current === generation && request === itemsRequest)
      itemsError.value = error?.err_msg || "加载轮播失败";
  } finally {
    if (current === generation && request === itemsRequest)
      itemsLoading.value = false;
  }
}

async function loadArticles() {
  const request = ++articlesRequest;
  const current = generation;
  const projectIdValue = projectId.value;
  if (!projectIdValue) return;
  articlesLoading.value = true;
  articlesError.value = "";
  try {
    const { data } = await listSiteArticles(projectIdValue, {
      ...filters,
      category_id: filters.category_id || undefined,
      status: filters.status || undefined,
    });
    if (current !== generation || request !== articlesRequest) return;
    if (data.code !== 0) throw data;
    articles.value = data.result?.rows || [];
    total.value = Number(data.result?.total) || 0;
  } catch (error: any) {
    if (current === generation && request === articlesRequest)
      articlesError.value = error?.err_msg || "加载文章失败";
  } finally {
    if (current === generation && request === articlesRequest)
      articlesLoading.value = false;
  }
}
function searchArticles() {
  filters.page = 1;
  loadArticles();
}
function selectCategory(id: number) {
  filters.category_id = id;
  searchArticles();
}
function openArticle(id?: number, fromLibrary = false) {
  if (busy.value || articleVisible.value || articleLibraryVisible.value) return;
  initialArticle.value = undefined;
  editingArticleId.value = id;
  if (fromLibrary) articleLibraryVisible.value = true;
  else articleVisible.value = true;
}

function selectLibraryArticle(article: { title: string; content: string }) {
  if (!articleLibraryVisible.value || busy.value || !projectId.value) return;
  initialArticle.value = { title: article.title, content: article.content };
  editingArticleId.value = undefined;
  articleLibraryVisible.value = false;
  articleVisible.value = true;
}

function startItemSort() {
  if (busy.value || itemSortBlocked.value) return;
  itemSortSnapshot = {
    session: ++sortSession,
    generation,
    projectId: projectId.value,
    groupId: selectedGroupId.value,
    page: itemsPage.value,
    rows: [...items.value],
  };
  busy.value = "item-drag";
}

async function finishItemSort() {
  const snapshot = itemSortSnapshot;
  if (!snapshot || busy.value !== "item-drag") return;
  const current = () =>
    snapshot.session === sortSession &&
    snapshot.generation === generation &&
    snapshot.projectId === projectId.value &&
    snapshot.groupId === selectedGroupId.value &&
    snapshot.page === itemsPage.value;
  if (!current()) return;
  const beforeIds = snapshot.rows.map((item) => Number(item.id));
  const afterIds = items.value.map((item) => Number(item.id));
  if (beforeIds.every((id, index) => id === afterIds[index])) {
    busy.value = "";
    itemSortSnapshot = undefined;
    return;
  }
  busy.value = "item-sort";
  try {
    const { data } = await sortCarouselItems(
      snapshot.groupId,
      beforeIds,
      afterIds,
    );
    if (!current()) return;
    if (data.code !== 0) throw data;
    showToastSuccess("轮播顺序已保存");
  } catch (error: any) {
    if (!current()) return;
    items.value = snapshot.rows;
    showToastFail(
      error?.err_msg || "排序结果未确认，将重新加载，请核对后再调整",
    );
  } finally {
    if (current()) {
      await loadItems();
      if (current()) {
        busy.value = "";
        itemSortSnapshot = undefined;
      }
    }
  }
}

function resetItemSort() {
  sortSession++;
  itemSortSnapshot = undefined;
  if (busy.value === "item-drag" || busy.value === "item-sort") busy.value = "";
}

function resetBatchItems() {
  batchSession++;
  batchMediaSession.value++;
  batchPickerKey.value++;
  batchDialogVisible.value = false;
  batchMediaVisible.value = false;
  batchItems.value = [];
  batchStarted.value = false;
  if (busy.value === "items-batch-save") busy.value = "";
}

function batchContextCurrent(session: number) {
  return (
    session === batchSession &&
    batchDialogVisible.value &&
    batchTarget.generation === generation &&
    batchTarget.projectId === projectId.value &&
    batchTarget.groupId === selectedGroupId.value
  );
}

function openBatchItems() {
  if (
    busy.value ||
    !selectedGroupId.value ||
    itemDialogVisible.value ||
    batchDialogVisible.value
  )
    return;
  resetBatchItems();
  batchTarget = {
    projectId: projectId.value,
    groupId: selectedGroupId.value,
    generation,
  };
  batchGroupName.value = selectedGroupName.value || "当前轮播图组";
  batchDialogVisible.value = true;
  openBatchMedia();
}

function beforeCloseBatch(done: () => void) {
  if (!busy.value && !batchMediaVisible.value) done();
}

function openBatchMedia() {
  if (busy.value || batchStarted.value || !batchContextCurrent(batchSession))
    return;
  const session = batchSession;
  const mediaSession = ++batchMediaSession.value;
  confirmBatchMedia.value = (records: SelectedMedia[]) => {
    if (
      !batchContextCurrent(session) ||
      !batchMediaVisible.value ||
      mediaSession !== batchMediaSession.value ||
      batchStarted.value
    )
      return;
    if (
      !records.length ||
      records.length > 20 ||
      records.some(
        (item) =>
          !item.key ||
          !item.url ||
          (item.mediaType !== "image" && item.mediaType !== "video"),
      )
    ) {
      showToastFail("素材类型或预览信息不完整，请重新选择图片或视频");
      return;
    }
    const seen = new Set<string>();
    const selected: BatchItem[] = [];
    for (const item of records) {
      if (seen.has(item.key)) continue;
      seen.add(item.key);
      selected.push({
        ...item,
        mediaType: item.mediaType as "image" | "video",
        status: "pending",
        error: "",
      });
    }
    batchItems.value = selected;
  };
  batchMediaVisible.value = true;
}

function removeBatchItem(index: number) {
  if (!busy.value && !batchMediaVisible.value && !batchStarted.value)
    batchItems.value.splice(index, 1);
}

async function submitBatchItems() {
  const session = batchSession;
  if (
    busy.value ||
    batchMediaVisible.value ||
    !batchRemaining.value ||
    !batchContextCurrent(session)
  )
    return;
  const groupId = batchTarget.groupId;
  const queue = batchItems.value.filter((item) => item.status === "pending");
  if (
    queue.some(
      (item) => item.mediaType !== "image" && item.mediaType !== "video",
    )
  ) {
    showToastFail("素材类型不完整，请重新选择");
    return;
  }
  batchStarted.value = true;
  busy.value = "items-batch-save";
  try {
    for (const item of queue) {
      if (!batchContextCurrent(session)) return;
      item.status = "saving";
      try {
        const { data } = await saveCarouselItem(groupId, {
          title: "",
          media_type: item.mediaType,
          image_key: item.mediaType === "image" ? item.key : "",
          video_key: item.mediaType === "video" ? item.key : "",
          link_url: "",
          sort_order: 0,
          enabled: true,
        });
        if (!batchContextCurrent(session)) return;
        if (data?.code !== 0) {
          item.status =
            data && typeof data.code === "number" ? "failed" : "unknown";
          item.error =
            data?.err_msg || "未收到保存成功的确认，请先返回列表核对";
          break;
        }
        item.status = "saved";
      } catch (error: any) {
        if (!batchContextCurrent(session)) return;
        item.status =
          !(error instanceof ResponseErr) && typeof error?.code === "number"
            ? "failed"
            : "unknown";
        item.error =
          error?.err_msg ||
          error?.message ||
          "网络异常，无法确认保存结果，请先返回列表核对";
        break;
      }
    }
    if (batchContextCurrent(session)) {
      await loadItems();
      if (batchContextCurrent(session) && itemsError.value)
        showToastFail("批量处理结果已保留，列表刷新失败，请稍后刷新");
    }
  } finally {
    if (batchContextCurrent(session)) busy.value = "";
  }
}

function editItem(item?: SiteCarouselItem) {
  if (busy.value || !selectedGroupId.value) return;
  itemTargetGroup = selectedGroupId.value;
  itemMediaSession.value++;
  Object.assign(
    itemForm,
    emptyItem(),
    { id: item?.id },
    item
      ? {
          title: item.title,
          media_type: item.media_type || "image",
          image_key: item.image_key,
          video_key: item.video_key || "",
          link_url: item.link_url,
          sort_order: item.sort_order,
          enabled: item.enabled,
        }
      : {},
  );
  itemPreview.value =
    (item?.media_type === "video" ? item.video_url : item?.image_url) || "";
  itemDialogVisible.value = true;
}

function changeItemMediaType(value: unknown) {
  if (
    busy.value ||
    itemMediaVisible.value ||
    (value !== "image" && value !== "video")
  )
    return;
  itemMediaSession.value++;
  itemForm.media_type = value;
  itemForm.image_key = "";
  itemForm.video_key = "";
  itemPreview.value = "";
}

function openItemMedia() {
  if (busy.value) return;
  const current = generation;
  const session = ++itemMediaSession.value;
  const mediaType = itemForm.media_type;
  confirmItemMedia.value = (records: SelectedMedia[]) => {
    if (
      !itemDialogVisible.value ||
      !itemMediaVisible.value ||
      current !== generation ||
      session !== itemMediaSession.value ||
      mediaType !== itemForm.media_type ||
      !records.length
    )
      return;
    itemForm.image_key = mediaType === "video" ? "" : records[0].key;
    itemForm.video_key = mediaType === "video" ? records[0].key : "";
    itemPreview.value = records[0].url;
  };
  itemMediaVisible.value = true;
}

async function submitItem() {
  if (busy.value) return;
  if (!itemSelectedKey.value) {
    showToastFail(
      itemForm.media_type === "video" ? "请选择轮播视频" : "请选择轮播图片",
    );
    return;
  }
  const current = generation;
  const groupId = itemTargetGroup;
  const payload = {
    id: itemForm.id,
    title: itemForm.title,
    media_type: itemForm.media_type,
    image_key: itemForm.media_type === "video" ? "" : itemForm.image_key,
    video_key: itemForm.media_type === "video" ? itemForm.video_key : "",
    link_url: itemForm.link_url,
    sort_order: itemForm.sort_order,
    enabled: itemForm.enabled,
  };
  busy.value = "item-save";
  try {
    const { data } = await saveCarouselItem(groupId, payload);
    if (current !== generation) return;
    if (data.code !== 0) throw data;
    itemDialogVisible.value = false;
    showToastSuccess("轮播内容已保存");
  } catch (error: any) {
    if (current === generation)
      showToastFail(error?.err_msg || "保存失败，待补偿记录可在列表中查看");
  } finally {
    if (current === generation) {
      busy.value = "";
      loadItems();
    }
  }
}

async function removeItem(item: SiteCarouselItem) {
  if (busy.value || !item.id) return;
  const current = generation;
  busy.value = `item-delete:${item.id}`;
  try {
    await ElMessageBox.confirm(
      `确认删除「${item.title || "该轮播项"}」？访客将不再看到该项。`,
      "删除轮播项",
      { type: "warning", confirmButtonText: "删除", cancelButtonText: "取消" },
    );
    if (current !== generation) return;
    const { data } = await deleteCarouselItem(Number(item.id));
    if (current !== generation) return;
    if (data.code !== 0) throw data;
    showToastSuccess("已删除");
    await loadItems();
  } catch (error: any) {
    if (current === generation && error !== "cancel" && error !== "close")
      showToastFail(error?.err_msg || "删除失败");
  } finally {
    if (current === generation) busy.value = "";
  }
}

async function changePublication(article: SiteArticle, publish: boolean) {
  if (busy.value) return;
  const current = generation;
  busy.value = `article:${article.id}`;
  try {
    await ElMessageBox.confirm(
      publish
        ? `确认发布「${article.title}」的已保存草稿？线上正文将立即更新。`
        : `确认下架「${article.title}」？公开详情将无法访问。`,
      publish ? "发布文章" : "下架文章",
      {
        type: "warning",
        confirmButtonText: publish ? "发布" : "下架",
        cancelButtonText: "取消",
      },
    );
    if (current !== generation) return;
    const { data } = await (publish
      ? publishSiteArticle(article.id)
      : unpublishSiteArticle(article.id));
    if (current !== generation) return;
    if (data.code !== 0) throw data;
    showToastSuccess(publish ? "文章已发布" : "文章已下架");
    await loadArticles();
  } catch (error: any) {
    if (current === generation && error !== "cancel" && error !== "close") {
      showToastFail(error?.err_msg || "操作失败");
      loadArticles();
    }
  } finally {
    if (current === generation) busy.value = "";
  }
}

async function reconcileMedia(kind: "item" | "article", id: number) {
  if (busy.value) return;
  const current = generation;
  busy.value = `${kind}-media:${id}`;
  try {
    const { data } = await (kind === "item"
      ? reconcileCarouselMedia(id)
      : reconcileArticleMedia(id));
    if (current !== generation) return;
    if (data.code !== 0) throw data;
    showToastSuccess("素材补偿已完成，请重新保存需要的内容");
    await (kind === "item" ? loadItems() : loadArticles());
  } catch (error: any) {
    if (current === generation)
      showToastFail(error?.err_msg || "补偿失败，进行中的操作请稍后重试");
  } finally {
    if (current === generation) busy.value = "";
  }
}
const closeBlocked = computed(
  () =>
    !!busy.value ||
    itemDialogVisible.value ||
    itemMediaVisible.value ||
    batchDialogVisible.value ||
    batchMediaVisible.value ||
    articleVisible.value ||
    articleLibraryVisible.value ||
    groupBlocked.carousel ||
    groupBlocked.article,
);
watch(closeBlocked, (blocked) => emit("close-blocked", blocked), {
  immediate: true,
  flush: "sync",
});
watch(
  selectedGroupId,
  () => {
    resetItemSort();
    resetBatchItems();
    items.value = [];
    itemsPage.value = 1;
    itemsTotal.value = 0;
    itemsError.value = "";
    itemDialogVisible.value = false;
    itemMediaVisible.value = false;
    loadItems();
  },
  { flush: "sync" },
);
watch(
  projectId,
  () => {
    generation++;
    itemsRequest++;
    articlesRequest++;
    resetItemSort();
    resetBatchItems();
    groups.value = [];
    categories.value = [];
    selectedGroupId.value = 0;
    groupBlocked.carousel = false;
    groupBlocked.article = false;
    activeTab.value = props.initialTab || "carousel";
    items.value = [];
    articles.value = [];
    total.value = 0;
    busy.value = "";
    itemsLoading.value = false;
    articlesLoading.value = false;
    itemDialogVisible.value = false;
    itemMediaVisible.value = false;
    articleVisible.value = false;
    articleLibraryVisible.value = false;
    initialArticle.value = undefined;
    Object.assign(filters, { page: 1, title: "", category_id: 0, status: "" });
    if (Number.isInteger(projectId.value) && projectId.value > 0)
      loadArticles();
  },
  { immediate: true },
);
onBeforeUnmount(() => {
  generation++;
  itemsRequest++;
  articlesRequest++;
  resetItemSort();
  resetBatchItems();
});
</script>

<style scoped lang="scss">
.site-content-manager {
  min-width: 0;
}
.tabs-hidden :deep(.content-tabs > .el-tabs__header) {
  display: none;
}
.section-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 16px;
}
h2 {
  margin: 0;
  font-size: 17px;
  color: var(--el-text-color-primary);
}
p {
  margin: 7px 0;
  color: var(--el-text-color-regular);
  font-size: 12px;
  line-height: 1.6;
}
.content-tabs {
  min-width: 0;
}
.content-tabs :deep(.el-tabs__header) {
  margin: 0 0 16px;
  padding: 0;
  border: 0;
  background: transparent;
}
.content-tabs :deep(.el-tabs__nav-wrap) {
  padding: 0;
}
.content-tabs :deep(.el-tabs__nav-wrap::after),
.content-tabs :deep(.el-tabs__active-bar) {
  display: none;
}
.content-tabs :deep(.el-tabs__nav) {
  display: flex;
  gap: 4px;
  padding: 4px;
  border-radius: 9px;
  background: var(--el-fill-color-light);
}
.content-tabs :deep(.el-tabs__item) {
  height: 34px;
  padding: 0 18px !important;
  border-radius: 6px;
  color: var(--el-text-color-regular);
  font-size: 13px;
  transition:
    color 0.18s ease,
    background-color 0.18s ease;
}
.content-tabs :deep(.el-tabs__item:hover) {
  color: var(--el-color-primary);
}
.content-tabs :deep(.el-tabs__item.is-active) {
  color: var(--el-color-primary);
  background: var(--el-bg-color);
  font-weight: 600;
  box-shadow: 0 1px 3px rgb(0 0 0 / 8%);
}
.content-tabs :deep(.el-tabs__item:focus-visible) {
  outline: 2px solid var(--el-color-primary);
  outline-offset: -2px;
}
.content-layout {
  display: grid;
  grid-template-columns: 240px minmax(0, 1fr);
  align-items: stretch;
  gap: 16px;
}
.content-main {
  min-width: 0;
  display: grid;
  align-content: start;
  gap: 16px;
  padding: 20px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 12px;
  background: var(--el-bg-color);
}
.section-toolbar {
  padding-bottom: 16px;
  border-bottom: 1px solid var(--el-border-color-lighter);
}
.section-toolbar p {
  margin-bottom: 0;
}
.carousel-list {
  display: grid;
}
.load-error {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
}
.load-error .el-alert {
  flex: 1 1 200px;
}
.sort-hint {
  margin: 0 0 12px;
}
.carousel-drag-handle {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: 0 0 28px;
  width: 28px;
  height: 36px;
  padding: 0;
  border: 0;
  border-radius: 6px;
  background: var(--el-fill-color-light);
  color: var(--el-text-color-regular);
  cursor: grab;
  touch-action: none;
}
.carousel-drag-handle:active {
  cursor: grabbing;
}
.carousel-drag-handle:hover {
  color: var(--el-color-primary);
}
.carousel-drag-handle:focus-visible {
  outline: 2px solid var(--el-color-primary);
  outline-offset: 2px;
}
.carousel-drag-handle:disabled {
  cursor: not-allowed;
  opacity: 0.5;
}
.carousel-sort-ghost {
  opacity: 0.4;
  background: var(--el-color-primary-light-9);
}
.carousel-card {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 16px;
  padding: 16px 0;
  border-bottom: 1px solid var(--el-border-color);
}
.carousel-card:first-child {
  padding-top: 0;
}
.carousel-card > img,
.image-empty {
  width: 160px;
  height: 90px;
  border-radius: 6px;
  object-fit: cover;
}
.carousel-card > video {
  display: block;
  flex: 0 0 160px;
  width: 160px;
  max-width: 100%;
  height: 160px;
  border-radius: 8px;
  object-fit: contain;
  background: #000;
}
.image-empty {
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--el-fill-color-light);
  color: var(--el-text-color-placeholder);
  font-size: 28px;
}
.carousel-copy {
  flex: 1;
  min-width: 160px;
  overflow-wrap: anywhere;
}
.carousel-copy strong {
  font-size: 14px;
}
.item-meta {
  display: flex;
  align-items: center;
  gap: 10px;
  color: var(--el-text-color-regular);
  font-size: 12px;
}
.table-scroll :deep(.el-table) {
  --el-table-border-color: var(--el-border-color);
  --el-table-header-text-color: var(--el-text-color-regular);
}
.item-actions {
  display: flex;
  flex-wrap: wrap;
}
.article-filters {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
}
.article-filters .el-input {
  width: min(240px, 100%);
}
.article-filters .el-select {
  width: 140px;
}
.table-scroll {
  overflow-x: auto;
  max-width: 100%;
}
.article-table :deep(.el-table__cell) {
  padding: 6px 0;
}
.article-table :deep(.cell) {
  line-height: 20px;
}
.article-table :deep(.article-operation-column .cell) {
  white-space: nowrap;
}
.article-table :deep(.el-button) {
  height: 24px;
  padding: 2px 6px;
  font-size: 12px;
}
.article-table :deep(.el-button + .el-button) {
  margin-left: 2px;
}
.article-title {
  display: block;
  max-width: 100%;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
  padding: 0;
  border: 0;
  background: transparent;
  color: var(--el-color-primary);
  text-align: left;
  font: inherit;
  line-height: 20px;
  cursor: pointer;
}
.article-title:focus-visible {
  outline: 2px dotted var(--el-color-primary);
  outline-offset: 3px;
}
.article-summary {
  margin: 2px 0 0;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
  color: var(--el-text-color-regular);
  font-size: 12px;
  line-height: 18px;
}
.item-image {
  display: flex;
  width: 100%;
  align-items: center;
  flex-wrap: wrap;
  gap: 12px;
}
.item-image img {
  width: 180px;
  max-width: 100%;
  height: 100px;
  object-fit: cover;
  border-radius: 7px;
}
.item-image video {
  display: block;
  flex: 0 0 100%;
  width: 100%;
  max-width: 100%;
  aspect-ratio: 16 / 9;
  object-fit: contain;
  border-radius: 8px;
  background: #000;
}
.item-form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
}
.toolbar-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
.toolbar-actions .el-button + .el-button {
  margin-left: 0;
}
.batch-content {
  display: grid;
  gap: 14px;
  min-width: 0;
}
.batch-heading {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}
.batch-heading strong {
  color: var(--el-text-color-primary);
  overflow-wrap: anywhere;
}
.batch-heading p,
.batch-content > p {
  margin: 0;
}
.batch-progress {
  display: grid;
  gap: 10px;
  color: var(--el-text-color-regular);
  font-size: 13px;
  line-height: 1.6;
}
.batch-list {
  max-height: min(42vh, 380px);
  overflow-y: auto;
  overscroll-behavior: contain;
}
.batch-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 12px;
  padding: 12px 0;
  border-bottom: 1px solid var(--el-border-color-lighter);
}
.batch-row:first-child {
  padding-top: 0;
}
.batch-row > img,
.batch-image-empty {
  flex: 0 0 84px;
  width: 84px;
  height: 60px;
  border-radius: 6px;
  object-fit: cover;
  background: var(--el-fill-color-light);
}
.batch-row > video {
  display: block;
  flex: 0 1 240px;
  width: 240px;
  max-width: 100%;
  aspect-ratio: 16 / 9;
  border-radius: 6px;
  object-fit: contain;
  background: #000;
}
.batch-image-empty {
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--el-text-color-secondary);
}
.batch-copy {
  flex: 1 1 140px;
  min-width: 0;
}
.batch-copy strong {
  font-size: 13px;
  color: var(--el-text-color-primary);
}
.batch-key {
  overflow-wrap: anywhere;
}
.batch-error {
  color: var(--el-color-danger);
  overflow-wrap: anywhere;
}
@media (max-width: 800px) {
  .content-layout {
    grid-template-columns: 1fr;
  }
}
@media (max-width: 460px) {
  .content-main {
    padding: 16px;
  }
  .carousel-card > img {
    width: 100%;
    height: 160px;
  }
  .item-form-grid {
    grid-template-columns: 1fr;
  }
}
</style>
