<template>
  <div class="full-layout" style="overflow-y: auto">
    <div class="ac-page m-15">
      <div class="hero">
        <div class="hero-deco hero-deco--1"></div>
        <div class="hero-deco hero-deco--2"></div>

        <div class="hero-grid">
          <div class="hero-left">
            <div class="hero-brand">
              <el-icon> <Wallet /> </el-icon><span>蓝鲸账户</span>
              <span class="hero-date">{{ todayStr }}</span>
              <span
                class="hero-refresh"
                @click="handleRefresh"
                :class="{ 'is-disabled': refreshDisabled }"
              >
                <el-icon>
                  <Refresh />
                </el-icon>
                <span v-if="refreshCountdown > 0">{{ refreshCountdown }}s</span>
              </span>
            </div>
            <div class="hero-balance">
              <span class="hero-balance-label">可用算力</span>
              <div class="hero-balance-row">
                <span class="hero-balance-num"
                  ><count-to
                    :startVal="prevAccount.balance"
                    :endVal="account.balance"
                    :duration="800"
                /></span>
                <el-button
                  class="hero-recharge-btn"
                  type="primary"
                  round
                  size="small"
                  @click="showRecharge = true"
                >
                  <el-icon>
                    <Plus />
                  </el-icon>
                  兑换
                </el-button>
              </div>
            </div>
            <div class="hero-pills">
              <span class="hero-pill hero-pill--green"
                ><el-icon>
                  <Top />
                </el-icon>
                总充值
                <count-to
                  :startVal="prevAccount.income"
                  :endVal="account.income"
                  :duration="800"
              /></span>
              <span class="hero-pill hero-pill--red"
                ><el-icon>
                  <Bottom />
                </el-icon>
                消耗
                <count-to
                  :startVal="prevAccount.outcome"
                  :endVal="account.outcome"
                  :duration="800"
              /></span>
              <span class="hero-pill hero-pill--blue"
                ><el-icon>
                  <Lock />
                </el-icon>
                不可用
                <count-to
                  :startVal="prevAccount.freeze_amount"
                  :endVal="account.freeze_amount"
                  :duration="800"
              /></span>
              <span class="hero-pill hero-pill--cyan"
                ><el-icon>
                  <DataAnalysis />
                </el-icon>
                <count-to
                  :startVal="prevTotalTransactions"
                  :endVal="totalTransactions"
                  :duration="800"
                />
                笔</span
              >
            </div>
          </div>

          <div class="hero-heatmap">
            <div class="hm-tip-bar" v-if="hoverCell >= 0">
              {{ heatmapData[hoverCell].date }} · 消费
              <b>{{ heatmapData[hoverCell].val }}</b> 算力
            </div>
            <div class="hm-body">
              <div class="hm-days">
                <span>一</span><span></span><span>三</span><span></span
                ><span>五</span><span></span><span>日</span>
              </div>
              <div class="hm-grid">
                <div
                  v-for="(cell, i) in heatmapData"
                  :key="i"
                  class="hm-cell"
                  :class="'hm-l' + cell.level"
                  @mouseenter="hoverCell = i"
                  @mouseleave="hoverCell = -1"
                >
                </div>
              </div>
            </div>
            <div class="hm-legend">
              <span>较少</span>
              <i class="hm-sq hm-l0"></i>
              <i class="hm-sq hm-l1"></i>
              <i class="hm-sq hm-l2"></i>
              <i class="hm-sq hm-l3"></i>
              <i class="hm-sq hm-l4"></i>
              <span>较多</span>
            </div>
          </div>
        </div>
      </div>

      <div class="stat-cards">
        <div class="stat-card" v-for="c in statCards" :key="c.key">
          <div class="stat-card-head">
            <div
              class="stat-card-icon"
              :style="{ background: c.iconBg, color: c.iconColor }"
            >
              <el-icon>
                <component :is="c.icon" />
              </el-icon>
            </div>
            <span class="stat-card-name">{{ c.name }}</span>
            <span
              class="stat-chip"
              :class="c.up ? 'stat-chip-up' : 'stat-chip-down'"
              >{{ c.up ? "↑" : "↓" }}{{ c.pct }}</span
            >
          </div>
          <div class="stat-card-val"
            ><count-to
              :startVal="c.prevValue"
              :endVal="c.value"
              :duration="800"
            /><span class="stat-card-unit">{{ c.unit }}</span></div
          >
          <div class="stat-card-subs">
            <div class="stat-sub" v-for="s in c.subs" :key="s.label">
              <span class="stat-sub-val" :style="{ color: s.color || '' }">{{
                s.val
              }}</span>
              <span class="stat-sub-label">{{ s.label }}</span>
            </div>
          </div>
          <div class="stat-card-bar-track" v-if="c.bar">
            <div
              class="stat-card-bar-fill"
              :style="{ width: c.bar + '%', background: c.iconColor }"
            ></div>
          </div>
        </div>
      </div>

      <div class="ac-section">
        <div class="ac-section-head">
          <span class="ac-section-title">交易流水</span>
          <div class="ac-section-actions">
            <el-select
              v-model="recordParams.type"
              placeholder="交易类型"
              clearable
              size="small"
              style="width: 120px"
              @change="handleSearch"
            >
              <el-option label="收入" value="income" /><el-option
                label="支出"
                value="expense"
              />
            </el-select>
            <el-select
              v-model="recordParams.biz_type"
              placeholder="业务类型"
              clearable
              size="small"
              style="width: 130px"
              @change="handleSearch"
            >
              <el-option label="充值" value="recharge" /><el-option
                label="AI诊断"
                value="ai_diagnose"
              /><el-option label="蒸馏拓词" value="ai_distillation" />
            </el-select>
          </div>
        </div>
        <el-table
          v-loading="loading"
          :data="dataList"
          :cell-style="{ padding: '8px 0' }"
          size="small"
        >
          <el-table-column
            label="流水单号"
            prop="record_on"
            min-width="180"
            align="center"
            show-overflow-tooltip
          />
          <el-table-column
            label="交易主题"
            prop="subject"
            min-width="160"
            show-overflow-tooltip
          />
          <el-table-column label="业务类型" min-width="180" align="center">
            <template #default="{ row }">
              <span class="biz-tag" :class="'biz-' + row.biz_type">{{
                bizTagText(row.biz_type)
              }}</span>
            </template>
          </el-table-column>
          <el-table-column label="类型" width="80" align="center">
            <template #default="{ row }">
              <el-tag
                size="small"
                :class="{ 'tag-pre': isPreDeduct(row) }"
                :type="
                  isRefund(row)
                    ? 'success'
                    : isPreDeduct(row)
                      ? 'info'
                      : row.amount > 0
                        ? 'success'
                        : 'warning'
                "
                effect="light"
              >
                {{
                  isRefund(row)
                    ? "退回"
                    : isPreDeduct(row)
                      ? "预扣款"
                      : row.amount > 0
                        ? "转入"
                        : "消费"
                }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="交易前算力" min-width="120" align="center">
            <template #default="{ row }"
              ><span style="color: var(--el-text-color-placeholder)">{{
                row.before_balance
              }}</span></template
            >
          </el-table-column>
          <el-table-column label="变动算力" min-width="120" align="center">
            <template #default="{ row }">
              <span
                :style="{
                  color: isRefund(row)
                    ? 'var(--el-color-success)'
                    : isPreDeduct(row)
                      ? '#7c3aed'
                      : row.amount > 0
                        ? 'var(--el-color-success)'
                        : 'var(--el-color-warning)',
                  fontWeight: 600,
                }"
              >
                {{ row.amount > 0 ? "+" + row.amount : row.amount }}
              </span>
            </template>
          </el-table-column>
          <el-table-column label="交易后算力" min-width="120" align="center">
            <template #default="{ row }"
              ><span class="txt-blue">{{ row.after_balance }}</span></template
            >
          </el-table-column>
          <el-table-column label="时间" min-width="160" align="center">
            <template #default="{ row }">{{
              formatTime(row.created_at)
            }}</template>
          </el-table-column>
          <el-table-column label="状态" min-width="160" align="center">
            <template #default="{ row }">
              <span
                class="status-tag"
                :class="
                  isRefund(row)
                    ? 'status-in'
                    : isPreDeduct(row)
                      ? 'status-pending'
                      : row.amount > 0
                        ? 'status-in'
                        : 'status-out'
                "
                >{{ row.status_text }}</span
              >
            </template>
          </el-table-column>
          <el-table-column
            label="备注"
            prop="remarks"
            min-width="140"
            show-overflow-tooltip
          />
        </el-table>
        <div class="footer-pagination-container">
          <el-pagination
            size="small"
            v-model:current-page="recordParams.page"
            v-model:page-size="recordParams.page_size"
            :page-sizes="[10, 20, 30, 50]"
            layout="total, sizes, prev, pager, next, jumper"
            :total="dataListTotal"
            @size-change="() => queryRecordList()"
            @current-change="() => queryRecordList()"
          />
        </div>
      </div>
    </div>

    <el-dialog
      v-model="showRecharge"
      title="卡密兑换"
      width="460px"
      destroy-on-close
      append-to-body
      align-center
    >
      <el-form label-position="top">
        <el-form-item label="卡密">
          <el-input v-model="cardKey" placeholder="请输入卡密" clearable />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showRecharge = false">取消</el-button>
        <el-button
          type="primary"
          :loading="exchangeLoading"
          @click="handleExchange"
          >确认兑换</el-button
        >
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts" name="accountInfo">
import {
  getAccountStats,
  getAccountRecordList,
  getAccountHeatmap,
  exchangeRedemptionCode,
} from "@/api/biz/accountInfo";
import { showToastOk, showToastFail } from "@/components/f-toast";
import { queryDict } from "@/utils/dict";
import { CountTo } from "vue3-count-to";
import bus from "@/utils/bus";
import dayjs from "dayjs";

interface RecordParams {
  page: number;
  page_size: number;
  type: string;
  biz_type: string;
}

const loading = ref(false);
const dataList = ref<any[]>([]);
const dataListTotal = ref(0);

const recordParams = ref<RecordParams>({
  page: 1,
  page_size: 20,
  type: "",
  biz_type: "",
});

const account = reactive({
  balance: 0,
  income: 0,
  outcome: 0,
  freeze_amount: 0,
});
const prevAccount = reactive({
  balance: 0,
  income: 0,
  outcome: 0,
  freeze_amount: 0,
});

const monthIncome = ref(0);
const monthOutcome = ref(0);
const totalTransactions = ref(0);
const aiCost = ref(0);
const distillCost = ref(0);
const aiCount = ref(0);
const distillCount = ref(0);
const prevMonthIncome = ref(0);
const prevMonthOutcome = ref(0);
const prevTotalTransactions = ref(0);
const prevAiCost = ref(0);
const prevDistillCost = ref(0);
const prevAiCount = ref(0);
const prevDistillCount = ref(0);

const refreshCountdown = ref(0);
const refreshDisabled = computed(() => refreshCountdown.value > 0);
let refreshTimer: any = null;

const todayStr = new Date().toLocaleDateString("zh-CN", {
  month: "long",
  day: "numeric",
  weekday: "long",
});

const hoverCell = ref(-1);
const showRecharge = ref(false);
const cardKey = ref("");
const exchangeLoading = ref(false);

const heatmapData = ref<any[]>([]);

const formatNum = (val: any) => {
  const num = Number(val) || 0;
  return String(Math.round(num));
};

const bizTypeOptions = ref<any[]>([]);

const bizTagText = (biz: string) => {
  const item = bizTypeOptions.value.find((d: any) => d.value === biz);
  return item?.label || biz || "-";
};

const isPreDeduct = (row: any) =>
  /预扣/.test(row?.status_text || "") && !/退回/.test(row?.status_text || "");
const isRefund = (row: any) => /退回/.test(row?.status_text || "");

const formatTime = (val: any) => {
  return val ? dayjs(val).format("YYYY-MM-DD HH:mm") : "-";
};

const statCards = computed(() => {
  const total = account.outcome || 1;
  return [
    {
      name: "日均消费",
      key: "daily",
      icon: "DataLine",
      iconBg: "rgba(0,94,236,0.08)",
      iconColor: "#005eec",
      value: Math.round(monthOutcome.value / 30),
      prevValue: Math.round(prevMonthOutcome.value / 30),
      unit: "算力/天",
      up: false,
      pct: "8.3%",
      bar: 65,
      subs: [
        { val: formatNum(monthOutcome.value), label: "本月消费" },
        {
          val: Math.round(monthOutcome.value / 30),
          label: "日均",
          color: "#94a3b8",
        },
        { val: formatNum(totalTransactions.value), label: "交易笔数" },
      ],
    },
    {
      name: "AI 诊断",
      key: "diagnose",
      icon: "Aim",
      iconBg: "rgba(0,94,236,0.08)",
      iconColor: "#005eec",
      value: aiCost.value,
      prevValue: prevAiCost.value,
      unit: "算力",
      up: false,
      pct: "3.1%",
      bar: total > 0 ? Math.round((aiCost.value / total) * 100) : 0,
      subs: [
        { val: formatNum(aiCount.value), label: "诊断次数" },
        {
          val:
            aiCount.value > 0
              ? formatNum(Math.round(aiCost.value / aiCount.value))
              : "0",
          label: "均价/次",
        },
        {
          val:
            total > 0 ? Math.round((aiCost.value / total) * 100) + "%" : "0%",
          label: "消费占比",
        },
      ],
    },
    {
      name: "蒸馏拓词",
      key: "distill",
      icon: "MagicStick",
      iconBg: "rgba(6,182,212,0.08)",
      iconColor: "#06b6d4",
      value: distillCost.value,
      prevValue: prevDistillCost.value,
      unit: "算力",
      up: true,
      pct: "25.0%",
      bar: total > 0 ? Math.round((distillCost.value / total) * 100) : 0,
      subs: [
        { val: formatNum(distillCount.value), label: "拓词次数" },
        { val: formatNum(distillCount.value * 50), label: "生成选题" },
        {
          val:
            total > 0
              ? Math.round((distillCost.value / total) * 100) + "%"
              : "0%",
          label: "消费占比",
        },
      ],
    },
    {
      name: "本月净增",
      key: "net",
      icon: "TrendCharts",
      iconBg: "rgba(16,185,129,0.08)",
      iconColor: "#10b981",
      value: monthIncome.value - monthOutcome.value,
      prevValue: prevMonthIncome.value - prevMonthOutcome.value,
      unit: "算力",
      up: true,
      pct: "15.2%",
      bar: 72,
      subs: [
        {
          val: "+" + formatNum(monthIncome.value),
          label: "充值",
          color: "#10b981",
        },
        {
          val: "-" + formatNum(monthOutcome.value),
          label: "消费",
          color: "#e11d48",
        },
        { val: formatNum(account.balance), label: "当前余额" },
      ],
    },
  ];
});

const handleSearch = () => {
  recordParams.value.page = 1;
  queryRecordList();
};

const handleRefresh = () => {
  if (refreshCountdown.value > 0) return;
  queryStats();
  queryHeatmap();
  queryRecordList();
  bus.emit("refresh-account-balance");
  refreshCountdown.value = 10;
  refreshTimer = setInterval(() => {
    refreshCountdown.value--;
    if (refreshCountdown.value <= 0) {
      clearInterval(refreshTimer);
      refreshTimer = null;
    }
  }, 1000);
};

const handleExchange = async () => {
  if (!cardKey.value.trim()) {
    showToastFail("请输入卡密");
    return;
  }
  exchangeLoading.value = true;
  showLoading("兑换中...");
  try {
    const { data: res } = await exchangeRedemptionCode(cardKey.value.trim());
    showToastOk(`兑换成功，获得 ${formatNum(res?.result?.amount)} 算力`);
    cardKey.value = "";
    showRecharge.value = false;
    bus.emit("refresh-account-balance");
    queryStats();
    queryHeatmap();
    queryRecordList();
  } catch (error: any) {
    showToastFail(error.err_msg || "兑换失败");
  } finally {
    exchangeLoading.value = false;
  }
};

async function queryStats() {
  try {
    const { data: res } = await getAccountStats();
    const r = res?.result || {};
    prevAccount.balance = account.balance;
    prevAccount.income = account.income;
    prevAccount.outcome = account.outcome;
    prevAccount.freeze_amount = account.freeze_amount;
    prevMonthIncome.value = monthIncome.value;
    prevMonthOutcome.value = monthOutcome.value;
    prevTotalTransactions.value = totalTransactions.value;
    prevAiCost.value = aiCost.value;
    prevAiCount.value = aiCount.value;
    prevDistillCost.value = distillCost.value;
    prevDistillCount.value = distillCount.value;
    account.balance = r.balance || 0;
    account.income = r.income || 0;
    account.outcome = r.outcome || 0;
    account.freeze_amount = r.freeze_amount || 0;
    monthIncome.value = r.month_income || 0;
    monthOutcome.value = r.month_outcome || 0;
    totalTransactions.value = r.total_transactions || 0;
    aiCost.value = r.ai_cost || 0;
    aiCount.value = r.ai_count || 0;
    distillCost.value = r.distill_cost || 0;
    distillCount.value = r.distill_count || 0;
  } catch (error: any) {
    showToastFail(error?.err_msg || "获取统计数据失败");
  }
}

async function queryHeatmap() {
  try {
    const { data: res } = await getAccountHeatmap();
    heatmapData.value = res?.result || [];
  } catch (error: any) {
    heatmapData.value = [];
  }
}

async function queryRecordList() {
  loading.value = true;
  try {
    const params: any = { ...recordParams.value };
    Object.keys(params).forEach((key) => {
      if (params[key] === undefined || params[key] === "") delete params[key];
    });
    const { data: res } = await getAccountRecordList(params);
    const result = res?.result || {};
    dataList.value = result.rows || [];
    dataListTotal.value = result.total ?? 0;
  } catch (error: any) {
    showToastFail(error?.err_msg || "获取流水记录失败");
    dataList.value = [];
    dataListTotal.value = 0;
  } finally {
    loading.value = false;
  }
}

onMounted(() => {
  queryDict("UserAccountRecordBizType").then((data) => {
    bizTypeOptions.value = data || [];
  });
  queryStats();
  queryHeatmap();
  queryRecordList();
});

onUnmounted(() => {
  if (refreshTimer) {
    clearInterval(refreshTimer);
    refreshTimer = null;
  }
});
</script>

<style lang="scss" scoped>
$blue: #005eec;
$blue-light: #3a7eff;
$blue-dim: #6ba0ff;
$hero-1: #06112e;
$hero-2: #091c52;
$hero-3: #0c2870;
$on-dark: #e2e8f0;
$on-dark-sub: #94a3b8;
$on-dark-dim: #64748b;

.ac-page {
  border-radius: 12px;
  padding: 24px;
  background-color: var(--el-bg-color);
}

.hero {
  position: relative;
  overflow: hidden;
  border-radius: 16px;
  margin-bottom: 16px;
  background: linear-gradient(135deg, $hero-1 0%, $hero-2 50%, $hero-3 100%);

  .hero-deco {
    position: absolute;
    border-radius: 50%;
    filter: blur(60px);

    &--1 {
      width: 300px;
      height: 300px;
      top: -100px;
      right: 10%;
      background: rgba(96, 165, 250, 0.1);
    }

    &--2 {
      width: 200px;
      height: 200px;
      bottom: -80px;
      left: 15%;
      background: rgba(34, 211, 238, 0.05);
    }
  }

  .hero-grid {
    position: relative;
    display: flex;
    align-items: center;
    gap: 28px;
    padding: 28px 32px;
  }

  .hero-left {
    flex: 1;

    .hero-brand {
      display: flex;
      align-items: center;
      gap: 6px;
      font-size: 13px;
      font-weight: 600;
      color: $blue-dim;
      margin-bottom: 18px;

      .hero-date {
        font-weight: 400;
        color: $on-dark-dim;
        margin-left: 6px;
      }

      .hero-refresh {
        display: flex;
        align-items: center;
        gap: 4px;
        margin-left: auto;
        padding: 4px 12px;
        border-radius: 16px;
        font-size: 13px;
        font-weight: 500;
        color: $on-dark-sub;
        background: rgba(#fff, 0.08);
        cursor: pointer;
        transition: all 0.2s;

        .el-icon {
          font-size: 15px;
        }

        &:hover {
          color: #fff;
          background: rgba(#fff, 0.14);
        }

        &.is-disabled {
          color: $on-dark-dim;
          cursor: not-allowed;
          opacity: 0.4;
        }
      }
    }

    .hero-balance {
      display: flex;
      flex-direction: column;
      gap: 4px;
      margin-bottom: 18px;

      .hero-balance-label {
        font-size: 13px;
        color: $on-dark-sub;
      }

      .hero-balance-num {
        font-size: 42px;
        font-weight: 800;
        color: #fff;
        line-height: 1;
        font-variant-numeric: tabular-nums;
      }
    }

    .hero-pills {
      display: flex;
      gap: 8px;
      flex-wrap: wrap;

      .hero-pill {
        display: inline-flex;
        align-items: center;
        gap: 4px;
        padding: 5px 10px;
        border-radius: 20px;
        font-size: 12px;
        font-weight: 500;

        &--green {
          background: rgba(74, 222, 128, 0.1);
          color: #4ade80;
        }

        &--red {
          background: rgba(252, 165, 165, 0.1);
          color: #fca5a5;
        }

        &--blue {
          background: rgba(96, 165, 250, 0.1);
          color: $blue-light;
        }

        &--cyan {
          background: rgba(34, 211, 238, 0.1);
          color: #22d3ee;
        }
      }
    }
  }

  .hero-donut {
    flex-shrink: 0;
    position: relative;
    width: 130px;
    height: 130px;

    .donut-svg {
      width: 100%;
      height: 100%;
    }

    .donut-center {
      position: absolute;
      top: 50%;
      left: 50%;
      transform: translate(-50%, -50%);
      display: flex;
      flex-direction: column;
      align-items: center;
      gap: 2px;

      .donut-total {
        font-size: 16px;
        font-weight: 700;
        color: #fff;
        font-variant-numeric: tabular-nums;
      }

      .donut-label {
        font-size: 10px;
        color: $on-dark-dim;
      }
    }
  }

  .hero-heatmap {
    flex-shrink: 0;
    display: flex;
    flex-direction: column;
    gap: 8px;

    .hm-head {
      display: flex;
      align-items: center;
      gap: 8px;

      span {
        font-size: 13px;
        color: $on-dark-sub;
      }

      .hm-unit {
        font-size: 10px;
        color: $on-dark-dim;
        padding: 2px 8px;
        border-radius: 8px;
        background: rgba(#fff, 0.06);
      }
    }

    .hm-tip-bar {
      position: absolute;
      z-index: 10;
      top: 0;
      right: 0;
      font-size: 12px;
      color: #fff;
      padding: 3px 10px;
      border-radius: 6px;
      background: rgba(0, 0, 0, 0.6);
      pointer-events: none;
      white-space: nowrap;

      b {
        color: #3a7eff;
        font-weight: 700;
        font-size: 14px;
      }
    }

    .hm-tip-empty {
      display: none;
    }

    .hm-body {
      display: flex;
      gap: 8px;

      .hm-days {
        display: grid;
        grid-template-rows: repeat(7, 16px);
        gap: 4px;
        flex-shrink: 0;

        span {
          font-size: 10px;
          color: $on-dark-dim;
          height: 16px;
          line-height: 16px;
          text-align: right;
          width: 12px;
        }
      }

      .hm-grid {
        display: grid;
        grid-template-columns: repeat(26, 16px);
        grid-template-rows: repeat(7, 16px);
        grid-auto-flow: column;
        gap: 4px;

        .hm-cell {
          width: 16px;
          height: 16px;
          border-radius: 2px;
          cursor: pointer;
          transition:
            transform 0.12s,
            outline 0.12s;

          &:hover {
            transform: scale(1.3);
            outline: 2px solid rgba(#fff, 0.4);
            outline-offset: 1px;
          }
        }

        .hm-l0 {
          background: rgba(#fff, 0.05);
        }

        .hm-l1 {
          background: rgba(80, 150, 255, 0.35);
        }

        .hm-l2 {
          background: rgba(80, 150, 255, 0.55);
        }

        .hm-l3 {
          background: rgba(80, 150, 255, 0.75);
        }

        .hm-l4 {
          background: rgba(80, 150, 255, 1);
        }
      }
    }

    .hm-legend {
      display: flex;
      align-items: center;
      gap: 5px;

      span {
        font-size: 10px;
        color: $on-dark-dim;
      }

      .hm-sq {
        width: 13px;
        height: 13px;
        border-radius: 3px;
      }
    }
  }

  .hm-l0 {
    background: rgba(#fff, 0.05);
  }

  .hm-l1 {
    background: rgba(80, 150, 255, 0.35);
  }

  .hm-l2 {
    background: rgba(80, 150, 255, 0.55);
  }

  .hm-l3 {
    background: rgba(80, 150, 255, 0.75);
  }

  .hm-l4 {
    background: rgba(80, 150, 255, 1);
  }
}

.stat-cards {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 12px;
  margin-bottom: 16px;
}

.stat-card {
  padding: 15px 17px;
  border: 1px solid rgba(0, 0, 0, 0.045);
  border-radius: 12px;
  background-color: var(--el-bg-color);

  .stat-card-head {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-bottom: 12px;

    .stat-card-icon {
      width: 30px;
      height: 30px;
      border-radius: 8px;
      display: flex;
      align-items: center;
      justify-content: center;
      font-size: 16px;
      flex-shrink: 0;
    }

    .stat-card-name {
      flex: 1;
      font-size: 13px;
      color: var(--el-text-color-secondary);
    }

    .stat-chip {
      font-size: 10px;
      font-weight: 600;
      padding: 1px 5px;
      border-radius: 3px;
    }

    .stat-chip-up {
      color: #059669;
      background: rgba(16, 185, 129, 0.08);
    }

    .stat-chip-down {
      color: #e11d48;
      background: rgba(225, 29, 72, 0.08);
    }
  }

  .stat-card-val {
    font-size: 26px;
    font-weight: 800;
    color: var(--el-text-color-primary);
    font-variant-numeric: tabular-nums;
    line-height: 1.2;
    margin-bottom: 12px;

    .stat-card-unit {
      font-size: 11px;
      font-weight: 500;
      color: var(--el-text-color-placeholder);
      margin-left: 4px;
    }
  }

  .stat-card-subs {
    display: flex;
    gap: 12px;
    margin-bottom: 10px;

    .stat-sub {
      display: flex;
      flex-direction: column;
      gap: 2px;
      flex: 1;

      .stat-sub-val {
        font-size: 14px;
        font-weight: 700;
        color: var(--el-text-color-primary);
        font-variant-numeric: tabular-nums;
      }

      .stat-sub-label {
        font-size: 10px;
        color: var(--el-text-color-placeholder);
      }
    }
  }

  .stat-card-bar-track {
    height: 4px;
    border-radius: 2px;
    background: var(--el-fill-color);
    overflow: hidden;

    .stat-card-bar-fill {
      height: 100%;
      border-radius: 2px;
      transition: width 0.4s;
    }
  }
}

.ac-section {
  .ac-section-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 14px;
  }

  .ac-section-title {
    font-size: 16px;
    font-weight: 600;
    color: var(--el-text-color-primary);
  }

  .ac-section-actions {
    display: flex;
    gap: 8px;
  }
}

.biz-tag {
  display: inline-block;
  padding: 1px 8px;
  border-radius: 3px;
  font-size: 11px;
  font-weight: 500;
  line-height: 1.5;
}

.biz-recharge {
  color: #059669;
  background: rgba(16, 185, 129, 0.06);
}

.biz-ai_diagnose {
  color: $blue;
  background: rgba(59, 130, 246, 0.06);
}

.biz-ai_distillation {
  color: #0891b2;
  background: rgba(6, 182, 212, 0.06);
}

.tag-pre {
  --el-tag-bg-color: rgba(124, 58, 237, 0.08) !important;
  --el-tag-border-color: transparent !important;
  --el-tag-text-color: #7c3aed !important;
}

.txt-income {
  color: #059669;
  font-weight: 600;
}

.txt-expense {
  color: #e11d48;
  font-weight: 600;
}

.txt-blue {
  color: $blue;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}

.status-tag {
  display: inline-block;
  padding: 6px 8px;
  border-radius: 4px;
  font-size: 11px;
  line-height: 1;
  font-weight: 500;

  &.status-in {
    color: #059669;
    background: var(--el-color-success-light-9);
  }

  &.status-out {
    color: var(--el-color-danger);
    background: var(--el-color-danger-light-9);
  }

  &.status-pending {
    color: #7c3aed;
    background: rgba(124, 58, 237, 0.1);
  }
}

.hero-balance-row {
  display: flex;
  align-items: center;
  gap: 16px;
}

.hero-recharge-btn {
  background: #005eec !important;
  border-color: #005eec !important;
  font-weight: 600;
}
</style>
