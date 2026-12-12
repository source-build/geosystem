<template>
  <div class="full-layout" style="overflow-y: auto">
    <div class="card m-15">
      <div class="container-head">
        <div class="container-head-column">
          <h5 class="container-label">客服信息配置</h5>
        </div>
        <el-button type="primary" @click="submitForm" v-if="!isEmptyConfig"
          >保存</el-button
        >
      </div>

      <span class="form-item-desc mb-20" style="margin-top: 0"
        >如果不配置客服信息，客户端不会显示客服入口。</span
      >
      <div class="form" v-loading="loading">
        <el-form label-position="right" label-width="auto">
          <div class="flex" style="flex-direction: column; row-gap: 10px">
            <div class="item">
              <el-form-item label="在线客服链接">
                <div class="content-item">
                  <el-input
                    v-model="formData.link"
                    placeholder="请输入"
                    style="max-width: 500px"
                  />
                </div>
                <span class="form-item-desc"
                  >微信客服链接获取方式请参考：https://zhuanlan.zhihu.com/p/440074459，或联系技术人员协助处理。</span
                >
              </el-form-item>
            </div>
            <div class="item">
              <el-form-item label="微信号">
                <div class="content-item">
                  <el-input
                    v-model="formData.wechat_code"
                    placeholder="请输入客服微信号"
                    style="max-width: 500px"
                  />
                </div>
              </el-form-item>
            </div>
            <div class="item">
              <el-form-item label="微信二维码">
                <div class="content-item">
                  <el-button
                    type="primary"
                    link
                    @click="selectDocumentCenterShow = true"
                  >
                    {{ formData.wechat_qrcode ? "重新选择" : "选择图片" }}
                  </el-button>
                  <el-button
                    v-if="formData.wechat_qrcode"
                    type="danger"
                    link
                    @click="formData.wechat_qrcode = ''"
                  >
                    删除图片
                  </el-button>
                  <f-image
                    class="h-140 ml-10"
                    :src="formData.wechat_qrcode"
                    v-if="formData.wechat_qrcode"
                  />
                </div>
              </el-form-item>
            </div>
            <div class="item">
              <el-form-item label="客服电话列表">
                <div
                  class="content-item flex flex-col gap-y-10"
                  style="align-items: flex-start; row-gap: 10px"
                >
                  <div
                    class="flex items-center"
                    v-for="(item, index) in formData.tels"
                  >
                    <el-input
                      v-model="item.label"
                      placeholder="名称(如:咨询客服)"
                      style="max-width: 150px"
                      class="mr-10"
                    />
                    -
                    <el-input
                      class="ml-10"
                      v-model="item.tel"
                      placeholder="联系电话"
                      style="max-width: 180px"
                    />
                    <el-icon
                      v-if="index == formData.tels.length - 1"
                      class="ml-10 click-active"
                      size="20"
                      @click="formData.tels.push({ label: '', tel: '' })"
                    >
                      <CirclePlusFilled />
                    </el-icon>
                  </div>
                </div>
                <span class="form-item-desc"
                  >不建议超过2个，否则会影响客户端展示效果。</span
                >
              </el-form-item>
            </div>
          </div>
        </el-form>
      </div>
    </div>

    <select-document-center
      v-model:show="selectDocumentCenterShow"
      @select="onSelect"
    />
  </div>
</template>
<script setup lang="ts">
import {
  getCustomerServiceInfo,
  saveCustomerServiceInfo,
} from "@/api/settings/customerService";

const loading = ref(false);
const isEmptyConfig = ref(false);
const selectDocumentCenterShow = ref<boolean>(false);
const formData = ref<any>({
  link: "",
  wechat_code: "",
  wechat_qrcode: "",
  tels: [{ label: "", tel: "" }],
});

const submitForm = async () => {
  showLoading();
  try {
    let form = { ...formData.value };
    let tels = [];
    for (let i = 0; i < form.tels.length; i++) {
      const item = form.tels[i];
      if (!item.label || !item.tel) {
        continue;
      }
      item.tel = item.tel.replace(/\s+/g, "");
      tels.push(item);
    }
    form.tels = tels;
    await saveCustomerServiceInfo({ data: JSON.stringify(form) });
    showToastOk("保存成功");
  } catch (error: any) {
    showToastFail(error.err_msg);
  }
};
const onSelect = (vs: any) => {
  const v = vs[0];
  formData.value.wechat_qrcode = v.Key;
  selectDocumentCenterShow.value = false;
};

async function getConfigRequest() {
  loading.value = true;
  try {
    const { data: response } = await getCustomerServiceInfo();
    if (!response.result || Object.keys(response.result).length === 0) {
      return;
    }

    const form = JSON.parse(response.result);
    if (!form.tels || form.tels.length == 0) {
      form.tels = [{ label: "", tel: "" }];
    }
    formData.value = form;
  } catch (error: any) {
    showToastFail(error.err_msg);
  } finally {
    loading.value = false;
  }
}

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
