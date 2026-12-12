<template>
  <main class="dashboard-content tenant-dashboard">
    <section class="tenant-overview">
      <header class="tenant-overview-head">
        <div class="tenant-heading">
          <span class="tenant-heading-icon"
            ><DashboardIcon name="tenant"
          /></span>
          <div>
            <div class="tenant-title-row"
              ><h1>租户经营总览</h1
              ><time :datetime="now.toISOString()">{{ currentTime }}</time></div
            >
            <p
              >{{ scopeLabel || "当前租户数据"
              }}<span />账户成本、租户用户经营与业务运转</p
            >
          </div>
        </div>
        <div class="tenant-head-actions">
          <el-dropdown v-if="links.length" trigger="click" @command="open">
            <button
              class="tenant-shortcut-trigger"
              type="button"
              aria-haspopup="menu"
              ><DashboardIcon name="platform" /><span>快捷入口</span
              ><DashboardIcon class="tenant-shortcut-chevron" name="arrow"
            /></button>
            <template #dropdown
              ><el-dropdown-menu
                ><el-dropdown-item
                  v-for="link in links"
                  :key="link.path"
                  :command="link.path"
                  ><span
                    class="tenant-quick-menu-item"
                    :class="`tenant-quick-menu-item--${link.icon}`"
                    ><DashboardIcon :name="link.icon" /><span>{{
                      link.title
                    }}</span
                    ><DashboardIcon
                      name="arrow" /></span></el-dropdown-item></el-dropdown-menu
            ></template>
          </el-dropdown>
          <el-popover placement="bottom-end" :width="276" trigger="click">
            <template #reference
              ><button
                class="tenant-auto-refresh"
                :class="{ 'is-active': autoRefresh }"
                type="button"
                :aria-label="autoRefresh ? '调整自动刷新设置' : '设置自动刷新'"
                ><DashboardIcon name="refresh" /><span>{{
                  autoRefresh
                    ? busy
                      ? "正在更新"
                      : `${countdown} 秒后刷新`
                    : "自动刷新"
                }}</span
                ><i /></button
            ></template>
            <div class="tenant-refresh-settings">
              <div
                ><strong>自动刷新数据</strong
                ><el-switch v-model="autoRefresh" aria-label="开启自动刷新"
              /></div>
              <label
                ><span>刷新间隔</span
                ><el-input-number
                  v-model="refreshSeconds"
                  :min="10"
                  :max="3600"
                  :step="10"
                  controls-position="right"
                  size="small"
                  aria-label="自动刷新间隔秒数"
                /><span>秒</span></label
              >
              <p
                >默认关闭，仅原位更新数据。请求完成后重新计时，不会重载页面。</p
              >
            </div>
          </el-popover>
          <DateRangeFilter v-model="days" :loading="busy" @refresh="reload" />
        </div>
      </header>
    </section>

    <div class="db-metrics tenant-metrics">
      <MetricCard
        separator=""
        label="今日登录人数"
        :value="todayActiveUsers"
        icon="activity"
        unit="人"
        :loading="account.loading"
        :error="loginStatsError"
        caption="今日有登录行为的租户内人员"
      />
      <MetricCard
        separator=""
        label="租户用户"
        :value="metrics?.customer_count"
        icon="users"
        tone="teal"
        unit="人"
        :loading="account.loading"
        :error="account.error"
        :caption="`${rangeLabel}新增 ${formatNumber(metrics?.new_customer_count)} 人`"
      />
      <MetricCard
        separator=""
        label="管理端人员"
        :value="memberCount"
        icon="platform"
        tone="violet"
        unit="人"
        :loading="account.loading"
        :error="memberError"
        :caption="`${rangeLabel}新增 ${formatNumber(metrics?.new_member_count)} 人`"
      />
      <MetricCard
        separator=""
        label="期间登录"
        :value="logins?.users"
        icon="refresh"
        tone="orange"
        unit="人"
        :loading="account.loading"
        :error="loginStatsError"
        :caption="`${rangeLabel} · 去重登录人数`"
      />
    </div>

    <section class="tenant-zone tenant-zone--visibility">
      <div class="tenant-zone-grid tenant-zone-grid--visibility">
        <div class="tenant-visibility-card">
          <DiagnosisVisibilityPanel
            :insight="insight"
            :loading="geo.loading"
            :unavailable="insightUnavailable"
            :range-label="rangeLabel"
          />
        </div>
        <ChartCard
          persistent
          class="tenant-visibility-brands"
          title="品牌提及明细"
          :caption="`${rangeLabel} · 按提及率排序`"
          :loading="geo.loading"
          :error="geo.error"
          :partial="!!geo.data"
          :height="272"
          @retry="reload"
        >
          <DiagnosisBrandList
            :rows="insight?.brands || []"
            :loading="geo.loading"
          />
        </ChartCard>
        <ChartCard
          persistent
          class="tenant-visibility-trend"
          title="提及率趋势"
          :caption="`${rangeLabel} · 各品牌每日提及率`"
          :loading="geo.loading"
          :error="geo.error"
          :partial="!!geo.data"
          :height="272"
          @retry="reload"
        >
          <template #action>
            <button
              v-if="trendChart?.rowCount"
              class="tenant-data-toggle"
              :class="{ 'is-open': trendChart?.detailsOpen }"
              type="button"
              @click="trendChart?.toggleDetails()"
            >
              <DashboardIcon name="activity" />{{
                trendChart?.detailsOpen ? "收起数据" : "查看数据"
              }}
            </button>
          </template>
          <DashboardChart
            ref="trendChart"
            summary-inline
            appearance="classic"
            :pending="geo.loading"
            :spec="visibilityTrendSpec"
            :height="230"
            label="各品牌每日提及率"
          />
        </ChartCard>
        <ChartCard
          class="tenant-visibility-competitors"
          title="竞品提及 TOP5"
          :caption="`${rangeLabel} · 全部报告合计`"
          :loading="geo.loading"
          :error="geo.error"
          :partial="!!geo.data"
          :height="280"
          @retry="reload"
        >
          <DashboardChart
            appearance="classic"
            :pending="geo.loading"
            :spec="competitorSpec"
            :height="228"
            label="竞品品牌被提及次数排行"
          />
        </ChartCard>
        <ChartCard
          persistent
          class="tenant-visibility-calendar"
          title="GEO 业务日历"
          caption="近 90 天 · 每日任务量"
          :loading="geo.loading"
          :error="geo.error"
          :partial="!!geo.data"
          :height="280"
          @retry="reload"
        >
          <MiniHeatmap
            :days="geoCalendarDays"
            :loading="geo.loading"
            label="GEO 任务"
            unit="个"
            :cell-size="20"
          />
        </ChartCard>
        <ChartCard
          class="tenant-visibility-platforms"
          title="平台提及分布"
          :caption="`${rangeLabel} · 各AI平台提及率`"
          :loading="geo.loading"
          :error="geo.error"
          :partial="!!geo.data"
          :height="280"
          @retry="reload"
        >
          <DashboardChart
            appearance="classic"
            :pending="geo.loading"
            :spec="platformSpec"
            :height="228"
            label="各AI平台品牌提及率"
          />
        </ChartCard>
      </div>
    </section>

    <section class="tenant-zone tenant-zone--account">
      <div class="tenant-zone-grid tenant-zone-grid--account">
        <div class="tenant-account-card">
          <TenantAccountPanel
            :metrics="metrics"
            :loading="account.loading"
            :error="account.error"
            :range-label="rangeLabel"
            @retry="reload"
          />
        </div>
        <ChartCard
          persistent
          class="tenant-consume"
          title="租户账户消耗趋势"
          :caption="`${rangeLabel} · 扣费减退款`"
          :loading="account.loading"
          :error="account.error"
          :partial="!!account.data"
          :height="280"
          @retry="reload"
        >
          <DashboardChart
            appearance="classic"
            :pending="account.loading"
            :spec="tenantAccountSpec"
            :height="212"
            label="本租户租户账户每日已结算算力净消耗"
          />
        </ChartCard>
        <ChartCard
          persistent
          class="tenant-customer-consume"
          title="租户用户账户消耗趋势"
          :caption="`${rangeLabel} · 个人账户合计`"
          :loading="account.loading"
          :error="account.error"
          :partial="!!account.data"
          :height="280"
          @retry="reload"
        >
          <DashboardChart
            appearance="classic"
            :pending="account.loading"
            :spec="tenantCustomerSpec"
            :height="212"
            label="本租户租户用户个人账户每日已结算算力净消耗"
          />
        </ChartCard>
      </div>
    </section>

    <section class="tenant-zone tenant-zone--customer">
      <div class="tenant-zone-grid tenant-zone-grid--customer">
        <ChartCard
          persistent
          class="tenant-growth"
          title="租户用户增长"
          :caption="`${rangeLabel} · 每日新增`"
          :loading="account.loading"
          :error="account.error"
          :partial="!!account.data"
          :height="308"
          @retry="reload"
        >
          <div class="tenant-customer-chips">
            <div class="tenant-customer-chip tenant-customer-chip--total"
              ><span><i />当前总数</span
              ><strong
                ><DashboardNumber
                  :value="metrics?.customer_count"
                  separator=""
                /><small>人</small></strong
              ></div
            >
            <div class="tenant-customer-chip tenant-customer-chip--new"
              ><span><i />期间新增</span
              ><strong
                ><DashboardNumber
                  :value="metrics?.new_customer_count"
                  separator=""
                /><small>人</small></strong
              ></div
            >
            <div class="tenant-customer-chip tenant-customer-chip--logged"
              ><span><i />期间登录</span
              ><strong v-if="customerLogged != null"
                ><DashboardNumber :value="customerLogged" separator="" /><small
                  >人</small
                ></strong
              ><strong v-else>—</strong></div
            >
          </div>
          <DashboardChart
            appearance="classic"
            :pending="account.loading"
            :spec="customerGrowthSpec"
            :height="212"
            label="本租户租户用户每日新增"
          />
        </ChartCard>
        <ChartCard
          class="tenant-ranking"
          title="租户用户消耗排行"
          badge="TOP 10"
          :caption="rangeLabel"
          :loading="account.loading"
          :error="account.error"
          :partial="!!account.data"
          :height="308"
          @retry="reload"
        >
          <ConsumptionRanking
            :rows="account.data?.ranking || []"
            entity="租户用户"
          />
        </ChartCard>
      </div>
    </section>

    <section class="tenant-zone tenant-zone--business">
      <div class="tenant-zone-grid tenant-zone-grid--business">
        <ChartCard
          persistent
          class="tenant-diagnosis"
          title="品牌诊断"
          :caption="`${rangeLabel} · GEO 核心业务`"
          :loading="tasksLoading"
          :error="taskError"
          :partial="tasks.length > 0"
          :height="332"
          @retry="reload"
        >
          <TenantDiagnosisOverview
            :task="diagnosisTask"
            :spec="diagnosisSpec"
            :recent="diagnosisRecent"
            :loading="tasksLoading"
          />
        </ChartCard>
        <ChartCard
          persistent
          class="tenant-trend"
          title="业务任务趋势"
          :caption="`${rangeLabel} · 每日创建量`"
          :loading="tasksLoading"
          :error="taskError"
          :partial="tasks.length > 0"
          :height="332"
          @retry="reload"
        >
          <div v-if="displayedTasks.length" class="tenant-business-summary">
            <div
              v-for="task in displayedTasks"
              :key="task.key"
              class="tenant-business-item"
              :class="`tenant-business-item--${task.key}`"
              ><span><i />{{ task.label }}</span
              ><strong
                ><DashboardNumber :value="task.total" /><small
                  >个</small
                ></strong
              ></div
            >
          </div>
          <DashboardChart
            appearance="classic"
            :pending="tasksLoading"
            :spec="tenantTaskTrendSpec"
            :height="252"
            label="本租户各业务每日创建任务数"
          />
        </ChartCard>
        <ChartCard
          persistent
          class="tenant-status"
          title="任务执行状态"
          caption="期间任务 · 当前状态"
          :loading="tasksLoading"
          :error="taskError"
          :partial="tasks.length > 0"
          :height="332"
          @retry="reload"
        >
          <TaskStatusOverview :tasks="displayedTasks" />
        </ChartCard>
        <ChartCard
          persistent
          class="tenant-sites"
          title="网站上线概览"
          caption="当前状态"
          :loading="site.loading"
          :error="site.error"
          :partial="!!site.data"
          :height="300"
          @retry="reload"
        >
          <SiteOverview :sites="site.data?.sites" note="当前租户项目总量" />
        </ChartCard>
        <ChartCard
          class="tenant-recent"
          title="最近业务动态"
          :caption="rangeLabel"
          :loading="tasksLoading"
          :error="taskError"
          :partial="recent.length > 0"
          :height="300"
          @retry="reload"
        >
          <RecentActivity :items="recent.slice(0, 5)" />
        </ChartCard>
      </div>
    </section>

    <section class="tenant-zone tenant-zone--people">
      <div class="tenant-zone-grid tenant-zone-grid--people">
        <ChartCard
          class="tenant-personnel"
          title="人员概况"
          caption="当前快照"
          :loading="account.loading"
          :error="account.error"
          :height="300"
          @retry="reload"
        >
          <template #action>
            <div
              class="tenant-personnel-tabs"
              role="group"
              aria-label="人员分组"
            >
              <button
                type="button"
                :class="{ 'is-active': personnelGroup === 'customers' }"
                :aria-pressed="personnelGroup === 'customers'"
                @click="personnelGroup = 'customers'"
                >租户用户</button
              >
              <button
                type="button"
                :class="{ 'is-active': personnelGroup === 'members' }"
                :aria-pressed="personnelGroup === 'members'"
                @click="personnelGroup = 'members'"
                >管理端人员</button
              >
            </div>
          </template>
          <TenantPersonnelOverview
            :personnel="account.data?.personnel"
            :loading="account.loading"
            :group="personnelGroup"
          />
        </ChartCard>
        <ChartCard
          persistent
          class="tenant-logins"
          title="登录活跃"
          :caption="`${rangeLabel} · 人员登录`"
          :loading="account.loading"
          :error="account.error"
          :partial="!!account.data"
          :height="300"
          @retry="reload"
        >
          <div class="tenant-login-chips">
            <div class="tenant-login-chip"
              ><span>期间登录</span
              ><strong
                ><DashboardNumber :value="logins?.total" separator="" /><small
                  >次</small
                ></strong
              ></div
            >
            <div class="tenant-login-chip"
              ><span>登录人数</span
              ><strong
                ><DashboardNumber :value="logins?.users" separator="" /><small
                  >人</small
                ></strong
              ></div
            >
          </div>
          <DashboardChart
            appearance="classic"
            :pending="account.loading"
            :spec="loginTrendSpec"
            :height="118"
            label="本租户人员每日登录次数"
          />
          <div v-if="loginPlaces.length" class="tenant-login-places">
            <span class="tenant-login-places-heading">登录地点 TOP5</span>
            <div
              v-for="place in loginPlaces"
              :key="place.name"
              class="tenant-place"
            >
              <span class="tenant-place-name" :title="place.name">{{
                place.name
              }}</span>
              <span class="tenant-place-track" aria-hidden="true"
                ><i :style="{ width: `${place.width}%` }"
              /></span>
              <strong>{{ place.value }} 次</strong>
            </div>
          </div>
        </ChartCard>
        <ChartCard
          persistent
          class="tenant-login-devices"
          title="登录方式与设备"
          :caption="`${rangeLabel} · 登录分布`"
          :loading="account.loading"
          :error="account.error"
          :partial="!!account.data"
          :height="300"
          @retry="reload"
        >
          <div class="tenant-split">
            <div class="tenant-split-item">
              <span class="tenant-split-heading">登录方式</span>
              <DashboardChart
                appearance="classic"
                :pending="account.loading"
                :spec="methodSpec"
                :height="196"
                label="登录方式分布"
              />
            </div>
            <div class="tenant-split-item">
              <span class="tenant-split-heading">登录环境</span>
              <DashboardChart
                appearance="classic"
                :pending="account.loading"
                :spec="deviceSpec"
                :height="196"
                label="登录环境分布"
              />
            </div>
          </div>
        </ChartCard>
        <ChartCard
          class="tenant-attributes"
          title="租户用户属性"
          caption="当前快照"
          :loading="account.loading"
          :error="account.error"
          :height="300"
          @retry="reload"
        >
          <div class="tenant-attr">
            <div
              v-for="gender in genderRows"
              :key="gender.label"
              class="tenant-attr-row"
            >
              <span>{{ gender.label }}</span>
              <span class="tenant-place-track" aria-hidden="true"
                ><i
                  :class="`tenant-attr-bar--${gender.key}`"
                  :style="{ width: `${gender.width}%` }"
              /></span>
              <strong>{{ formatNumber(gender.value) }} 人</strong>
            </div>
            <div class="tenant-attr-identified">
              <div
                ><span>已实名认证</span
                ><strong
                  >{{ formatNumber(attributes?.identified) }} /
                  {{ formatNumber(metrics?.customer_count) }} 人</strong
                ></div
              >
              <span class="tenant-place-track" aria-hidden="true"
                ><i
                  class="tenant-attr-bar--identified"
                  :style="{ width: `${identifiedPercent}%` }"
              /></span>
            </div>
            <div v-if="regionRows.length" class="tenant-login-places">
              <span class="tenant-login-places-heading">主要地域 TOP5</span>
              <div
                v-for="region in regionRows"
                :key="region.name"
                class="tenant-place"
              >
                <span class="tenant-place-name" :title="region.name">{{
                  region.name
                }}</span>
                <span class="tenant-place-track" aria-hidden="true"
                  ><i :style="{ width: `${region.width}%` }"
                /></span>
                <strong>{{ region.value }} 人</strong>
              </div>
            </div>
          </div>
        </ChartCard>
        <ChartCard
          persistent
          class="tenant-login-recent"
          title="最近登录"
          :caption="rangeLabel"
          :loading="account.loading"
          :error="account.error"
          :partial="!!account.data"
          :height="300"
          @retry="reload"
        >
          <div v-if="loginRecent.length" class="tenant-login-list">
            <div
              v-for="(item, index) in loginRecent"
              :key="index"
              class="tenant-login-item"
            >
              <span class="tenant-login-name" :title="item.name">{{
                item.name || "未命名用户"
              }}</span>
              <span
                class="tenant-login-tag"
                :class="{ 'is-member': item.isMember }"
                >{{ item.isMember ? "管理端" : "租户用户" }}</span
              >
              <span class="tenant-login-meta">{{ item.method }}</span>
              <span class="tenant-login-meta" :title="item.place">{{
                item.place || "—"
              }}</span>
              <span class="tenant-login-meta">{{ item.device }}</span>
              <time>{{ item.time }}</time>
            </div>
          </div>
          <div v-else class="tenant-login-empty">{{
            account.loading ? "正在加载最近登录" : "所选期间暂无登录记录"
          }}</div>
        </ChartCard>
      </div>
    </section>

    <footer class="tenant-footer"
      ><span
        ><DashboardIcon name="tenant" />{{ scopeLabel || "当前租户数据" }}</span
      ><span>租户账户与租户用户账户独立统计 · 消耗为扣费减退款</span></footer
    >
  </main>
</template>

<script setup lang="ts">
import { computed, ref } from "vue";
import dayjs from "dayjs";
import type { ChartSpec, DashboardTask } from "@/api/dashboard";
import {
  formatNumber,
  numeric,
  useDashboard,
  useDashboardLinks,
} from "./composables/useDashboard";
import { useDashboardRefresh } from "./composables/useDashboardRefresh";
import ChartCard from "./shared/ChartCard.vue";
import ConsumptionRanking from "./shared/ConsumptionRanking.vue";
import DashboardChart from "./shared/DashboardChart.vue";
import DiagnosisBrandList from "./shared/DiagnosisBrandList.vue";
import DiagnosisVisibilityPanel from "./shared/DiagnosisVisibilityPanel.vue";
import DashboardIcon from "./shared/DashboardIcon.vue";
import DashboardNumber from "./shared/DashboardNumber.vue";
import DateRangeFilter from "./shared/DateRangeFilter.vue";
import MetricCard from "./shared/MetricCard.vue";
import MiniHeatmap from "./shared/MiniHeatmap.vue";
import RecentActivity from "./shared/RecentActivity.vue";
import SiteOverview from "./shared/SiteOverview.vue";
import TaskStatusOverview from "./shared/TaskStatusOverview.vue";
import TenantAccountPanel from "./tenant/TenantAccountPanel.vue";
import TenantDiagnosisOverview from "./tenant/TenantDiagnosisOverview.vue";
import TenantPersonnelOverview from "./tenant/TenantPersonnelOverview.vue";

defineProps<{ scopeLabel?: string }>();
const {
  days,
  account,
  geo,
  site,
  busy,
  tasksLoading,
  tasks,
  taskError,
  metrics,
  rangeLabel,
  recent,
  growthSpec,
  consumeSpec,
  taskTrendSpec,
  reload,
} = useDashboard("tenant");
const { now, currentTime, autoRefresh, refreshSeconds, countdown } =
  useDashboardRefresh(busy, reload);
const { links, open } = useDashboardLinks();

const customerLogged = computed(
  () => account.data?.personnel?.customers?.logged,
);
const trendChart = ref<InstanceType<typeof DashboardChart> | null>(null);
const personnelGroup = ref<"customers" | "members">("customers");
const logins = computed(() => account.data?.logins);
const loginPlaces = computed(() => {
  const rows = logins.value?.places || [];
  const maximum = Math.max(0, ...rows.map((row) => numeric(row.value)));
  return rows.map((row) => ({
    name: row.name,
    value: numeric(row.value),
    width: maximum > 0 ? Math.max(4, (numeric(row.value) / maximum) * 100) : 0,
  }));
});
const loginTrendSpec = computed(() => {
  const rows = logins.value?.trend || [];
  return pendingTrend(
    {
      type: "bar",
      unit: "次",
      categories: rows.map((row) => row.date),
      series: [
        {
          key: "login-count",
          name: "登录次数",
          values: rows.map((row) => numeric(row.count)),
        },
      ],
    },
    account.loading && !rows.length,
  );
});
const methodLabels: Record<string, string> = {
  WX_H5: "微信公众号",
  WX_MP: "微信小程序",
  ALIPAY_MP: "支付宝小程序",
  PHONE_CAPT: "验证码登录",
  ADMIN: "账号密码",
};
const deviceLabels: Record<string, string> = {
  WEB: "电脑网页",
  H5: "手机网页",
  WX_H5: "微信公众号",
  WX_MP: "微信小程序",
  ALIPAY_MP: "支付宝小程序",
};
const methodSpec = computed<ChartSpec>(() => {
  const rows = logins.value?.methods || [];
  return {
    type: rows.length > 4 ? "rank" : "donut",
    unit: "次",
    categories: rows.map((row) => methodLabels[row.name] || row.name),
    series: [
      {
        key: "login-methods",
        name: "登录次数",
        values: rows.map((row) => numeric(row.value)),
      },
    ],
  };
});
const deviceSpec = computed<ChartSpec>(() => {
  const rows = logins.value?.deviceTypes || [];
  return {
    type: "rank",
    unit: "次",
    categories: rows.map((row) => deviceLabels[row.name] || row.name),
    series: [
      {
        key: "login-devices",
        name: "登录次数",
        values: rows.map((row) => numeric(row.value)),
      },
    ],
  };
});
const loginRecent = computed(() =>
  (logins.value?.recent || []).map((row) => ({
    name: row.name,
    isMember: String(row.platform || "").startsWith("1"),
    method: methodLabels[row.method] || row.method || "—",
    place: row.place,
    device: deviceLabels[row.device] || row.device || "—",
    time: row.created_at ? dayjs(row.created_at).format("MM-DD HH:mm") : "—",
  })),
);
const attributes = computed(
  () => account.data?.personnel?.customers?.attributes,
);
const genderRows = computed(() => {
  const rows = [
    { key: "male", label: "男", value: numeric(attributes.value?.male) },
    { key: "female", label: "女", value: numeric(attributes.value?.female) },
    {
      key: "unknown",
      label: "未知",
      value: numeric(attributes.value?.unknown),
    },
  ];
  const total = rows.reduce((sum, row) => sum + row.value, 0);
  return rows.map((row) => ({
    ...row,
    width:
      total > 0
        ? Math.max(row.value > 0 ? 3 : 0, (row.value / total) * 100)
        : 0,
  }));
});
const identifiedPercent = computed(() => {
  const total = numeric(metrics.value?.customer_count);
  return total > 0
    ? Math.round((numeric(attributes.value?.identified) / total) * 100)
    : 0;
});
const regionRows = computed(() => {
  const rows = attributes.value?.regions || [];
  const maximum = Math.max(0, ...rows.map((row) => numeric(row.value)));
  return rows.map((row) => ({
    name: row.name,
    value: numeric(row.value),
    width: maximum > 0 ? Math.max(4, (numeric(row.value) / maximum) * 100) : 0,
  }));
});
const personnelReady = computed(
  () => account.data != null && account.data.metrics.member_count != null,
);
const memberError = computed(
  () =>
    account.error ||
    (account.data && !personnelReady.value
      ? "人员统计需更新后的 user 服务"
      : ""),
);
const memberCount = computed(() =>
  personnelReady.value ? account.data?.metrics.member_count : null,
);
const loginsReady = computed(
  () => account.data != null && account.data.logins != null,
);
const loginStatsError = computed(
  () =>
    account.error ||
    (account.data && !loginsReady.value ? "登录统计需更新后的 user 服务" : ""),
);
const todayActiveUsers = computed(() => {
  const rows = logins.value?.trend;
  if (!rows?.length) return null;
  return rows[rows.length - 1]?.users;
});

const insight = computed(() => geo.data?.diagnosis);
const insightUnavailable = computed(
  () => !geo.loading && !geo.error && !!geo.data && !geo.data?.diagnosis,
);
const platformLabels: Record<string, string> = {
  chatgpt: "ChatGPT",
  openai: "ChatGPT",
  gemini: "Gemini",
  perplexity: "Perplexity",
  doubao: "豆包",
  kimi: "Kimi",
  deepseek: "DeepSeek",
  hunyuan: "混元",
  qwen: "通义千问",
  metaso: "秘塔",
};
const visibilityTrendSpec = computed(() => {
  const rows = insight.value?.trend || [];
  const brandRows = (insight.value?.brands || [])
    .filter((row) => row.trend?.length)
    .slice(0, 5);
  const aggregate = {
    type: "line" as const,
    unit: "%",
    categories: rows.map((row) => row.date),
    series: [
      {
        key: "geo-visibility",
        name: "平均提及率",
        values: rows.map((row) => numeric(row.rate)),
      },
    ],
    notes: [
      { name: "总回答", values: rows.map((row) => numeric(row.answers)) },
      { name: "被提及", values: rows.map((row) => numeric(row.mentions)) },
      { name: "报告数", values: rows.map((row) => numeric(row.reports)) },
    ],
  };
  if (!brandRows.length)
    return pendingTrend(aggregate, geo.loading && !rows.length);
  const dates = brandRows[0].trend.map((point) => point.date);
  const spec: ChartSpec = {
    type: "line",
    unit: "%",
    categories: dates,
    series: brandRows.map((row) => ({
      key: `brand-rate-${row.brand}`,
      name: row.brand || "未命名品牌",
      values: row.trend.map((point) => numeric(point.rate)),
    })),
    notes: [
      {
        name: "整体提及率",
        values: dates.map((date) => {
          const row = rows.find((item) => item.date === date);
          return row ? `${formatNumber(row.rate, 1)}%` : "—";
        }),
      },
      {
        name: "总回答",
        values: dates.map((date) => {
          const row = rows.find((item) => item.date === date);
          return row ? numeric(row.answers) : 0;
        }),
      },
      {
        name: "报告数",
        values: dates.map((date) => {
          const row = rows.find((item) => item.date === date);
          return row ? numeric(row.reports) : 0;
        }),
      },
    ],
  };
  return pendingTrend(spec, geo.loading && !rows.length);
});
const competitorSpec = computed<ChartSpec>(() => {
  const rows = insight.value?.competitors || [];
  return {
    type: "rank",
    unit: "次",
    categories: rows.map((row) => row.brand),
    series: [
      {
        key: "competitor-mentions",
        name: "被提及次数",
        values: rows.map((row) => numeric(row.mentions)),
      },
    ],
    notes: [
      {
        name: "提及率",
        values: rows.map((row) => `${formatNumber(row.rate, 1)}%`),
      },
    ],
  };
});
const platformSpec = computed<ChartSpec>(() => {
  const rows = insight.value?.platforms || [];
  return {
    type: "rank",
    unit: "%",
    categories: rows.map((row) => platformLabels[row.platform] || row.platform),
    series: [
      {
        key: "platform-visibility",
        name: "平台提及率",
        values: rows.map((row) => numeric(row.rate)),
      },
    ],
    notes: [
      { name: "被提及", values: rows.map((row) => numeric(row.mentioned)) },
      { name: "总回答", values: rows.map((row) => numeric(row.total)) },
    ],
  };
});
const geoCalendarDays = computed(() => {
  const rows = geo.data?.activity;
  if (rows?.length)
    return rows.map((row) => ({ date: row.date, value: numeric(row.value) }));
  const end = dayjs().startOf("day");
  return Array.from({ length: 90 }, (_, index) => ({
    date: end.subtract(89 - index, "day").format("YYYY-MM-DD"),
    value: 0,
  }));
});

const pendingTasks: DashboardTask[] = [
  { key: "diagnosis", label: "品牌诊断" },
  { key: "ai_creation", label: "AI 创作" },
  { key: "smart_publish", label: "智能发布" },
  { key: "site_build", label: "网站构建" },
].map((task) => ({
  ...task,
  total: 0,
  states: { running: 0, succeeded: 0, failed: 0, cancelled: 0 },
  trend: [],
}));
const displayedTasks = computed(() =>
  tasksLoading.value && !tasks.value.length ? pendingTasks : tasks.value,
);
const pendingDates = computed(() => {
  const end = dayjs().startOf("day");
  return Array.from({ length: days.value }, (_, index) =>
    end.subtract(days.value - index - 1, "day").format("YYYY-MM-DD"),
  );
});
function pendingTrend(spec: ChartSpec, pending: boolean): ChartSpec {
  if (!pending) return spec;
  return {
    ...spec,
    categories: pendingDates.value,
    series: spec.series.map((series) => ({
      ...series,
      values: pendingDates.value.map(() => 0),
    })),
  };
}
const tenantTaskTrendSpec = computed(() =>
  pendingTrend(
    tasksLoading.value
      ? {
          type: "line",
          unit: "任务",
          categories: [],
          series: displayedTasks.value.map((task) => ({
            key: task.key,
            name: task.label,
            values: [],
          })),
        }
      : taskTrendSpec(),
    tasksLoading.value,
  ),
);
const tenantAccountSpec = computed(() => {
  const spec = pendingTrend(consumeSpec("tenant"), account.loading);
  return {
    ...spec,
    series: spec.series.map((series) => ({
      ...series,
      key: "tenant-consumed",
    })),
  };
});
const tenantCustomerSpec = computed(() => {
  const spec = pendingTrend(
    consumeSpec("user", "租户用户净消耗"),
    account.loading,
  );
  const rows = account.data?.consumption || [];
  const usersKnown = rows.some((row) => row.users != null);
  const users = new Map(rows.map((row) => [row.date, numeric(row.users)]));
  const categories = account.loading ? pendingDates.value : spec.categories;
  return {
    ...spec,
    categories,
    series: spec.series.map((series) => ({
      ...series,
      key: "customer-consumed",
      values: account.loading ? categories.map(() => 0) : series.values,
    })),
    notes: usersKnown
      ? [
          {
            name: "消耗用户数",
            values: categories.map((date) => users.get(date) || 0),
          },
        ]
      : undefined,
  };
});
const customerGrowthSpec = computed(() => {
  const spec = pendingTrend(
    growthSpec("customers", "line", "新增租户用户"),
    account.loading,
  );
  return {
    ...spec,
    series: spec.series.map((series) => ({
      ...series,
      key: "customer-growth",
    })),
  };
});
const diagnosisTask = computed(() =>
  displayedTasks.value.find((task) => task.key === "diagnosis"),
);
const diagnosisRecent = computed(() =>
  recent.value.filter((item) => item.kind === "diagnosis").slice(0, 3),
);
const diagnosisSpec = computed<ChartSpec>(() => {
  const task = tasks.value.find((item) => item.key === "diagnosis");
  const values = new Map(
    (task?.trend || []).map((point) => [point.date, numeric(point.value)]),
  );
  const dates = (task?.trend || []).map((point) => point.date);
  return pendingTrend(
    {
      type: "line",
      unit: "任务",
      categories: dates,
      series: [
        {
          key: "tenant-diagnosis",
          name: "品牌诊断",
          values: dates.map((date) => values.get(date) || 0),
        },
      ],
    },
    tasksLoading.value && !task,
  );
});
</script>

<style scoped lang="scss">
.tenant-dashboard {
  max-width: none;
  padding: 14px;
  --db-blue: #2f7bff;
  --db-red: #ff2442;
  --db-orange: #ff9d2e;
  --db-teal: #0ecb8f;
  --db-violet: #8b5cf6;
  --db-muted: var(--el-text-color-regular, #64748b);
}
.tenant-overview {
  margin-bottom: 12px;
  overflow: hidden;
  border-radius: 12px;
  background: var(--db-surface);
  box-shadow: var(--db-shadow);
}
.tenant-overview-head {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  align-items: center;
  gap: 18px;
  min-height: 80px;
  padding: 16px 20px;
  background: linear-gradient(
    105deg,
    var(--db-surface) 60%,
    color-mix(in srgb, var(--db-teal) 4%, var(--db-surface))
  );
}
.tenant-heading {
  display: flex;
  align-items: center;
  gap: 12px;
  min-width: 0;
}
.tenant-heading-icon {
  display: grid;
  place-items: center;
  width: 40px;
  height: 40px;
  flex-shrink: 0;
  border-radius: 11px;
  background: color-mix(in srgb, var(--db-teal) 10%, var(--db-surface));
  color: var(--db-teal);
}
.tenant-heading-icon svg {
  width: 22px;
  height: 22px;
}
.tenant-heading > div {
  min-width: 0;
}
.tenant-title-row {
  display: flex;
  align-items: baseline;
  flex-wrap: wrap;
  gap: 5px 16px;
}
.tenant-title-row h1 {
  font-size: 19px;
  line-height: 1.4;
  font-weight: 600;
}
.tenant-title-row time {
  color: var(--db-muted);
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}
.tenant-heading p {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 4px;
  color: var(--db-muted);
  font-size: 11px;
}
.tenant-heading p > span {
  width: 1px;
  height: 9px;
  background: var(--db-border);
}
.tenant-head-actions {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  flex-wrap: wrap;
  gap: 10px;
}
.tenant-shortcut-trigger {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  min-height: 34px;
  padding: 6px 10px;
  border: 0;
  border-radius: 8px;
  color: var(--db-muted);
  background: var(--db-soft);
  font-size: 11px;
  white-space: nowrap;
  transition:
    color 0.2s,
    background 0.2s;
}
.tenant-shortcut-trigger:hover,
.tenant-shortcut-trigger:focus-visible {
  color: var(--db-teal);
  background: color-mix(in srgb, var(--db-teal) 8%, var(--db-surface));
}
.tenant-shortcut-trigger svg {
  width: 14px;
  height: 14px;
}
.tenant-shortcut-trigger .tenant-shortcut-chevron {
  width: 11px;
  height: 11px;
  transform: rotate(90deg);
}
.tenant-quick-menu-item {
  display: flex;
  align-items: center;
  gap: 9px;
  min-width: 132px;
  padding: 3px 0;
  font-size: 12px;
}
.tenant-quick-menu-item svg {
  width: 16px;
  height: 16px;
  color: var(--el-color-primary);
}
.tenant-quick-menu-item--publish svg {
  color: #ff2442;
}
.tenant-quick-menu-item--site svg {
  color: #f59e0b;
}
.tenant-quick-menu-item svg:last-child {
  width: 13px;
  height: 13px;
  margin-left: auto;
  color: var(--el-text-color-secondary);
}
.tenant-auto-refresh {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 4px;
  width: 112px;
  flex: 0 0 112px;
  min-height: 34px;
  padding: 6px 8px;
  border: 0;
  border-radius: 8px;
  background: var(--db-soft);
  color: var(--db-muted);
  font-size: 11px;
  transition:
    background 0.2s,
    color 0.2s;
}
.tenant-auto-refresh > span {
  flex: 1;
  text-align: center;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}
.tenant-auto-refresh svg {
  width: 14px;
  height: 14px;
  flex-shrink: 0;
}
.tenant-auto-refresh i {
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: currentColor;
  opacity: 0.5;
  flex-shrink: 0;
}
.tenant-auto-refresh.is-active,
.tenant-auto-refresh:hover {
  color: var(--db-teal);
  background: color-mix(in srgb, var(--db-teal) 8%, var(--db-surface));
}
.tenant-auto-refresh:focus-visible {
  outline: 2px solid var(--db-teal);
  outline-offset: 3px;
}
.tenant-refresh-settings > div {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}
.tenant-refresh-settings strong {
  font-size: 13px;
  font-weight: 600;
}
.tenant-refresh-settings label {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 14px;
  font-size: 12px;
}
.tenant-refresh-settings :deep(.el-input-number) {
  width: 120px;
  margin-left: auto;
}
.tenant-refresh-settings p {
  margin: 14px 0 0;
  color: var(--el-text-color-secondary);
  font-size: 11px;
  line-height: 1.7;
}
.tenant-head-actions :deep(.db-range-control) {
  border: 0;
  border-radius: 8px;
  padding: 3px;
  background: var(--db-soft);
  box-shadow: none;
}
.tenant-head-actions :deep(.db-range-control button) {
  padding: 5px 12px;
  border-radius: 5px;
}
.tenant-head-actions :deep(.db-range-control button.active) {
  color: var(--db-teal);
  background: var(--db-surface);
  box-shadow: 0 1px 5px rgb(0 0 0 / 8%);
}
.tenant-head-actions :deep(.db-refresh) {
  width: 34px;
  height: 34px;
  border: 0;
  border-radius: 8px;
  background: var(--db-soft);
}
.tenant-metrics {
  gap: 12px;
  margin-bottom: 12px;
}
.tenant-metrics :deep(.db-metric) {
  --metric-start: #5493ff;
  display: flex;
  flex-direction: column;
  border: 0;
  border-radius: 12px;
  padding: 13px 18px 10px;
  background: var(--db-surface);
  box-shadow: var(--db-shadow);
}
.tenant-metrics :deep(.db-metric--teal) {
  --metric-start: #63e6b0;
}
.tenant-metrics :deep(.db-metric--violet) {
  --metric-start: #a077ff;
}
.tenant-metrics :deep(.db-metric--orange) {
  --metric-accent: var(--db-orange);
  --metric-start: #ffd077;
}
.tenant-metrics :deep(.db-metric::after) {
  width: 110px;
  height: 110px;
  right: -38px;
  top: -46px;
  opacity: 0.8;
}
.tenant-metrics :deep(.db-metric-top) {
  padding-right: 46px;
  min-height: 22px;
}
.tenant-metrics :deep(.db-metric-label) {
  font-size: 12px;
  color: var(--db-muted);
}
.tenant-metrics :deep(.db-metric-icon) {
  position: absolute;
  top: 14px;
  right: 16px;
  width: 36px;
  height: 36px;
  border-radius: 11px;
  color: #fff;
  background: linear-gradient(
    140deg,
    var(--metric-start),
    var(--metric-accent)
  );
  box-shadow:
    0 5px 12px color-mix(in srgb, var(--metric-accent) 18%, transparent),
    inset 0 1px 0 rgb(255 255 255 / 20%);
}
.tenant-metrics :deep(.db-metric-icon svg) {
  width: 19px;
  height: 19px;
}
.tenant-metrics :deep(.db-metric-number) {
  margin: 6px 0 10px;
  min-height: 30px;
}
.tenant-metrics :deep(.db-metric-number > span) {
  font-size: clamp(22px, 1.6vw, 26px);
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  letter-spacing: -0.3px;
}
.tenant-metrics :deep(.db-metric-bottom) {
  position: absolute;
  right: 16px;
  bottom: 12px;
  justify-content: flex-end;
  padding-top: 0;
  max-width: 60%;
  font-size: 10px;
}
.tenant-metrics :deep(.db-metric-bottom) span {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.tenant-metrics :deep(.db-period-dot) {
  display: none;
}
.tenant-zone {
  margin-top: 12px;
}
.tenant-zone-grid {
  display: grid;
  gap: 12px;
  align-items: stretch;
}
.tenant-zone-grid--visibility {
  grid-template-columns: repeat(6, minmax(0, 1fr));
}
.tenant-visibility-card {
  grid-column: 1 / -1;
  border-radius: 12px;
  background: var(--db-surface);
  box-shadow: var(--db-shadow);
  padding: 18px 20px;
}
.tenant-visibility-brands,
.tenant-visibility-trend {
  grid-column: span 3;
  height: 304px;
  display: flex;
  flex-direction: column;
}
.tenant-visibility-trend {
  min-height: 304px;
  height: auto;
}
.tenant-data-toggle {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  margin-left: auto;
  min-height: 24px;
  padding: 3px 10px;
  border: 0;
  border-radius: 6px;
  color: var(--db-muted);
  background: var(--db-soft);
  font-size: 11px;
  white-space: nowrap;
  transition:
    color 0.2s,
    background 0.2s;
}
.tenant-data-toggle:hover,
.tenant-data-toggle:focus-visible {
  color: var(--db-red);
  background: color-mix(in srgb, var(--db-red) 7%, var(--db-surface));
}
.tenant-data-toggle.is-open {
  color: var(--db-red);
  background: color-mix(in srgb, var(--db-red) 7%, var(--db-surface));
}
.tenant-data-toggle svg {
  width: 13px;
  height: 13px;
}
.tenant-personnel-tabs {
  display: inline-flex;
  margin-left: auto;
  padding: 3px;
  border-radius: 8px;
  background: var(--db-soft);
}
.tenant-personnel-tabs button {
  min-height: 24px;
  padding: 3px 11px;
  border: 0;
  border-radius: 6px;
  color: var(--db-muted);
  font-size: 11px;
  transition:
    color 0.2s,
    background 0.2s;
}
.tenant-personnel-tabs button.is-active {
  color: var(--db-orange);
  background: var(--db-surface);
  box-shadow: 0 1px 5px rgb(0 0 0 / 8%);
}
.tenant-visibility-competitors,
.tenant-visibility-calendar,
.tenant-visibility-platforms {
  grid-column: span 2;
}
.tenant-visibility-calendar {
  --panel-accent: var(--db-teal);
}
.tenant-visibility-trend {
  --panel-accent: var(--db-red);
}
.tenant-visibility-competitors {
  --panel-accent: var(--db-violet);
}
.tenant-visibility-platforms {
  --panel-accent: var(--db-blue);
}
.tenant-zone-grid--account {
  grid-template-columns: repeat(6, minmax(0, 1fr));
}
.tenant-zone-grid--customer {
  grid-template-columns: repeat(6, minmax(0, 1fr));
}
.tenant-zone-grid--people {
  grid-template-columns: repeat(6, minmax(0, 1fr));
}
.tenant-personnel,
.tenant-logins,
.tenant-login-devices,
.tenant-attributes {
  grid-column: span 2;
}
.tenant-login-recent {
  grid-column: span 4;
}
.tenant-login-devices {
  --panel-accent: var(--db-blue);
}
.tenant-attributes {
  --panel-accent: var(--db-teal);
}
.tenant-login-recent {
  --panel-accent: var(--db-blue);
}
.tenant-split {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
}
.tenant-split-item {
  min-width: 0;
}
.tenant-split-heading {
  display: block;
  margin-bottom: 6px;
  color: var(--db-muted);
  font-size: 11px;
}
.tenant-attr {
  display: flex;
  flex-direction: column;
  gap: 9px;
}
.tenant-attr-row {
  display: grid;
  grid-template-columns: 34px minmax(0, 1fr) 64px;
  align-items: center;
  gap: 8px;
}
.tenant-attr-row > span:first-child {
  color: var(--db-muted);
  font-size: 11px;
}
.tenant-attr-row strong {
  text-align: right;
  color: var(--db-text);
  font-size: 11px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}
.tenant-attr-bar--male {
  background: #2f7bff;
}
.tenant-attr-bar--female {
  background: #ff6fa5;
}
.tenant-attr-bar--unknown {
  background: #cdd6e4;
}
.tenant-attr-bar--identified {
  background: linear-gradient(
    90deg,
    color-mix(in srgb, var(--db-teal) 45%, var(--db-surface)),
    var(--db-teal)
  );
}
.tenant-attr-identified {
  display: flex;
  flex-direction: column;
  gap: 7px;
  padding-top: 2px;
}
.tenant-attr-identified > div {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 10px;
}
.tenant-attr-identified span {
  color: var(--db-muted);
  font-size: 11px;
}
.tenant-attr-identified strong {
  color: var(--db-text);
  font-size: 11px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}
.tenant-login-list {
  display: flex;
  flex-direction: column;
}
.tenant-login-item {
  display: grid;
  grid-template-columns: minmax(0, 1.2fr) 58px 68px minmax(0, 1.3fr) 68px 74px;
  align-items: center;
  gap: 10px;
  padding: 10px 0;
}
.tenant-login-item + .tenant-login-item {
  border-top: 1px solid var(--db-grid);
}
.tenant-login-name {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--db-text);
  font-size: 12px;
  font-weight: 500;
}
.tenant-login-tag {
  justify-self: start;
  padding: 2px 7px;
  border-radius: 5px;
  color: var(--db-teal);
  background: color-mix(in srgb, var(--db-teal) 8%, var(--db-surface));
  font-size: 10px;
  line-height: 1.4;
  white-space: nowrap;
}
.tenant-login-tag.is-member {
  color: var(--db-violet);
  background: color-mix(in srgb, var(--db-violet) 8%, var(--db-surface));
}
.tenant-login-meta {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--db-muted);
  font-size: 11px;
}
.tenant-login-item time {
  color: var(--db-muted);
  font-size: 10px;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
  text-align: right;
}
.tenant-login-empty {
  display: grid;
  place-items: center;
  min-height: 200px;
  color: var(--db-muted);
  font-size: 12px;
}
.tenant-zone-grid--business {
  grid-template-columns: repeat(6, minmax(0, 1fr));
}
.tenant-account-card {
  grid-column: 1 / -1;
  border-radius: 12px;
  background: var(--db-surface);
  box-shadow: var(--db-shadow);
  padding: 18px 20px;
}
.tenant-consume {
  grid-column: span 3;
  --panel-accent: var(--db-red);
}
.tenant-customer-consume {
  grid-column: span 3;
  --panel-accent: var(--db-violet);
}
.tenant-growth {
  grid-column: span 4;
  --panel-accent: var(--db-teal);
}
.tenant-ranking {
  grid-column: span 2;
  --panel-accent: var(--db-red);
}
.tenant-diagnosis {
  grid-column: span 2;
  --panel-accent: var(--db-red);
}
.tenant-trend {
  grid-column: span 4;
  --panel-accent: var(--db-blue);
}
.tenant-status {
  grid-column: span 2;
  --panel-accent: var(--db-teal);
}
.tenant-sites {
  grid-column: span 2;
  --panel-accent: var(--db-blue);
}
.tenant-personnel {
  --panel-accent: var(--db-orange);
}
.tenant-recent {
  grid-column: span 2;
  --panel-accent: var(--db-orange);
}
.tenant-logins {
  --panel-accent: var(--db-orange);
}
.tenant-login-chips {
  display: flex;
  gap: 8px;
  margin-bottom: 10px;
}
.tenant-login-chip {
  display: inline-flex;
  align-items: baseline;
  gap: 8px;
  width: fit-content;
  padding: 8px 13px;
  border-radius: 8px;
  background: color-mix(in srgb, var(--db-orange) 5%, var(--db-surface));
}
.tenant-login-chip span {
  color: var(--db-muted);
  font-size: 11px;
  white-space: nowrap;
}
.tenant-login-chip strong {
  display: flex;
  align-items: baseline;
  gap: 4px;
  color: var(--db-text);
  font-size: 17px;
  line-height: 1.2;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}
.tenant-login-chip strong small {
  font-size: 10px;
  color: var(--db-muted);
  font-weight: 400;
}
.tenant-login-places {
  margin-top: 10px;
}
.tenant-login-places-heading {
  display: block;
  color: var(--db-muted);
  font-size: 10px;
}
.tenant-place {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 84px 46px;
  align-items: center;
  gap: 8px;
  padding: 7px 0;
}
.tenant-place + .tenant-place {
  border-top: 1px solid var(--db-grid);
}
.tenant-place-name {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--db-text);
  font-size: 11px;
}
.tenant-place-track {
  height: 4px;
  border-radius: 4px;
  background: var(--db-soft);
  overflow: hidden;
}
.tenant-place-track i {
  display: block;
  height: 100%;
  border-radius: inherit;
  background: linear-gradient(
    90deg,
    color-mix(in srgb, var(--db-orange) 45%, var(--db-surface)),
    var(--db-orange)
  );
  transition: width 0.8s cubic-bezier(0.25, 0.8, 0.35, 1);
}
.tenant-place strong {
  text-align: right;
  color: var(--db-muted);
  font-size: 10px;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}
.tenant-zone-grid :deep(.db-panel) {
  border: 0;
  border-radius: 12px;
  padding: 18px 20px 12px;
  box-shadow: var(--db-shadow);
}
.tenant-zone-grid :deep(.db-panel-head) {
  min-height: 26px;
  margin-bottom: 12px;
  gap: 8px 12px;
}
.tenant-zone-grid :deep(.db-panel-heading h2) {
  font-size: 16px;
  font-weight: 600;
}
.tenant-zone-grid :deep(.db-panel-heading::before) {
  content: "";
  width: 6px;
  height: 6px;
  border-radius: 2px;
  background: var(--panel-accent, var(--db-blue));
  box-shadow: 0 0 0 4px
    color-mix(in srgb, var(--panel-accent, var(--db-blue)) 8%, transparent);
  margin-right: 3px;
  flex-shrink: 0;
}
.tenant-zone-grid :deep(.db-panel-mark) {
  display: none;
}
.tenant-zone-grid :deep(.db-panel-caption) {
  font-size: 12px;
}
.tenant-zone-grid :deep(.chart-data) {
  border-top: 0;
  margin-top: 4px;
}
.tenant-zone-grid :deep(.chart-data summary) {
  width: fit-content;
  padding: 6px 0;
  font-size: 11px;
  opacity: 0.8;
}
.tenant-zone-grid :deep(.chart-data summary span) {
  display: none;
}
.tenant-customer-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 12px;
}
.tenant-customer-chip {
  --chip-color: var(--db-teal);
  display: flex;
  align-items: center;
  gap: 12px;
  width: fit-content;
  max-width: 100%;
  padding: 9px 14px;
  border-radius: 8px;
  background: color-mix(in srgb, var(--chip-color) 5%, var(--db-surface));
}
.tenant-customer-chip--new {
  --chip-color: var(--db-blue);
}
.tenant-customer-chip--logged {
  --chip-color: var(--db-red);
}
.tenant-customer-chip span {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  color: var(--db-muted);
  font-size: 11px;
  white-space: nowrap;
}
.tenant-customer-chip i {
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: var(--chip-color);
  flex-shrink: 0;
}
.tenant-customer-chip strong {
  display: flex;
  align-items: baseline;
  gap: 4px;
  color: var(--db-text);
  font-size: 18px;
  line-height: 1.2;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  overflow-wrap: anywhere;
}
.tenant-customer-chip strong small {
  font-size: 10px;
  color: var(--db-muted);
  font-weight: 400;
}
.tenant-business-summary {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 8px;
  margin-bottom: 12px;
}
.tenant-business-item {
  --business-color: var(--db-blue);
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  min-height: 48px;
  min-width: 0;
  padding: 9px 12px;
  border-radius: 8px;
  background: color-mix(in srgb, var(--business-color) 4%, var(--db-surface));
}
.tenant-business-item--ai_creation {
  --business-color: var(--db-violet);
}
.tenant-business-item--smart_publish {
  --business-color: var(--db-red);
}
.tenant-business-item--site_build {
  --business-color: var(--db-orange);
}
.tenant-business-item > span {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 11px;
  color: var(--db-muted);
  white-space: nowrap;
}
.tenant-business-item i {
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: var(--business-color);
  flex-shrink: 0;
}
.tenant-business-item strong {
  font-size: 18px;
  font-weight: 600;
  line-height: 1.2;
  color: var(--db-text);
  font-variant-numeric: tabular-nums;
  overflow-wrap: anywhere;
}
.tenant-business-item small {
  margin-left: 3px;
  font-size: 10px;
  color: var(--db-muted);
  font-weight: 400;
}
.tenant-recent :deep(.db-activity-item) {
  padding: 12px 0;
  gap: 10px;
}
.tenant-recent :deep(.db-activity-icon--ai_creation) {
  color: var(--db-violet);
  background: color-mix(in srgb, var(--db-violet) 8%, var(--db-surface));
}
.tenant-recent :deep(.db-activity-icon--site) {
  color: var(--db-orange);
  background: color-mix(in srgb, var(--db-orange) 8%, var(--db-surface));
}
.tenant-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 6px 12px;
  margin-top: 12px;
  padding: 0 4px 4px;
  color: var(--db-muted);
  font-size: 10px;
}
.tenant-footer > span {
  display: inline-flex;
  align-items: center;
  gap: 5px;
}
.tenant-footer svg {
  width: 12px;
  height: 12px;
}
@media (max-width: 1199px) {
  .tenant-overview-head {
    grid-template-columns: minmax(0, 1fr);
    gap: 12px;
  }
  .tenant-head-actions {
    justify-content: flex-start;
  }
  .tenant-zone-grid--visibility {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .tenant-visibility-card {
    grid-column: 1 / -1;
  }
  .tenant-visibility-brands,
  .tenant-visibility-trend,
  .tenant-visibility-competitors,
  .tenant-visibility-calendar,
  .tenant-visibility-platforms {
    grid-column: span 1;
  }
  .tenant-zone-grid--account {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .tenant-account-card {
    grid-column: 1 / -1;
  }
  .tenant-consume,
  .tenant-customer-consume {
    grid-column: span 1;
  }
  .tenant-zone-grid--customer {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .tenant-growth,
  .tenant-ranking {
    grid-column: span 2;
  }
  .tenant-zone-grid--business {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .tenant-diagnosis {
    grid-column: span 1;
  }
  .tenant-trend,
  .tenant-status {
    grid-column: span 2;
  }
  .tenant-sites,
  .tenant-personnel,
  .tenant-logins,
  .tenant-login-devices,
  .tenant-attributes,
  .tenant-recent {
    grid-column: span 1;
  }
  .tenant-login-recent {
    grid-column: 1 / -1;
  }
  .tenant-business-summary {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
@media (max-width: 767px) {
  .tenant-overview-head {
    gap: 14px;
    padding: 16px;
  }
  .tenant-title-row h1 {
    font-size: 18px;
  }
  .tenant-title-row time {
    font-size: 11px;
  }
  .tenant-head-actions {
    width: 100%;
    justify-content: stretch;
    margin-left: 0;
  }
  .tenant-head-actions :deep(.db-toolbar) {
    width: 100%;
  }
  .tenant-zone {
    margin-top: 14px;
  }
  .tenant-zone-grid--visibility,
  .tenant-zone-grid--account,
  .tenant-zone-grid--customer,
  .tenant-zone-grid--people,
  .tenant-zone-grid--business {
    grid-template-columns: minmax(0, 1fr);
  }
  .tenant-zone-grid--visibility > *,
  .tenant-zone-grid--account > *,
  .tenant-zone-grid--customer > *,
  .tenant-zone-grid--people > *,
  .tenant-zone-grid--business > * {
    grid-column: 1;
  }
  .tenant-account-card {
    padding: 16px;
  }
  .tenant-zone-grid :deep(.db-panel) {
    padding: 18px 16px 12px;
  }
  .tenant-zone-grid :deep(.db-panel-heading h2) {
    font-size: 15px;
  }
  .tenant-zone-grid :deep(.db-panel-caption) {
    font-size: 11px;
  }
}
</style>
