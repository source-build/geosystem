<template>
  <div class="full-layout update-notification-settings" v-loading="loading">
    <div class="card m-15 settings-card">
      <div class="container-head">
        <div class="container-head-column">
          <h5 class="container-label">主站配置</h5>
        </div>
        <div class="header-actions">
          <el-button
            :loading="testing"
            :disabled="saving || !loaded"
            @click="verifyConfig"
            >校验配置</el-button
          >
          <el-button
            type="primary"
            :loading="saving"
            :disabled="!loaded"
            @click="submitForm"
            >保存配置</el-button
          >
        </div>
      </div>

      <el-alert
        title="请粘贴公钥，不要填写私钥。保存约 5 秒后生效；校验使用当前填写的配置，无需先保存。"
        type="warning"
        :closable="false"
        show-icon
        class="notice"
      />

      <el-form
        ref="formRef"
        :model="formData"
        :rules="rules"
        label-width="160px"
        class="settings-form"
      >
        <el-form-item label="签名密钥 ID" prop="key_id">
          <el-input
            v-model.trim="formData.key_id"
            maxlength="64"
            placeholder="主站分配的 key_id"
          />
          <span class="form-item-desc">轮换密钥时，与下方公钥一起更新。</span>
        </el-form-item>
        <el-form-item label="公钥" prop="public_key_pem">
          <el-input
            v-model.trim="formData.public_key_pem"
            type="textarea"
            :rows="9"
            placeholder="-----BEGIN PUBLIC KEY-----"
            class="public-key-input"
          />
        </el-form-item>
        <el-form-item label="主站 API 基础地址" prop="main_api_endpoint">
          <el-input
            v-model.trim="formData.main_api_endpoint"
            placeholder="https://api.example.com/api"
          />
          <span class="form-item-desc"
            >必须是公网 HTTPS 基础地址；系统自动拼接
            <code>/system/openapi/update/read</code
            >，无需填写回报接口路径。</span
          >
        </el-form-item>
        <el-form-item label="外部通知接收路径" prop="receive_path">
          <el-input
            v-model.trim="formData.receive_path"
            placeholder="/api/system/openapi/update/receive"
          />
          <span class="form-item-desc"
            >填写主站实际请求的 URL path，包含网关剥除的前缀（如
            <code>/api</code>）；无前缀时填写
            <code>/system/openapi/update/receive</code>。</span
          >
        </el-form-item>
      </el-form>
    </div>
  </div>
</template>

<script setup lang="ts" name="mainStationSettings">
import type { FormInstance, FormRules } from "element-plus";
import { getSettingConfig, saveSettingConfig } from "@/api/settings/config";
import { verifyMainStationConfig } from "@/api/system/updateNotification";

const mainStationKey = "main_station";
const notificationKey = "update_notification";
const receivePath = "/system/openapi/update/receive";
const formRef = ref<FormInstance>();
const loading = ref(false);
const saving = ref(false);
const testing = ref(false);
const loaded = ref(false);
const storedMainStation = ref<Record<string, unknown>>({});
const storedNotification = ref<Record<string, unknown>>({});
const formData = reactive({
  key_id: "",
  public_key_pem: "",
  main_api_endpoint: "",
  receive_path: receivePath,
});

const rules: FormRules = {
  key_id: [
    { required: true, message: "请输入签名密钥 ID", trigger: "blur" },
    { max: 64, message: "签名密钥 ID 不能超过 64 个字符", trigger: "blur" },
  ],
  public_key_pem: [{ required: true, message: "请填写公钥", trigger: "blur" }],
  main_api_endpoint: [
    { required: true, message: "请输入主站 API 基础地址", trigger: "blur" },
    {
      pattern: /^https:\/\/[^/?#@\s]+(?:\/[A-Za-z0-9._~/-]+)?\/?$/,
      message: "请输入不带参数的 HTTPS API 基础地址",
      trigger: "blur",
    },
  ],
  receive_path: [
    { required: true, message: "请输入外部通知接收路径", trigger: "blur" },
    {
      validator: (_rule, value: string, callback) => {
        if (
          !value.startsWith("/") ||
          !value.endsWith(receivePath) ||
          value.includes("//") ||
          /[%?#]/.test(value)
        )
          callback(
            new Error("路径必须以通知接收路径结尾，且不能包含参数或转义字符"),
          );
        else callback();
      },
      trigger: "blur",
    },
  ],
};

async function loadConfig() {
  loading.value = true;
  loaded.value = false;
  try {
    const [mainResponse, notificationResponse] = await Promise.all([
      getSettingConfig(mainStationKey),
      getSettingConfig(notificationKey),
    ]);
    if (mainResponse.data.code !== 0) throw mainResponse.data;
    if (notificationResponse.data.code !== 0) throw notificationResponse.data;
    const main = (mainResponse.data.result || {}) as Record<string, unknown>;
    const notification = (notificationResponse.data.result || {}) as Record<
      string,
      unknown
    >;
    storedMainStation.value = { ...main };
    storedNotification.value = { ...notification };
    formData.key_id = String(main.key_id || "");
    formData.main_api_endpoint = String(main.main_api_endpoint || "");
    formData.receive_path = String(notification.receive_path || receivePath);
    formData.public_key_pem = main.public_key_base64
      ? atob(String(main.public_key_base64))
      : "";
    loaded.value = true;
  } catch (error: any) {
    showToastFail(error?.err_msg || "读取主站配置失败，请刷新页面重试");
  } finally {
    loading.value = false;
  }
}

async function submitForm() {
  if (
    !loaded.value ||
    saving.value ||
    !(await formRef.value?.validate().catch(() => false))
  )
    return;
  const publicKey = formData.public_key_pem.trim();
  if (
    !/^-----BEGIN PUBLIC KEY-----\s+[A-Za-z0-9+/=\s]+-----END PUBLIC KEY-----$/.test(
      publicKey,
    ) ||
    publicKey.length > 8192
  ) {
    showToastFail("请填写不超过 8192 字节的 PUBLIC KEY 格式公钥 PEM");
    return;
  }
  saving.value = true;
  try {
    const main: Record<string, unknown> = {
      ...storedMainStation.value,
      key_id: formData.key_id.trim(),
      main_api_endpoint: formData.main_api_endpoint.trim(),
      public_key_base64: btoa(publicKey),
    };
    delete main.customer_id;
    delete main.public_key_file;
    delete main.receive_path;
    const notification: Record<string, unknown> = {
      ...storedNotification.value,
      receive_path: formData.receive_path.trim(),
    };
    delete notification.key_id;
    delete notification.public_key_base64;
    delete notification.public_key_file;
    delete notification.main_api_endpoint;
    const { data: mainResult } = await saveSettingConfig({
      key: mainStationKey,
      config: main,
    });
    if (mainResult.code !== 0) throw mainResult;
    storedMainStation.value = main;
    try {
      const { data: notificationResult } = await saveSettingConfig({
        key: notificationKey,
        config: notification,
      });
      if (notificationResult.code !== 0) throw notificationResult;
      storedNotification.value = notification;
    } catch (error: any) {
      showToastFail(
        error?.err_msg || "主站配置已保存，但通知接收路径保存失败，请重试",
      );
      return;
    }
    showToastOk("保存成功，配置中心同步后生效");
  } catch (error: any) {
    showToastFail(error?.err_msg || "保存主站配置失败");
  } finally {
    saving.value = false;
  }
}

async function verifyConfig() {
  if (testing.value || !(await formRef.value?.validate().catch(() => false)))
    return;
  testing.value = true;
  try {
    const { data: response } = await verifyMainStationConfig({
      main_api_endpoint: formData.main_api_endpoint.trim(),
      key_id: formData.key_id.trim(),
      public_key_base64: btoa(formData.public_key_pem.trim()),
      receive_path: formData.receive_path.trim(),
    });
    if (response.code !== 0) throw response;
    showToastOk("主站登记的密钥 ID 与公钥校验通过（不代表通知投递测试通过）");
  } catch (error: any) {
    showToastFail(error?.err_msg || "通知配置校验失败，请检查填写内容");
  } finally {
    testing.value = false;
  }
}

onMounted(loadConfig);
</script>

<style lang="scss" scoped>
.update-notification-settings {
  overflow-y: auto;
}
.settings-card {
  padding-bottom: 28px;
}
.notice {
  margin: 16px 0 24px;
}
.header-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
.header-actions :deep(.el-button + .el-button) {
  margin-left: 0;
}
.settings-form {
  max-width: 940px;
}
.settings-form :deep(.el-form-item__content) {
  display: block;
  min-width: 0;
}
.settings-form :deep(.el-input),
.settings-form :deep(.el-textarea) {
  max-width: 680px;
}
.public-key-input :deep(textarea) {
  font-family: ui-monospace, SFMono-Regular, Consolas, monospace;
}
.form-item-desc {
  display: block;
  margin-top: 5px;
  color: var(--el-text-color-secondary);
  font-size: 12px;
  line-height: 1.6;
}
.form-item-desc code {
  font-family: ui-monospace, SFMono-Regular, Consolas, monospace;
}
@media (max-width: 700px) {
  .settings-form :deep(.el-form-item__label) {
    width: 100% !important;
    justify-content: flex-start;
  }
}
</style>
