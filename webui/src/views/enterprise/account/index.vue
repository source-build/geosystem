<template>
  <div class="account-page">
    <div class="account-cards">
      <div class="account-card balance-card">
        <div class="card-bg-pattern">
          <svg viewBox="0 0 200 200" xmlns="http://www.w3.org/2000/svg">
            <circle cx="160" cy="40" r="80" fill="rgba(255,255,255,0.06)" />
            <circle cx="30" cy="170" r="60" fill="rgba(255,255,255,0.04)" />
            <circle cx="180" cy="160" r="40" fill="rgba(255,255,255,0.05)" />
          </svg>
        </div>
        <div class="card-content">
          <div class="card-header">
            <div class="card-icon">
              <svg
                width="22"
                height="22"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="2"
                stroke-linecap="round"
                stroke-linejoin="round"
              >
                <rect x="2" y="4" width="20" height="16" rx="2" />
                <path d="M12 10v4" />
                <path d="M10 12h4" />
              </svg>
            </div>
            <span class="card-type">算力账户</span>
            <div class="card-actions" v-if="isMasterTenant">
              <button
                class="action-btn action-btn-light"
                @click="handleRecharge"
              >
                <svg
                  width="14"
                  height="14"
                  viewBox="0 0 24 24"
                  fill="none"
                  stroke="currentColor"
                  stroke-width="2.5"
                >
                  <path d="M12 5v14M5 12h14" />
                </svg>
                充值
              </button>
            </div>
          </div>
          <div class="card-amount">
            <span class="amount-label">可用算力</span>
            <div class="amount-value">
              <span class="currency"></span>
              <span class="number">{{ accountInfo.balance }}</span>
            </div>
          </div>
          <div class="card-stats">
            <div class="stat-item">
              <span class="stat-label">累计充值</span>
              <span class="stat-value">{{ accountInfo.total_recharge }}</span>
            </div>
            <div class="stat-divider"></div>
            <div class="stat-item">
              <span class="stat-label">累计消耗</span>
              <span class="stat-value">{{ accountInfo.total_consume }}</span>
            </div>
            <div class="stat-divider"></div>
            <div class="stat-item">
              <span class="stat-label">不可用算力</span>
              <span class="stat-value">{{ accountInfo.freeze_amount }}</span>
            </div>
          </div>
        </div>
      </div>

      <div class="account-card earnings-card">
        <div class="card-bg-pattern">
          <svg viewBox="0 0 200 200" xmlns="http://www.w3.org/2000/svg">
            <circle cx="160" cy="40" r="80" fill="rgba(255,255,255,0.06)" />
            <circle cx="30" cy="170" r="60" fill="rgba(255,255,255,0.04)" />
            <circle cx="180" cy="160" r="40" fill="rgba(255,255,255,0.05)" />
          </svg>
        </div>
        <div class="card-content">
          <div class="card-header">
            <div class="card-icon">
              <svg
                width="22"
                height="22"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="2"
                stroke-linecap="round"
                stroke-linejoin="round"
              >
                <polyline points="23 6 13.5 15.5 8.5 10.5 1 18" />
                <polyline points="17 6 23 6 23 12" />
              </svg>
            </div>
            <span class="card-type">收益账户</span>
            <div class="card-actions" v-if="isMasterTenant">
              <button
                class="action-btn action-btn-light"
                @click="handleClearing"
              >
                <svg
                  width="14"
                  height="14"
                  viewBox="0 0 24 24"
                  fill="none"
                  stroke="currentColor"
                  stroke-width="2.5"
                >
                  <path
                    d="M3 6h18M19 6v14a2 2 0 01-2 2H7a2 2 0 01-2-2V6M8 6V4a2 2 0 012-2h4a2 2 0 012 2v2"
                  />
                </svg>
                平账
              </button>
            </div>
            <div class="card-actions" v-else>
              <button
                class="action-btn action-btn-light"
                @click="handleWithdraw"
              >
                <svg
                  width="14"
                  height="14"
                  viewBox="0 0 24 24"
                  fill="none"
                  stroke="currentColor"
                  stroke-width="2.5"
                >
                  <path d="M12 5v14M5 12l7 7 7-7" />
                </svg>
                申请提现
              </button>
            </div>
          </div>
          <div class="card-amount">
            <span class="amount-label">可用收益</span>
            <div class="amount-value">
              <span class="currency"></span>
              <span class="number">{{ accountInfo.earnings }}</span>
            </div>
          </div>
          <div class="card-stats">
            <div class="stat-item">
              <span class="stat-label">提现中</span>
              <span class="stat-value highlight">{{
                accountInfo.withdraw_amount
              }}</span>
            </div>
            <div class="stat-divider"></div>
            <div class="stat-item">
              <span class="stat-label">累计收益</span>
              <span class="stat-value">{{ accountInfo.total_earnings }}</span>
            </div>
            <div class="stat-divider"></div>
            <div class="stat-item">
              <span class="stat-label">累计提现</span>
              <span class="stat-value">{{ accountInfo.total_withdraw }}</span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <div class="records-section">
      <div class="records-header">
        <h3 class="records-title">
          <svg
            width="20"
            height="20"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
            stroke-linecap="round"
            stroke-linejoin="round"
            style="color: var(--el-color-primary)"
          >
            <path d="M14 2H6a2 2 0 00-2 2v16a2 2 0 002 2h12a2 2 0 002-2V8z" />
            <polyline points="14 2 14 8 20 8" />
            <line x1="16" y1="13" x2="8" y2="13" />
            <line x1="16" y1="17" x2="8" y2="17" />
            <polyline points="10 9 9 9 8 9" />
          </svg>
          交易明细
        </h3>
        <div class="records-filters">
          <el-select
            v-model="queryParams.account_type"
            placeholder="账户类型"
            clearable
            style="width: 130px"
            @change="handleFilterChange"
          >
            <el-option label="全部" value="" />
            <el-option label="算力" value="balance" />
            <el-option label="收益" value="earnings" />
          </el-select>
          <el-select
            v-model="queryParams.biz_type"
            placeholder="业务类型"
            clearable
            style="width: 140px"
            @change="handleFilterChange"
          >
            <el-option label="全部" value="" />
            <el-option label="充值" value="recharge" />
            <el-option label="消费" value="consume" />
            <el-option label="退款" value="refund" />
            <el-option label="转入" value="transfer_in" />
            <el-option label="抽成" value="commission" />
            <el-option label="差价" value="price_diff" />
            <el-option label="提现" value="withdraw" />
            <el-option label="转出" value="transfer_out" />
            <el-option label="平账" value="clearing" />
          </el-select>
        </div>
      </div>

      <div class="records-table-wrapper">
        <el-table
          v-loading="recordsLoading"
          :data="recordsList"
          class="records-table"
          height="100%"
          :header-cell-style="{
            background: '#fafbfc',
            color: '#5a5f6d',
            fontWeight: 600,
            fontSize: '13px',
          }"
          :cell-style="{ fontSize: '13px' }"
        >
          <el-table-column
            label="流水单号"
            prop="record_on"
            min-width="180"
            show-overflow-tooltip
          >
            <template #default="{ row }">
              <span class="record-no">{{ row.record_on || "-" }}</span>
            </template>
          </el-table-column>
          <el-table-column label="账户类型" width="100" align="center">
            <template #default="{ row }">
              <span
                :class="[
                  'type-tag',
                  row.account_type === 'balance'
                    ? 'type-balance'
                    : 'type-earnings',
                ]"
              >
                {{ row.account_type === "balance" ? "算力账户" : "收益账户" }}
              </span>
            </template>
          </el-table-column>
          <el-table-column
            label="交易主题"
            prop="subject"
            min-width="160"
            show-overflow-tooltip
          />
          <el-table-column label=" 明细类型" min-width="150" align="center">
            <template #default="{ row }">
              <el-tag type="warning">{{
                formatTenantRecordType(row.type)
              }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="交易" width="140" align="center">
            <template #default="{ row }">
              <span
                :class="[
                  'amount-cell',
                  row.amount >= 0 ? 'amount-positive' : 'amount-negative',
                ]"
              >
                {{ row.amount >= 0 ? "+" : "" }}{{ row.amount }}
              </span>
            </template>
          </el-table-column>
          <el-table-column label="交易前算力" width="120" align="center">
            <template #default="{ row }">
              <span class="balance-text">{{ row.before_balance }}</span>
            </template>
          </el-table-column>
          <el-table-column label="交易后算力" width="120" align="center">
            <template #default="{ row }">
              <span class="balance-text">{{ row.after_balance }}</span>
            </template>
          </el-table-column>
          <el-table-column label="时间" width="170" align="center">
            <template #default="{ row }">
              <span class="time-text">{{
                dayjs(row.created_at).format("YYYY-MM-DD HH:mm:ss")
              }}</span>
            </template>
          </el-table-column>
          <el-table-column label="操作人" min-width="130">
            <template #default="{ row }">
              <span class="time-text">{{ row.operator_name || "-" }}</span>
            </template>
          </el-table-column>
          <el-table-column
            label="备注"
            prop="remarks"
            min-width="140"
            show-overflow-tooltip
          >
            <template #default="{ row }">
              <span class="remark-text">{{ row.remarks || "-" }}</span>
            </template>
          </el-table-column>
          <el-table-column label="状态" width="90" align="center" fixed="right">
            <template #default="{ row }">
              <span :class="['status-dot', getStatusClass(row.status_text)]">
                {{ row.status_text }}
              </span>
            </template>
          </el-table-column>
        </el-table>
      </div>

      <div class="records-pagination" v-if="recordsTotal > 0">
        <el-pagination
          v-model:current-page="queryParams.page"
          v-model:page-size="queryParams.page_size"
          :page-sizes="[10, 20, 50]"
          layout="total, sizes, prev, pager, next, jumper"
          :total="recordsTotal"
          @size-change="queryRecords"
          @current-change="queryRecords"
          small
        />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts" name="enterpriseAccount">
import { dayjs } from "element-plus";
import {
  getTenantAccountInfo,
  getTenantAccountRecords,
} from "@/api/tenantAccount";
import { queryDict } from "@/utils/dict";

const accountInfo = reactive({
  balance: 0,
  earnings: 0,
  withdraw_amount: 0,
  total_recharge: 0,
  total_consume: 0,
  total_earnings: 0,
  total_withdraw: 0,
  freeze_amount: 0,
});
const isMasterTenant = ref(false);
const recordsLoading = ref(false);
const recordsList = ref<any[]>([]);
const recordsTotal = ref(0);
const queryParams = reactive({
  page: 1,
  page_size: 50,
  account_type: "",
  biz_type: "",
});
const dicts = reactive({
  TenantRecordType: <any[]>[],
});

const formatTenantRecordType = computed(() => {
  return (value: any) => {
    return (
      dicts.TenantRecordType.find((item: any) => item.value === value)?.label ||
      value
    );
  };
});

const getStatusClass = (status: string) => {
  if (status === "成功") return "status-success";
  if (status === "失败") return "status-fail";
  if (status === "处理中") return "status-pending";
  return "status-success";
};
const detectTenantRole = () => {
  try {
    const raw = localStorage.getItem("userInfo");
    if (raw) {
      const user = JSON.parse(raw);
      isMasterTenant.value = user?.tenant_id === "000000";
    }
  } catch {}
};
const handleRecharge = () => {
  showToastFail("功能开发中，敬请期待");
};
const handleClearing = () => {
  showToastFail("功能开发中，敬请期待");
};
const handleTransfer = () => {
  showToastFail("功能开发中，敬请期待");
};
const handleWithdraw = () => {
  showToastFail("功能开发中，敬请期待");
};
const handleFilterChange = () => {
  queryParams.page = 1;
  queryRecords();
};

async function fetchAccountInfo() {
  try {
    const { data: response } = await getTenantAccountInfo();
    if (response?.result) {
      Object.assign(accountInfo, response.result);
    }
  } catch (error: any) {
    showToastFail(error.err_msg || "获取账户信息失败");
  }
}
async function queryRecords() {
  recordsLoading.value = true;
  try {
    const params: any = {
      page: queryParams.page,
      page_size: queryParams.page_size,
    };
    if (queryParams.account_type)
      params.account_type = queryParams.account_type;
    if (queryParams.biz_type) params.biz_type = queryParams.biz_type;

    const { data: response } = await getTenantAccountRecords(params);
    recordsList.value = response.result.rows || [];
    recordsTotal.value = response.result.total || 0;
  } catch (error: any) {
    showToastFail(error.err_msg || "获取流水记录失败");
  } finally {
    recordsLoading.value = false;
  }
}
async function loadTenantRecordType() {
  dicts.TenantRecordType = await queryDict("TenantRecordType");
}

onMounted(() => {
  loadTenantRecordType();
  detectTenantRole();
  fetchAccountInfo();
  queryRecords();
});
</script>

<style lang="scss" scoped>
.account-page {
  display: flex;
  flex-direction: column;
  gap: 16px;
  padding: 10px;
  height: 100%;
  overflow: hidden;
}

.account-cards {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px;
}

.account-card {
  position: relative;
  border-radius: 12px;
  padding: 16px 20px 14px;
  color: #fff;
  overflow: hidden;
  display: flex;
  flex-direction: column;
  transition:
    transform 0.2s ease,
    box-shadow 0.2s ease;

  &:hover {
    transform: translateY(-2px);
    box-shadow: 0 8px 20px rgba(0, 0, 0, 0.1);
  }
}

.balance-card {
  background: linear-gradient(135deg, #005eec 0%, #0041b8 50%, #00308d 100%);
  box-shadow: 0 8px 24px rgba(0, 94, 236, 0.25);
}

.earnings-card {
  background: linear-gradient(135deg, #f59e0b 0%, #d97706 50%, #b45309 100%);
  box-shadow: 0 8px 24px rgba(245, 158, 11, 0.25);
}

.card-bg-pattern {
  position: absolute;
  inset: 0;
  pointer-events: none;
  opacity: 0.7;

  svg {
    width: 100%;
    height: 100%;
  }
}

.card-content {
  position: relative;
  z-index: 1;
  display: flex;
  flex-direction: column;
  flex: 1;
}

.card-header {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-bottom: 8px;
}

.card-actions {
  display: flex;
  gap: 6px;
  margin-left: auto;
}

.card-icon {
  width: 28px;
  height: 28px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgba(255, 255, 255, 0.15);
  border-radius: 8px;
  backdrop-filter: blur(4px);
}

.card-type {
  font-size: 13px;
  font-weight: 500;
  opacity: 0.9;
  letter-spacing: 0.3px;
}

.card-amount {
  margin-bottom: 10px;
}

.amount-label {
  font-size: 11px;
  opacity: 0.7;
  display: block;
  margin-bottom: 2px;
}

.amount-value {
  display: flex;
  align-items: baseline;
  gap: 2px;

  .currency {
    font-size: 16px;
    font-weight: 500;
    opacity: 0.8;
    margin-right: 1px;
  }

  .number {
    font-size: 26px;
    font-weight: 700;
    letter-spacing: -0.5px;
    line-height: 1.1;
    font-variant-numeric: tabular-nums;
  }
}

.card-stats {
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 8px 12px;
  background: rgba(255, 255, 255, 0.1);
  border-radius: 8px;
  margin-top: auto;
}

.stat-item {
  display: flex;
  flex-direction: column;
  gap: 1px;
}

.stat-label {
  font-size: 10px;
  opacity: 0.6;
}

.stat-value {
  font-size: 13px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;

  &.highlight {
    color: #ffd666;
  }
}

.stat-divider {
  width: 1px;
  height: 22px;
  background: rgba(255, 255, 255, 0.15);
}

.action-btn {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 4px 12px;
  border: none;
  border-radius: 6px;
  font-size: 11px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.2s ease;

  &-light {
    background: rgba(255, 255, 255, 0.2);
    color: #fff;
    backdrop-filter: blur(4px);

    &:hover {
      background: rgba(255, 255, 255, 0.3);
    }

    &:active {
      transform: scale(0.96);
    }
  }
}

.records-section {
  background: #fff;
  border-radius: 14px;
  padding: 20px 24px;
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.04);
}

.records-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16px;
  flex-shrink: 0;
}

.records-title {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 16px;
  font-weight: 600;
  color: #1a2434;
  margin: 0;
}

.records-filters {
  display: flex;
  gap: 10px;
  align-items: center;
}

.records-table-wrapper {
  flex: 1;
  min-height: 0;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.records-table {
  border-radius: 10px;

  :deep(.el-table__header th) {
    border-bottom: 1px solid #f0f0f0;
  }

  :deep(.el-table__row) {
    transition: background-color 0.15s;

    &:hover > td {
      background-color: #f8faff !important;
    }
  }

  :deep(.el-table__body td) {
    border-bottom: 1px solid #f5f5f5;
  }
}

.record-no {
  font-family: "SF Mono", "Fira Code", monospace;
  font-size: 12px;
  color: #6b7280;
  letter-spacing: 0.3px;
}

.type-tag {
  display: inline-block;
  padding: 2px 10px;
  border-radius: 6px;
  font-size: 12px;
  font-weight: 500;
}

.type-balance {
  background: rgba(0, 94, 236, 0.08);
  color: #005eec;
}

.type-earnings {
  background: rgba(245, 158, 11, 0.08);
  color: #d97706;
}

.biz-tag {
  font-size: 12px;
  color: #5a5f6d;
}

.amount-cell {
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  font-family: "SF Mono", "Fira Code", monospace;
  font-size: 13px;
}

.amount-positive {
  color: var(--el-color-success);
}

.amount-negative {
  color: var(--el-color-danger);
}

.balance-text {
  color: #6b7280;
  font-variant-numeric: tabular-nums;
  font-size: 12px;
}

.status-dot {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 12px;
  font-weight: 500;

  &::before {
    content: "";
    width: 6px;
    height: 6px;
    border-radius: 50%;
    display: inline-block;
  }
}

.status-success {
  color: var(--el-color-success);

  &::before {
    background: var(--el-color-success);
  }
}

.status-fail {
  color: var(--el-color-danger);

  &::before {
    background: var(--el-color-danger);
  }
}

.status-pending {
  color: var(--el-color-warning);

  &::before {
    background: var(--el-color-warning);
  }
}

.time-text {
  color: #6b7280;
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}

.remark-text {
  color: #8b8fa3;
  font-size: 12px;
}

.records-pagination {
  display: flex;
  justify-content: flex-end;
  padding-top: 16px;
  flex-shrink: 0;
}

@media screen and (max-width: 900px) {
  .account-cards {
    grid-template-columns: 1fr;
  }

  .amount-value .number {
    font-size: 22px;
  }
}
</style>
