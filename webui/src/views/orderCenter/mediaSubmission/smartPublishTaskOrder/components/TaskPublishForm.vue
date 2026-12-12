<template>
  <section class="task-publish-form">
    <div class="panel-header">
      <div>
        <h3>填写发稿结果</h3>
        <p>确认文章和媒体后填写线上稿件地址，账号密码为选填项。</p>
      </div>
      <div v-if="selectedMedia" class="selected-media-budget">
        本次消耗 <strong>{{ formatPower(selectedMedia.power) }}</strong> 算力
      </div>
    </div>

    <el-form ref="formRef" :model="form" :rules="rules" label-position="top">
      <div class="form-grid">
        <el-form-item label="已选文章">
          <el-input
            :model-value="selectedArticle?.title || ''"
            placeholder="请先从文章池选择"
            readonly
          />
        </el-form-item>
        <el-form-item label="已选媒体">
          <el-input
            :model-value="selectedMedia?.name || ''"
            placeholder="请先从媒体池选择"
            readonly
          />
        </el-form-item>
      </div>
      <el-form-item label="发稿地址" prop="publish_url">
        <el-input
          v-model="form.publish_url"
          clearable
          placeholder="请输入以 http:// 或 https:// 开头的完整 URL"
        />
      </el-form-item>
      <div class="form-grid">
        <el-form-item label="发稿账号">
          <div class="account-input-row">
            <el-input v-model="form.account" clearable placeholder="选填" />
            <el-button @click="() => openAccountPicker()">选择账号</el-button>
          </div>
        </el-form-item>
        <el-form-item label="发稿密码">
          <el-input
            v-model="form.password"
            type="password"
            show-password
            clearable
            placeholder="选填"
          />
        </el-form-item>
      </div>
      <div class="submit-row">
        <span v-if="blockedReason" class="blocked-reason">{{
          blockedReason
        }}</span>
        <span v-else class="publish-tip"
          >提交后将立即计入发稿记录并划扣对应算力。</span
        >
        <el-button
          type="primary"
          :loading="submitting"
          :disabled="Boolean(blockedReason)"
          @click="() => submitForm()"
        >
          确认发稿
        </el-button>
      </div>
    </el-form>

    <el-dialog
      v-model="accountPickerShow"
      class="account-picker-dialog"
      title="选择发稿账号"
      width="640px"
      append-to-body
      destroy-on-close
    >
      <div class="account-search-row">
        <el-input
          v-model="accountQuery.site_name"
          clearable
          size="small"
          placeholder="搜索站点名称"
          @clear="() => handleAccountSearch()"
          @keyup.enter="() => handleAccountSearch()"
        />
        <el-button
          type="primary"
          size="small"
          @click="() => handleAccountSearch()"
          >搜索</el-button
        >
      </div>
      <el-table
        v-loading="accountLoading"
        :data="accountList"
        row-key="id"
        size="small"
        max-height="360"
      >
        <el-table-column
          label="站点名称"
          prop="site_name"
          min-width="160"
          show-overflow-tooltip
        />
        <el-table-column
          label="账号"
          prop="account"
          min-width="150"
          show-overflow-tooltip
        />
        <el-table-column label="密码" width="90" align="center">
          <template #default="{ row }">{{
            row.password ? "已配置" : "-"
          }}</template>
        </el-table-column>
        <el-table-column label="操作" width="80" align="center">
          <template #default="{ row }">
            <el-button link type="primary" @click="() => pickAccount(row)"
              >选择</el-button
            >
          </template>
        </el-table-column>
      </el-table>
      <div class="pagination-row">
        <el-pagination
          v-model:current-page="accountQuery.page"
          v-model:page-size="accountQuery.page_size"
          :page-sizes="[10, 20, 30]"
          size="small"
          layout="total, sizes, prev, pager, next"
          :total="accountTotal"
          @size-change="() => loadAccountList()"
          @current-change="() => loadAccountList()"
        />
      </div>
    </el-dialog>
  </section>
</template>

<script setup lang="ts">
import type { FormInstance, FormRules } from "element-plus";
import { queryAccountPasswordList } from "@/api/biz/accountPassword";
import type {
  AccountItem,
  PublishFormData,
  TaskArticle,
  TaskMedia,
} from "../types";
import { formatPower, toNumber } from "../utils";

interface LocalPublishForm {
  publish_url: string;
  account: string;
  password: string;
}

const props = defineProps<{
  selectedArticle?: TaskArticle;
  selectedMedia?: TaskMedia;
  blockedReason: string;
  submitting: boolean;
}>();
const emit = defineEmits<{
  (event: "submit", value: PublishFormData): void;
}>();
defineExpose({ reset });
const formRef = ref<FormInstance>();
const form = reactive<LocalPublishForm>({
  publish_url: "",
  account: "",
  password: "",
});
const rules: FormRules<LocalPublishForm> = {
  publish_url: [
    { required: true, message: "请输入发稿地址", trigger: "blur" },
    { validator: validatePublishUrl, trigger: "blur" },
  ],
};
const accountPickerShow = ref(false);
const accountLoading = ref(false);
const accountList = ref<AccountItem[]>([]);
let accountRequestId = 0;
const accountTotal = ref(0);
const accountQuery = reactive({ site_name: "", page: 1, page_size: 10 });

function validatePublishUrl(
  _: unknown,
  value: string,
  callback: (error?: Error) => void,
) {
  try {
    const url = new URL((value || "").trim());
    if (url.protocol === "http:" || url.protocol === "https:") {
      callback();
      return;
    }
  } catch {}
  callback(new Error("请输入有效的 HTTP 或 HTTPS 地址"));
}

async function submitForm() {
  if (props.blockedReason) {
    showToastError(props.blockedReason);
    return;
  }
  if (!props.selectedArticle) {
    showToastError("请选择文章");
    return;
  }
  if (!props.selectedMedia) {
    showToastError("请选择媒体");
    return;
  }
  if (!formRef.value) return;

  try {
    await formRef.value.validate();
  } catch {
    return;
  }

  const account = form.account.trim();
  const password = form.password.trim();
  const data: PublishFormData = { publish_url: form.publish_url.trim() };
  if (account || password)
    data.publish_account = JSON.stringify({ account, password });
  emit("submit", data);
}

function openAccountPicker() {
  accountQuery.site_name = props.selectedMedia?.name || "";
  accountQuery.page = 1;
  accountList.value = [];
  accountTotal.value = 0;
  accountPickerShow.value = true;
  loadAccountList();
}

function handleAccountSearch() {
  accountQuery.page = 1;
  loadAccountList();
}

async function loadAccountList() {
  const requestId = ++accountRequestId;
  accountLoading.value = true;
  try {
    const params: { site_name?: string; page: number; page_size: number } = {
      page: accountQuery.page,
      page_size: accountQuery.page_size,
    };
    if (accountQuery.site_name.trim())
      params.site_name = accountQuery.site_name.trim();

    const { data: response } = await queryAccountPasswordList(params);
    if (requestId !== accountRequestId) return;
    const result = response?.result || {};
    accountList.value = Array.isArray(result.rows) ? result.rows : [];
    accountTotal.value = toNumber(result.total);
  } catch (error: any) {
    if (requestId === accountRequestId) {
      accountList.value = [];
      accountTotal.value = 0;
      showToastError(error.err_msg || "获取账号列表失败");
    }
  } finally {
    if (requestId === accountRequestId) accountLoading.value = false;
  }
}

function pickAccount(account: AccountItem) {
  form.account = account.account || "";
  form.password = account.password || "";
  accountPickerShow.value = false;
}

function reset() {
  form.publish_url = "";
  form.account = "";
  form.password = "";
  nextTick(() => formRef.value?.clearValidate());
}

onBeforeUnmount(() => {
  accountRequestId += 1;
});
</script>

<style lang="scss" scoped>
.task-publish-form {
  padding: 16px;
  background-color: var(--el-bg-color);
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 8px;

  .panel-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    margin-bottom: 14px;

    h3 {
      margin: 0;
      font-size: 15px;
      font-weight: 600;
      color: var(--el-text-color-primary);
    }

    p {
      margin: 3px 0 0;
      font-size: 12px;
      color: var(--el-text-color-secondary);
    }

    .selected-media-budget {
      font-size: 13px;
      color: var(--el-text-color-secondary);

      strong {
        color: var(--el-color-warning);
      }
    }
  }

  .form-grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 14px;

    .account-input-row {
      display: flex;
      width: 100%;
      gap: 8px;
    }
  }

  .submit-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    padding-top: 4px;

    .blocked-reason {
      font-size: 12px;
      color: var(--el-color-danger);
    }

    .publish-tip {
      font-size: 12px;
      color: var(--el-text-color-secondary);
    }
  }

  @media (max-width: 1200px) {
    .form-grid {
      grid-template-columns: 1fr;
    }
  }

  @media (max-width: 760px) {
    .panel-header,
    .submit-row {
      align-items: stretch;
      flex-direction: column;
    }
  }
}

.account-picker-dialog {
  .account-search-row {
    display: flex;
    gap: 8px;
    margin-bottom: 12px;

    .el-input {
      width: 220px;
    }
  }

  .pagination-row {
    display: flex;
    justify-content: flex-end;
    margin-top: 12px;
  }
}
</style>
