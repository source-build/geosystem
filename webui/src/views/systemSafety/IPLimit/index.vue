<template>
  <div class="full-layout" style="overflow-y: auto">
    <div class="card m-15">
      <div class="container-head">
        <div class="container-head-column">
          <h5 class="container-label">IP管控</h5>
        </div>
        <el-button type="primary" @click="submitForm" v-if="!isEmptyConfig"
          >保存</el-button
        >
        <el-button type="warning" plain @click="">返回</el-button>
      </div>
      <span
        class="form-item-desc mb-20"
        style="margin-top: 0; color: red"
        v-if="isEmptyConfig"
        >找不到配置，请参考产品手册中的方法对系统进行初始化。</span
      >
      <span class="form-item-desc mb-20" style="margin-top: 0" v-else
        >保存配置5秒后生效，5秒后系统自动刷新页面。</span
      >
      <div class="form" v-loading="loading" v-if="formData">
        <el-form label-position="right" label-width="auto">
          <div class="flex" style="flex-direction: column; row-gap: 10px">
            <div class="item">
              <el-form-item label="单个IP可发送多少条验证码">
                <div class="content-item">
                  <el-input
                    v-model="formData['sms-verify-code-max-send-count']"
                    placeholder="请输入"
                    style="max-width: 250px"
                  />
                  <span class="unit">分钟</span>
                </div>
                <span class="form-item-desc"
                  >防止用户恶意发送验证码，虽然系统限制了每个手机号每分钟发送次数，但是用户可以使用不同手机号发送验证码。</span
                >
              </el-form-item>
            </div>
            <div class="item">
              <el-form-item label="IP黑名单列表">
                <div class="content-item">
                  <el-input
                    v-model="formData.blacklistStr"
                    type="textarea"
                    :autosize="{ minRows: 5, maxRows: 10 }"
                    autosize
                    placeholder="1行写1个IP"
                    resize="none"
                    style="max-width: 250px"
                  />
                </div>
                <span class="form-item-desc"
                  >每个IP一行，黑名单中的IP将无法访问系统。</span
                >
              </el-form-item>
            </div>
          </div>
        </el-form>
      </div>
    </div>
  </div>
</template>
<script setup lang="ts">
import { getSettingConfig, saveSettingConfig } from "@/api/settings/config";

const loading = ref(false);
const isEmptyConfig = ref(false);
const formData = ref<any>(null);

let timeoutInstance: any = null;
const submitForm = async () => {
  clearTimeout(timeoutInstance);
  showLoading();
  try {
    let form = { ...formData.value };
    if (!form.blacklistStr) {
      form.blacklists = [];
    } else {
      form.blacklists = [...new Set(form.blacklistStr.split("\n"))];
      for (let i = 0; i < form.blacklists.length; i++) {
        const ip = form.blacklists[i];
        if (!/^\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3}$/.test(ip)) {
          showToastFail(`IP ${ip} 不合法，IP格式为：192.168.1.1`);
          return;
        }
      }
    }
    delete form.blacklistStr;
    delete form.blackliststr;
    await saveSettingConfig({ key: "ip-limit", config: form });
    showToastOk("保存成功，分布式云同步中，6秒后生效");
    timeoutInstance = setTimeout(() => {
      getConfigRequest();
    }, 5000);
  } catch (error: any) {
    console.log(error);
    showToastFail(error.err_msg);
  }
};

async function getConfigRequest() {
  loading.value = true;
  try {
    const { data: response } = await getSettingConfig("ip-limit");
    if (!response.result || Object.keys(response.result).length === 0) {
      isEmptyConfig.value = true;
      return;
    }
    console.log(response);
    formData.value = response.result;

    if (response.result.blacklists) {
      formData.value.blacklistStr = response.result.blacklists.join("\n");
    }
  } catch (error: any) {
    showToastFail(error.err_msg);
  } finally {
    loading.value = false;
  }
}

onUnmounted(() => {
  clearTimeout(timeoutInstance);
});

getConfigRequest();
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
      white-space: nowrap;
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
</style>
