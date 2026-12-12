<template>
  <div class="vertical-layout page-table-layout">
    <div class="performance-bar mb-10">
      <div class="perf-cell is-published">
        <span class="perf-num">{{ performance.published?.today ?? 0 }}</span>
        <span class="perf-label">今日发稿</span>
      </div>
      <div class="perf-cell is-published">
        <span class="perf-num">{{ performance.published?.week ?? 0 }}</span>
        <span class="perf-label">本周发稿</span>
      </div>
      <div class="perf-cell is-published">
        <span class="perf-num">{{ performance.published?.month ?? 0 }}</span>
        <span class="perf-label">本月发稿</span>
      </div>
      <div class="perf-divider"></div>
      <div class="perf-cell is-claimed">
        <span class="perf-num">{{ performance.claimed?.today ?? 0 }}</span>
        <span class="perf-label">今日认领</span>
      </div>
      <div class="perf-cell is-claimed">
        <span class="perf-num">{{ performance.claimed?.week ?? 0 }}</span>
        <span class="perf-label">本周认领</span>
      </div>
      <div class="perf-cell is-claimed">
        <span class="perf-num">{{ performance.claimed?.month ?? 0 }}</span>
        <span class="perf-label">本月认领</span>
      </div>
      <div class="perf-divider"></div>
      <div class="perf-cell is-processing">
        <span class="perf-num">{{ performance.processing_count ?? 0 }}</span>
        <span class="perf-label">处理中</span>
      </div>
      <div class="perf-cell is-pending">
        <span class="perf-num">{{
          performance.pending_publish_count ?? 0
        }}</span>
        <span class="perf-label">待发布</span>
      </div>
    </div>

    <div class="main">
      <div class="content" style="padding-top: 0">
        <div class="order-tabs-bar mb-[10px]">
          <el-tabs v-model="activeTab" @tab-change="handleTabChange">
            <el-tab-pane name="all">
              <template #label>
                <el-badge
                  :value="claimCount"
                  :hidden="claimCount <= 0"
                  :max="99"
                  type="danger"
                  class="claim-tab-badge"
                >
                  <span>全部订单</span>
                </el-badge>
              </template>
            </el-tab-pane>
            <el-tab-pane name="mine">
              <template #label>
                <el-badge
                  :value="myCount"
                  :hidden="myCount <= 0"
                  :max="99"
                  type="warning"
                  class="claim-tab-badge"
                >
                  <span>我的订单</span>
                </el-badge>
              </template>
            </el-tab-pane>
          </el-tabs>
          <div class="tabs-filter flex items-center gap-[8px]">
            <el-input
              v-model="queryParams.order_no"
              placeholder="订单号"
              clearable
              size="small"
              style="width: 140px"
              @clear="handleSearch"
              @keyup.enter.native="handleSearch"
            />
            <el-select
              v-model="queryParams.status"
              placeholder="状态"
              clearable
              size="small"
              style="width: 100px"
              @change="handleSearch"
            >
              <el-option
                v-for="s in orderStatusOptions"
                :key="s.value"
                :label="s.label"
                :value="s.value"
              />
            </el-select>
            <el-button
              type="primary"
              icon="Search"
              size="small"
              @click="handleSearch"
              >搜索</el-button
            >
            <el-button icon="Refresh" size="small" @click="handleReset"
              >重置</el-button
            >
            <el-button
              icon="RefreshRight"
              circle
              size="small"
              @click="handleRefresh"
            />
          </div>
        </div>

        <el-table
          ref="mainTableRef"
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
                        ><span style="font-size: 12px; color: #333">{{
                          item.article_title || `文章#${item.article_id}`
                        }}</span></el-link
                      >
                    </template>
                  </el-table-column>
                  <el-table-column
                    label="本篇算力"
                    prop="power"
                    width="90"
                    align="center"
                  >
                    <template #default="{ row: item }"
                      ><span>{{ item.power }}</span></template
                    >
                  </el-table-column>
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
                  <el-table-column label="账号密码" min-width="180">
                    <template #default="{ row: item }">
                      <div
                        v-if="
                          row.claim_user_id === userInfo.id &&
                          parseAccount(item.publish_account)
                        "
                        class="flex flex-col leading-[1.5]"
                      >
                        <span
                          >账号：{{
                            parseAccount(item.publish_account).account
                          }}</span
                        >
                        <span
                          >密码：{{
                            revealedAccountIds.has(item.id)
                              ? parseAccount(item.publish_account).password
                              : "••••••"
                          }}
                          <el-icon
                            class="cursor-pointer align-middle ml-[2px]"
                            style="color: var(--el-color-primary)"
                            @click="toggleAccountReveal(item.id)"
                          >
                            <Hide v-if="revealedAccountIds.has(item.id)" />
                            <View v-else />
                          </el-icon>
                        </span>
                      </div>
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
                    label="退单原因"
                    min-width="130"
                    show-overflow-tooltip
                  >
                    <template #default="{ row: item }">{{
                      item.refund_remark
                    }}</template>
                  </el-table-column>
                  <el-table-column
                    label="操作"
                    width="160"
                    align="center"
                    fixed="right"
                  >
                    <template #default="{ row: item }">
                      <el-button
                        size="small"
                        link
                        type="primary"
                        @click="openArticleInfo(item.article_id)"
                        >文章</el-button
                      >
                      <template
                        v-if="
                          activeTab === 'mine' &&
                          item.status === 1 &&
                          row.claim_user_id === userInfo.id
                        "
                      >
                        <el-button
                          size="small"
                          link
                          type="primary"
                          @click="openPublish(item, row.media_name)"
                          >发稿</el-button
                        >
                        <el-button
                          size="small"
                          link
                          type="danger"
                          @click="handleRefundItem(item)"
                          >退单</el-button
                        >
                      </template>
                    </template>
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
          <el-table-column label="站点预计发稿时间" width="130" align="center">
            <template #default="{ row }">{{
              formatPublishDuration(row.media_publish_duration)
            }}</template>
          </el-table-column>
          <el-table-column label="站点出稿率" width="90" align="center">
            <template #default="{ row }">{{
              row.media_publish_rate != null
                ? row.media_publish_rate + "%"
                : "-"
            }}</template>
          </el-table-column>
          <el-table-column label="剩余时间" width="120" align="center">
            <template #default="{ row }">
              <span
                :style="
                  remainingTime(row).startsWith('超时')
                    ? 'color: var(--el-color-danger); font-weight: 500;'
                    : ''
                "
                >{{ remainingTime(row) }}</span
              >
            </template>
          </el-table-column>
          <el-table-column label="篇数" width="70" align="center">
            <template #default="{ row }">{{ row.article_count }}</template>
          </el-table-column>
          <el-table-column label="已发布" width="70" align="center">
            <template #default="{ row }">{{
              row.published_article_count
            }}</template>
          </el-table-column>
          <el-table-column
            label="总算力"
            prop="power"
            width="90"
            align="center"
          >
            <template #default="{ row }"
              ><span>{{ row.power }}</span></template
            >
          </el-table-column>
          <el-table-column label="状态" width="100" align="center">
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
          <el-table-column label="下单时间" width="150" align="center">
            <template #default="{ row }">{{
              formatDateTime(row.created_at)
            }}</template>
          </el-table-column>
          <el-table-column label="认领时间" width="150" align="center">
            <template #default="{ row }">
              <span v-if="row.claim_at">{{
                formatDateTime(row.claim_at)
              }}</span>
            </template>
          </el-table-column>
          <el-table-column label="认领人" min-width="120" align="center">
            <template #default="{ row }">
              <div
                v-if="row.claim_user"
                class="flex items-center justify-center gap-[6px]"
              >
                <f-image
                  :src="row.claim_user.avatar"
                  adminAvatar
                  class="w-[20px] h-[20px] rounded-full flex-shrink-0"
                />
                <span>{{ row.claim_user.nick_name || "-" }}</span>
              </div>
              <span v-else>-</span>
            </template>
          </el-table-column>
          <el-table-column
            label="备注"
            prop="remark"
            min-width="130"
            show-overflow-tooltip
          >
            <template #default="{ row }">{{ row.remark }}</template>
          </el-table-column>
          <el-table-column
            label="操作"
            :width="activeTab === 'mine' ? 120 : 80"
            align="center"
            fixed="right"
          >
            <template #default="{ row }">
              <div class="flex justify-center">
                <el-button
                  v-if="row.status === 1"
                  size="small"
                  link
                  type="primary"
                  @click="handleClaim(row)"
                  >认领</el-button
                >
                <template
                  v-else-if="
                    activeTab === 'mine' && row.claim_user_id === userInfo.id
                  "
                >
                  <el-button
                    v-if="canRefundOrder(row)"
                    size="small"
                    link
                    type="danger"
                    @click="handleRefundOrder(row)"
                    >退单</el-button
                  >
                  <el-button
                    size="small"
                    link
                    type="primary"
                    @click="handleViewUser(row)"
                    >查用户</el-button
                  >
                </template>
              </div>
            </template>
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
      member
    />

    <el-dialog
      v-model="userDialogShow"
      title="下单用户"
      append-to-body
      align-center
      width="420px"
      destroy-on-close
    >
      <div v-loading="userLoading" class="flex items-center gap-[12px]">
        <f-image
          :src="orderUser.avatar"
          adminAvatar
          class="w-[48px] h-[48px] rounded-full flex-shrink-0"
        />
        <div class="flex flex-col gap-[4px]">
          <span class="text-[15px] font-medium">{{
            orderUser.nick_name || orderUser.name || "-"
          }}</span>
          <span class="text-[13px] text-[var(--el-text-color-secondary)]"
            >PID:{{ orderUser.platform_id || "-" }}</span
          >
        </div>
      </div>
    </el-dialog>

    <el-dialog
      v-model="publishDialogShow"
      title="明细发稿"
      append-to-body
      align-center
      width="480px"
      destroy-on-close
    >
      <el-form
        ref="publishFormRef"
        :model="publishForm"
        :rules="publishRules"
        label-width="auto"
      >
        <el-form-item label="发稿地址" prop="publish_url">
          <el-input
            v-model="publishForm.publish_url"
            placeholder="请输入发稿地址（稿件链接）"
            clearable
          />
        </el-form-item>
        <el-row>
          <el-col :span="12">
            <el-form-item label="发稿账号">
              <div class="flex items-center gap-[8px] w-full">
                <el-input
                  v-model="publishForm.account"
                  placeholder="选填"
                  class="flex-1"
                />
                <el-button
                  text
                  type="primary"
                  size="small"
                  @click="openAccountPicker"
                  >选择</el-button
                >
              </div>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="发稿密码">
              <el-input v-model="publishForm.password" placeholder="选填" />
            </el-form-item>
          </el-col>
        </el-row>
      </el-form>
      <template #footer>
        <el-button @click="publishDialogShow = false">取消</el-button>
        <el-button type="primary" @click="submitPublish">确认发稿</el-button>
      </template>
    </el-dialog>

    <el-dialog
      v-model="accountPickerShow"
      title="选择账号密码"
      append-to-body
      align-center
      width="640px"
      destroy-on-close
    >
      <div class="mb-[10px] flex items-center">
        <el-input
          v-model="accountQuery.site_name"
          placeholder="搜索站点名称"
          clearable
          size="small"
          style="width: 200px"
          @clear="handleAccountSearch"
          @keyup.enter.native="handleAccountSearch"
        />
        <el-button
          type="primary"
          size="small"
          class="ml-[8px]"
          @click="handleAccountSearch"
          >搜索</el-button
        >
      </div>
      <el-table
        v-loading="accountLoading"
        :data="accountList"
        size="small"
        max-height="360"
        row-key="id"
      >
        <el-table-column
          label="站点名称"
          prop="site_name"
          min-width="140"
          show-overflow-tooltip
        />
        <el-table-column
          label="账号"
          prop="account"
          min-width="120"
          show-overflow-tooltip
        />
        <el-table-column
          label="密码"
          prop="password"
          min-width="110"
          show-overflow-tooltip
        />
        <el-table-column label="操作" width="80" align="center">
          <template #default="{ row }">
            <el-button
              size="small"
              link
              type="primary"
              @click="pickAccount(row)"
              >选择</el-button
            >
          </template>
        </el-table-column>
      </el-table>
      <div class="footer-pagination-container">
        <el-pagination
          size="small"
          v-model:current-page="accountQuery.page"
          v-model:page-size="accountQuery.page_size"
          :page-sizes="[10, 20, 30]"
          layout="total, prev, pager, next"
          :total="accountTotal"
          @size-change="loadAccountList"
          @current-change="loadAccountList"
        />
      </div>
    </el-dialog>

    <el-dialog
      v-model="articleInfoShow"
      title="文章详情"
      append-to-body
      align-center
      width="640px"
      destroy-on-close
    >
      <el-descriptions
        v-loading="articleInfoLoading"
        :column="2"
        border
        size="small"
      >
        <el-descriptions-item label="标题" :span="2">{{
          articleInfo.title || "-"
        }}</el-descriptions-item>
        <el-descriptions-item
          label="原始标题"
          :span="2"
          v-if="articleInfo.title_rewritten"
          >{{ articleInfo.original_title || "-" }}</el-descriptions-item
        >
        <el-descriptions-item label="主关键词">{{
          articleInfo.keyword_text || "-"
        }}</el-descriptions-item>
        <el-descriptions-item label="品牌命中词">{{
          articleInfo.brand_keywords || "-"
        }}</el-descriptions-item>
        <el-descriptions-item label="文章来源">{{
          articleInfo.source === 1 ? "手动创作" : "AI创作"
        }}</el-descriptions-item>
        <el-descriptions-item label="重写标题">{{
          articleInfo.title_rewritten ? "是" : "否"
        }}</el-descriptions-item>
        <el-descriptions-item label="累计投稿">{{
          articleInfo.total_submission_count ?? 0
        }}</el-descriptions-item>
        <el-descriptions-item label="创建时间">{{
          formatDateTime(articleInfo.created_at)
        }}</el-descriptions-item>
      </el-descriptions>
    </el-dialog>
  </div>
</template>

<script setup lang="ts" name="singleSubmissionOrder">
import { dayjs, ElMessageBox } from "element-plus";
import {
  queryTenantMemberSubmissionOrderList,
  claimSubmissionOrder,
  publishSubmissionOrder,
  queryOrderCounts,
  queryPerformance,
  refundSubmissionItem,
  refundSubmissionOrder,
  queryOrderUserInfo,
} from "@/api/biz/submissionSingleMediaOrder";
import ArticlePreviewDialog from "@/components/ArticlePreviewDialog/index.vue";
import { getLocalStoreUserInfo } from "@/utils/auth";
import { queryAccountPasswordList } from "@/api/biz/accountPassword";
import { getArticleDetailMember } from "@/api/biz/article";

const loading = ref(false);
const dataList = ref<any[]>([]);
const dataListTotal = ref(0);
const userInfo = getLocalStoreUserInfo();

const activeTab = ref<"all" | "mine">("mine");
const queryParams = ref({
  order_no: "",
  status: undefined as number | undefined,
  mine: true,
  page: 1,
  page_size: 10,
});

const orderStatusOptions = [
  { label: "待认领", value: 1 },
  { label: "处理中", value: 2 },
  { label: "已完成", value: 3 },
  { label: "已退单", value: 4 },
] as const;

const orderStatusLabel = computed(() => {
  const map: Record<number, string> = {
    1: "待认领",
    2: "处理中",
    3: "已完成",
    4: "已退单",
  };
  return (s: number) => map[s] || "-";
});
const orderStatusBadge = computed(() => {
  const map: Record<number, string> = {
    1: "is-claim",
    2: "is-pending",
    3: "is-published",
    4: "is-rejected",
  };
  return (s: number) => map[s] || "is-claim";
});
const itemStatusLabel = computed(() => {
  const map: Record<number, string> = { 1: "待发布", 2: "已发布", 3: "已退单" };
  return (s: number) => map[s] || "-";
});
const itemStatusBadge = computed(() => {
  const map: Record<number, string> = {
    1: "is-pending",
    2: "is-published",
    3: "is-rejected",
  };
  return (s: number) => map[s] || "is-pending";
});

const orderCompletion = computed(() => (row: any) => {
  const items = row.items || [];
  if (!items.length) return "";
  if (items.every((it: any) => it.status === 2)) return "全部完成";
  if (items.every((it: any) => it.status === 3)) return "全部退单";
  if (row.status === 3 && items.some((it: any) => it.status === 3))
    return "部分退单";
  return "";
});

const formatDateTime = computed(
  () => (iso?: string) => (iso ? dayjs(iso).format("YYYY-MM-DD HH:mm") : "-"),
);

const formatPublishDuration = computed(() => (seconds?: number) => {
  if (seconds == null) return "-";
  if (seconds < 3600) return Math.ceil(seconds / 60) + "分钟";
  if (seconds < 86400) return Math.ceil((seconds / 3600) * 10) / 10 + "小时";
  return Math.ceil((seconds / 86400) * 10) / 10 + "天";
});

const formatSec = (sec: number) => {
  const d = Math.floor(sec / 86400);
  const h = Math.floor((sec % 86400) / 3600);
  const m = Math.floor((sec % 3600) / 60);
  const parts: string[] = [];
  if (d > 0) parts.push(`${d}天`);
  if (h > 0) parts.push(`${h}小时`);
  if (m > 0) parts.push(`${m}分`);
  return parts.length ? parts.join("") : "0分";
};

const remainingTime = computed(() => (row: any) => {
  if (row.status !== 2 || !row.claim_at || !row.media_publish_duration)
    return "-";
  const elapsedSec = dayjs().diff(dayjs(row.claim_at), "second");
  const remainingSec = row.media_publish_duration - elapsedSec;
  if (remainingSec <= 0) return "超时 " + formatSec(Math.abs(remainingSec));
  return "剩 " + formatSec(remainingSec);
});

const parseAccount = computed(() => (val: any) => {
  if (!val) return null;
  let obj: any = val;
  if (typeof obj === "string") {
    try {
      obj = JSON.parse(obj);
      if (typeof obj === "string") obj = JSON.parse(obj);
    } catch {
      return null;
    }
  }
  if (!obj || typeof obj !== "object") return null;
  const account = obj.account || "";
  const password = obj.password || "";
  return account || password ? { account, password } : null;
});
const revealedAccountIds = ref<Set<any>>(new Set());
const toggleAccountReveal = (id: any) => {
  const s = new Set(revealedAccountIds.value);
  if (s.has(id)) s.delete(id);
  else s.add(id);
  revealedAccountIds.value = s;
};

const durationText = computed(
  () => (publishTime?: string, claimAt?: string) => {
    if (!publishTime || !claimAt) return "-";
    const ms = dayjs(publishTime).diff(claimAt);
    if (Number.isNaN(ms) || ms < 0) return "-";
    const sec = Math.floor(ms / 1000);
    const d = Math.floor(sec / 86400);
    const h = Math.floor((sec % 86400) / 3600);
    const m = Math.floor((sec % 3600) / 60);
    const s = sec % 60;
    if (d > 0) return `${d}天${h}时`;
    if (h > 0) return `${h}时${m}分`;
    if (m > 0) return `${m}分${s}秒`;
    return `${s}秒`;
  },
);

const articlePreviewShow = ref(false);
const currentArticleId = ref<number | string>("");
const openArticleDetail = (id?: number) => {
  if (!id) return;
  currentArticleId.value = id;
  articlePreviewShow.value = true;
};

const articleInfoShow = ref(false);
const articleInfoLoading = ref(false);
const articleInfo = ref<any>({});
const openArticleInfo = async (id?: number) => {
  if (!id) return;
  articleInfoShow.value = true;
  articleInfoLoading.value = true;
  articleInfo.value = {};
  try {
    const { data: res } = await getArticleDetailMember(id);
    articleInfo.value = res?.result || {};
  } catch {
    showToastError("获取文章详情失败");
  } finally {
    articleInfoLoading.value = false;
  }
};

const handleSearch = () => {
  queryParams.value.page = 1;
  queryListData();
  loadClaimCount();
};
const handleTabChange = (name: string | number) => {
  queryParams.value.mine = name === "mine";
  queryParams.value.page = 1;
  queryListData();
};
const handleReset = () => {
  queryParams.value = {
    order_no: "",
    status: undefined,
    mine: activeTab.value === "mine",
    page: 1,
    page_size: 10,
  };
  queryListData();
  loadClaimCount();
};

const claimCount = ref(0);
const myCount = ref(0);
const performance = ref<any>({});
const loadClaimCount = async () => {
  const [countsR, perfR] = await Promise.allSettled([
    queryOrderCounts(),
    queryPerformance(),
  ]);
  if (countsR.status === "fulfilled") {
    const r = countsR.value?.data?.result || {};
    claimCount.value = r.pending_claim_count ?? 0;
    myCount.value = r.my_processing_count ?? 0;
  } else {
    claimCount.value = 0;
    myCount.value = 0;
  }
  if (perfR.status === "fulfilled") {
    performance.value = perfR.value?.data?.result || {};
  }
};
const handleRefresh = () => {
  queryListData();
  loadClaimCount();
};

const handleClaim = async (row: any) => {
  try {
    await ElMessageBox.confirm(
      `确认认领订单「${row.order_no}」？认领后该订单将由你负责跟进。`,
      "确认认领",
      {
        confirmButtonText: "确认认领",
        cancelButtonText: "取消",
        type: "warning",
      },
    );
  } catch {
    return;
  }
  showLoading("正在认领...");
  try {
    await claimSubmissionOrder(row.id);
    showToastOk("认领成功");
    queryListData();
    loadClaimCount();
  } catch (error: any) {
    showToastError(error.err_msg || "认领失败");
  }
};

const canRefundOrder = (row: any) =>
  row.status === 2 &&
  row.claim_user_id === userInfo.id &&
  (row.items || []).length > 0 &&
  (row.items || []).every((it: any) => it.status === 1);

const handleRefundOrder = async (row: any) => {
  let remark = "";
  try {
    const { value } = await ElMessageBox.prompt(
      "请输入退单原因（选填）",
      "确认退单",
      {
        confirmButtonText: "确认退单",
        cancelButtonText: "取消",
        type: "warning",
        confirmButtonType: "danger",
        inputPlaceholder: "退单原因（可不填）",
        inputValidator: () => true,
      },
    );
    remark = (value || "").trim();
  } catch {
    return;
  }
  showLoading("正在退单...");
  try {
    await refundSubmissionOrder(row.id, remark || undefined);
    showToastOk("退单成功");
    queryListData();
    loadClaimCount();
  } catch (error: any) {
    showToastError(error.err_msg || "退单失败");
  }
};

const userDialogShow = ref(false);
const userLoading = ref(false);
const orderUser = ref<any>({});
const handleViewUser = async (row: any) => {
  userDialogShow.value = true;
  userLoading.value = true;
  orderUser.value = {};
  try {
    const { data: res } = await queryOrderUserInfo(row.id);
    orderUser.value = res?.result || {};
  } catch (error: any) {
    showToastError(error.err_msg || "获取用户信息失败");
  } finally {
    userLoading.value = false;
  }
};

const publishDialogShow = ref(false);
const publishFormRef = ref<any>();
const publishForm = reactive({
  id: undefined as any,
  publish_url: "",
  account: "",
  password: "",
});
const publishRules = {
  publish_url: [{ required: true, message: "请输入发稿地址", trigger: "blur" }],
};
const currentMediaName = ref("");
const accountPickerShow = ref(false);
const accountLoading = ref(false);
const accountList = ref<any[]>([]);
const accountTotal = ref(0);
const accountQuery = reactive({ site_name: "", page: 1, page_size: 10 });
const openPublish = (item: any, mediaName?: string) => {
  publishForm.id = item.id;
  publishForm.publish_url = "";
  publishForm.account = "";
  publishForm.password = "";
  currentMediaName.value = mediaName || "";
  publishDialogShow.value = true;
};
const submitPublish = async () => {
  if (!publishFormRef.value) return;
  try {
    await publishFormRef.value.validate();
  } catch {
    return;
  }
  showLoading("正在发稿...");
  try {
    const account = (publishForm.account || "").trim();
    const password = (publishForm.password || "").trim();
    const payload: any = {
      id: publishForm.id,
      publish_url: publishForm.publish_url,
    };
    if (account || password)
      payload.publish_account = JSON.stringify({ account, password });
    await publishSubmissionOrder(payload);
    showToastOk("发稿成功");
    publishDialogShow.value = false;
    queryListData();
    loadClaimCount();
  } catch (error: any) {
    showToastError(error.err_msg || "发稿失败");
  }
};

const openAccountPicker = () => {
  accountQuery.site_name = currentMediaName.value || "";
  accountQuery.page = 1;
  accountPickerShow.value = true;
  loadAccountList();
};
const handleAccountSearch = () => {
  accountQuery.page = 1;
  loadAccountList();
};
const loadAccountList = async () => {
  accountLoading.value = true;
  try {
    const params: any = {
      page: accountQuery.page,
      page_size: accountQuery.page_size,
    };
    if (accountQuery.site_name) params.site_name = accountQuery.site_name;
    const { data: res } = await queryAccountPasswordList(params);
    const result = res?.result || {};
    accountList.value = result.rows || [];
    accountTotal.value = result.total ?? 0;
  } catch {
    accountList.value = [];
    accountTotal.value = 0;
  } finally {
    accountLoading.value = false;
  }
};
const pickAccount = (row: any) => {
  publishForm.account = row.account || "";
  publishForm.password = row.password || "";
  accountPickerShow.value = false;
};

const handleRefundItem = async (item: any) => {
  let remark = "";
  try {
    const { value } = await ElMessageBox.prompt(
      "请输入退单原因（选填）",
      "确认退单",
      {
        confirmButtonText: "确认退单",
        cancelButtonText: "取消",
        type: "warning",
        confirmButtonType: "danger",
        inputPlaceholder: "退单原因（可不填）",
        inputValidator: () => true,
      },
    );
    remark = (value || "").trim();
  } catch {
    return;
  }
  showLoading("正在退单...");
  try {
    const payload: any = { id: item.id };
    if (remark) payload.refund_remark = remark;
    await refundSubmissionItem(payload);
    showToastOk("退单成功");
    queryListData();
    loadClaimCount();
  } catch (error: any) {
    showToastError(error.err_msg || "退单失败");
  }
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

const mainTableRef = ref<any>();

async function queryListData() {
  loading.value = true;
  try {
    const params: any = { ...queryParams.value };
    Object.keys(params).forEach((key) => {
      if (params[key] === undefined || params[key] === "") delete params[key];
    });
    const { data: response } =
      await queryTenantMemberSubmissionOrderList(params);
    const result = response?.result || {};
    const rows = result.rows || [];
    for (const row of rows) {
      row.items = parseOrderItems(row.items);
    }
    dataList.value = rows;
    dataListTotal.value = result.total ?? 0;
    nextTick(() => {
      rows.forEach((r: any) => {
        if (r.status === 2) mainTableRef.value?.toggleRowExpansion(r, true);
      });
    });
  } catch (error: any) {
    showToastFail(error.err_msg || "获取投稿订单失败");
    dataList.value = [];
    dataListTotal.value = 0;
  } finally {
    loading.value = false;
  }
}

onMounted(() => {
  queryListData();
  loadClaimCount();
});
</script>

<style lang="scss" scoped>
.performance-bar {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 20px 24px;
  background-color: var(--el-bg-color);
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 8px;

  .perf-cell {
    flex: 1;
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 6px;
    min-width: 0;

    .perf-icon {
      font-size: 16px;
      flex-shrink: 0;
    }

    .perf-num {
      font-size: 24px;
      font-weight: 700;
      line-height: 1;
    }

    .perf-label {
      font-size: 12px;
      color: var(--el-text-color-placeholder);
      white-space: nowrap;
    }

    &.is-published {
      .perf-icon,
      .perf-num {
        color: var(--el-color-warning);
      }
    }

    &.is-claimed {
      .perf-icon,
      .perf-num {
        color: var(--el-color-success);
      }
    }

    &.is-processing .perf-num {
      color: var(--el-color-primary);
    }

    &.is-pending .perf-num {
      color: var(--el-color-danger);
    }
  }

  .perf-divider {
    width: 1px;
    align-self: stretch;
    background-color: var(--el-border-color-lighter);
  }
}

.order-tabs-bar {
  display: flex;
  align-items: center;
  gap: 12px;
  border-bottom: 1px solid var(--el-border-color-lighter);

  :deep(.el-tabs) {
    flex: 1;
  }

  :deep(.el-tabs__header) {
    margin: 0;
  }

  :deep(.el-tabs__nav-wrap::after) {
    display: none;
  }
}

.claim-tab-badge {
  span {
    padding-right: 6px;
  }

  :deep(.el-badge__content) {
    font-size: 10px;
    height: 16px;
    line-height: 16px;
    padding: 0 4px;
  }
}

.font-medium {
  font-weight: 500;
  color: var(--el-text-color-primary);
}

.article-title-link {
  font-weight: 500;
  text-decoration: underline;
  color: #000;
}

.status-badge {
  font-size: 12px;

  &.is-claim {
    color: var(--el-color-warning);
  }

  &.is-pending {
    color: var(--el-color-primary);
  }

  &.is-published {
    color: var(--el-color-success);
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
