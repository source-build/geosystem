<template>
  <div class="full-layout" style="overflow-y: auto" v-loading="loading">
    <div class="card m-15">
      <div class="container-head">
        <div class="container-head-column">
          <h5 class="container-label">网关配置</h5>
        </div>
        <el-button type="primary" @click="submitForm">保存</el-button>
      </div>

      <span class="form-item-desc mb-20" style="margin-top: 0"
        >保存配置5秒后生效，5秒后系统自动刷新页面，由于系统需要将配置同步到所有服务节点中，所以建议不要高峰期间频繁更改配置，避免影响业务。</span
      >
      <div class="form" v-if="formData">
        <el-form
          style="max-width: 70%"
          label-position="right"
          label-width="auto"
        >
          <div class="flex" style="flex-direction: column; row-gap: 10px">
            <div class="item">
              <el-form-item label="外网网关地址">
                <div class="content-item">
                  <el-input v-model="formData.notify" placeholder="请输入" />
                </div>
                <span class="form-item-desc">外网出口域名，结尾不要带/</span>
              </el-form-item>
              <el-form-item label="内网网关地址">
                <div class="content-item">
                  <el-input v-model="formData.lanurl" placeholder="请输入" />
                </div>
                <span class="form-item-desc"
                  >局域网网关地址(可使用ip)，用于内部服务间通信，结尾不要带/</span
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
const formData = ref<any>({});
let timeoutInstance: any = null;

const submitForm = async () => {
  clearTimeout(timeoutInstance);
  showLoading();
  try {
    await saveSettingConfig({ key: "gateway", config: { ...formData.value } });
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
    const { data: response } = await getSettingConfig("gateway");
    if (!response.result || Object.keys(response.result).length === 0) {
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
