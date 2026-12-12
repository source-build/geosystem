<template>
  <div class="full-layout" style="overflow-y: auto" v-loading="loading">
    <div class="card m-15">
      <div class="container-head">
        <div class="container-head-column">
          <h5 class="container-label">登录配置</h5>
        </div>
        <el-button type="primary" @click="submitForm" v-if="!isEmptyConfig"
          >保存</el-button
        >
      </div>
      <span
        class="form-item-desc mb-20"
        style="margin-top: 0; color: red"
        v-if="isEmptyConfig"
        >找不到配置，请参考产品手册中的方法对系统进行初始化。</span
      >
      <span class="form-item-desc mb-20" style="margin-top: 0" v-else
        >保存配置5秒后生效，5秒后系统自动刷新页面，由于系统需要将配置同步到所有服务节点中，所以建议不要高峰期间频繁更改配置，避免影响业务。</span
      >
      <div class="form" v-if="formData">
        <el-tabs v-model="activeValue" class="demo-tabs">
          <el-tab-pane label="后台管理系统" :name="1" />
        </el-tabs>
        <el-form label-position="right" label-width="auto">
          <div class="flex flex-col gap-y-10" v-if="activeValue === 1">
            <div class="item">
              <el-form-item>
                <div class="content-item">
                  <span class="font-bold">登录方式、授权人员等配置</span>
                </div>
                <span class="form-item-desc"
                  >配置后台管理系统登录相关信息。</span
                >
              </el-form-item>
            </div>
            <div class="item">
              <el-form-item label="开启账号密码登录">
                <div class="content-item">
                  <el-switch
                    v-model="formData.is_account_login"
                    inline-prompt
                    style="
                      --el-switch-on-color: var(--el-color-success);
                      --el-switch-off-color: #ff4949;
                    "
                    active-text="开启"
                    inactive-text="关闭"
                  />
                </div>
                <span class="form-item-desc">
                  关闭后，不支持通过账号密码登录。</span
                >
              </el-form-item>
            </div>
            <div class="item">
              <el-form-item label="绑定微信(超级管理员)">
                <div class="content-item">
                  <el-button
                    v-if="!isRootAdminWxBinded"
                    type="success"
                    size="small"
                    @click="bindWechatRootAdmin"
                    >绑定微信</el-button
                  >
                  <div v-else class="bind-status">
                    <el-icon color="#67c23a">
                      <CircleCheckFilled />
                    </el-icon>
                    <span class="bind-text">已绑定</span>
                  </div>
                </div>
                <span class="form-item-desc">
                  只能绑定一个微信用户作为超级管理员。</span
                >
              </el-form-item>
            </div>
            <div class="item">
              <el-form-item label="绑定微信(管理员)">
                <div class="content-item admin-wx-list">
                  <div class="admin-list">
                    <div
                      v-for="(admin, index) in adminWxAuthList"
                      :key="admin.id || index"
                      class="admin-item"
                    >
                      <div class="admin-info">
                        <el-icon
                          color="var(--el-color-primary)"
                          class="admin-icon"
                        >
                          <User />
                        </el-icon>
                        <span class="admin-openid">{{ admin.openid }}</span>
                        <el-tag
                          :type="admin.status === 2 ? 'success' : 'warning'"
                          size="small"
                          class="admin-status"
                        >
                          {{ admin.status === 2 ? "正常" : "待确认" }}
                        </el-tag>
                      </div>
                      <div class="admin-actions">
                        <el-button
                          v-if="admin.status === 1"
                          type="primary"
                          size="small"
                          @click="confirmAdminWxAuth(admin)"
                        >
                          管理员确认
                        </el-button>
                        <el-button
                          type="danger"
                          size="small"
                          @click="deleteAdminWxAuthItem(admin)"
                        >
                          删除
                        </el-button>
                      </div>
                    </div>

                    <el-button
                      type="success"
                      size="small"
                      @click="addAdminWxAuth"
                      class="add-admin-btn"
                    >
                      <el-icon>
                        <Plus />
                      </el-icon>
                      新增
                    </el-button>
                  </div>
                </div>
                <span class="form-item-desc">
                  可绑定多个用户，绑定时需要超级管理员确认。</span
                >
              </el-form-item>
            </div>
          </div>
        </el-form>
      </div>
    </div>

    <el-dialog
      v-model="qrCodeDialogVisible"
      :title="qrCodeDialogTitle"
      destroy-on-close
      append-to-body
      width="400px"
      align-center
      @close="closeQrCodeDialog"
    >
      <div class="qr-code-container">
        <div class="qr-code-wrapper">
          <img
            v-if="qrCodeImage"
            :src="qrCodeImage"
            alt="微信绑定二维码"
            class="qr-code-image"
          />
          <div v-else class="qr-code-loading">
            <el-icon class="is-loading">
              <Loading />
            </el-icon>
            <p>正在生成二维码...</p>
          </div>
        </div>
        <div class="qr-code-tip">
          <el-icon>
            <WarningFilled />
          </el-icon>
          <span>{{ qrCodeTipText }}</span>
        </div>
      </div>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="qrCodeDialogVisible = false">完成</el-button>
        </div>
      </template>
    </el-dialog>
  </div>
</template>
<script setup lang="ts">
import {
  checkRootAdminWxAuthBind,
  createRootAdminWxAuthQrcode,
  queryAdminWxAuthLis,
  createAdminWxAuthQrcode,
  confirmAdminWxAuthBind,
  deleteAdminWxAuth,
} from "@/api/login";
import { getSettingConfig, saveSettingConfig } from "@/api/settings/config";
import { ElMessageBox } from "element-plus";
import {
  CircleCheckFilled,
  Loading,
  WarningFilled,
  User,
  Plus,
} from "@element-plus/icons-vue";

interface AdminWxAuth {
  id?: number;
  user_id?: number;
  tenant_id?: string;
  openid: string;
  role?: string;
  status: number;
}

const key = "login_method";
const loading = ref(false);
const isEmptyConfig = ref(false);
const formData = ref<any>(null);
const activeValue = ref(1);

const qrCodeDialogVisible = ref(false);
const qrCodeImage = ref<string>("");
const qrCodeDialogTitle = ref("微信绑定");
const qrCodeTipText = ref("请使用需要绑定者的微信扫码");

const isRootAdminWxBinded = ref(false);

const adminWxAuthList = ref<AdminWxAuth[]>([]);

const currentAdminAuth = ref<AdminWxAuth | null>(null);

let timeoutInstance: any = null;
const submitForm = async () => {
  clearTimeout(timeoutInstance);
  showLoading();
  try {
    await saveSettingConfig({ key: key, config: { ...formData.value } });
    showToastOk("保存成功，分布式云同步中，6秒后生效");
    timeoutInstance = setTimeout(() => {
      getConfigRequest();
    }, 5000);
  } catch (error: any) {
    console.log(error);
    showToastFail(error.err_msg);
  }
};

const handlerCheckRootAdminWxAuthBind = async () => {
  try {
    const { data: response } = await checkRootAdminWxAuthBind();
    isRootAdminWxBinded.value = response.result;
  } catch (error: any) {
    console.error("检查绑定状态失败:", error);
    showToastFail(error.err_msg);
  }
};

const bindWechatRootAdmin = async () => {
  showLoading();
  try {
    const { data: response } = await createRootAdminWxAuthQrcode();
    if (response.result) {
      let base64Data = response.result;
      if (!base64Data.startsWith("data:image/")) {
        base64Data = `data:image/png;base64,${base64Data}`;
      }
      qrCodeImage.value = base64Data;
      qrCodeDialogTitle.value = "微信绑定";
      qrCodeTipText.value = "请使用需要绑定者的微信扫码";
      qrCodeDialogVisible.value = true;
    }
    hideLoading();
  } catch (error: any) {
    showToastFail(error.err_msg);
  }
};

const addAdminWxAuth = async () => {
  showLoading();
  try {
    const { data: response } = await createAdminWxAuthQrcode();
    if (response.result) {
      let base64Data = response.result;
      if (!base64Data.startsWith("data:image/")) {
        base64Data = `data:image/png;base64,${base64Data}`;
      }
      qrCodeImage.value = base64Data;
      qrCodeDialogTitle.value = "新增管理员";
      qrCodeTipText.value = "请使用需要绑定者的微信扫码";
      qrCodeDialogVisible.value = true;
    }
    hideLoading();
  } catch (error: any) {
    showToastFail(error.err_msg);
  }
};

const confirmAdminWxAuth = async (admin: AdminWxAuth) => {
  currentAdminAuth.value = admin;

  showLoading();
  try {
    const { data: response } = await confirmAdminWxAuthBind(admin.id);
    if (response.result) {
      let base64Data = response.result;
      if (!base64Data.startsWith("data:image/")) {
        base64Data = `data:image/png;base64,${base64Data}`;
      }
      qrCodeImage.value = base64Data;
      qrCodeDialogTitle.value = "管理员确认";
      qrCodeTipText.value = "请使用超级管理员微信扫码确认";
      qrCodeDialogVisible.value = true;
    }
    hideLoading();
  } catch (error: any) {
    showToastFail(error.err_msg);
  }
};

const deleteAdminWxAuthItem = async (admin: AdminWxAuth) => {
  try {
    await ElMessageBox.confirm(
      `确认删除管理员 ${admin.openid} 的微信绑定吗？`,
      "删除确认",
      {
        confirmButtonText: "确认删除",
        cancelButtonText: "取消",
        type: "warning",
      },
    );

    showLoading("删除中...");
    try {
      await deleteAdminWxAuth(admin.id);
      showToastOk("删除成功");
      await queryAdminWxAuthLisRequest();
    } catch (error: any) {
      showToastFail(error.err_msg);
    } finally {
      hideLoading();
    }
  } catch (error) {
    console.log("用户取消删除操作");
  }
};

const closeQrCodeDialog = async () => {
  qrCodeDialogVisible.value = false;
  qrCodeImage.value = "";
  currentAdminAuth.value = null;

  await handlerCheckRootAdminWxAuthBind();
  await queryAdminWxAuthLisRequest();
};

const queryAdminWxAuthLisRequest = async () => {
  try {
    const { data: response } = await queryAdminWxAuthLis();
    const rows = response.result || [];
    console.log("管理员微信授权列表:", rows);
    adminWxAuthList.value = rows;
  } catch (error: any) {
    console.error("查询管理员微信授权列表失败:", error);
    showToastFail(error.err_msg);
  }
};

async function getConfigRequest() {
  loading.value = true;
  try {
    const { data: response } = await getSettingConfig(key);
    if (!response.result || Object.keys(response.result).length === 0) {
      formData.value = {};
      return;
    }
    formData.value = response.result;
  } catch (error: any) {
    showToastFail(error.err_msg);
  } finally {
    loading.value = false;
  }
}

onUnmounted(() => {
  clearTimeout(timeoutInstance);
});

onMounted(() => {
  getConfigRequest();
  handlerCheckRootAdminWxAuthBind();
  queryAdminWxAuthLisRequest();
});
</script>
<style lang="scss" scoped>
.form {
  display: flex;
  flex-direction: column;

  .item {
    .content-item {
      width: 100%;
      display: flex;
      align-items: center;
    }

    .unit {
      font-size: 13px;
      margin: 0 10px;
    }
  }
  .item:nth-child(1) {
    margin-top: 0;
  }
}

.form-item-desc {
  display: flex;
  font-size: 12px;
  color: #a8a8a8;
  line-height: 1.5;
  margin-top: 5px;
}

.bind-status {
  display: flex;
  align-items: center;
  gap: 6px;

  .bind-text {
    color: #67c23a;
    font-size: 14px;
    font-weight: 500;
  }
}

.admin-wx-list {
  width: 100%;
}

.admin-list {
  width: 100%;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.admin-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px 16px;
  border: 1px solid #e4e7ed;
  border-radius: 6px;
  background-color: #f9f9f9;
  transition: all 0.3s ease;

  &:hover {
    border-color: var(--el-color-primary);
    background-color: var(--el-color-primary-light-9);
  }
}

.admin-info {
  display: flex;
  align-items: center;
  gap: 8px;
  flex: 1;
}

.admin-icon {
  font-size: 18px;
}

.admin-openid {
  font-size: 14px;
  color: #303133;
  font-family: monospace;
  word-break: break-all;
  flex: 1;
}

.admin-status {
  margin-left: 8px;
}

.admin-actions {
  display: flex;
  gap: 8px;
  margin-left: 20px;
}

.add-admin-btn {
  margin-top: 10px;
  align-self: flex-start;
}

.qr-code-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 20px 0;
}

.qr-code-wrapper {
  width: 220px;
  height: 220px;
  display: flex;
  justify-content: center;
  align-items: center;
  border: 1px dashed #dcdfe6;
  border-radius: 8px;
  margin-bottom: 20px;
  background-color: #f5f7fa;
}

.qr-code-image {
  width: 200px;
  height: 200px;
  object-fit: contain;
}

.qr-code-loading {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  color: #909399;

  .el-icon {
    font-size: 32px;
    margin-bottom: 10px;
  }

  p {
    margin: 0;
    font-size: 14px;
  }
}

.qr-code-tip {
  display: flex;
  align-items: center;
  color: #e6a23c;
  font-size: 14px;

  .el-icon {
    margin-right: 6px;
    font-size: 16px;
  }
}

.dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
</style>
