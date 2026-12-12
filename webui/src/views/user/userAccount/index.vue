<template>
  <div class="vertical-layout page-table-layout">
    <div class="inline-form mb-10 flex">
      <el-form :inline="true">
        <el-form-item label="用户名">
          <el-input
            placeholder="请输入用户名"
            v-model="queryParams.nick_name"
            :clearable="true"
            style="width: 200px"
            @clear="queryListData"
            @keyup.enter.native="queryListData"
          />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" icon="Search" @click="queryListData">
            搜索
          </el-button>
          <el-button icon="Refresh" @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>
      <div class="flex-1"></div>
      <el-button icon="RefreshRight" link @click="queryListData" />
    </div>

    <div class="main">
      <div class="content">
        <el-table
          v-loading="loading"
          :data="dataList"
          :cell-style="{ padding: '4px 0' }"
        >
          <el-table-column label="用户信息" width="330" fixed="left">
            <template #default="{ row }">
              <div class="user-info-cell">
                <div class="avatar-wrapper">
                  <f-image
                    v-if="row.avatar"
                    class="user-avatar"
                    :src="row.avatar"
                    fit="cover"
                    preview
                  />
                  <f-image adminAvatar v-else class="user-avatar-empty" />
                </div>
                <div class="user-detail">
                  <div class="user-name-row">
                    <span class="user-name">{{
                      row.nick_name || "未设置昵称"
                    }}</span>
                    <f-status-badge
                      :text="getStatusText(row.status)"
                      :type="getStatusType(row.status)"
                      plain
                      class="user-type-badge"
                    />
                  </div>
                  <div class="user-meta">
                    <span class="platform-id">UID: {{ row.user_id }}</span>
                    <span class="platform-id">PID: {{ row.platform_id }}</span>
                  </div>
                </div>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="可用算力" width="120" align="center">
            <template #default="{ row }">
              <span class="balance-text">{{ row.balance ?? 0 }}</span>
            </template>
          </el-table-column>
          <el-table-column label="总充值算力" width="110" align="center">
            <template #default="{ row }">
              <span class="amount-income">+{{ row.income ?? 0 }}</span>
            </template>
          </el-table-column>
          <el-table-column label="总消耗算力" width="110" align="center">
            <template #default="{ row }">
              <span class="amount-expense">-{{ row.outcome ?? 0 }}</span>
            </template>
          </el-table-column>
          <el-table-column label="冻结算力" width="110" align="center">
            <template #default="{ row }">
              <span
                :style="{
                  color:
                    Number(row.freeze_amount) > 0
                      ? 'var(--el-color-warning)'
                      : '#c0c4cc',
                  fontWeight: 500,
                }"
                >{{ row.freeze_amount ?? 0 }}</span
              >
            </template>
          </el-table-column>
          <el-table-column label="提现/限制" min-width="200" align="center">
            <template #default="{ row }">
              <div class="compact-info compact-center">
                <div class="info-row">
                  <span class="info-label">提现中</span>
                  <span class="info-value">{{ row.withdraw_amount ?? 0 }}</span>
                </div>
                <div class="info-row">
                  <span class="info-label">最低提现</span>
                  <span class="info-value">{{
                    row.min_withdraw_amount ?? 0
                  }}</span>
                </div>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="创建时间" min-width="160" align="left">
            <template #default="{ row }">
              <span style="font-size: 12px; color: #6b7280">{{
                dayjs(row.created_at).format("YYYY-MM-DD HH:mm")
              }}</span>
            </template>
          </el-table-column>
          <el-table-column
            label="操作"
            align="center"
            width="140"
            fixed="right"
          >
            <template #default="{ row }">
              <el-button
                v-permission="'recharge'"
                size="small"
                link
                type="primary"
                icon="Wallet"
                @click="openRechargeDialog(row)"
                >充值</el-button
              >
              <el-button
                size="small"
                link
                type="primary"
                icon="Document"
                @click="openRecordDrawer(row)"
                >流水</el-button
              >
            </template>
          </el-table-column>
        </el-table>

        <div class="footer-pagination-container">
          <el-pagination
            v-model:current-page="queryParams.page"
            v-model:page-size="queryParams.page_size"
            :page-sizes="[10, 20, 30, 50]"
            layout="total, sizes, prev, pager, next, jumper"
            :total="dataListTotal"
            @size-change="() => queryListData(false)"
            @current-change="() => queryListData(false)"
          />
        </div>
      </div>
    </div>

    <el-drawer
      v-model="drawerShow"
      :title="`${drawerUser?.nick_name || '用户'} 的账户流水`"
      size="65%"
      destroy-on-close
    >
      <div v-if="drawerUser" class="drawer-content">
        <div class="drawer-summary">
          <f-image
            :src="drawerUser.avatar"
            adminAvatar
            class="w-[40px] h-[40px] rounded-full"
          />
          <div class="drawer-summary-info">
            <span class="drawer-summary-name">{{
              drawerUser.nick_name || "未设置昵称"
            }}</span>
            <span class="drawer-summary-id"
              >UID: {{ drawerUser.user_id }} | PID:{{
                drawerUser.platform_id
              }}</span
            >
          </div>
          <div class="drawer-summary-balance">
            <span class="drawer-summary-label">当前算力</span>
            <span class="drawer-summary-amount"
              >{{ drawerUser.balance ?? 0 }}
              <span class="drawer-summary-unit"></span
            ></span>
          </div>
        </div>

        <div class="drawer-filter">
          <el-select
            v-model="recordParams.biz_type"
            placeholder="业务类型"
            :clearable="true"
            style="width: 140px"
            @change="queryRecordList"
          >
            <el-option label="充值" value="recharge" />
            <el-option label="AI诊断" value="ai_diagnose" />
          </el-select>
          <el-select
            v-model="recordParams.type"
            placeholder="交易类型"
            :clearable="true"
            style="width: 140px"
            @change="queryRecordList"
          >
            <el-option label="收入" value="income" />
            <el-option label="支出" value="expense" />
          </el-select>
        </div>

        <el-table
          v-loading="recordLoading"
          :data="recordList"
          :cell-style="{ padding: '6px 0' }"
        >
          <el-table-column label="交易摘要" min-width="180">
            <template #default="{ row }">
              <div class="record-subject">
                <span
                  class="record-type-dot"
                  :class="row.type === 'income' ? 'dot-income' : 'dot-expense'"
                ></span>
                <span>{{ row.subject }}</span>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="变动算力" min-width="130" align="center">
            <template #default="{ row }">
              <span
                :style="{
                  color:
                    row.amount >= 0
                      ? 'var(--el-color-success)'
                      : 'var(--el-color-danger)',
                  fontWeight: 600,
                }"
                >{{ row.amount >= 0 ? "+" : "" }}{{ row.amount }}</span
              >
            </template>
          </el-table-column>
          <el-table-column label="算力变动" width="200" align="center">
            <template #default="{ row }">
              <span class="record-balance-change"
                >{{ row.before_balance }} → {{ row.after_balance }}</span
              >
            </template>
          </el-table-column>
          <el-table-column label="状态" width="150" align="center">
            <template #default="{ row }">
              <f-status-badge
                :text="row.status_text"
                :type="row.type === 'income' ? 'success' : 'warning'"
                plain
              />
            </template>
          </el-table-column>
          <el-table-column label="业务单号" min-width="220">
            <template #default="{ row }">
              <span class="record-biz-id">{{ row.biz_id || "-" }}</span>
            </template>
          </el-table-column>
          <el-table-column label="备注" min-width="140">
            <template #default="{ row }">
              <span style="color: #6b7280; font-size: 12px">{{
                row.remarks || "-"
              }}</span>
            </template>
          </el-table-column>
          <el-table-column label="交易时间" width="170">
            <template #default="{ row }">
              <span style="font-size: 12px; color: #6b7280">{{
                dayjs(row.created_at).format("YYYY-MM-DD HH:mm:ss")
              }}</span>
            </template>
          </el-table-column>
        </el-table>

        <div class="footer-pagination-container" style="margin-top: 12px">
          <el-pagination
            v-model:current-page="recordParams.page"
            v-model:page-size="recordParams.page_size"
            :page-sizes="[10, 20, 30, 50]"
            layout="total, sizes, prev, pager, next, jumper"
            :total="recordTotal"
            @size-change="queryRecordList"
            @current-change="queryRecordList"
          />
        </div>
      </div>
    </el-drawer>

    <el-dialog
      v-model="rechargeVisible"
      title="账户充值"
      width="560px"
      destroy-on-close
    >
      <div v-if="rechargeUser" class="recharge-info">
        <span class="recharge-user-name">{{
          rechargeUser.nick_name || "未设置昵称"
        }}</span>
        <span class="recharge-user-id">UID: {{ rechargeUser.user_id }}</span>
        <span class="recharge-balance"
          >当前算力：{{ rechargeUser.balance ?? 0 }}</span
        >
      </div>
      <el-form
        ref="rechargeFormRef"
        :model="rechargeForm"
        :rules="rechargeRules"
        label-width="80px"
        style="margin-top: 16px"
      >
        <el-form-item label="充值算力" prop="amount">
          <el-input-number
            v-model="rechargeForm.amount"
            :min="1"
            :max="tenantBalance"
            :precision="0"
            :step="100"
            step-strictly
            controls-position="right"
            style="width: 100%"
          />
          <div class="recharge-quick">
            <span
              v-for="val in rechargeQuickAmounts"
              :key="val"
              :class="[
                'recharge-quick-chip',
                { active: rechargeForm.amount === val },
              ]"
              @click="rechargeForm.amount = val"
              >{{ val }}</span
            >
            <span class="recharge-quick-sep">|</span>
            <el-input-number
              :model-value="
                rechargeForm.amount ? rechargeForm.amount / 100 : undefined
              "
              @update:model-value="
                (v: number) =>
                  (rechargeForm.amount = v ? Math.round(v * 100) : undefined)
              "
              :min="0.01"
              :precision="2"
              :step="1"
              size="small"
              controls-position="right"
              style="width: 100px"
              placeholder="元"
            />
            <span class="recharge-quick-label">元换算</span>
          </div>
        </el-form-item>
        <el-form-item label="备注" prop="remarks">
          <el-input
            v-model="rechargeForm.remarks"
            placeholder="请输入备注（选填，最多128字）"
            maxlength="128"
            show-word-limit
            type="textarea"
            :rows="2"
            resize="none"
          />
        </el-form-item>
      </el-form>
      <div class="recharge-tip">
        租户可用算力：<span class="recharge-tip-amount">{{
          tenantBalance
        }}</span
        >，充值后将从租户算力扣除
      </div>
      <template #footer>
        <el-button @click="rechargeVisible = false">取消</el-button>
        <el-button
          type="primary"
          :loading="rechargeLoading"
          @click="handleRecharge"
          >确认充值</el-button
        >
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts" name="userAccount">
import {
  queryUserAccountList,
  queryUserAccountRecordList,
  rechargeTenantUserAccount,
} from "@/api/user/userAccount";
import { getTenantAccountInfo } from "@/api/tenantAccount";
import { showToastOk, showToastFail } from "@/components/f-toast";
import dayjs from "dayjs";
import bus from "@/utils/bus";

const loading = ref(false);
const dataList = ref<any[]>([]);
const dataListTotal = ref(0);

const queryParams = ref({
  page: 1,
  page_size: 20,
  nick_name: "",
});

const getStatusText = (status: number) => {
  const map: Record<number, string> = {
    0: "正常",
    1: "禁用",
    2: "已注销",
    3: "锁定",
    4: "未绑定部门",
  };
  return map[status] || "未知";
};

const getStatusType = (status: number) => {
  const map: Record<number, string> = {
    0: "success",
    1: "danger",
    2: "info",
    3: "warning",
    4: "info",
  };
  return map[status] || "info";
};

const handleReset = () => {
  queryParams.value = { page: 1, page_size: 20, nick_name: "" };
  queryListData();
};

async function queryListData() {
  loading.value = true;
  try {
    const params: any = { ...queryParams.value };
    Object.keys(params).forEach((key) => {
      if (params[key] === undefined || params[key] === "") delete params[key];
    });
    const { data: response } = await queryUserAccountList(params);
    dataList.value = response.result.rows || [];
    dataListTotal.value = response.result.total || 0;
  } catch (error: any) {
    showToastFail(error.err_msg || "获取列表失败");
    dataList.value = [];
    dataListTotal.value = 0;
  } finally {
    loading.value = false;
  }
}

const drawerShow = ref(false);
const drawerUser = ref<any>(null);
const recordLoading = ref(false);
const recordList = ref<any[]>([]);
const recordTotal = ref(0);
const recordParams = ref({
  page: 1,
  page_size: 20,
  user_id: 0,
  biz_type: "",
  type: "",
});

const openRecordDrawer = (row: any) => {
  drawerUser.value = row;
  recordParams.value = {
    page: 1,
    page_size: 20,
    user_id: row.user_id,
    biz_type: "",
    type: "",
  };
  drawerShow.value = true;
  queryRecordList();
};

async function queryRecordList() {
  recordLoading.value = true;
  try {
    const params: any = { ...recordParams.value };
    Object.keys(params).forEach((key) => {
      if (params[key] === undefined || params[key] === "") delete params[key];
    });
    const { data: response } = await queryUserAccountRecordList(params);
    recordList.value = response.result.rows || [];
    recordTotal.value = response.result.total || 0;
  } catch (error: any) {
    showToastFail(error.err_msg || "获取流水失败");
    recordList.value = [];
    recordTotal.value = 0;
  } finally {
    recordLoading.value = false;
  }
}

const rechargeVisible = ref(false);
const rechargeUser = ref<any>(null);
const rechargeLoading = ref(false);
const tenantBalance = ref(0);
const rechargeFormRef = ref<any>(null);
const rechargeForm = ref({
  amount: undefined as number | undefined,
  remarks: "",
});

const rechargeQuickAmounts = [100, 1000, 5000, 10000, 100000];

const rechargeRules = {
  amount: [{ required: true, message: "请输入充值算力", trigger: "blur" }],
};

const openRechargeDialog = async (row: any) => {
  rechargeUser.value = row;
  rechargeForm.value = { amount: undefined, remarks: "" };
  try {
    const { data: response } = await getTenantAccountInfo();
    tenantBalance.value = Number(response.result?.balance ?? 0);
  } catch {
    tenantBalance.value = 0;
  }
  rechargeVisible.value = true;
};

const handleRecharge = async () => {
  const valid = await rechargeFormRef.value?.validate().catch(() => false);
  if (!valid) return;

  const amount = rechargeForm.value.amount;
  if (!amount || amount <= 0) {
    showToastFail("充值算力必须大于0");
    return;
  }
  if (amount > tenantBalance.value) {
    showToastFail("充值算力不能超过租户可用算力");
    return;
  }

  rechargeLoading.value = true;
  try {
    await rechargeTenantUserAccount({
      user_id: rechargeUser.value.user_id,
      amount: amount,
      remarks: rechargeForm.value.remarks,
    });
    showToastOk("充值成功");
    rechargeVisible.value = false;
    queryListData();
    bus.emit("refresh-account-balance");
  } catch (error: any) {
    showToastFail(error.err_msg || "充值失败");
  } finally {
    rechargeLoading.value = false;
  }
};

onMounted(() => {
  queryListData();
});
</script>

<style lang="scss" scoped>
.user-info-cell {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 3px 0;

  .avatar-wrapper {
    flex-shrink: 0;
    width: 44px;
    height: 44px;

    .user-avatar {
      width: 100%;
      height: 100%;
      border-radius: 50%;
      overflow: hidden;
      border: 2px solid transparent;
    }

    .user-avatar-empty {
      width: 100%;
      height: 100%;
      border-radius: 50%;
      display: flex;
      align-items: center;
      justify-content: center;
      color: #8a8e99;
      border: 2px solid transparent;
    }
  }

  .user-detail {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    margin-left: 4px;

    .user-name-row {
      display: flex;
      align-items: center;
      gap: 8px;
    }

    .user-name {
      font-size: 14px;
      font-weight: 500;
      color: #1f2937;
      line-height: 1.2;
    }

    .user-type-badge {
      font-size: 10px;
      padding: 3px 5px;
      line-height: 1;
      border-radius: 4px;
    }

    .user-meta {
      display: flex;
      align-items: center;
      gap: 8px;
      font-size: 12px;
      margin-top: 4px;

      .platform-id {
        color: #6b7280;
      }
    }
  }
}

.balance-text {
  font-size: 14px;
  font-weight: 600;
  color: #303133;
}

.amount-income {
  font-size: 14px;
  font-weight: 500;
  color: var(--el-color-success);
}

.amount-expense {
  font-size: 14px;
  font-weight: 500;
  color: var(--el-color-danger);
}

.compact-info {
  display: flex;
  flex-direction: column;
  align-items: center;

  &.compact-center {
    align-items: center;
  }

  .info-row {
    display: flex;
    align-items: center;
    gap: 6px;
    font-size: 12px;

    .info-label {
      color: #9ca3af;
      width: 50px;
      text-align: right;
    }

    .info-value {
      color: #374151;
    }
  }
}

.drawer-content {
  padding: 0 4px;
}

.drawer-summary {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 16px;
  background: #f5f7fa;
  border-radius: 8px;
  margin-bottom: 16px;

  .drawer-summary-info {
    display: flex;
    flex-direction: column;
    gap: 2px;

    .drawer-summary-name {
      font-size: 14px;
      font-weight: 600;
      color: #303030;
    }

    .drawer-summary-id {
      font-size: 12px;
      color: #909399;
    }
  }

  .drawer-summary-balance {
    margin-left: auto;
    display: flex;
    flex-direction: column;
    align-items: flex-end;

    .drawer-summary-label {
      font-size: 12px;
      color: #909399;
    }

    .drawer-summary-amount {
      font-size: 20px;
      font-weight: 700;
      color: var(--el-color-primary);

      .drawer-summary-unit {
        font-size: 12px;
        font-weight: 400;
        color: #909399;
      }
    }
  }
}

.drawer-filter {
  display: flex;
  gap: 10px;
  margin-bottom: 12px;
}

.record-subject {
  display: flex;
  align-items: center;
  gap: 6px;

  .record-type-dot {
    width: 6px;
    height: 6px;
    border-radius: 50%;
    flex-shrink: 0;
  }

  .dot-income {
    background-color: var(--el-color-success);
  }

  .dot-expense {
    background-color: var(--el-color-danger);
  }
}

.record-balance-change {
  font-size: 12px;
  color: #6b7280;
  font-family: monospace;
}

.record-biz-id {
  font-size: 12px;
  color: #6b7280;
  font-family: monospace;
}

.recharge-info {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 10px 14px;
  background: #f5f7fa;
  border-radius: 8px;

  .recharge-user-name {
    font-size: 14px;
    font-weight: 600;
    color: #303133;
  }

  .recharge-user-id {
    font-size: 12px;
    color: #909399;
  }

  .recharge-balance {
    font-size: 12px;
    color: #6b7280;
    margin-left: auto;
  }
}

.recharge-tip {
  font-size: 12px;
  color: #909399;
  margin-top: 4px;

  .recharge-tip-amount {
    font-weight: 600;
    color: var(--el-color-primary);
  }
}

.recharge-quick {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  margin-top: 10px;
}

.recharge-quick-chip {
  display: flex;
  padding: 7px 8px;
  line-height: 1;
  border-radius: 4px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
  background-color: var(--el-fill-color);
  cursor: pointer;
  transition: all 0.15s;

  &:hover {
    color: var(--el-color-primary);
    background-color: var(--el-color-primary-light-9);
  }

  &.active {
    color: var(--el-color-primary);
    background-color: var(--el-color-primary-light-9);
  }
}

.recharge-quick-sep {
  color: var(--el-text-color-placeholder);
  font-size: 12px;
}

.recharge-quick-label {
  font-size: 11px;
  color: var(--el-text-color-placeholder);
}
</style>
