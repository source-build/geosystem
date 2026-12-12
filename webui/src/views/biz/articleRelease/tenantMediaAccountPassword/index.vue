<template>
  <div class="vertical-layout page-table-layout">
    <div class="inline-form mb-10 flex">
      <el-form :inline="true" size="small">
        <el-form-item label="站点名称">
          <el-input
            v-model="queryParams.site_name"
            placeholder="请输入站点名称"
            clearable
            style="width: 180px"
            @clear="handleSearch"
            @keyup.enter.native="handleSearch"
          />
        </el-form-item>
        <el-form-item label="账号">
          <el-input
            v-model="queryParams.account"
            placeholder="请输入账号"
            clearable
            style="width: 180px"
            @clear="handleSearch"
            @keyup.enter.native="handleSearch"
          />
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
          <h5 class="container-label !mb-0">账号密码本</h5>
          <div class="flex items-center gap-[8px]">
            <el-button
              v-permission="'add'"
              type="primary"
              icon="Plus"
              size="small"
              @click="openCreate"
              >新增</el-button
            >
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
          <el-table-column
            label="站点名称"
            prop="site_name"
            align="center"
            min-width="140"
            show-overflow-tooltip
          >
            <template #default="{ row }"
              ><span class="font-medium">{{
                row.site_name || "-"
              }}</span></template
            >
          </el-table-column>
          <el-table-column label="站点链接" width="100" show-overflow-tooltip>
            <template #default="{ row }">
              <el-link
                v-if="row.site_url"
                :href="row.site_url"
                target="_blank"
                type="primary"
                underline="never"
                class="link-sm"
                >访问站点</el-link
              >
              <span v-else>-</span>
            </template>
          </el-table-column>
          <el-table-column
            label="账号"
            prop="account"
            width="150"
            align="center"
            show-overflow-tooltip
          >
            <template #default="{ row }">
              <span>{{ row.account || "-" }}</span>
              <el-icon
                v-if="row.account"
                class="copy-icon"
                @click="copyText(row.account)"
                ><CopyDocument
              /></el-icon>
            </template>
          </el-table-column>
          <el-table-column
            label="密码"
            prop="password"
            width="150"
            align="center"
            show-overflow-tooltip
          >
            <template #default="{ row }">
              <span>{{ row.password || "-" }}</span>
              <el-icon
                v-if="row.password"
                class="copy-icon"
                @click="copyText(row.password)"
                ><CopyDocument
              /></el-icon>
            </template>
          </el-table-column>
          <el-table-column
            label="昵称"
            prop="nickname"
            width="130"
            align="center"
            show-overflow-tooltip
          >
            <template #default="{ row }">{{ row.nickname || "-" }}</template>
          </el-table-column>
          <el-table-column
            label="操作"
            width="140"
            align="center"
            fixed="right"
          >
            <template #default="{ row }">
              <el-button
                v-permission="'edit'"
                size="small"
                link
                type="primary"
                icon="Edit"
                @click="openEdit(row)"
                >编辑</el-button
              >
              <el-button
                v-permission="'delete'"
                size="small"
                link
                type="danger"
                icon="Delete"
                @click="deleteSubmit(row)"
                >删除</el-button
              >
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
            :total="total"
            @size-change="queryListData"
            @current-change="queryListData"
          />
        </div>
      </div>
    </div>

    <el-dialog
      v-model="dialogShow"
      :title="dialogType === 1 ? '编辑账号密码' : '新增账号密码'"
      destroy-on-close
      append-to-body
      align-center
      width="560px"
    >
      <el-form ref="formRef" :model="form" :rules="rules" label-width="90px">
        <el-row :gutter="15">
          <el-col :span="24">
            <el-form-item label="站点名称" prop="site_name">
              <div class="flex items-center gap-[8px] w-full">
                <el-input
                  v-model="form.site_name"
                  placeholder="请输入站点名称"
                  :maxlength="100"
                  class="flex-1"
                />
                <el-button
                  text
                  type="primary"
                  size="small"
                  @click="openSitePicker"
                  >选择</el-button
                >
              </div>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="站点链接" prop="site_url">
              <el-input v-model="form.site_url" placeholder="选填" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="账号" prop="account">
              <el-input
                v-model="form.account"
                placeholder="请输入账号"
                :maxlength="100"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="密码" prop="password">
              <el-input v-model="form.password" placeholder="请输入密码" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="昵称" prop="nickname">
              <el-input
                v-model="form.nickname"
                placeholder="选填"
                :maxlength="50"
              />
            </el-form-item>
          </el-col>
        </el-row>
      </el-form>
      <template #footer>
        <el-button @click="dialogShow = false">取消</el-button>
        <el-button type="primary" @click="submitForm">确定</el-button>
      </template>
    </el-dialog>

    <el-dialog
      v-model="sitePickerShow"
      title="选择站点"
      append-to-body
      align-center
      width="640px"
      destroy-on-close
    >
      <div class="mb-[10px] flex items-center">
        <el-input
          v-model="siteQuery.name"
          placeholder="搜索媒体名称"
          clearable
          size="small"
          style="width: 220px"
          @clear="handleSiteSearch"
          @keyup.enter.native="handleSiteSearch"
        />
        <el-button
          type="primary"
          size="small"
          class="ml-[8px]"
          @click="handleSiteSearch"
          >搜索</el-button
        >
      </div>
      <el-table
        v-loading="siteLoading"
        :data="siteList"
        size="small"
        max-height="360"
        row-key="id"
      >
        <el-table-column
          label="站点名称"
          prop="name"
          min-width="160"
          show-overflow-tooltip
        />
        <el-table-column label="站点链接" min-width="220" show-overflow-tooltip>
          <template #default="{ row }">
            <el-link
              v-if="row.site_url"
              :href="row.site_url"
              target="_blank"
              type="primary"
              underline="never"
              class="link-sm"
              >{{ row.site_url }}</el-link
            >
            <span v-else>-</span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="80" align="center">
          <template #default="{ row }">
            <el-button size="small" link type="primary" @click="pickSite(row)"
              >选择</el-button
            >
          </template>
        </el-table-column>
      </el-table>
      <div class="footer-pagination-container">
        <el-pagination
          size="small"
          v-model:current-page="siteQuery.page"
          v-model:page-size="siteQuery.page_size"
          :page-sizes="[10, 20, 30]"
          layout="total, prev, pager, next"
          :total="siteTotal"
          @size-change="loadSiteList"
          @current-change="loadSiteList"
        />
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts" name="tenantMediaAccountPassword">
import { ElMessageBox, FormInstance, FormRules } from "element-plus";
import {
  queryAccountPasswordList,
  createAccountPassword,
  updateAccountPassword,
  deleteAccountPassword,
} from "@/api/biz/accountPassword";
import { queryTenantMediaList } from "@/api/biz/tenantSubmissionMedia";

const loading = ref(false);
const dataList = ref<any[]>([]);
const total = ref(0);

const queryParams = reactive({
  site_name: "",
  account: "",
  page: 1,
  page_size: 10,
});

const dialogShow = ref(false);
const dialogType = ref<0 | 1>(0);
const formRef = ref<FormInstance>();
let editId: any = null;

const formInit = {
  site_name: "",
  site_url: "",
  account: "",
  password: "",
  nickname: "",
};
const form = reactive<any>({ ...formInit });

const rules = computed<FormRules>(() => ({
  site_name: [{ required: true, message: "请输入站点名称", trigger: "blur" }],
  account: [{ required: true, message: "请输入账号", trigger: "blur" }],
  password: [{ required: true, message: "请输入密码", trigger: "blur" }],
}));

const sitePickerShow = ref(false);
const siteLoading = ref(false);
const siteList = ref<any[]>([]);
const siteTotal = ref(0);
const siteQuery = reactive({ name: "", page: 1, page_size: 10 });
const openSitePicker = () => {
  siteQuery.name = "";
  siteQuery.page = 1;
  sitePickerShow.value = true;
  loadSiteList();
};
const handleSiteSearch = () => {
  siteQuery.page = 1;
  loadSiteList();
};
const loadSiteList = async () => {
  siteLoading.value = true;
  try {
    const params: any = {
      page: siteQuery.page,
      page_size: siteQuery.page_size,
    };
    if (siteQuery.name) params.name = siteQuery.name;
    const { data: res } = await queryTenantMediaList(params);
    const result = res?.result || {};
    siteList.value = result.rows || [];
    siteTotal.value = result.total ?? 0;
  } catch {
    siteList.value = [];
    siteTotal.value = 0;
  } finally {
    siteLoading.value = false;
  }
};
const pickSite = (row: any) => {
  form.site_name = row.name || "";
  form.site_url = row.site_url || "";
  sitePickerShow.value = false;
};

const copyText = async (text?: string) => {
  if (!text) return;
  try {
    await navigator.clipboard.writeText(text);
    showToastOk("已复制");
  } catch {
    showToastFail("复制失败");
  }
};

const handleSearch = () => {
  queryParams.page = 1;
  queryListData();
};
const handleReset = () => {
  queryParams.site_name = "";
  queryParams.account = "";
  queryParams.page = 1;
  queryListData();
};

async function queryListData() {
  loading.value = true;
  try {
    const params: any = { ...queryParams };
    Object.keys(params).forEach((k) => {
      if (params[k] === undefined || params[k] === "") delete params[k];
    });
    const { data: res } = await queryAccountPasswordList(params);
    const result = res?.result || {};
    dataList.value = result.rows || [];
    total.value = result.total ?? 0;
  } catch (error: any) {
    showToastFail(error.err_msg || "获取列表失败");
    dataList.value = [];
    total.value = 0;
  } finally {
    loading.value = false;
  }
}

const openCreate = () => {
  dialogType.value = 0;
  editId = null;
  Object.assign(form, formInit);
  dialogShow.value = true;
};
const openEdit = (row: any) => {
  dialogType.value = 1;
  editId = row.id;
  Object.assign(form, {
    site_name: row.site_name || "",
    site_url: row.site_url || "",
    account: row.account || "",
    password: row.password || "",
    nickname: row.nickname || "",
  });
  dialogShow.value = true;
};

const submitForm = async () => {
  if (!formRef.value) return;
  try {
    await formRef.value.validate();
  } catch {
    return;
  }
  showLoading("提交中...");
  try {
    const payload: any = {
      site_name: form.site_name,
      site_url: form.site_url || undefined,
      account: form.account,
      nickname: form.nickname || undefined,
    };
    payload.password = form.password;
    if (dialogType.value === 1) {
      await updateAccountPassword(editId, payload);
      showToastOk("编辑成功");
    } else {
      await createAccountPassword(payload);
      showToastOk("新增成功");
    }
    dialogShow.value = false;
    queryListData();
  } catch (error: any) {
    showToastError(error.err_msg || "操作失败");
  }
};

const deleteSubmit = async (row: any) => {
  try {
    await ElMessageBox.confirm(
      `确认删除「${row.site_name || ""}」账号密码？`,
      "确认删除",
      {
        confirmButtonText: "确认删除",
        cancelButtonText: "取消",
        type: "warning",
        confirmButtonType: "danger",
      },
    );
  } catch {
    return;
  }
  showLoading("删除中...");
  try {
    await deleteAccountPassword(row.id);
    showToastOk("删除成功");
    if (dataList.value.length === 1 && queryParams.page > 1)
      queryParams.page -= 1;
    queryListData();
  } catch (error: any) {
    showToastError(error.err_msg || "删除失败");
  }
};

onMounted(() => {
  queryListData();
});
</script>

<style lang="scss" scoped>
.font-medium {
  font-weight: 500;
  color: var(--el-text-color-primary);
}

.copy-icon {
  margin-left: 4px;
  font-size: 13px;
  color: var(--el-color-primary);
  vertical-align: middle;
  cursor: pointer;
  transition: opacity 0.15s;

  &:hover {
    opacity: 0.7;
  }
}
</style>
