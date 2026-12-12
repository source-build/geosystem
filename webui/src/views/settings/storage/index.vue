<template>
  <div class="full-layout" style="overflow-y: auto">
    <div class="card m-15">
      <div class="container-head">
        <div class="container-head-column">
          <h5 class="container-label">对象存储配置</h5>
        </div>
        <el-button type="primary" @click="submitForm">保存</el-button>
      </div>

      <span class="form-item-desc mb-20" style="margin-top: 0">
        保存配置5秒后生效，5秒后系统自动刷新页面，由于系统需要将配置同步到所有服务节点中，所以建议不要高峰期间频繁更改配置，避免影响业务。</span
      >

      <div class="form" v-loading="loading" v-if="formData">
        <el-form
          style="max-width: 60%"
          label-position="right"
          label-width="auto"
        >
          <div class="flex" style="flex-direction: column; row-gap: 10px">
            <div>
              <div class="item">
                <el-form-item label="当前使用">
                  <el-select v-model="formData.use" placeholder="请选择">
                    <el-option label="腾讯云 COS" value="cos" disabled />
                    <el-option label="阿里云 OSS" value="oss" disabled />
                    <el-option label="兼容S3协议" value="s3" />
                  </el-select>
                </el-form-item>
              </div>
            </div>
            <div v-if="formData.use == 's3'">
              <div class="item">
                <el-form-item label="AccessKey ID">
                  <div class="content-item">
                    <el-input
                      v-model="formData.s3.access_key_id"
                      placeholder="请输入"
                      maxlength="255"
                      show-word-limit
                    />
                  </div>
                  <span class="form-item-desc">AccessKey ID</span>
                </el-form-item>
                <el-form-item label="AccessKey Secret">
                  <div class="content-item">
                    <el-input
                      v-model="formData.s3.access_key_secret"
                      placeholder="请输入"
                      maxlength="255"
                      show-word-limit
                    />
                  </div>
                  <span class="form-item-desc">AccessKey Secret</span>
                </el-form-item>
                <el-form-item label="Endpoint">
                  <div class="content-item">
                    <el-input
                      v-model="formData.s3.endpoint"
                      placeholder="请输入"
                      maxlength="255"
                      show-word-limit
                    />
                  </div>
                  <span class="form-item-desc"
                    >可以通过 Endpoint 参数，自定义服务请求的访问域名</span
                  >
                </el-form-item>
                <el-form-item label="Region">
                  <div class="content-item">
                    <el-input
                      v-model="formData.s3.region"
                      placeholder="请输入"
                      maxlength="255"
                      show-word-limit
                    />
                  </div>
                  <span class="form-item-desc">请确保Region(地域)正确</span>
                </el-form-item>
                <el-form-item label="Bucket">
                  <div class="content-item">
                    <el-input
                      v-model="formData.s3.bucket"
                      placeholder="请输入"
                      maxlength="255"
                      show-word-limit
                    />
                  </div>
                  <span class="form-item-desc">请确保Bucket(桶名称)正确</span>
                </el-form-item>
                <el-form-item label="Url">
                  <div class="content-item">
                    <el-input
                      v-model="formData.s3.url"
                      placeholder="请输入"
                      maxlength="255"
                      show-word-limit
                    />
                  </div>
                  <span class="form-item-desc">对象存储URL</span>
                </el-form-item>
              </div>
            </div>
            <div v-if="formData.use == 1">
              <div class="item">
                <el-form-item label="Secret Id">
                  <div class="content-item">
                    <el-input
                      v-model="formData.cos.secret_id"
                      placeholder="请输入"
                      maxlength="255"
                      show-word-limit
                    />
                  </div>
                  <span class="form-item-desc">请确保secretId正确</span>
                </el-form-item>
                <el-form-item label="Secret Key">
                  <div class="content-item">
                    <el-input
                      v-model="formData.cos.secret_key"
                      placeholder="请输入"
                      maxlength="255"
                      show-word-limit
                    />
                  </div>
                  <span class="form-item-desc">请确保secretKey正确</span>
                </el-form-item>
                <el-form-item label="Appid">
                  <div class="content-item">
                    <el-input
                      v-model="formData.cos.appid"
                      placeholder="请输入"
                      maxlength="32"
                      show-word-limit
                    />
                  </div>
                  <span class="form-item-desc">请确保appid正确</span>
                </el-form-item>
                <el-form-item label="Bucket">
                  <div class="content-item">
                    <el-input
                      v-model="formData.cos.bucket"
                      placeholder="请输入"
                      maxlength="255"
                      show-word-limit
                    />
                  </div>
                  <span class="form-item-desc">请确保bucket(桶名称)正确</span>
                </el-form-item>
                <el-form-item label="Region">
                  <div class="content-item">
                    <el-input
                      v-model="formData.cos.region"
                      placeholder="请输入"
                      maxlength="255"
                      show-word-limit
                    />
                  </div>
                  <span class="form-item-desc">请确保region(地域)正确</span>
                </el-form-item>
                <el-form-item label="Url">
                  <div class="content-item">
                    <el-input
                      v-model="formData.cos.url"
                      placeholder="请输入"
                      maxlength="255"
                      show-word-limit
                    />
                  </div>
                  <span class="form-item-desc">对象存储URL</span>
                </el-form-item>
              </div>
            </div>
            <div v-if="formData.use == 2">
              <div class="item">
                <el-form-item label="AccessKey ID">
                  <div class="content-item">
                    <el-input
                      v-model="formData.oss.access_key_id"
                      placeholder="请输入"
                      maxlength="255"
                      show-word-limit
                    />
                  </div>
                  <span class="form-item-desc">AccessKey ID</span>
                </el-form-item>
                <el-form-item label="AccessKey Secret">
                  <div class="content-item">
                    <el-input
                      v-model="formData.oss.access_key_secret"
                      placeholder="请输入"
                      maxlength="255"
                      show-word-limit
                    />
                  </div>
                  <span class="form-item-desc">AccessKey Secret</span>
                </el-form-item>
                <el-form-item label="Region">
                  <div class="content-item">
                    <el-input
                      v-model="formData.oss.region"
                      placeholder="请输入"
                      maxlength="255"
                      show-word-limit
                    />
                  </div>
                  <span class="form-item-desc">请确保Region(地域)正确</span>
                </el-form-item>
                <el-form-item label="Endpoint">
                  <div class="content-item">
                    <el-input
                      v-model="formData.oss.endpoint"
                      placeholder="请输入"
                      maxlength="255"
                      show-word-limit
                    />
                  </div>
                  <span class="form-item-desc"
                    >可以通过 Endpoint 参数，自定义服务请求的访问域名</span
                  >
                </el-form-item>
                <el-form-item label="STS Endpoint">
                  <div class="content-item">
                    <el-input
                      v-model="formData.oss.sts_endpoint"
                      placeholder="请输入"
                      maxlength="255"
                      show-word-limit
                    />
                  </div>
                  <span class="form-item-desc"
                    >STS
                    服务地址，根据服务器所处地域，选择对应或相近的STS服务接入点地址进行填写，请参考
                    https://api.aliyun.com/product/Sts</span
                  >
                </el-form-item>
                <el-form-item label="ARN">
                  <div class="content-item">
                    <el-input
                      v-model="formData.oss.arn"
                      placeholder="请输入"
                      maxlength="255"
                      show-word-limit
                    />
                  </div>
                  <span class="form-item-desc"
                    >RAM角色的RamRoleArn，通常在：RAM 访问控制 -> 角色 -> xxx
                    中获取</span
                  >
                </el-form-item>

                <el-form-item label="Bucket">
                  <div class="content-item">
                    <el-input
                      v-model="formData.oss.bucket"
                      placeholder="请输入"
                      maxlength="255"
                      show-word-limit
                    />
                  </div>
                  <span class="form-item-desc">请确保Bucket(桶名称)正确</span>
                </el-form-item>
                <el-form-item label="Url">
                  <div class="content-item">
                    <el-input
                      v-model="formData.oss.url"
                      placeholder="请输入"
                      maxlength="255"
                      show-word-limit
                    />
                  </div>
                  <span class="form-item-desc">对象存储URL</span>
                </el-form-item>
              </div>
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
const formData = ref<any>(null);
let timeoutInstance: any = null;

const submitForm = async () => {
  clearTimeout(timeoutInstance);
  showLoading();
  try {
    await saveSettingConfig({ key: "storage", config: { ...formData.value } });
    showToastOk("保存成功，分布式云同步中，6秒后生效");
    timeoutInstance = setTimeout(() => {
      getConfigRequest();
    }, 5000);
  } catch (error: any) {
    console.log(error);
    showToastFail(error.err_msg);
  }
};
const getConfigRequest = async () => {
  loading.value = true;
  try {
    const { data: response } = await getSettingConfig("storage");
    if (!response.result || Object.keys(response.result).length === 0) {
      formData.value = { oss: {}, cos: {}, s3: {}, use: "s3" };
      return;
    }
    console.log(response.result);
    formData.value = response.result;
  } catch (error: any) {
    showToastFail(error.err_msg);
  } finally {
    loading.value = false;
  }
};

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
  margin-top: 8px;
}
</style>
