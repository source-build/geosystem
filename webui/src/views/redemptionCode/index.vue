<template>
  <div class="vertical-layout page-table-layout">

    <div class="inline-form mb-10 flex">
      <el-form :inline="true" size="small">
        <el-form-item label="状态">
          <el-select v-model="queryParams.status" placeholder="全部" clearable style="width: 130px"
            @change="handleSearch">
            <el-option label="未使用" :value="0" />
            <el-option label="已使用" :value="1" />
            <el-option label="已作废" :value="2" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" icon="Search" @click="queryListData">搜索</el-button>
          <el-button icon="Refresh" @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>
      <div class="flex-1"></div>
    </div>

    <div class="main">
      <div class="content">
        <div class="container-head justify-between mb-[10px]">
          <div class="container-head-column">
            <h5 class="container-label !mb-0">卡密管理</h5>
          </div>
          <div class="container-head-actions flex items-center">
            <el-button type="primary" icon="Plus" size="small" @click="openDialog()">生成卡密</el-button>
            <el-button icon="RefreshRight" circle size="small" @click="queryListData" />
          </div>
        </div>
        <el-table v-loading="loading" :data="dataList" :cell-style="{ padding: '5px 0' }" size="small">
          <el-table-column label="卡密码" prop="code" min-width="220" show-overflow-tooltip>
            <template #default="{ row }">
              <el-button link class="font-mono" :aria-label="'复制卡密 ' + row.code" @click="copyCode(row.code)">{{ row.code }}</el-button>
            </template>
          </el-table-column>
          <el-table-column label="算力面额" width="100" align="center">
            <template #default="{ row }">
              <div class="flex items-center justify-center">
                <span class="amount-badge">{{ formatNum(row.amount) }}</span>
                <span class="amount-badge">算力</span>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="备注" prop="remark" min-width="140" show-overflow-tooltip>
            <template #default="{ row }">{{ row.remark || "-" }}</template>
          </el-table-column>
          <el-table-column label="兑换者" min-width="140" align="center">
            <template #default="{ row }">
              <div v-if="row.exchanged_user_id" class="exchanged-user">
                <f-image :src="row.exchanged_avatar" adminAvatar class="exchanged-avatar" />
                <span class="exchanged-name">{{ row.exchanged_nick_name || "未知" }}</span>
              </div>
              <span v-else>-</span>
            </template>
          </el-table-column>
          <el-table-column label="兑换时间" width="160" align="center">
            <template #default="{ row }">
              {{ row.exchanged_at ? dayjs(row.exchanged_at).format("YYYY-MM-DD HH:mm") : "-" }}
            </template>
          </el-table-column>
          <el-table-column label="生成时间" width="160" align="center">
            <template #default="{ row }">
              {{ row.created_at ? dayjs(row.created_at).format("YYYY-MM-DD HH:mm") : "-" }}
            </template>
          </el-table-column>
          <el-table-column label="状态" width="80" align="center" fixed="right">
            <template #default="{ row }">
              <el-tag size="small" effect="light" :type="getStatusType(row.status)">
                {{ getStatusText(row.status) }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="80" align="center" fixed="right">
            <template #default="{ row }">
              <el-button v-if="row.status === 0" size="small" icon="Delete" link type="danger"
                @click="handleVoid(row)">作废</el-button>
              <span v-else>-</span>
            </template>
          </el-table-column>
        </el-table>
        <div class="footer-pagination-container">
          <el-pagination size="small" v-model:current-page="queryParams.page" v-model:page-size="queryParams.page_size"
            :page-sizes="[10, 20, 30, 50]" layout="total, sizes, prev, pager, next, jumper" :total="dataListTotal"
            @size-change="() => queryListData()" @current-change="() => queryListData()" />
        </div>
      </div>
    </div>

    <el-dialog v-model="dialogShow" title="生成卡密" destroy-on-close append-to-body align-center width="480px">
      <el-form ref="formRef" :model="form" :rules="rules" label-position="top">
        <el-form-item label="面额（算力）" prop="amount">
          <el-input-number v-model="form.amount" :min="1" :precision="0" :step="100"
            controls-position="right" style="width: 100%" placeholder="每张卡密的面额" />
          <div class="amount-quick">
            <span v-for="v in [100, 500, 1000, 5000, 10000]" :key="v" class="amount-chip" @click="form.amount = v">{{ v
              }}</span>
            <span class="amount-sep">|</span>
            <el-input-number :model-value="form.amount / 100"
              @update:model-value="(v: number) => form.amount = Math.round(v * 100)" :min="0.01" :precision="2"
              :step="1" size="small" controls-position="right" style="width: 100px" placeholder="元" />
            <span class="amount-label">元换算</span>
          </div>
        </el-form-item>
        <el-form-item label="生成数量" prop="quantity">
          <el-input-number v-model="form.quantity" :min="1" :max="500" :precision="0" :step="1"
            controls-position="right" style="width: 100%" placeholder="1~500" />
        </el-form-item>
        <el-form-item label="预计冻结算力">
          <span class="freeze-tip">{{ formatNum(form.amount * form.quantity) }} 算力（从可用算力冻结）</span>
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="form.remark" type="textarea" :rows="2" resize="none" :maxlength="255" show-word-limit
            placeholder="备注（选填）" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogShow = false">取消</el-button>
        <el-button type="primary" @click="submitForm" :loading="submitLoading">确认生成</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts" name="redemptionCode">
import { ElMessageBox, type FormInstance, type FormRules } from "element-plus";
import { onMounted, reactive, ref } from "vue";
import dayjs from "dayjs";
import {
  queryRedemptionCodeList,
  createRedemptionCode,
  voidRedemptionCode,
} from "@/api/biz/redemptionCode";
import {
  showToastOk,
  showToastFail,
  showToastError,
  showLoading,
} from "@/components/f-toast";
import bus from "@/utils/bus";

interface QueryParams {
  page: number;
  page_size: number;
  status: number | undefined;
}

const loading = ref(false);
const dataList = ref<any[]>([]);
const dataListTotal = ref(0);

const queryParams = ref<QueryParams>({
  page: 1,
  page_size: 20,
  status: undefined,
});

const dialogShow = ref(false);
const submitLoading = ref(false);
const formRef = ref<FormInstance>();
const formInit = { amount: 1000, quantity: 1, remark: "" };
const form = reactive({ ...formInit });
const rules = reactive<FormRules>({
  amount: [{ required: true, message: "请输入面额", trigger: "blur" }],
  quantity: [{ required: true, message: "请输入数量", trigger: "blur" }],
});

const getStatusText = (status: number) => {
  const map: Record<number, string> = { 0: "未使用", 1: "已使用", 2: "已作废" };
  return map[status] || "未知";
};

const getStatusType = (status: number) => {
  const map: Record<number, string> = { 0: "success", 1: "info", 2: "danger" };
  return (map[status] as any) || "info";
};

const formatNum = (val: any) => {
  const num = Number(val) || 0;
  return new Intl.NumberFormat("zh-CN", { maximumFractionDigits: 2 }).format(num);
};

const copyCode = (code: string) => {
  navigator.clipboard.writeText(code).then(
    () => showToastOk("已复制卡密码"),
    () => showToastFail("复制失败，请手动复制卡密码"),
  );
};

const handleSearch = () => {
  queryParams.value.page = 1;
  queryListData();
};

const handleReset = () => {
  queryParams.value = { page: 1, page_size: 20, status: undefined };
  queryListData();
};

const openDialog = () => {
  Object.assign(form, formInit);
  dialogShow.value = true;
};

const submitForm = async () => {
  if (!formRef.value || submitLoading.value) return;
  try {
    await formRef.value.validate();
  } catch {
    return;
  }
  submitLoading.value = true;
  showLoading("生成中...");
  try {
    await createRedemptionCode({
      amount: form.amount,
      quantity: form.quantity,
      remark: form.remark,
    });
    showToastOk("生成成功");
    dialogShow.value = false;
    bus.emit("refresh-account-balance");
    queryParams.value.page = 1;
    queryListData();
  } catch (error: any) {
    showToastFail(error.err_msg || "操作失败");
  } finally {
    submitLoading.value = false;
  }
};

const handleVoid = async (row: any) => {
  try {
    await ElMessageBox.confirm(
      `确认作废卡密「${row.code}」（面额 ${formatNum(row.amount)}）？作废后冻结算力退回可用，不可恢复。`,
      "确认作废",
      { confirmButtonText: "确认作废", cancelButtonText: "取消", type: "warning" },
    );
  } catch {
    return;
  }
  showLoading("处理中...");
  try {
    await voidRedemptionCode(row.id);
    showToastOk("作废成功");
    bus.emit("refresh-account-balance");
    queryListData();
  } catch (error: any) {
    showToastError(error.err_msg || "作废失败");
  }
};

async function queryListData() {
  loading.value = true;
  try {
    const params: any = { page: queryParams.value.page, page_size: queryParams.value.page_size };
    if (queryParams.value.status !== undefined) params.status = queryParams.value.status;
    const { data: response } = await queryRedemptionCodeList(params);
    const result = response.result || {};
    dataList.value = result.rows || [];
    dataListTotal.value = result.total ?? 0;
  } catch (error: any) {
    showToastFail(error.err_msg || "获取列表失败");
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
.font-mono {
  font-family: "Courier New", monospace;
  font-size: 13px;
  color: var(--el-color-primary);
}

.amount-badge {
  display: flex;
  color: var(--el-color-primary);
  font-size: 12px;
  margin-right: 4px;
}

.amount-quick {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-top: 10px;
  flex-wrap: wrap;
}

.amount-chip {
  padding: 5px 10px;
  border-radius: 4px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
  background: var(--el-fill-color);
  cursor: pointer;
  transition: all 0.15s;
  line-height: 1;

  &:hover {
    color: var(--el-color-primary);
    background: var(--el-color-primary-light-9);
  }
}

.amount-sep {
  color: var(--el-text-color-placeholder);
  font-size: 12px;
}

.amount-label {
  font-size: 11px;
  color: var(--el-text-color-placeholder);
}

.freeze-tip {
  font-size: 13px;
  font-weight: 600;
  color: var(--el-color-warning);
}

.exchanged-user {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
}

.exchanged-avatar {
  width: 20px;
  height: 20px;
  border-radius: 50%;
  flex-shrink: 0;
}

.exchanged-name {
  font-size: 12px;
  color: var(--el-text-color-regular);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
</style>
