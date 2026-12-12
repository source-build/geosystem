<template>
  <div class="full-layout" style="overflow-y: auto">
    <div class="card m-15">
      <div class="container-head">
        <div class="container-head-column">
          <h5 class="container-label">商品条码查询接口配置</h5>
        </div>
        <el-button type="primary" @click="submitForm">保存</el-button>
      </div>
      <span class="form-item-desc mb-20" style="margin-top: 0"
        >保存配置5秒后生效，5秒后系统自动刷新页面，由于系统需要将配置同步到所有服务节点中，所以建议不要高峰期间频繁更改配置，避免影响业务。</span
      >
      <div class="form" v-loading="loading">
        <el-form
          style="max-width: 70%"
          label-position="right"
          label-width="auto"
        >
          <div class="flex" style="flex-direction: column; row-gap: 10px">
            <div class="item">
              <el-form-item label="接口平台">
                <div class="content-item">
                  <span>阿里云市场-杭州安那其科技有限公司</span>
                </div>
                <span class="form-item-desc"
                  >商品地址：https://market.aliyun.com/detail/cmapi00049717?spm=5176.29867242_210807074.0.0.44e83e7el2zYrY#sku=yuncode43717000010</span
                >
              </el-form-item>
            </div>
            <div class="item">
              <el-form-item label="接口地址">
                <div class="content-item">
                  <el-input v-model="formData.apiurl" placeholder="请输入" />
                </div>
                <span class="form-item-desc"
                  >接口地址，非专业人员禁止修改，修改可能导致无法正常请求</span
                >
              </el-form-item>
              <el-form-item label="AppCode">
                <div class="content-item">
                  <el-input v-model="formData.appcode" placeholder="请输入" />
                </div>
                <span class="form-item-desc"
                  >阿里云控制台“云市场>我的服务”中商品的AppCoe</span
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
const formData = ref<any>({});

let timeoutInstance: any = null;
const submitForm = async () => {
  clearTimeout(timeoutInstance);
  showLoading();
  try {
    await saveSettingConfig({
      key: "goods_barcode_query",
      config: { ...formData.value },
    });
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
    const { data: response } = await getSettingConfig("goods_barcode_query");
    if (!response.result || Object.keys(response.result).length === 0) {
      isEmptyConfig.value = true;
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
