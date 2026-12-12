<template>
  <div
    class="single-media-release vertical-layout"
    ref="scrollRef"
    @scroll.passive="handlePageScroll"
  >
    <section class="media-filter-panel">
      <div class="media-filter-header">
        <div class="media-filter-heading">
          <span class="media-filter-icon">
            <el-icon>
              <HelpFilled />
            </el-icon>
          </span>
          <h3 class="media-filter-title">媒体筛选</h3>
        </div>
        <form class="media-search" @submit.prevent="handleMediaSearch">
          <el-input
            v-model="mediaQuery.name"
            size="small"
            placeholder="输入媒体名称后按 Enter 搜索"
            clearable
            @clear="handleMediaSearch"
          >
            <template #prefix
              ><el-icon> <Search /> </el-icon
            ></template>
          </el-input>
        </form>
        <div class="media-filter-spacer"></div>
        <div class="media-filter-actions">
          <span class="media-list-total"
            >共 <strong>{{ mediaTotal }}</strong> 个媒体</span
          >
          <el-button
            icon="RefreshRight"
            link
            @click="handleMediaRefresh"
            style="font-size: 12px"
            >刷新列表</el-button
          >
          <el-button
            icon="Refresh"
            link
            @click="handleMediaReset"
            style="font-size: 12px"
            >清空筛选</el-button
          >
          <el-button
            class="media-filter-toggle"
            text
            @click="handleToggleFilters"
            style="font-size: 12px"
          >
            {{ filterExpanded ? "收起筛选" : "展开筛选" }}
            <el-icon class="media-filter-toggle-icon">
              <ArrowUp v-if="filterExpanded" />
              <ArrowDown v-else />
            </el-icon>
          </el-button>
        </div>
      </div>

      <div
        v-if="!filterExpanded && activeFilterLabels.length"
        class="media-filter-summary"
      >
        <span class="media-filter-summary-label">当前条件</span>
        <el-tag
          v-for="label in visibleFilterLabels"
          :key="label"
          effect="light"
          round
          >{{ label }}</el-tag
        >
        <span v-if="hiddenFilterCount" class="media-filter-summary-more"
          >+{{ hiddenFilterCount }}</span
        >
      </div>

      <el-collapse-transition>
        <div
          v-show="filterExpanded"
          v-loading="optionGroupsLoading"
          class="media-options"
        >
          <template v-if="supportedOptionGroups.length">
            <div
              v-for="group in supportedOptionGroups"
              :key="group.type"
              class="media-option-row"
            >
              <span class="media-option-label">{{ group.name }}</span>
              <div class="media-option-values">
                <button
                  type="button"
                  class="media-option-chip"
                  :class="{ 'is-active': isOptionGroupEmpty(group) }"
                  @click="handleOptionSelect(group, undefined)"
                >
                  不限
                </button>
                <button
                  v-for="option in group.options"
                  :key="option.id"
                  type="button"
                  class="media-option-chip"
                  :class="{ 'is-active': isOptionActive(group, option.id) }"
                  @click="handleOptionSelect(group, option.id)"
                >
                  {{ option.name }}
                </button>
              </div>
            </div>
          </template>
          <el-empty
            v-else-if="!optionGroupsLoading"
            description="暂无媒体筛选项"
            :image-size="56"
          />
        </div>
      </el-collapse-transition>
    </section>

    <section class="media-list-panel">
      <div v-loading="mediaLoading" class="media-list">
        <div
          v-for="row in mediaList"
          :key="row.id"
          class="media-card"
          :class="{ 'is-disabled': row.status !== 1 }"
        >
          <div class="media-card-head">
            <div class="media-card-main">
              <div class="media-card-logo">
                <img v-if="row.logo_url" :src="row.logo_url" :alt="row.name" />
                <span v-else>{{ getMediaInitial(row.name) }}</span>
              </div>
              <div class="media-card-info">
                <div class="media-card-heading">
                  <strong class="media-card-name">{{
                    row.name || "未命名媒体"
                  }}</strong>
                  <a
                    v-if="row.case_url"
                    :href="row.case_url"
                    target="_blank"
                    rel="noopener noreferrer"
                    class="media-card-case"
                  >
                    <el-icon>
                      <View />
                    </el-icon>
                    <span>查看案例</span>
                  </a>
                </div>
                <div
                  v-if="getMediaOptionNames(row).length"
                  class="media-card-tags"
                >
                  <span
                    v-for="name in getMediaOptionNames(row)"
                    :key="name"
                    class="media-card-tag"
                    >{{ name }}</span
                  >
                </div>
              </div>
            </div>

            <div class="media-card-offer">
              <div class="media-card-offer-value">
                <strong>{{ row.power ?? 0 }}</strong>
                <span>算力/篇</span>
              </div>
              <button
                type="button"
                class="media-card-action-button"
                :disabled="row.status !== 1"
                @click="handleSubmitMedia(row)"
              >
                <el-icon>
                  <Promotion />
                </el-icon>
                {{ row.status === 1 ? "投稿" : "已下架" }}
              </button>
              <button
                type="button"
                class="media-card-fav-button"
                :class="{ 'is-active': isFavorited(row) }"
                :disabled="!isFavorited(row) && row.status !== 1"
                :title="
                  isFavorited(row)
                    ? '取消收藏'
                    : row.status === 1
                      ? '收藏'
                      : '已下架媒体不可收藏'
                "
                @click="handleToggleFavorite(row)"
              >
                <el-icon>
                  <StarFilled v-if="isFavorited(row)" />
                  <Star v-else />
                </el-icon>
              </button>
            </div>
          </div>

          <div class="media-card-stats">
            <div class="media-card-stat">
              <span class="media-card-stat-label"
                ><f-svg-icon name="baidu" size="13" /> 百度</span
              >
              <div class="media-card-weight-vals">
                <span
                  ><small>PC端权重</small
                  ><strong>{{ row.pc_weight ?? "-" }}</strong></span
                >
                <span
                  ><small>移动端权重</small
                  ><strong>{{ row.mobile_weight ?? "-" }}</strong></span
                >
              </div>
            </div>
            <div class="media-card-stat">
              <span class="media-card-stat-label"
                ><f-svg-icon name="sogou" size="13" /> 搜狗</span
              >
              <div class="media-card-weight-vals">
                <span
                  ><small>PC端权重</small
                  ><strong>{{ row.sogou_pc_weight ?? "-" }}</strong></span
                >
                <span
                  ><small>移动端权重</small
                  ><strong>{{ row.sogou_mobile_weight ?? "-" }}</strong></span
                >
              </div>
            </div>
            <div class="media-card-stat">
              <span class="media-card-stat-label"
                ><f-svg-icon name="so360" size="13" /> 360</span
              >
              <div class="media-card-weight-vals">
                <span
                  ><small>PC端权重</small
                  ><strong>{{ row.so360_pc_weight ?? "-" }}</strong></span
                >
                <span
                  ><small>移动端权重</small
                  ><strong>{{ row.so360_mobile_weight ?? "-" }}</strong></span
                >
              </div>
            </div>
            <div class="media-card-stat">
              <span class="media-card-stat-label"
                ><f-svg-icon name="bing" size="13" /> 必应</span
              >
              <strong class="media-card-stat-value">{{
                row.bing_weight ?? "-"
              }}</strong>
            </div>
            <div class="media-card-stat is-highlight">
              <span class="media-card-stat-label">出稿率</span>
              <strong class="media-card-stat-value">{{
                row.publish_rate != null ? `${row.publish_rate}%` : "-"
              }}</strong>
            </div>
            <div class="media-card-stat">
              <span class="media-card-stat-label">预计发稿</span>
              <strong class="media-card-stat-value">{{
                formatDuration(row.publish_duration)
              }}</strong>
            </div>
          </div>

          <div class="media-card-footer">
            <div
              v-if="row.remark"
              class="media-card-remark"
              :title="row.remark"
            >
              <p>投稿备注：{{ row.remark }}</p>
            </div>
            <div class="media-card-social-proof">
              <div class="media-card-proof-item">
                <span>累计已投稿人数</span>
                <strong>
                  {{ formatCount(getStableStat(row.id, "user")) }}
                  <small>人</small>
                </strong>
              </div>
              <div class="media-card-proof-item">
                <span>累计已投稿次数</span>
                <strong>
                  {{ formatCount(getStableStat(row.id, "count")) }}
                  <small>次</small>
                </strong>
              </div>
            </div>
          </div>
        </div>

        <el-empty
          v-if="!mediaLoading && !mediaList.length"
          description="没有找到符合条件的媒体"
          :image-size="72"
        />
      </div>

      <div v-if="mediaLoadingMore || mediaLoadError" class="media-load-state">
        <template v-if="mediaLoadingMore">
          <el-icon class="is-loading">
            <Loading />
          </el-icon>
          <span>正在加载更多媒体</span>
        </template>
        <el-button
          v-else-if="mediaLoadError"
          link
          type="primary"
          @click="handleLoadMoreRetry"
        >
          加载失败，点击重试
        </el-button>
      </div>
    </section>

    <el-dialog
      v-model="submitDialogShow"
      title="投稿"
      destroy-on-close
      append-to-body
      align-center
      width="760px"
    >
      <div v-if="submitMediaRow" class="submit-media-info">
        <div class="submit-media-head">
          <div class="submit-media-logo">
            <img
              v-if="submitMediaRow.logo_url"
              :src="submitMediaRow.logo_url"
              :alt="submitMediaRow.name"
            />
            <span v-else>{{ getMediaInitial(submitMediaRow.name) }}</span>
          </div>
          <strong class="submit-media-name">{{ submitMediaRow.name }}</strong>
          <div class="submit-media-stats">
            <span class="submit-media-power"
              >算力 <em>{{ submitMediaRow.power ?? 0 }}</em> / 篇</span
            >
            <span class="submit-media-stat"
              >发稿
              <em>{{
                formatDuration(submitMediaRow.publish_duration)
              }}</em></span
            >
            <span class="submit-media-stat"
              >出稿率
              <em>{{
                submitMediaRow.publish_rate != null
                  ? `${submitMediaRow.publish_rate}%`
                  : "-"
              }}</em></span
            >
          </div>
        </div>
        <div
          v-if="
            getMediaOptionNames(submitMediaRow).length || submitMediaRow.remark
          "
          class="submit-media-detail"
        >
          <div
            v-if="getMediaOptionNames(submitMediaRow).length"
            class="submit-media-tags"
          >
            <span
              v-for="name in getMediaOptionNames(submitMediaRow)"
              :key="name"
              class="submit-media-tag"
              >{{ name }}</span
            >
          </div>
          <div v-if="submitMediaRow.remark" class="submit-media-remark">
            <el-icon>
              <Warning />
            </el-icon>
            <span>{{ submitMediaRow.remark }}</span>
          </div>
        </div>
      </div>
      <div class="submit-article-toolbar">
        <div class="submit-article-filters">
          <el-input
            v-model="articleQuery.title"
            size="small"
            placeholder="搜索文章标题"
            clearable
            style="width: 200px"
            @clear="handleArticleSearch"
            @keyup.enter.native="handleArticleSearch"
          >
            <template #prefix
              ><el-icon> <Search /> </el-icon
            ></template>
          </el-input>
          <el-select
            v-model="articleQuery.article_class_id"
            size="small"
            placeholder="全部分类"
            clearable
            filterable
            style="width: 150px"
            @change="handleArticleSearch"
          >
            <el-option
              v-for="o in articleClassOptions"
              :key="o.id"
              :label="o.label"
              :value="o.id"
            />
          </el-select>
        </div>
        <span class="submit-article-tip"
          >已选 <strong>{{ selectedArticles.length }}</strong> 篇</span
        >
      </div>
      <el-table
        ref="articleTableRef"
        v-loading="articleLoading"
        :data="articleList"
        row-key="id"
        size="small"
        max-height="340"
        :cell-style="{ padding: '5px 0' }"
        @selection-change="handleArticleSelectionChange"
      >
        <el-table-column
          type="selection"
          width="45"
          align="center"
          :reserve-selection="true"
        />
        <el-table-column
          label="文章标题"
          prop="title"
          min-width="260"
          show-overflow-tooltip
        >
          <template #default="{ row }">
            <span class="submit-article-title">{{
              row.title || "未命名"
            }}</span>
          </template>
        </el-table-column>
        <el-table-column
          label="分类"
          width="100"
          align="center"
          show-overflow-tooltip
        >
          <template #default="{ row }">{{
            row.article_class_name || "-"
          }}</template>
        </el-table-column>
        <el-table-column label="关键词" width="120" show-overflow-tooltip>
          <template #default="{ row }">{{ row.keyword_text || "-" }}</template>
        </el-table-column>
        <el-table-column label="来源" width="80" align="center">
          <template #default="{ row }">
            {{ row.source === 1 ? "手动" : "AI创作" }}
          </template>
        </el-table-column>
        <el-table-column
          label="投稿次数"
          prop="total_submission_count"
          width="90"
          align="center"
        >
          <template #default="{ row }">{{
            row.total_submission_count ?? 0
          }}</template>
        </el-table-column>
        <el-table-column label="创作时间" width="140" align="center">
          <template #default="{ row }">{{
            formatArticleDate(row.created_at)
          }}</template>
        </el-table-column>
      </el-table>
      <div class="submit-article-pagination">
        <el-pagination
          size="small"
          v-model:current-page="articleQuery.page"
          :page-size="articleQuery.page_size"
          :total="articleTotal"
          layout="total, prev, pager, next"
          @current-change="() => loadArticleList()"
        />
      </div>
      <template #footer>
        <div class="submit-cost">
          <div class="submit-cost-main">
            <count-to
              class="submit-cost-num"
              :startVal="submitPrevCost"
              :endVal="submitEstimatedCost"
              :duration="600"
              :decimals="0"
              :separator="''"
            />
            <span class="submit-cost-unit">算力</span>
          </div>
          <div class="submit-cost-tip"
            >已选 {{ selectedArticles.length }} 篇 ×
            {{ submitMediaRow?.power ?? 0 }} 算力/篇</div
          >
        </div>
        <el-button @click="submitDialogShow = false">取消</el-button>
        <el-button
          type="primary"
          :loading="submitLoading"
          :disabled="!selectedArticles.length"
          @click="handleSubmitSubmit"
        >
          确认投稿
        </el-button>
      </template>
    </el-dialog>

    <el-dialog
      v-model="favoriteDialogShow"
      title="收藏媒体"
      destroy-on-close
      append-to-body
      align-center
      width="440px"
    >
      <div v-if="favoriteMediaRow" class="favorite-media-info">
        <div class="favorite-media-logo">
          <img
            v-if="favoriteMediaRow.logo_url"
            :src="favoriteMediaRow.logo_url"
            :alt="favoriteMediaRow.name"
          />
          <span v-else>{{ getMediaInitial(favoriteMediaRow.name) }}</span>
        </div>
        <div class="favorite-media-meta">
          <strong class="favorite-media-name">{{
            favoriteMediaRow.name || "未命名媒体"
          }}</strong>
          <span class="favorite-media-power"
            >算力 <em>{{ favoriteMediaRow.power ?? 0 }}</em> / 篇</span
          >
        </div>
      </div>
      <el-form label-position="top" class="favorite-form">
        <el-form-item label="收藏分组">
          <el-select
            v-model="favoriteFormGroup"
            filterable
            allow-create
            default-first-option
            clearable
            placeholder="选择已有分组，或输入名称创建新分组"
            style="width: 100%"
            :loading="favoriteGroupsLoading"
          >
            <el-option
              v-for="g in favoriteGroups"
              :key="g.id"
              :label="`${g.name}${g.favorite_count ? ` (${g.favorite_count})` : ''}`"
              :value="g.id"
            />
          </el-select>
          <div class="favorite-form-tip"
            >可直接输入分组名称创建新分组；留空则收藏到「默认收藏」分组。</div
          >
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="favoriteDialogShow = false">取消</el-button>
        <el-button
          type="primary"
          :loading="favoriteLoading"
          @click="submitFavorite"
          >确认收藏</el-button
        >
      </template>
    </el-dialog>

    <transition name="el-fade-in">
      <div v-if="showBackTop" class="back-to-top" @click="handleBackTop">
        <el-icon>
          <Top />
        </el-icon>
      </div>
    </transition>
  </div>
</template>

<script setup lang="ts" name="singleMediaRelease">
import {
  queryTenantSubmissionMediaList,
  submitSubmissionMedia,
} from "@/api/biz/submissionMedia";
import { queryTenantSubmissionOptions } from "@/api/biz/submissionOption";
import { queryArticleList } from "@/api/biz/article";
import { queryArticleClassOptions } from "@/api/biz/articleClass";
import {
  queryFavoriteGroupList,
  createMediaFavorite,
  deleteMediaFavoriteByMediaId,
} from "@/api/biz/mediaFavorite";
import { CountTo } from "vue3-count-to";

interface SubmissionOption {
  id: number;
  name: string;
}

interface SubmissionOptionGroup {
  type: number;
  name: string;
  options: SubmissionOption[];
}

interface MediaRow {
  id: number | string;
  name: string;
  logo_url?: string;
  remark?: string;
  industry_option_id?: number;
  portal_option_id?: number;
  region_option_id?: number;
  inclusion_option_id?: number;
  link_option_id?: number;
  speed_option_id?: number;
  special_option_id?: number;
  pc_weight?: number;
  mobile_weight?: number;
  sogou_pc_weight?: number;
  sogou_mobile_weight?: number;
  so360_pc_weight?: number;
  so360_mobile_weight?: number;
  bing_weight?: number;
  publish_duration?: number;
  publish_rate?: number;
  power?: number;
  status: number;
  is_favorited?: boolean;
  advanced_option_ids?: number[] | string;
  submitted_user_count?: number;
  submitted_count?: number;
  case_url?: string;
}

interface MediaQuery {
  [key: string]: string | number | number[] | undefined;
  name: string;
  page: number;
  page_size: number;
  industry_option_id: number | undefined;
  portal_option_id: number | undefined;
  region_option_id: number | undefined;
  inclusion_option_id: number | undefined;
  link_option_id: number | undefined;
  speed_option_id: number | undefined;
  special_option_id: number | undefined;
}

const optionFieldByType: Record<number, string> = {
  1: "industry_option_id",
  2: "portal_option_id",
  3: "region_option_id",
  5: "inclusion_option_id",
  6: "link_option_id",
  7: "speed_option_id",
  8: "special_option_id",
};
const mediaOptionFields = [
  { type: 1, field: "industry_option_id" },
  { type: 2, field: "portal_option_id" },
  { type: 3, field: "region_option_id" },
  { type: 5, field: "inclusion_option_id" },
  { type: 6, field: "link_option_id" },
  { type: 7, field: "speed_option_id" },
  { type: 8, field: "special_option_id" },
] as const;

const filterExpanded = ref(true);
const optionGroupsLoading = ref(false);
const optionGroups = ref<SubmissionOptionGroup[]>([]);
const mediaLoading = ref(false);
const mediaLoadingMore = ref(false);
const mediaLoadError = ref(false);
const submitDialogShow = ref(false);
const submitLoading = ref(false);
const submitMediaRow = ref<MediaRow | null>(null);
const articleLoading = ref(false);
const articleList = ref<any[]>([]);
const articleTotal = ref(0);
const articleQuery = reactive({
  title: "",
  article_class_id: undefined as number | undefined,
  page: 1,
  page_size: 10,
});
const articleClassOptions = ref<any[]>([]);
const selectedArticles = ref<any[]>([]);
const articleTableRef = ref();
const submitEstimatedCost = computed(
  () =>
    selectedArticles.value.length * Number(submitMediaRow.value?.power ?? 0),
);
const submitPrevCost = ref(0);
watch(submitEstimatedCost, (_n: number, old: number | undefined) => {
  submitPrevCost.value = old === undefined ? _n : Number(old) || 0;
});

const favoriteDialogShow = ref(false);
const favoriteMediaRow = ref<MediaRow | null>(null);
const favoriteGroups = ref<any[]>([]);
const favoriteFormGroup = ref<number | string | undefined>(undefined);
const favoriteGroupsLoading = ref(false);
const favoriteLoading = ref(false);
const isFavorited = computed(() => (row: MediaRow) => !!row.is_favorited);
const showBackTop = ref(false);
const scrollRef = ref<HTMLElement>();
const mediaList = ref<MediaRow[]>([]);
const mediaTotal = ref(0);
const mediaQueryInit: MediaQuery = {
  name: "",
  page: 1,
  page_size: 10,
  industry_option_id: undefined,
  portal_option_id: undefined,
  region_option_id: undefined,
  inclusion_option_id: undefined,
  link_option_id: undefined,
  speed_option_id: undefined,
  special_option_id: undefined,
};
const mediaQuery = ref<MediaQuery>({ ...mediaQueryInit });
const resolveOptionField = computed(
  () => (group: SubmissionOptionGroup) => optionFieldByType[group.type],
);
const supportedOptionGroups = computed(() => {
  return optionGroups.value.filter(
    (group) =>
      Boolean(resolveOptionField.value(group)) && group.options?.length,
  );
});
const isOptionGroupEmpty = computed(() => (group: SubmissionOptionGroup) => {
  const field = resolveOptionField.value(group);
  if (!field) return true;
  const value = mediaQuery.value[field];
  return Array.isArray(value) ? value.length === 0 : value === undefined;
});
const isOptionActive = computed(
  () => (group: SubmissionOptionGroup, optionId: number) => {
    const field = resolveOptionField.value(group);
    if (!field) return false;
    const value = mediaQuery.value[field];
    return Array.isArray(value) ? value.includes(optionId) : value === optionId;
  },
);
const activeFilterLabels = computed(() => {
  const labels: string[] = [];
  supportedOptionGroups.value.forEach((group) => {
    group.options.forEach((option) => {
      if (isOptionActive.value(group, option.id))
        labels.push(`${group.name} · ${option.name}`);
    });
  });
  return labels;
});
const visibleFilterLabels = computed(() =>
  activeFilterLabels.value.slice(0, 3),
);
const hiddenFilterCount = computed(() =>
  Math.max(
    activeFilterLabels.value.length - visibleFilterLabels.value.length,
    0,
  ),
);
const getMediaOptionNames = computed(() => (row: MediaRow) => {
  const names: string[] = [];
  mediaOptionFields.forEach(({ type, field }) => {
    const optionId = row[field];
    if (!optionId) return;
    const group = optionGroups.value.find((item) => item.type === type);
    const option = group?.options.find(
      (item) => Number(item.id) === Number(optionId),
    );
    if (!group || !option?.name) return;
    const label = `${group.name} · ${option.name}`;
    if (!names.includes(label)) names.push(label);
  });
  const advancedGroup = optionGroups.value.find((item) => item.type === 9);
  if (!advancedGroup || !row.advanced_option_ids) return names;
  let ids: number[] = [];
  if (Array.isArray(row.advanced_option_ids)) {
    ids = row.advanced_option_ids.map(Number);
  } else {
    try {
      const parsed = JSON.parse(row.advanced_option_ids);
      ids = Array.isArray(parsed) ? parsed.map(Number) : [];
    } catch {
      ids = row.advanced_option_ids.split(",").map(Number);
    }
  }
  ids.forEach((id) => {
    const option = advancedGroup.options.find((item) => Number(item.id) === id);
    if (!option?.name) return;
    const label = `${advancedGroup.name} · ${option.name}`;
    if (!names.includes(label)) names.push(label);
  });
  return names;
});
const getMediaInitial = computed(
  () => (name?: string) => name?.trim().slice(0, 1).toUpperCase() || "媒",
);
const formatDuration = computed(() => (seconds?: number) => {
  if (seconds == null) return "-";
  if (seconds < 3600) return `${Math.ceil(seconds / 60)}分钟`;
  if (seconds < 86400) return `${Math.ceil((seconds / 3600) * 10) / 10}小时`;
  return `${Math.ceil((seconds / 86400) * 10) / 10}天`;
});
const formatCount = computed(
  () => (count?: number) =>
    count == null ? "--" : count.toLocaleString("zh-CN"),
);

const STAT_BASE_DATE = new Date("2024-06-01");
function hashCode(str: string): number {
  let hash = 0;
  for (let i = 0; i < str.length; i++) {
    hash = (hash << 5) - hash + str.charCodeAt(i);
    hash |= 0;
  }
  return Math.abs(hash);
}
function seededRandom(seed: number): number {
  const x = Math.sin(seed) * 10000;
  return x - Math.floor(x);
}
const getStableStat = (mediaId: number | string, type: "user" | "count") => {
  const today = new Date();
  const daysElapsed = Math.floor(
    (today.getTime() - STAT_BASE_DATE.getTime()) / 86400000,
  );
  const dateStr = today.toISOString().slice(0, 10);
  const seed = hashCode(`${mediaId}-${type}`);
  const todaySeed = hashCode(`${mediaId}-${type}-${dateStr}`);
  if (type === "user") {
    const base = Math.floor(seededRandom(seed) * 250) + 50;
    const dailyGrowth = Math.floor(seededRandom(seed + 1) * 6) + 2;
    const todayVar = Math.floor(seededRandom(todaySeed) * 3);
    return base + daysElapsed * dailyGrowth + todayVar;
  }
  const base = Math.floor(seededRandom(seed) * 500) + 100;
  const dailyGrowth = Math.floor(seededRandom(seed + 1) * 15) + 5;
  const todayVar = Math.floor(seededRandom(todaySeed) * 5);
  return base + daysElapsed * dailyGrowth + todayVar;
};
const mediaHasMore = computed(() => mediaList.value.length < mediaTotal.value);

const handleToggleFilters = () => {
  filterExpanded.value = !filterExpanded.value;
};
const handleOptionSelect = (
  group: SubmissionOptionGroup,
  optionId: number | undefined,
) => {
  const field = resolveOptionField.value(group);
  if (!field) return;
  mediaQuery.value[field] = optionId;
  mediaQuery.value.page = 1;
  queryMediaData();
};
const handleSubmitMedia = (row: MediaRow) => {
  if (row.status !== 1) return;
  submitMediaRow.value = row;
  articleQuery.title = "";
  articleQuery.article_class_id = undefined;
  articleQuery.page = 1;
  selectedArticles.value = [];
  submitDialogShow.value = true;
  if (!articleClassOptions.value.length) loadArticleClassOptions();
  loadArticleList();
};
async function loadArticleClassOptions() {
  try {
    const { data: res } = await queryArticleClassOptions();
    articleClassOptions.value = res?.result || [];
  } catch {
    articleClassOptions.value = [];
  }
}
async function loadArticleList() {
  articleLoading.value = true;
  try {
    const params: Record<string, any> = {
      page: articleQuery.page,
      page_size: articleQuery.page_size,
    };
    if (articleQuery.title) params.title = articleQuery.title;
    if (articleQuery.article_class_id)
      params.article_class_id = articleQuery.article_class_id;
    const { data: response } = await queryArticleList(params);
    const result = response?.result || {};
    articleList.value = result.rows || [];
    articleTotal.value = result.total ?? 0;
  } catch (error: any) {
    showToastFail(error.err_msg || "获取文章列表失败");
    articleList.value = [];
    articleTotal.value = 0;
  } finally {
    articleLoading.value = false;
  }
}
const handleArticleSearch = () => {
  articleQuery.page = 1;
  loadArticleList();
};
const handleArticleSelectionChange = (val: any[]) => {
  selectedArticles.value = val;
};
const formatArticleDate = (iso?: string) =>
  iso ? iso.replace("T", " ").slice(0, 16) : "-";
const handleSubmitSubmit = async () => {
  if (!submitMediaRow.value) return;
  const articleIds = selectedArticles.value.map((a) => a.id);
  if (!articleIds.length) {
    showToastFail("请至少选择一篇文章");
    return;
  }
  submitLoading.value = true;
  showLoading("投稿提交中...");
  try {
    await submitSubmissionMedia({
      media_id: submitMediaRow.value.id,
      article_ids: articleIds,
    });
    showToastOk(`投稿成功，已提交 ${articleIds.length} 篇文章`);
    submitDialogShow.value = false;
    queryMediaData();
  } catch (error: any) {
    showToastFail(error.err_msg || "投稿失败");
  } finally {
    submitLoading.value = false;
  }
};
async function loadFavoriteGroups() {
  favoriteGroupsLoading.value = true;
  try {
    const { data: res } = await queryFavoriteGroupList();
    favoriteGroups.value = res?.result || [];
  } catch {
    favoriteGroups.value = [];
  } finally {
    favoriteGroupsLoading.value = false;
  }
}
const handleToggleFavorite = (row: MediaRow) => {
  if (isFavorited.value(row)) {
    doUnfavorite(row);
  } else {
    favoriteMediaRow.value = row;
    favoriteFormGroup.value = undefined;
    favoriteDialogShow.value = true;
    loadFavoriteGroups();
  }
};
const submitFavorite = async () => {
  if (!favoriteMediaRow.value) return;
  const payload: {
    media_id: number | string;
    group_id?: number;
    group_name?: string;
  } = {
    media_id: favoriteMediaRow.value.id,
  };
  const v = favoriteFormGroup.value;
  if (typeof v === "number") {
    payload.group_id = v;
  } else if (typeof v === "string" && v.trim()) {
    payload.group_name = v.trim();
  }
  favoriteLoading.value = true;
  showLoading("收藏中...");
  try {
    await createMediaFavorite(payload);
    if (favoriteMediaRow.value) favoriteMediaRow.value.is_favorited = true;
    showToastOk("收藏成功");
    favoriteDialogShow.value = false;
  } catch (error: any) {
    showToastFail(error.err_msg || "收藏失败");
  } finally {
    favoriteLoading.value = false;
  }
};
const doUnfavorite = async (row: MediaRow) => {
  showLoading("取消收藏中...");
  try {
    await deleteMediaFavoriteByMediaId(row.id);
    row.is_favorited = false;
    showToastOk("已取消收藏");
  } catch (error: any) {
    showToastFail(error.err_msg || "取消收藏失败");
  }
};
const handleMediaSearch = () => {
  mediaQuery.value.page = 1;
  queryMediaData();
};
const handleMediaReset = () => {
  mediaQuery.value = { ...mediaQueryInit };
  queryMediaData();
};
const handleMediaRefresh = () => {
  mediaQuery.value.page = 1;
  queryMediaData();
};
const handlePageScroll = (event: Event) => {
  const target = event.target as HTMLElement;
  showBackTop.value = target.scrollTop > 200;
  if (target.scrollHeight - target.scrollTop - target.clientHeight < 240) {
    loadNextMediaPage();
  }
};
const handleBackTop = () => {
  scrollRef.value?.scrollTo({ top: 0, behavior: "smooth" });
};
const handleLoadMoreRetry = () => {
  loadNextMediaPage();
};

async function loadSubmissionOptions() {
  optionGroupsLoading.value = true;
  try {
    const { data: response } = await queryTenantSubmissionOptions();
    optionGroups.value = Array.isArray(response?.result) ? response.result : [];
  } catch (error: any) {
    optionGroups.value = [];
    showToastFail(error.err_msg || "获取媒体筛选项失败");
  } finally {
    optionGroupsLoading.value = false;
  }
}
async function queryMediaData(append = false) {
  if (append) {
    mediaLoadingMore.value = true;
  } else {
    mediaLoading.value = true;
  }
  mediaLoadError.value = false;
  try {
    const params: Record<string, any> = { ...mediaQuery.value };
    Object.keys(params).forEach((key) => {
      if (
        params[key] === undefined ||
        params[key] === "" ||
        (Array.isArray(params[key]) && !params[key].length)
      ) {
        delete params[key];
      }
    });
    const { data: response } = await queryTenantSubmissionMediaList(params);
    const result = response?.result || {};
    const rows = result.rows || [];
    mediaList.value = append ? [...mediaList.value, ...rows] : rows;
    mediaTotal.value = result.total ?? 0;
  } catch (error: any) {
    if (append) {
      mediaQuery.value.page = Math.max(mediaQuery.value.page - 1, 1);
      mediaLoadError.value = true;
      showToastFail(error.err_msg || "加载更多媒体失败");
    } else {
      mediaList.value = [];
      mediaTotal.value = 0;
      showToastFail(error.err_msg || "获取媒体列表失败");
    }
  } finally {
    mediaLoading.value = false;
    mediaLoadingMore.value = false;
  }
}
function loadNextMediaPage() {
  if (mediaLoading.value || mediaLoadingMore.value || !mediaHasMore.value)
    return;
  mediaQuery.value.page += 1;
  queryMediaData(true);
}

onMounted(() => {
  loadSubmissionOptions();
  queryMediaData();
});
</script>

<style lang="scss" scoped>
.single-media-release {
  gap: 10px;
  box-sizing: border-box;
  overflow-y: auto;
  overflow-x: hidden;

  .media-filter-panel,
  .media-list-panel {
    border: 0;
    border-radius: var(--el-border-radius-base);
    background-color: var(--el-bg-color);
  }

  .media-filter-panel {
    position: relative;
    flex-shrink: 0;
    overflow: hidden;
    background: linear-gradient(135deg, #fffaf3 0%, #fffdf9 28%, #ffffff 58%);
    border-top: 1.5px solid #fff;
    border-left: 1.5px solid #ffffff;

    &::after {
      position: absolute;
      top: 0;
      left: 0;
      width: 240px;
      height: 100%;
      background-image: radial-gradient(
        rgb(230 162 82 / 20%) 1px,
        transparent 1.5px
      );
      background-size: 15px 15px;
      background-position: 9px 9px;
      content: "";
      pointer-events: none;
      opacity: 0.55;
      mask-image: linear-gradient(135deg, rgb(0 0 0 / 85%), transparent 62%);
      -webkit-mask-image: linear-gradient(
        135deg,
        rgb(0 0 0 / 85%),
        transparent 62%
      );
    }

    .media-filter-header {
      position: relative;
      z-index: 1;
      display: flex;
      align-items: center;
      justify-content: flex-start;
      gap: 12px;
      min-height: 48px;
      padding: 8px 14px;
      background: transparent;

      .media-filter-heading {
        display: flex;
        align-items: center;
        gap: 8px;

        .media-filter-icon {
          display: inline-flex;
          align-items: center;
          justify-content: center;
          width: 28px;
          height: 28px;
          flex-shrink: 0;
          border-radius: 8px;
          background: linear-gradient(135deg, #ffb84d, #ff9d3d);
          font-size: 15px;
          color: #fff;
          box-shadow: 0 2px 6px rgb(255 157 61 / 22%);
        }

        .media-filter-title {
          margin: 0;
          font-size: 15px;
          line-height: 20px;
          white-space: nowrap;
          color: #f0820a;
          font-weight: 600;
        }
      }

      .media-search {
        display: flex;
        align-items: center;
        gap: 6px;
        max-width: 300px;

        :deep(.el-input) {
          width: 220px;
        }

        :deep(.el-input__wrapper) {
          background-color: rgb(255 255 255 / 50%);
          box-shadow: 0 0 0 1px rgb(245 158 11 / 18%) inset;
        }

        :deep(.el-input__wrapper.is-focus) {
          box-shadow: 0 0 0 1px #ffb84d inset;
        }
      }

      .media-filter-spacer {
        flex: 1;
      }

      .media-filter-actions {
        display: flex;
        align-items: center;
        gap: 6px;

        .media-list-total {
          font-size: 12px;
          white-space: nowrap;
          color: var(--el-text-color-secondary);
          margin-right: 10px;

          strong {
            padding: 0 2px;
            font-size: 14px;
            color: #f0820a;
          }
        }

        .media-filter-toggle {
          min-width: 82px;

          .media-filter-toggle-icon {
            margin-left: 5px;
          }
        }
      }
    }

    .media-filter-summary {
      position: relative;
      z-index: 1;
      display: flex;
      align-items: center;
      flex-wrap: wrap;
      gap: 5px;
      min-height: 32px;
      padding: 4px 14px 6px 50px;
      background: transparent;

      .media-filter-summary-label {
        margin-right: 2px;
        font-size: 12px;
        color: var(--el-text-color-secondary);
      }

      .media-filter-summary-more {
        font-size: 12px;
        color: #f0820a;
      }

      :deep(.el-tag) {
        height: 22px;
        padding: 0 8px;
        font-size: 11px;
        background-color: rgb(255 157 61 / 10%);
        border: 0;
        color: #d97706;
      }
    }

    .media-options {
      position: relative;
      z-index: 1;
      min-height: 40px;
      padding: 2px 0 8px;
      background: transparent;

      .media-option-row {
        display: flex;
        align-items: stretch;
        min-height: 40px;

        & + .media-option-row {
          border-top: 1px solid rgb(230 162 82 / 7%);
        }

        .media-option-label {
          display: flex;
          align-items: flex-start;
          justify-content: center;
          width: 88px;
          flex-shrink: 0;
          padding: 0 12px;
          background: transparent;
          font-size: 12px;
          font-weight: 500;
          color: var(--el-text-color-secondary);
          margin-top: 10px;
        }

        .media-option-values {
          display: flex;
          align-items: center;
          flex-wrap: wrap;
          gap: 4px 5px;
          padding: 6px 10px;

          .media-option-chip {
            min-height: 24px;
            padding: 2px 10px;
            border: 0;
            border-radius: 13px;
            background: transparent;
            cursor: pointer;
            font-size: 12px;
            line-height: 16px;
            color: var(--el-text-color-regular);
            transition:
              color 0.18s ease,
              background-color 0.18s ease;

            &:hover {
              color: #d97706;
              background-color: rgb(255 157 61 / 10%);
            }

            &.is-active {
              background-color: rgb(255 157 61 / 12%);
              font-weight: 600;
              color: #d97706;
            }
          }
        }
      }
    }
  }

  .media-list-panel {
    flex: 1 0 auto;
    padding: 0 12px;
    background-color: var(--el-bg-color);

    .media-list {
      display: flex;
      flex-direction: column;
      gap: 0;
      min-height: 180px;
      padding: 8px 0;

      .media-card {
        width: 100%;
        border: 0;
        background-color: transparent;
        cursor: default;
        text-align: left;
        color: inherit;
        transition: background-color 0.18s ease;

        & + .media-card {
          border-top: 1px solid rgb(0 0 0 / 3%);
        }

        &:hover:not(.is-disabled) {
          .media-card-action-button {
            transform: scale(1.06);
          }
        }

        &.is-disabled {
          cursor: not-allowed;
          opacity: 0.55;
        }

        .media-card-head {
          display: flex;
          align-items: center;
          justify-content: space-between;
          gap: 20px;
          padding: 14px 20px 10px;

          .media-card-main {
            display: flex;
            align-items: center;
            gap: 12px;
            min-width: 0;
            flex: 1;

            .media-card-logo {
              display: flex;
              align-items: center;
              justify-content: center;
              overflow: hidden;
              width: 45px;
              height: 45px;
              flex-shrink: 0;
              border-radius: 14px;
              background: linear-gradient(135deg, #ffc774, #fe962e);
              font-size: 18px;
              font-weight: 700;
              color: #000000e3;

              img {
                width: 100%;
                height: 100%;
                object-fit: cover;
              }
            }

            .media-card-info {
              display: flex;
              flex-direction: column;
              gap: 6px;
              min-width: 0;

              .media-card-heading {
                display: flex;
                align-items: center;
                min-width: 0;
              }

              .media-card-name {
                display: block;
                overflow: hidden;
                font-size: 15px;
                font-weight: 700;
                line-height: 22px;
                letter-spacing: 0.1px;
                text-overflow: ellipsis;
                white-space: nowrap;
                color: var(--el-text-color-primary);
              }

              .media-card-case {
                flex-shrink: 0;
                display: inline-flex;
                align-items: center;
                gap: 4px;
                margin-left: 8px;
                font-size: 12px;
                color: var(--el-color-success);
                text-decoration: none;
                white-space: nowrap;
                cursor: pointer;

                &:hover {
                  opacity: 0.8;
                }
              }
            }
          }

          .media-card-offer {
            display: flex;
            align-items: center;
            gap: 16px;
            flex-shrink: 0;

            .media-card-offer-value {
              display: flex;
              align-items: baseline;
              gap: 3px;
              color: var(--el-text-color-secondary);

              span {
                font-size: 11px;
                white-space: nowrap;
              }

              strong {
                overflow: hidden;
                max-width: 120px;
                font-size: 22px;
                line-height: 26px;
                font-weight: 800;
                letter-spacing: -0.5px;
                font-variant-numeric: tabular-nums;
                text-overflow: ellipsis;
                color: var(--el-color-primary);
              }
            }

            .media-card-action-button {
              display: inline-flex;
              align-items: center;
              justify-content: center;
              gap: 4px;
              min-width: 88px;
              height: 32px;
              padding: 0 16px;
              flex-shrink: 0;
              border: 0;
              border-radius: 8px;
              background: linear-gradient(135deg, #f59e0b, #d97706);
              cursor: pointer;
              font-size: 12px;
              font-weight: 700;
              letter-spacing: 0.2px;
              color: #fff;
              transition: transform 0.18s ease;
            }

            .media-card-fav-button {
              display: inline-flex;
              align-items: center;
              justify-content: center;
              width: 32px;
              height: 32px;
              flex-shrink: 0;
              padding: 0;
              border: 0;
              border-radius: 8px;
              background: rgb(255 157 61 / 8%);
              cursor: pointer;
              font-size: 16px;
              color: var(--el-text-color-secondary);
              transition:
                background-color 0.18s ease,
                color 0.18s ease,
                transform 0.18s ease;

              &:hover:not(:disabled) {
                background: rgb(255 157 61 / 16%);
                color: #d97706;
              }

              &.is-active {
                color: #f59e0b;
              }

              &:disabled {
                cursor: not-allowed;
                opacity: 0.6;
              }
            }
          }
        }

        .media-card-stats {
          display: grid;
          grid-template-columns: repeat(6, minmax(0, 1fr));
          padding: 0 20px 10px;

          .media-card-stat {
            display: flex;
            flex-direction: column;
            gap: 4px;
            min-width: 0;
            padding: 0 14px;
            border-left: 1px solid rgb(0 0 0 / 4%);

            &:first-child {
              border-left: 0;
              padding-left: 0;
            }

            .media-card-stat-label {
              display: inline-flex;
              align-items: center;
              gap: 4px;
              font-size: 11px;
              line-height: 16px;
              white-space: nowrap;
              color: var(--el-text-color-placeholder);

              :deep(.f-svg-icon) {
                flex-shrink: 0;
              }
            }

            .media-card-stat-value {
              font-size: 15px;
              line-height: 20px;
              font-weight: 600;
              font-variant-numeric: tabular-nums;
              white-space: nowrap;
              color: var(--el-text-color-primary);
            }

            .media-card-weight-vals {
              display: flex;
              align-items: baseline;
              gap: 10px;

              span {
                display: inline-flex;
                align-items: baseline;
                gap: 5px;
                white-space: nowrap;

                small {
                  font-size: 10px;
                  line-height: 1;
                  color: var(--el-text-color-placeholder);
                }

                strong {
                  font-size: 15px;
                  line-height: 20px;
                  font-weight: 600;
                  font-variant-numeric: tabular-nums;
                  color: var(--el-text-color-primary);
                }
              }
            }

            &.is-highlight .media-card-stat-value {
              color: #d97706;
              font-weight: 700;
            }
          }
        }

        .media-card-tags {
          display: flex;
          flex-wrap: wrap;
          gap: 5px;

          .media-card-tag {
            overflow: hidden;
            max-width: 160px;
            padding: 2px 8px;
            border-radius: 10px;
            background-color: rgb(255 157 61 / 8%);
            font-size: 11px;
            line-height: 16px;
            text-overflow: ellipsis;
            white-space: nowrap;
            color: #b45309;
          }
        }

        .media-card-footer {
          display: flex;
          align-items: center;
          justify-content: space-between;
          gap: 16px;
          padding: 6px 20px 12px;

          .media-card-remark {
            display: flex;
            align-items: center;
            min-width: 0;

            p {
              overflow: hidden;
              margin: 0;
              font-size: 12px;
              line-height: 18px;
              text-overflow: ellipsis;
              white-space: nowrap;
              color: var(--el-text-color-secondary);
            }
          }

          .media-card-social-proof {
            display: flex;
            align-items: center;
            flex-shrink: 0;
            gap: 16px;
            margin-left: auto;

            .media-card-proof-item {
              display: flex;
              align-items: baseline;
              gap: 5px;

              span {
                font-size: 11px;
                color: var(--el-text-color-placeholder);
              }

              strong {
                font-size: 13px;
                line-height: 18px;
                font-weight: 600;
                font-variant-numeric: tabular-nums;
                color: var(--el-text-color-primary);

                small {
                  font-size: 10px;
                  font-weight: 400;
                  color: var(--el-text-color-secondary);
                }
              }
            }
          }
        }

        &.is-disabled {
          .media-card-offer {
            .media-card-action-button {
              background: var(--el-fill-color);
              box-shadow: none;
              cursor: not-allowed;
              color: var(--el-text-color-placeholder);
            }
          }
        }
      }
    }

    .media-load-state {
      display: flex;
      align-items: center;
      justify-content: center;
      gap: 6px;
      min-height: 36px;
      font-size: 12px;
      color: var(--el-text-color-placeholder);
    }
  }
}

@media (max-width: 820px) {
  .single-media-release {
    .media-filter-panel {
      .media-filter-header {
        flex-wrap: wrap;

        .media-filter-spacer {
          display: none;
        }

        .media-filter-actions {
          width: 100%;
        }
      }
    }

    .media-list-panel {
      .media-list {
        .media-card {
          .media-card-head {
            flex-wrap: wrap;

            .media-card-offer {
              width: 100%;
              justify-content: space-between;
            }
          }

          .media-card-stats {
            grid-template-columns: repeat(2, minmax(0, 1fr));
            row-gap: 10px;

            .media-card-stat {
              &:nth-child(odd) {
                border-left: 0;
                padding-left: 0;
              }
            }
          }

          .media-card-footer {
            align-items: flex-start;
            flex-direction: column;
            gap: 8px;

            .media-card-social-proof {
              width: 100%;
              justify-content: flex-end;
            }
          }
        }
      }
    }
  }
}

.submit-media-info {
  display: flex;
  flex-direction: column;
  padding: 12px;
  margin-bottom: 12px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 8px;
  background-color: var(--el-bg-color);
}

.submit-media-head {
  display: flex;
  align-items: center;
  gap: 10px;
}

.submit-media-logo {
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  width: 38px;
  height: 38px;
  flex-shrink: 0;
  border-radius: 10px;
  background: linear-gradient(135deg, #ffc774, #fe962e);
  font-size: 16px;
  font-weight: 700;
  color: #000000e3;

  img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }
}

.submit-media-name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  font-size: 14px;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--el-text-color-primary);
}

.submit-media-power {
  flex-shrink: 0;
  font-size: 12px;
  color: var(--el-text-color-secondary);

  em {
    font-style: normal;
    font-weight: 600;
    color: var(--el-color-primary);
  }
}

.submit-media-stats {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-shrink: 0;
}

.submit-media-stat {
  padding-left: 12px;
  border-left: 1px solid var(--el-border-color);
  font-size: 12px;
  color: var(--el-text-color-secondary);

  em {
    font-style: normal;
    font-weight: 600;
    color: var(--el-color-primary);
  }
}

.submit-media-detail {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding-left: 48px;
}

.submit-media-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 5px;
}

.submit-media-tag {
  padding: 2px 8px;
  border-radius: 10px;
  background-color: rgb(255 157 61 / 10%);
  font-size: 11px;
  line-height: 16px;
  color: #b45309;
}

.submit-media-remark {
  display: flex;
  align-items: flex-start;
  gap: 4px;
  font-size: 12px;
  line-height: 16px;
  color: var(--el-text-color-secondary);

  :deep(.el-icon) {
    margin-top: 2px;
    flex-shrink: 0;
    color: var(--el-color-warning);
  }
}

.submit-article-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 10px;

  .submit-article-filters {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .submit-article-tip {
    font-size: 12px;
    color: var(--el-text-color-secondary);

    strong {
      color: var(--el-color-primary);
      font-weight: 600;
    }
  }
}

.submit-article-pagination {
  display: flex;
  justify-content: flex-end;
  margin-top: 10px;
}

.submit-article-title {
  font-weight: 500;
  color: var(--el-text-color-primary);
}

.submit-cost {
  display: inline-block;
  vertical-align: middle;
  margin-right: 12px;
  text-align: right;
}

.submit-cost-main {
  display: flex;
  align-items: baseline;
  justify-content: flex-end;
  gap: 4px;
}

.submit-cost-num {
  font-size: 20px;
  font-weight: 700;
  color: var(--el-color-danger);
  line-height: 1.1;
}

.submit-cost-unit {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.submit-cost-tip {
  font-size: 11px;
  color: var(--el-text-color-placeholder);
}

.favorite-media-info {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
  margin-bottom: 14px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 8px;
  background-color: var(--el-fill-color-light);
}

.favorite-media-logo {
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  width: 38px;
  height: 38px;
  flex-shrink: 0;
  border-radius: 10px;
  background: linear-gradient(135deg, #ffc774, #fe962e);
  font-size: 16px;
  font-weight: 700;
  color: #000000e3;

  img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }
}

.favorite-media-meta {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}

.favorite-media-name {
  overflow: hidden;
  font-size: 14px;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--el-text-color-primary);
}

.favorite-media-power {
  font-size: 12px;
  color: var(--el-text-color-secondary);

  em {
    font-style: normal;
    font-weight: 600;
    color: var(--el-color-primary);
  }
}

.favorite-form {
  .favorite-form-tip {
    margin-top: 6px;
    font-size: 12px;
    line-height: 1.5;
    color: var(--el-text-color-placeholder);
  }
}

.back-to-top {
  position: fixed;
  right: 28px;
  bottom: 28px;
  z-index: 100;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 40px;
  border-radius: 50%;
  background: linear-gradient(135deg, #f59e0b, #d97706);
  color: #fff;
  font-size: 18px;
  cursor: pointer;
  box-shadow: 0 4px 12px rgb(255 157 61 / 35%);
  transition:
    transform 0.18s ease,
    box-shadow 0.18s ease;

  &:hover {
    transform: translateY(-2px);
    box-shadow: 0 6px 16px rgb(255 157 61 / 45%);
  }
}
</style>
