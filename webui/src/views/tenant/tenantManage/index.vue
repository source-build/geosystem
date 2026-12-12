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
        <el-form-item label="联系人">
          <el-input
            placeholder="请输入联系人姓名"
            v-model="queryParams.contact_user_name"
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
            <h5 class="container-label">租户列表</h5>
          </div>
          <el-button type="primary" @click="openAddDialog">新增租户</el-button>
          <el-button icon="RefreshRight" circle @click="queryListData" />
        </div>
        <el-table v-loading="loading" :data="dataList">
          <el-table-column
            show-overflow-tooltip
            width="120"
            label="租户编号"
            prop="tenant_id"
            align="center"
          />
          <el-table-column
            show-overflow-tooltip
            min-width="140"
            label="租户名称"
            prop="tenant_name"
          />
          <el-table-column
            show-overflow-tooltip
            min-width="120"
            label="限制账号数量"
            align="center"
            prop="account_count"
          >
            <template #default="{ row }">
              <span v-if="row.account_count"> {{ row.account_count }}个 </span>
              <el-tag type="success" v-else>无限制</el-tag>
            </template>
          </el-table-column>
          <el-table-column
            show-overflow-tooltip
            min-width="180"
            label="过期时间"
            align="center"
            prop="expire_time"
          >
            <template #default="{ row }">
              <span v-if="row.expire_time">
                {{ dayjs(row.expire_time).format("YYYY-MM-DD HH:mm:ss") }}
              </span>
              <el-tag type="success" v-else> 无期限 </el-tag>
            </template>
          </el-table-column>
          <el-table-column
            show-overflow-tooltip
            min-width="280"
            label="登录/已绑定授权方式"
            align="center"
          >
            <template #default="{ row }">
              <div class="flex flex-col items-center text-[14px]">
                <div class="flex items-center" v-for="item in row.auths">
                  <span v-if="item.identity_type == 'TENANT'"
                    >用户名/密码登录：</span
                  >
                  <span>{{ item.identifier }}</span>
                </div>
              </div>
            </template>
          </el-table-column>
          <el-table-column
            show-overflow-tooltip
            min-width="120"
            label="联系人"
            prop="contact_user_name"
            align="center"
          />
          <el-table-column
            show-overflow-tooltip
            min-width="130"
            label="联系电话"
            prop="contact_phone"
            align="center"
          />
          <el-table-column
            min-width="80"
            label="状态"
            align="center"
            fixed="right"
          >
            <template #default="{ row }">
              <el-switch
                v-model="row.status"
                :disabled="row.tenant_id == '000000'"
                inline-prompt
                active-text="启用"
                inactive-text="禁用"
                :active-value="0"
                :inactive-value="1"
                :before-change="() => toggleTenantStatus(row)"
              />
            </template>
          </el-table-column>
          <el-table-column
            label="操作"
            align="center"
            width="160"
            fixed="right"
          >
            <template #default="{ row }">
              <template v-if="row.tenant_id != '000000'">
                <el-button
                  size="small"
                  icon="Edit"
                  link
                  @click="openEditDialog(row)"
                  type="primary"
                  >修改
                </el-button>
                <el-button
                  size="small"
                  icon="Delete"
                  link
                  @click="deleteTenantHandler(row)"
                  type="danger"
                  >删除
                </el-button>
              </template>
            </template>
          </el-table-column>
        </el-table>
        <div class="footer-pagination-container">
          <el-pagination
            v-model:current-page="queryParams.page"
            v-model:page-size="queryParams.page_size"
            :page-sizes="[5, 10, 25, 50]"
            layout="total, sizes, prev, pager, next, jumper"
            :total="dataListTotal"
            @size-change="queryListData"
            @current-change="queryListData"
          />
        </div>
      </div>
    </div>

    <el-dialog
      v-model="dialogShow"
      :title="dialogType == 'add' ? '新增租户' : '编辑租户'"
      destroy-on-close
      append-to-body
      width="750px"
    >
      <el-form
        ref="ruleFormRef"
        :model="formData.form"
        :rules="formData.rules"
        label-position="right"
        label-width="auto"
        @submit.native.prevent
      >
        <el-row :gutter="20">
          <el-col :span="24">
            <el-form-item label="租户ID" prop="tenant_id">
              <el-input
                v-model="formData.form.tenant_id"
                placeholder="请输入租户ID"
                maxlength="6"
                show-word-limit
                :disabled="dialogType.value == 'edit'"
              />
            </el-form-item>
          </el-col>
          <el-col :span="24">
            <el-form-item label="租户名称" prop="tenant_name">
              <el-input
                v-model="formData.form.tenant_name"
                placeholder="请输入租户名称"
                maxlength="64"
                show-word-limit
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="联系人" prop="contact_user_name">
              <el-input
                v-model="formData.form.contact_user_name"
                placeholder="请输入联系人姓名"
                maxlength="16"
                show-word-limit
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="联系电话" prop="contact_phone">
              <el-input
                v-model="formData.form.contact_phone"
                placeholder="请输入联系电话"
                maxlength="11"
                show-word-limit
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="管理员账号" prop="admin_user_name">
              <el-input
                v-model="formData.form.admin_user_name"
                placeholder="请输入管理员账号"
                maxlength="16"
                show-word-limit
                :readonly="dialogType != 'add'"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12" v-if="dialogType == 'add'">
            <el-form-item label="管理员密码" prop="admin_password">
              <el-input
                v-model="formData.form.admin_password"
                placeholder="请输入管理员密码"
                maxlength="16"
                show-word-limit
              />
            </el-form-item>
          </el-col>
          <el-col :span="24">
            <el-form-item label="公司名称" prop="company_name">
              <el-input
                v-model="formData.form.company_name"
                placeholder="请输入公司名称"
                maxlength="64"
                show-word-limit
              />
            </el-form-item>
          </el-col>
          <el-col :span="24">
            <el-form-item label="统一社会信用代码" prop="license_number">
              <el-input
                v-model="formData.form.license_number"
                placeholder="请输入统一社会信用代码"
                maxlength="64"
                show-word-limit
              />
            </el-form-item>
          </el-col>
          <el-col :span="24">
            <el-form-item label="公司地址" prop="address">
              <el-input
                v-model="formData.form.address"
                placeholder="请输入公司地址"
                maxlength="128"
                show-word-limit
                type="textarea"
                :rows="2"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="限制账号数量" prop="account_count">
              <div>
                <el-input-number
                  v-model="formData.form.account_count"
                  :min="0"
                  :max="999999"
                  placeholder="数量"
                />
                <div class="form-item-desc">
                  租户下允许创建的最大账号数量，0不限制
                </div>
              </div>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="过期时间" prop="expire_time">
              <div>
                <el-date-picker
                  v-model="formData.form.expire_time"
                  type="datetime"
                  placeholder="选择过期日期"
                  style="width: 100%"
                  format="YYYY-MM-DD HH:mm:ss"
                  value-format="YYYY-MM-DD HH:mm:ss"
                />
                <div class="form-item-desc">租户过期时间，空表示永久</div>
              </div>
            </el-form-item>
          </el-col>
          <el-col :span="24">
            <el-form-item label="绑定域名" prop="domain">
              <el-input
                v-model="formData.form.domain"
                placeholder="请输入域名"
                maxlength="255"
                show-word-limit
              />
            </el-form-item>
          </el-col>
          <el-col :span="24">
            <el-form-item label="租户状态" prop="status">
              <el-radio-group v-model="formData.form.status">
                <el-radio :value="0">启用</el-radio>
                <el-radio :value="1">禁用</el-radio>
                <el-radio :value="2">账户锁定</el-radio>
              </el-radio-group>
            </el-form-item>
          </el-col>
          <el-col :span="24">
            <el-form-item label="备注">
              <el-input
                v-model="formData.form.remark"
                placeholder="请输入备注信息"
                maxlength="255"
                show-word-limit
                type="textarea"
                :rows="3"
              />
            </el-form-item>
          </el-col>
        </el-row>
      </el-form>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="dialogShow = false">取 消</el-button>
          <el-button type="primary" @click="submitForm">确认</el-button>
        </div>
      </template>
    </el-dialog>
  </div>
</template>
<script setup lang="ts" name="tenantManage">
import { FormInstance, ElMessageBox, dayjs } from "element-plus";
import {
  queryTenantList,
  createTenant,
  updateTenant,
  getTenantDetail,
  deleteTenant,
  updateTenantStatus,
} from "@/api/tenantManage/tenant";

const route = useRoute();
const dataListTotal = ref<number>(0);
const dataList = ref<any[]>([]);
const loading = ref<boolean>(false);
const queryParams = ref<any>({
  page: 1,
  page_size: 50,
  tenant_name: "",
  contact_user_name: "",
});

const dialogShow = ref<boolean>(false);
const dialogType = ref<"add" | "edit">("add");
const ruleFormRef = ref<FormInstance>();
const initFormData = {
  tenant_id: "",
  tenant_name: "",
  contact_user_name: "",
  contact_phone: "",
  company_name: "",
  license_number: "",
  address: "",
  account_count: 0,
  domain: "",
  remark: "",
  expire_time: "",
  status: 0,
};
const formData = reactive({
  form: <any>JSON.parse(JSON.stringify(initFormData)),
  rules: {
    tenant_id: [
      { required: true, message: "请填写租户ID", trigger: "blur" },
      {
        pattern: /^[a-zA-Z0-9_-]+$/,
        message: "租户ID只能包含字母、数字、下划线和连字符",
        trigger: "blur",
      },
    ],
    admin_user_name: [
      { required: true, message: "请填写管理员账号", trigger: "blur" },
    ],
    admin_password: [
      { required: true, message: "请填写管理员密码", trigger: "blur" },
      {
        pattern: /^[a-zA-Z0-9_-]+$/,
        message: "只能包含字母、数字、下划线和连字符",
        trigger: "blur",
      },
    ],
    tenant_name: [
      { required: true, message: "请填写租户名称", trigger: "blur" },
    ],
    contact_user_name: [
      { required: true, message: "请填写联系人", trigger: "blur" },
    ],
    contact_phone: [
      { required: true, message: "请填写联系电话", trigger: "blur" },
      {
        pattern: /^1[3-9]\d{9}$/,
        message: "请输入正确的手机号码格式",
        trigger: "blur",
      },
    ],
    company_name: [
      { required: true, message: "请填写公司名称", trigger: "blur" },
    ],
  },
});

const restart = () => {
  dataListTotal.value = 0;
  dataList.value = [];
  queryParams.value = {
    page: 1,
    page_size: 50,
    tenant_name: "",
    contact_user_name: "",
  };
  queryListData();
};

const openAddDialog = () => {
  dialogType.value = "add";
  Object.assign(formData.form, JSON.parse(JSON.stringify(initFormData)));
  dialogShow.value = true;
};

const openEditDialog = async (item: any) => {
  dialogType.value = "edit";
  showLoading("加载中...");
  try {
    const { data: response } = await getTenantDetail(item.tenant_id);
    formData.form = response.result.tenant;
    formData.form.admin_user_name = response.result.admin_accounts.identifier;
    dialogShow.value = true;
    hideLoading();
  } catch (error: any) {
    showToastFail(error.err_msg);
  }
};

const submitForm = async () => {
  const validate = await ruleFormRef.value!.validate(() => {});
  if (!validate) {
    return;
  }

  showLoading("提交中...");
  let form: any = { ...formData.form };
  try {
    let response: any;
    if (dialogType.value === "add") {
      response = await createTenant(form);
    } else {
      response = await updateTenant(form.tenant_id, form);
    }
    showToastOk(response.msg);
    dialogShow.value = false;
    queryListData();
  } catch (error: any) {
    showToastFail(error.err_msg || "操作失败");
  } finally {
    const loadingEl = document.querySelector(".el-loading-mask");
    if (loadingEl) loadingEl.remove();
  }
};

const toggleTenantStatus = (item: any): Promise<boolean> => {
  return new Promise((resolve, reject) => {
    const newStatus = item.status == 0 ? 1 : 0;
    const statusText = newStatus === 1 ? "禁用" : "启用";

    let msg = `${statusText}该租户吗？`;
    if (newStatus == 0) {
      msg = `确定要启用该租户吗？启用后租户将恢复正常登录和使用服务。`;
    } else {
      msg = `确定要禁用该租户吗？禁用后租户以其租户所属的所有用户都将无法登录和使用服务。`;
    }

    ElMessageBox.confirm(msg, "确认操作", {
      confirmButtonText: "确定",
      cancelButtonText: "取消",
      type: "warning",
    })
      .then(async () => {
        showLoading(`${statusText}中...`);
        try {
          await updateTenantStatus(item.tenant_id, newStatus);
          showToastOk(`${statusText}成功`);
          resolve(true);
        } catch (error: any) {
          showToastFail(`${statusText}失败：${error.err_msg || ""}`);
          reject(false);
        }
      })
      .catch(() => {
        reject(false);
      });
  });
};

const deleteTenantHandler = async (item: any) => {
  ElMessageBox.confirm(`确定要删除该租户吗？删除后数据将无法恢复。`, {
    confirmButtonText: "确定删除",
    cancelButtonText: "取消",
    type: "warning",
  }).then(async () => {
    showLoading(`删除中...`);
    try {
      await deleteTenant(item.tenant_id);
      showToastOk("删除成功");
      queryListData();
    } catch (error: any) {
      showToastFail(`删除失败：${error.err_msg || ""}`);
    }
  });
};

async function queryListData() {
  loading.value = true;
  try {
    let form = { ...queryParams.value };
    const { data: response } = await queryTenantList(form);
    const rows = response.result.rows || [];
    for (let i = 0; i < rows.length; i++) {
      const item = rows[i];
      if (item.auths) {
        try {
          item.auths = JSON.parse(item.auths);
        } catch (error) {
          item.auths = [];
        }
      }
    }
    console.log(rows);
    dataList.value = rows;
    dataListTotal.value = response.result.total;
  } catch (error: any) {
    showToastFail(error.err_msg || "获取租户列表失败");
    dataList.value = [];
    dataListTotal.value = 0;
  } finally {
    loading.value = false;
  }
}

onMounted(() => {
  if (route.query.tenant_id) {
    queryParams.value.tenant_id = route.query.tenant_id;
  }
  queryListData();
});
</script>
<style lang="scss" scoped></style>
