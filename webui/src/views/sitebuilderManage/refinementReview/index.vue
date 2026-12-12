<template>
  <div class="vertical-layout page-table-layout">
    <div class="main">
      <div class="content">
        <div class="container-head">
          <div class="container-head-column">
            <h5 class="container-label">站点优化核账</h5>
            <span class="head-tip"
              >先到模型供应商后台核对调用与用量，再退款或按 Token
              结算；结清后会话自动解除冻结</span
            >
          </div>
          <el-button icon="RefreshRight" circle @click="load" />
        </div>
        <el-radio-group
          v-model="scope"
          class="review-scope"
          @change="changeScope"
        >
          <el-radio-button value="pending">待处理</el-radio-button>
          <el-radio-button value="history">已结清记录</el-radio-button>
        </el-radio-group>
        <el-table v-loading="loading" :data="rows">
          <el-table-column
            label="调用ID"
            prop="call_id"
            width="80"
            align="center"
          />
          <el-table-column label="会话/项目" width="130" align="center">
            <template #default="{ row }"
              >#{{ row.session_id }} / P{{ row.project_id }}</template
            >
          </el-table-column>
          <el-table-column label="租户/用户" width="130" align="center">
            <template #default="{ row }"
              >{{ row.tenant_id }} / {{ row.creator_user_id }}</template
            >
          </el-table-column>
          <el-table-column label="状态" width="100" align="center">
            <template #default="{ row }">
              <el-tag
                :type="
                  row.billing_status === 'settled'
                    ? 'success'
                    : ['reserved', 'unknown'].includes(row.billing_status)
                      ? 'warning'
                      : 'info'
                "
                effect="plain"
              >
                {{ billingStatus(row.billing_status) }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="预占算力" width="100" align="center">
            <template #default="{ row }">
              <span class="amount-cell">{{
                Number(row.reserved_amount || 0).toFixed(2)
              }}</span>
            </template>
          </el-table-column>
          <el-table-column label="会话已结算" min-width="140" align="center">
            <template #default="{ row }"
              >{{ row.session_total_tokens || 0 }} Token /
              {{ Number(row.session_deduct_amount || 0).toFixed(2) }}
              算力</template
            >
          </el-table-column>
          <el-table-column
            label="账务错误"
            min-width="220"
            align="center"
            show-overflow-tooltip
          >
            <template #default="{ row }">{{
              row.billing_error || "-"
            }}</template>
          </el-table-column>
          <el-table-column label="发生时间" width="170" align="center">
            <template #default="{ row }">{{
              formatTime(row.created_at)
            }}</template>
          </el-table-column>
          <el-table-column
            v-if="scope === 'history'"
            label="核账备注"
            min-width="180"
            show-overflow-tooltip
          >
            <template #default="{ row }">{{
              row.review_note || (row.reviewed_by ? "人工核账" : "自动结算")
            }}</template>
          </el-table-column>
          <el-table-column
            v-else
            label="操作"
            width="100"
            align="center"
            fixed="right"
          >
            <template #default="{ row }">
              <el-button
                v-if="['reserved', 'unknown'].includes(row.billing_status)"
                size="small"
                type="primary"
                @click="openReview(row)"
                >核账</el-button
              >
              <span v-else>待恢复结算</span>
            </template>
          </el-table-column>
        </el-table>
        <div class="pager">
          <el-pagination
            v-model:current-page="page"
            v-model:page-size="pageSize"
            :total="total"
            :page-sizes="[10, 20, 50]"
            layout="total, sizes, prev, pager, next"
            @current-change="load"
            @size-change="load"
          />
        </div>
      </div>
    </div>

    <el-dialog
      v-model="dialogVisible"
      title="人工核账"
      width="520px"
      :close-on-click-modal="false"
    >
      <template v-if="current">
        <el-descriptions :column="2" border size="small" class="summary">
          <el-descriptions-item label="调用ID">{{
            current.call_id
          }}</el-descriptions-item>
          <el-descriptions-item label="预占算力">{{
            Number(current.reserved_amount || 0).toFixed(2)
          }}</el-descriptions-item>
          <el-descriptions-item label="会话累计Token">{{
            current.session_total_tokens || 0
          }}</el-descriptions-item>
          <el-descriptions-item label="会话已扣算力">{{
            Number(current.session_deduct_amount || 0).toFixed(2)
          }}</el-descriptions-item>
        </el-descriptions>

        <el-radio-group v-model="form.action" class="actions">
          <el-radio value="refund">未发生调用，全额退回预占</el-radio>
          <el-radio value="consume">已发生调用，按 Token 结算</el-radio>
        </el-radio-group>

        <template v-if="form.action === 'consume'">
          <p class="field-note"
            >填写上方「调用ID」对应的这一次模型请求用量，不是整个会话的累计
            Token。请从模型供应商的用量记录获取数值；没有记录时不要猜测填写。</p
          >
          <div class="token-fields">
            <label class="token-field">
              <span>本次总 Token <em>必填</em></span>
              <el-input-number
                v-model="form.total_tokens"
                :min="0"
                :step="1"
                :precision="0"
                controls-position="right"
                aria-label="本次调用总 Token"
              />
              <small>本次输入与输出消耗的 Token 总数</small>
            </label>
            <label class="token-field">
              <span>输入 Token <em>可选</em></span>
              <el-input-number
                v-model="form.prompt_tokens"
                :min="0"
                :step="1"
                :precision="0"
                controls-position="right"
                aria-label="本次调用输入 Token"
              />
              <small>发给模型的提示词、上下文等</small>
            </label>
            <label class="token-field">
              <span>输出 Token <em>可选</em></span>
              <el-input-number
                v-model="form.completion_tokens"
                :min="0"
                :step="1"
                :precision="0"
                controls-position="right"
                aria-label="本次调用输出 Token"
              />
              <small>模型生成的回复</small>
            </label>
          </div>
          <p class="field-note"
            >只知道总数时，输入和输出都保持
            0；若填写分类，两个数相加必须等于总数。上方「会话累计Token」已结算，切勿重复填入。</p
          >
        </template>

        <el-input
          v-model="form.note"
          type="textarea"
          :rows="2"
          :maxlength="500"
          show-word-limit
          placeholder="核账依据备注，例如供应商后台查询结果"
        />
      </template>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="submit"
          >确认核账</el-button
        >
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts" name="sitebuilderRefinementReview">
import { onMounted, reactive, ref } from "vue";
import { ElMessageBox } from "element-plus";
import {
  getRefinementReviewList,
  reviewRefinementCall,
} from "@/api/sitebuilderManage";

const rows = ref<any[]>([]);
const total = ref(0);
const page = ref(1);
const pageSize = ref(20);
const scope = ref<"pending" | "history">("pending");
const loading = ref(false);
const dialogVisible = ref(false);
const submitting = ref(false);
const current = ref<any>(null);
const form = reactive({
  action: "refund",
  prompt_tokens: 0,
  completion_tokens: 0,
  total_tokens: 0,
  note: "",
});

async function load() {
  loading.value = true;
  try {
    const { data } = await getRefinementReviewList({
      page: page.value,
      page_size: pageSize.value,
      scope: scope.value,
    });
    if (data.code !== 0) throw data;
    rows.value = (data.result?.rows as any[]) || [];
    total.value = Number(data.result?.total || 0);
  } catch (error: any) {
    showToastFail(error?.err_msg || "查询待核账调用失败");
  } finally {
    loading.value = false;
  }
}

function formatTime(value: string) {
  return value ? String(value).replace("T", " ").slice(0, 19) : "-";
}

function billingStatus(status: string) {
  return (
    (
      {
        reserved: "预占待核",
        unknown: "用量待核",
        settled: "已结清",
        created: "预占未完成",
        reserve_pending: "预占待恢复",
        usage_recorded: "用量待结算",
        consumed: "划扣待退差",
        returned: "待写入结算",
      } as Record<string, string>
    )[status] || status
  );
}

function changeScope() {
  page.value = 1;
  load();
}

function openReview(row: any) {
  current.value = row;
  form.action = "refund";
  form.prompt_tokens = 0;
  form.completion_tokens = 0;
  form.total_tokens = 0;
  form.note = "";
  dialogVisible.value = true;
}

async function submit() {
  if (!current.value || submitting.value) return;
  if (form.action === "consume") {
    const sum = form.prompt_tokens + form.completion_tokens;
    if (form.total_tokens <= 0 || (sum > 0 && sum !== form.total_tokens)) {
      showToastFail("请填写合计Token，并保持输入输出与合计一致");
      return;
    }
  }
  const actionLabel =
    form.action === "refund" ? "全额退回预占算力" : "按录入Token结算";
  try {
    await ElMessageBox.confirm(
      `确认对该调用执行「${actionLabel}」？该操作会直接变更用户算力账户。`,
      "核账确认",
      { type: "warning" },
    );
  } catch {
    return;
  }
  submitting.value = true;
  try {
    const { data } = await reviewRefinementCall(current.value.call_id, form);
    if (data.code !== 0) throw data;
    showToastSuccess("核账完成");
    dialogVisible.value = false;
    await load();
  } catch (error: any) {
    showToastFail(error?.err_msg || "核账失败");
  } finally {
    submitting.value = false;
  }
}

onMounted(load);
</script>

<style lang="scss" scoped>
.head-tip {
  color: var(--el-text-color-secondary);
  font-size: 12px;
}
.review-scope {
  margin: 12px 0;
}
.amount-cell {
  font-variant-numeric: tabular-nums;
}
.pager {
  display: flex;
  justify-content: flex-end;
  margin-top: 14px;
}
.summary {
  margin-bottom: 14px;
}
.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px 20px;
  margin-bottom: 14px;
}
.actions :deep(.el-radio) {
  margin-right: 0;
}
.token-fields {
  display: grid;
  gap: 12px;
  margin-bottom: 14px;
}
.token-field {
  display: grid;
  grid-template-columns: 130px 1fr;
  align-items: center;
  gap: 3px 12px;
  font-size: 13px;
  :deep(.el-input-number) {
    width: 100%;
  }
  em {
    color: var(--el-text-color-placeholder);
    font-size: 12px;
    font-style: normal;
  }
  small {
    grid-column: 2;
    color: var(--el-text-color-secondary);
    font-size: 12px;
  }
}
.field-note {
  margin: 0 0 12px;
  color: var(--el-text-color-secondary);
  font-size: 12px;
  line-height: 1.6;
}
</style>
