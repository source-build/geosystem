<template>
  <div class="vertical-layout page-table-layout">
    <div class="inline-form mb-10">
      <el-form :inline="true">
        <el-form-item label="租户编号">
          <el-input
            placeholder="请输入租户编号"
            v-model="queryParams.tenant_id"
            :clearable="true"
            style="width: 140px"
            @clear="queryListData"
          />
        </el-form-item>
        <el-form-item label="租户名称">
          <el-input
            placeholder="请输入租户名称"
            v-model="queryParams.tenant_name"
            :clearable="true"
            style="width: 220px"
            @clear="queryListData"
          />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" icon="Search" @click="queryListData"
            >搜索</el-button
          >
          <el-button icon="Refresh" @click="restart">重置</el-button>
        </el-form-item>
      </el-form>
    </div>
    <div class="main">
      <div class="content">
        <div class="container-head">
          <div class="container-head-column">
            <h5 class="container-label">租户账户列表</h5>
          </div>
          <el-button icon="RefreshRight" circle @click="queryListData" />
        </div>
        <el-table v-loading="loading" :data="dataList">
          <el-table-column
            label="租户编号"
            prop="tenant_id"
            width="120"
            align="center"
            show-overflow-tooltip
          />
          <el-table-column
            label="租户名称"
            min-width="140"
            align="center"
            show-overflow-tooltip
          >
            <template #default="{ row }">
              <span
                class="link-text"
                @click="goToTenantManage(row.tenant_id)"
                >{{ row.tenant_name }}</span
              >
              <el-tag
                v-if="row.tenant_id === userInfo?.tenant_id"
                size="small"
                type="primary"
                effect="plain"
                class="ml-4"
                >当前</el-tag
              >
            </template>
          </el-table-column>
          <el-table-column label="算力账户" min-width="120" align="center">
            <template #default="{ row }">
              <span
                class="amount-cell"
                style="color: var(--el-color-success)"
                >{{ formatAmount(row.balance) }}</span
              >
            </template>
          </el-table-column>
          <el-table-column label="提现中" min-width="120" align="center">
            <template #default="{ row }">
              <span class="amount-cell highlight">{{
                formatAmount(row.withdraw_amount)
              }}</span>
            </template>
          </el-table-column>
          <el-table-column label="累计充值" min-width="120" align="center">
            <template #default="{ row }">
              <span class="amount-cell">{{
                formatAmount(row.total_recharge)
              }}</span>
            </template>
          </el-table-column>
          <el-table-column label="累计消耗" min-width="120" align="center">
            <template #default="{ row }">
              <span class="amount-cell">{{
                formatAmount(row.total_consume)
              }}</span>
            </template>
          </el-table-column>
          <el-table-column label="累计提现" min-width="120" align="center">
            <template #default="{ row }">
              <span class="amount-cell">{{
                formatAmount(row.total_withdraw)
              }}</span>
            </template>
          </el-table-column>
          <el-table-column label="创建时间" min-width="170" align="center">
            <template #default="{ row }">
              <span class="time-text">{{
                dayjs(row.created_at).format("YYYY-MM-DD HH:mm:ss")
              }}</span>
            </template>
          </el-table-column>
          <el-table-column label="状态" width="80" align="center" fixed="right">
            <template #default="{ row }">
              <el-tag
                :type="statusTagType(row.tenant_status)"
                size="small"
                effect="light"
              >
                {{ statusText(row.tenant_status) }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column
            label="操作"
            width="100"
            align="center"
            fixed="right"
          >
            <template #default="{ row }">
              <el-dropdown trigger="click">
                <el-button size="small" link type="primary" icon="Operation"
                  >操作</el-button
                >
                <template #dropdown>
                  <el-dropdown-menu>
                    <el-dropdown-item @click="openAdjustDialog(row)"
                      >调整算力</el-dropdown-item
                    >
                  </el-dropdown-menu>
                </template>
              </el-dropdown>
            </template>
          </el-table-column>
        </el-table>
        <div class="footer-pagination-container">
          <el-pagination
            v-model:current-page="queryParams.page"
            v-model:page-size="queryParams.page_size"
            :page-sizes="[10, 25, 50]"
            layout="total, sizes, prev, pager, next, jumper"
            :total="dataListTotal"
            @size-change="queryListData"
            @current-change="queryListData"
          />
        </div>
      </div>
    </div>

    <el-dialog
      v-model="adjustDialogShow"
      title="调整算力"
      destroy-on-close
      append-to-body
      width="580px"
    >
      <div v-if="adjustTarget" class="adjust-info">
        <span class="adjust-info-name">{{ adjustTarget.tenant_name }}</span>
        <span class="adjust-info-id">{{ adjustTarget.tenant_id }}</span>
        <span class="adjust-info-balance"
          >当前算力：{{ formatAmount(adjustTarget.balance) }}</span
        >
      </div>
      <el-form
        ref="adjustFormRef"
        :model="adjustForm"
        :rules="adjustRules"
        label-width="90px"
        style="margin-top: 16px"
      >
        <el-form-item label="变动类型" prop="type">
          <el-radio-group v-model="adjustForm.type">
            <el-radio value="balance_inc">增加</el-radio>
            <el-radio value="balance_dec">减少</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="变动算力" prop="amount">
          <el-input-number
            v-model="adjustForm.amount"
            :min="1"
            :precision="0"
            :step="100"
            step-strictly
            placeholder="请输入变动算力"
            style="width: 100%"
          />
          <div class="quick-amounts">
            <span
              v-for="val in quickAmounts"
              :key="val"
              :class="[
                'quick-amount-item',
                { active: adjustForm.amount === val },
              ]"
              @click="adjustForm.amount = val"
              >{{ val }}</span
            >
            <span class="quick-amount-sep">|</span>
            <el-input-number
              :model-value="
                adjustForm.amount ? adjustForm.amount / 100 : undefined
              "
              @update:model-value="
                (v: number) =>
                  (adjustForm.amount = v ? Math.round(v * 100) : undefined)
              "
              :min="0.01"
              :precision="2"
              :step="1"
              size="small"
              controls-position="right"
              style="width: 100px"
              placeholder="元"
            />
            <span class="quick-amount-label">元换算</span>
          </div>
        </el-form-item>
        <el-form-item label="备注" prop="remarks">
          <el-input
            v-model="adjustForm.remarks"
            type="textarea"
            :rows="3"
            resize="none"
            placeholder="请输入备注信息"
            :maxlength="255"
            show-word-limit
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="adjustDialogShow = false">取 消</el-button>
          <el-button
            type="primary"
            :loading="adjustLoading"
            @click="submitAdjust"
            >确认</el-button
          >
        </div>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts" name="tenantAccountManage">
import { dayjs, FormInstance } from "element-plus";
import {
  getTenantAccountList,
  adjustTenantBalance,
} from "@/api/adminTenantAccount";
import { getLocalStoreUserInfo } from "@/utils/auth";

const router = useRouter();

const userInfo = getLocalStoreUserInfo();
const loading = ref(false);
const dataList = ref<any[]>([]);
const dataListTotal = ref(0);
const queryParams = reactive({
  page: 1,
  page_size: 10,
  tenant_id: "",
  tenant_name: "",
});

const formatAmount = (val: any): string => {
  const num = parseFloat(val) || 0;
  return String(Math.round(num));
};

const statusTagType = (status: number): string => {
  if (status === 0) return "success";
  if (status === 1) return "danger";
  if (status === 2) return "warning";
  return "info";
};

const statusText = (status: number): string => {
  if (status === 0) return "正常";
  if (status === 1) return "禁用";
  if (status === 2) return "锁定";
  return "未知";
};

const goToTenantManage = (tenantId: string) => {
  router.push({
    path: "/admin/tenant/tenantManage",
    query: { tenant_id: tenantId },
  });
};

const quickAmounts = [100, 1000, 5000, 10000, 100000];

const adjustDialogShow = ref(false);
const adjustLoading = ref(false);
const adjustTarget = ref<any>(null);
const adjustFormRef = ref<FormInstance>();
const adjustFormInit = {
  type: "balance_inc",
  amount: undefined as number | undefined,
  remarks: "",
};
const adjustForm = reactive({ ...adjustFormInit });
const adjustRules = reactive({
  type: [{ required: true, message: "请选择变动类型", trigger: "change" }],
  amount: [{ required: true, message: "请输入变动算力", trigger: "blur" }],
});

const openAdjustDialog = (row: any) => {
  adjustTarget.value = row;
  Object.assign(adjustForm, { ...adjustFormInit });
  adjustDialogShow.value = true;
};

const restart = () => {
  Object.assign(queryParams, {
    page: 1,
    page_size: 10,
    tenant_id: "",
    tenant_name: "",
  });
  queryListData();
};

async function submitAdjust() {
  const validate = await adjustFormRef.value?.validate(
    (valid: boolean) => valid,
  );
  if (!validate) return;

  adjustLoading.value = true;
  try {
    await adjustTenantBalance({
      tenant_id: adjustTarget.value.tenant_id,
      amount: adjustForm.amount,
      type: adjustForm.type,
      remarks: adjustForm.remarks,
    });
    showToastOk("调整成功");
    adjustDialogShow.value = false;
    queryListData();
  } catch (error: any) {
    showToastFail(error.err_msg || "调整算力失败");
  } finally {
    adjustLoading.value = false;
  }
}

async function queryListData() {
  loading.value = true;
  try {
    const { data: response } = await getTenantAccountList(queryParams);
    dataList.value = response.result?.rows || [];
    dataListTotal.value = response.result?.total || 0;
  } catch (error: any) {
    showToastFail(error.err_msg || "获取租户账户列表失败");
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
.amount-cell {
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  font-size: 13px;
  color: #1a2434;

  &.highlight {
    color: #d97706;
  }
}

.link-text {
  color: var(--el-color-primary);
  cursor: pointer;

  &:hover {
    text-decoration: underline;
  }
}

.time-text {
  color: #6b7280;
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}

.quick-amounts {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  margin-top: 10px;
  line-height: 1.2;
}

.quick-amount-item {
  padding: 3px 8px;
  border-radius: 4px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
  background-color: var(--el-fill-color);
  cursor: pointer;
  transition: all 0.15s;
  font-variant-numeric: tabular-nums;

  &:hover {
    color: var(--el-color-primary);
    background-color: var(--el-color-primary-light-9);
  }

  &.active {
    color: var(--el-color-primary);
    background-color: var(--el-color-primary-light-9);
    font-weight: 500;
  }
}

.quick-amount-sep {
  color: var(--el-text-color-placeholder);
  font-size: 12px;
}

.quick-amount-label {
  font-size: 11px;
  color: var(--el-text-color-placeholder);
}

.adjust-info {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 12px;
  background-color: #f5f7fa;
  border-radius: 8px;

  .adjust-info-name {
    font-weight: 600;
    font-size: 13px;
  }

  .adjust-info-id {
    font-size: 12px;
    color: #909399;
  }

  .adjust-info-balance {
    margin-left: auto;
    font-size: 13px;
    color: #606266;
    font-variant-numeric: tabular-nums;
  }
}
</style>
