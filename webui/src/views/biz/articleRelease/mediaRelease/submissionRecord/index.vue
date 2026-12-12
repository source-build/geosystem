<template>
  <div class="vertical-layout page-table-layout">
    <div class="inline-form mb-10 flex">
      <el-form :inline="true" size="small">
        <el-form-item label="订单号">
          <el-input
            v-model="queryParams.order_no"
            placeholder="请输入订单号"
            clearable
            style="width: 190px"
            @clear="handleSearch"
            @keyup.enter.native="handleSearch"
          />
        </el-form-item>
        <el-form-item label="状态">
          <el-select
            v-model="queryParams.status"
            placeholder="全部"
            clearable
            style="width: 120px"
            @change="handleSearch"
          >
            <el-option
              v-for="s in orderStatusOptions"
              :key="s.value"
              :label="s.label"
              :value="s.value"
            />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" icon="Search" @click="handleSearch"
            >搜索</el-button
          >
          <el-button icon="Refresh" @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>
      <div class="flex-1"></div>
    </div>

    <div class="main">
      <div class="content">
        <div class="container-head justify-between mb-[10px]">
          <div class="container-head-column">
            <h5 class="container-label !mb-0">投稿记录</h5>
          </div>
          <div class="container-head-actions flex items-center">
            <el-button
              icon="RefreshRight"
              circle
              size="small"
              @click="queryListData"
            />
          </div>
        </div>

        <el-table
          v-loading="loading"
          :data="dataList"
          :cell-style="{ padding: '5px 0' }"
          size="small"
          row-key="id"
        >
          <el-table-column type="expand" fixed="left">
            <template #default="{ row }">
              <div class="order-items">
                <div class="order-items-title"
                  >订单明细（{{ (row.items || []).length }} 篇）</div
                >
                <el-table
                  :data="row.items || []"
                  size="small"
                  :cell-style="{ padding: '4px 0' }"
                >
                  <el-table-column
                    label="文章"
                    min-width="180"
                    show-overflow-tooltip
                  >
                    <template #default="{ row: item }">
                      <el-link
                        type="primary"
                        underline="never"
                        class="article-title-link"
                        @click="openArticleDetail(item.article_id)"
                        ><span style="font-size: 12px">{{
                          item.article_title || `文章#${item.article_id}`
                        }}</span></el-link
                      >
                    </template>
                  </el-table-column>
                  <el-table-column
                    label="篇数算力"
                    prop="power"
                    width="90"
                    align="center"
                  />
                  <el-table-column label="稿件状态" width="90" align="center">
                    <template #default="{ row: item }">
                      <span
                        class="status-badge"
                        :class="itemStatusBadge(item.status)"
                        >{{ itemStatusLabel(item.status) }}</span
                      >
                    </template>
                  </el-table-column>
                  <el-table-column
                    label="发稿地址"
                    min-width="110"
                    show-overflow-tooltip
                  >
                    <template #default="{ row: item }">
                      <el-link
                        v-if="item.publish_url"
                        :href="item.publish_url"
                        target="_blank"
                        type="primary"
                        underline="never"
                        ><span class="text-[12px]">查看稿件</span></el-link
                      >
                      <span v-else>-</span>
                    </template>
                  </el-table-column>
                  <el-table-column label="发布时间" width="150" align="center">
                    <template #default="{ row: item }">{{
                      formatDateTime(item.publish_time)
                    }}</template>
                  </el-table-column>
                  <el-table-column label="总耗时" width="110" align="center">
                    <template #default="{ row: item }">{{
                      durationText(item.publish_time, row.claim_at)
                    }}</template>
                  </el-table-column>
                  <el-table-column
                    label="审核消息"
                    min-width="130"
                    show-overflow-tooltip
                  >
                    <template #default="{ row: item }"
                      ><span style="color: var(--el-color-danger)">{{
                        item.refund_remark || "-"
                      }}</span></template
                    >
                  </el-table-column>
                </el-table>
              </div>
            </template>
          </el-table-column>
          <el-table-column
            label="订单号"
            prop="order_no"
            width="190"
            show-overflow-tooltip
          >
            <template #default="{ row }">
              <span class="font-medium">{{ row.order_no }}</span>
            </template>
          </el-table-column>
          <el-table-column
            label="投稿媒体"
            min-width="140"
            show-overflow-tooltip
          >
            <template #default="{ row }">
              <el-link
                v-if="row.media_site_url"
                :href="row.media_site_url"
                target="_blank"
                type="primary"
                underline="never"
                ><span class="text-[12px]">{{
                  row.media_name || `媒体#${row.media_id}`
                }}</span></el-link
              >
              <span v-else>{{ row.media_name || `媒体#${row.media_id}` }}</span>
            </template>
          </el-table-column>
          <el-table-column
            label="总算力"
            prop="power"
            width="90"
            align="center"
          />
          <el-table-column label="篇数" width="70" align="center">
            <template #default="{ row }">{{ row.article_count }}</template>
          </el-table-column>
          <el-table-column label="已发布" width="70" align="center">
            <template #default="{ row }">{{
              row.published_article_count
            }}</template>
          </el-table-column>
          <el-table-column label="稿件状态" width="100" align="center">
            <template #default="{ row }">
              <span
                class="status-badge"
                :class="orderStatusBadge(row.status)"
                >{{ orderStatusLabel(row.status) }}</span
              >
            </template>
          </el-table-column>
          <el-table-column label="状态说明" width="100" align="center">
            <template #default="{ row }">
              <span>{{ orderCompletion(row) || "-" }}</span>
            </template>
          </el-table-column>
          <el-table-column label="下单时间" width="160" align="center">
            <template #default="{ row }">{{
              formatDateTime(row.created_at)
            }}</template>
          </el-table-column>
          <el-table-column label="完成时间" width="160" align="center">
            <template #default="{ row }">{{
              formatDateTime(row.complete_at)
            }}</template>
          </el-table-column>
          <el-table-column
            label="备注"
            prop="remark"
            min-width="130"
            show-overflow-tooltip
          >
            <template #default="{ row }">{{ row.remark || "-" }}</template>
          </el-table-column>
        </el-table>

        <div class="footer-pagination-container">
          <el-pagination
            size="small"
            v-model:current-page="queryParams.page"
            v-model:page-size="queryParams.page_size"
            :page-sizes="[10, 20, 30, 50]"
            layout="total, sizes, prev, pager, next, jumper"
            :total="dataListTotal"
            @size-change="() => queryListData()"
            @current-change="() => queryListData()"
          />
        </div>
      </div>
    </div>

    <ArticlePreviewDialog
      v-model="articlePreviewShow"
      :article-id="currentArticleId"
    />
  </div>
</template>

<script setup lang="ts" name="submissionRecord">
import { dayjs } from "element-plus";
import { querySubmissionOrderList } from "@/api/biz/submissionSingleMediaOrder";
import ArticlePreviewDialog from "@/components/ArticlePreviewDialog/index.vue";

const loading = ref(false);
const dataList = ref<any[]>([]);
const dataListTotal = ref(0);

const queryParams = ref({
  order_no: "",
  status: undefined as number | undefined,
  page: 1,
  page_size: 10,
});

const orderStatusOptions = [
  { label: "已发布", value: 3 },
  { label: "已退单", value: 4 },
] as const;

const orderStatusLabel = (s: number) =>
  (
    ({ 1: "待处理", 2: "处理中", 3: "已完成", 4: "已退单" }) as Record<
      number,
      string
    >
  )[s] || "-";
const orderStatusBadge = (s: number) =>
  (
    ({
      1: "is-warning",
      2: "is-pending",
      3: "is-published",
      4: "is-rejected",
    }) as Record<number, string>
  )[s] || "is-pending";
const itemStatusLabel = (s: number) =>
  (({ 1: "待发布", 2: "已发布", 3: "已退单" }) as Record<number, string>)[s] ||
  "-";
const itemStatusBadge = (s: number) =>
  (
    ({ 1: "is-warning", 2: "is-published", 3: "is-rejected" }) as Record<
      number,
      string
    >
  )[s] || "is-pending";

const orderCompletion = (row: any) => {
  const items = row.items || [];
  if (!items.length) return "";
  if (items.every((it: any) => it.status === 2)) return "全部完成";
  if (items.every((it: any) => it.status === 3)) return "全部退单";
  if (row.status === 3 && items.some((it: any) => it.status === 3))
    return "部分退单";
  return "";
};

const formatDateTime = (iso?: string) =>
  iso ? iso.replace("T", " ").slice(0, 16) : "-";

const durationText = (publishTime?: string, claimAt?: string) => {
  if (!publishTime || !claimAt) return "";
  const ms = dayjs(publishTime).diff(claimAt);
  if (Number.isNaN(ms) || ms < 0) return "";
  const sec = Math.floor(ms / 1000);
  const d = Math.floor(sec / 86400);
  const h = Math.floor((sec % 86400) / 3600);
  const m = Math.floor((sec % 3600) / 60);
  const s = sec % 60;
  if (d > 0) return `${d}天${h}时`;
  if (h > 0) return `${h}时${m}分`;
  if (m > 0) return `${m}分${s}秒`;
  return `${s}秒`;
};

const articlePreviewShow = ref(false);
const currentArticleId = ref<number | string>("");
const openArticleDetail = (id?: number) => {
  if (!id) return;
  currentArticleId.value = id;
  articlePreviewShow.value = true;
};

const handleSearch = () => {
  queryParams.value.page = 1;
  queryListData();
};
const handleReset = () => {
  queryParams.value = {
    order_no: "",
    status: undefined,
    page: 1,
    page_size: 10,
  };
  queryListData();
};

const parseOrderItems = (raw: any): any[] => {
  if (Array.isArray(raw)) return raw;
  if (typeof raw === "string" && raw) {
    try {
      const parsed = JSON.parse(raw);
      return Array.isArray(parsed) ? parsed : [];
    } catch {
      return [];
    }
  }
  return [];
};

async function queryListData() {
  loading.value = true;
  try {
    const params: any = { ...queryParams.value };
    Object.keys(params).forEach((key) => {
      if (params[key] === undefined || params[key] === "") delete params[key];
    });
    const { data: response } = await querySubmissionOrderList(params);
    const result = response?.result || {};
    const rows = result.rows || [];
    for (const row of rows) {
      row.items = parseOrderItems(row.items);
    }
    dataList.value = rows;
    dataListTotal.value = result.total ?? 0;
  } catch (error: any) {
    showToastFail(error.err_msg || "获取投稿记录失败");
    dataList.value = [];
    dataListTotal.value = 0;
  } finally {
    loading.value = false;
  }
}

onMounted(() => {
  queryListData();
});
</script>

<style lang="scss" scoped>
.font-medium {
  font-weight: 500;
  color: var(--el-text-color-primary);
}

.status-badge {
  display: inline-block;
  font-size: 12px;
  color: #fff;

  &.is-pending {
    color: var(--el-color-primary);
  }

  &.is-published {
    color: var(--el-color-success);
  }

  &.is-warning {
    color: var(--el-color-warning);
  }

  &.is-rejected {
    color: var(--el-color-danger);
  }
}

.order-items {
  padding: 4px 16px 10px 50px;

  .order-items-title {
    margin-bottom: 6px;
    font-size: 12px;
    font-weight: 500;
    color: var(--el-text-color-secondary);
  }

  :deep(.el-table) {
    font-size: 12px;
  }
}
</style>
