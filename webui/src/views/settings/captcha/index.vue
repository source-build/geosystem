<template>
  <div class="full-layout" style="overflow-y: auto" v-loading="loading">
    <div class="card m-15">
      <div class="container-head">
        <div class="container-head-column">
          <h5 class="container-label">验证码配置</h5>
        </div>
        <el-button type="primary" @click="submitForm">保存</el-button>
      </div>

      <span class="form-item-desc mb-20" style="margin-top: 0">
        保存配置5秒后生效，5秒后系统自动刷新页面，由于系统需要将配置同步到所有服务节点中，所以建议不要高峰期间频繁更改配置，避免影响业务。</span
      >

      <div class="form" v-if="formData">
        <el-tabs v-model="activeValue" class="demo-tabs">
          <el-tab-pane label="登录验证码" name="login">
            <el-form
              class="config-form"
              label-position="right"
              label-width="auto"
            >
              <el-row :gutter="24" class="form-section">
                <el-col :span="24">
                  <div class="item intro-item">
                    <el-form-item>
                      <div class="content-item">
                        <span class="font-bold">滑动验证码配置</span>
                      </div>
                      <span class="form-item-desc"
                        >登录验证码当前使用滑块验证码进行验证。</span
                      >
                    </el-form-item>
                  </div>
                </el-col>

                <el-col :xs="24" :md="12">
                  <div class="item">
                    <el-form-item label="启用登录验证码">
                      <div class="content-item">
                        <el-switch
                          v-model="formData.login.enabled"
                          inline-prompt
                          style="
                            --el-switch-on-color: var(--el-color-success);
                            --el-switch-off-color: #ff4949;
                          "
                          active-text="开启"
                          inactive-text="关闭"
                        />
                      </div>
                      <span class="form-item-desc"
                        >开启后，登录时需要完成滑块验证码验证。</span
                      >
                    </el-form-item>
                  </div>
                </el-col>

                <el-col :span="24">
                  <div class="item">
                    <el-form-item label="背景图片接口 URL">
                      <div class="content-item">
                        <el-input
                          v-model.trim="formData.login.background_image_url"
                          type="url"
                          clearable
                          placeholder="例如：https://uapis.cn/api/v1/random/image"
                        />
                      </div>
                      <span class="form-item-desc"
                        >填写直接返回图片的 HTTP/HTTPS 接口，自动追加
                        t=时间戳；留空使用 Picsum，获取失败时使用 Bing
                        兜底。</span
                      >
                    </el-form-item>
                  </div>
                </el-col>

                <el-col :xs="24" :md="12">
                  <div class="item">
                    <el-form-item label="挑战有效期">
                      <div class="content-item challenge-control">
                        <el-input-number
                          v-model="formData.login.challenge_expire_seconds"
                          :min="1"
                          controls-position="right"
                        />
                        <div class="duration-presets">
                          <span class="preset-label">快捷选择：</span>
                          <el-button
                            v-for="preset in challengeDurationPresets"
                            :key="preset.value"
                            text
                            size="small"
                            :type="
                              formData.login.challenge_expire_seconds ===
                              preset.value
                                ? 'primary'
                                : 'default'
                            "
                            @click="setChallengeDuration(preset.value)"
                          >
                            {{ preset.label }}
                          </el-button>
                        </div>
                      </div>
                      <span class="form-item-desc">挑战有效期，单位秒。</span>
                    </el-form-item>
                  </div>
                </el-col>
                <el-col :xs="24" :md="12">
                  <div class="item">
                    <el-form-item label="Token有效期">
                      <div class="content-item">
                        <el-input-number
                          v-model="formData.login.token_expire_seconds"
                          :min="1"
                          controls-position="right"
                        />
                      </div>
                      <span class="form-item-desc"
                        >验证成功后 captcha_token 的有效期，单位秒。</span
                      >
                    </el-form-item>
                  </div>
                </el-col>
                <el-col :xs="24" :md="12">
                  <div class="item">
                    <el-form-item label="最大验证失败次数">
                      <div class="content-item">
                        <el-input-number
                          v-model="formData.login.max_verify_attempts"
                          :min="1"
                          controls-position="right"
                        />
                      </div>
                      <span class="form-item-desc"
                        >单个 challenge 最大验证失败次数。</span
                      >
                    </el-form-item>
                  </div>
                </el-col>
                <el-col :xs="24" :md="12">
                  <div class="item">
                    <el-form-item label="初始化最大次数">
                      <div class="content-item">
                        <el-input-number
                          v-model="formData.login.init_max_count"
                          :min="1"
                          controls-position="right"
                        />
                      </div>
                      <span class="form-item-desc"
                        >同 IP、同用途在窗口期内最多初始化次数。</span
                      >
                    </el-form-item>
                  </div>
                </el-col>
                <el-col :xs="24" :md="12">
                  <div class="item">
                    <el-form-item label="初始化统计窗口">
                      <div class="content-item">
                        <el-input-number
                          v-model="formData.login.init_window_seconds"
                          :min="1"
                          controls-position="right"
                        />
                      </div>
                      <span class="form-item-desc"
                        >初始化次数统计窗口，单位秒。</span
                      >
                    </el-form-item>
                  </div>
                </el-col>
                <el-col :xs="24" :md="12">
                  <div class="item">
                    <el-form-item label="初始化最小间隔">
                      <div class="content-item">
                        <el-input-number
                          v-model="formData.login.init_interval_seconds"
                          :min="0"
                          controls-position="right"
                        />
                      </div>
                      <span class="form-item-desc"
                        >同 IP、同用途两次初始化的最小间隔，单位秒。</span
                      >
                    </el-form-item>
                  </div>
                </el-col>
                <el-col :xs="24" :md="12">
                  <div class="item">
                    <el-form-item label="允许拖动误差">
                      <div class="content-item">
                        <el-input-number
                          v-model="formData.login.offset_tolerance"
                          :min="0"
                          controls-position="right"
                        />
                      </div>
                      <span class="form-item-desc"
                        >允许的拖动误差，单位像素。</span
                      >
                    </el-form-item>
                  </div>
                </el-col>
              </el-row>
            </el-form>
          </el-tab-pane>
        </el-tabs>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts" name="captchaConfig">
import { getSettingConfig, saveSettingConfig } from "@/api/settings/config";

const configKey = "captcha";
const loading = ref(false);
const activeValue = ref("login");
const formData = ref(createDefaultConfig());
let timeoutInstance: ReturnType<typeof setTimeout> | null = null;

const challengeDurationPresets = [
  { label: "1分钟", value: 60 },
  { label: "5分钟", value: 300 },
  { label: "10分钟", value: 600 },
  { label: "30分钟", value: 1800 },
];

const setChallengeDuration = (seconds: number) => {
  formData.value.login.challenge_expire_seconds = seconds;
};

function createDefaultConfig() {
  return {
    login: {
      enabled: false,
      background_image_url: "",
      challenge_expire_seconds: 120,
      token_expire_seconds: 120,
      max_verify_attempts: 5,
      init_max_count: 30,
      init_window_seconds: 600,
      init_interval_seconds: 2,
      offset_tolerance: 2,
    },
  };
}

function normalizeConfig(config: any) {
  const defaults = createDefaultConfig();
  const result = config && typeof config === "object" ? config : {};

  return {
    ...defaults,
    ...result,
    login: {
      ...defaults.login,
      ...(result.login || {}),
    },
  };
}

const submitForm = async () => {
  const imageURL = formData.value.login.background_image_url.trim();
  if (imageURL) {
    try {
      const url = new URL(imageURL);
      if (!["http:", "https:"].includes(url.protocol) || !url.hostname) {
        throw new Error("invalid image URL");
      }
    } catch {
      showToastFail("背景图片接口请填写有效的 HTTP/HTTPS 地址");
      return;
    }
  }
  formData.value.login.background_image_url = imageURL;

  if (timeoutInstance) {
    clearTimeout(timeoutInstance);
  }

  showLoading();
  try {
    await saveSettingConfig({
      key: configKey,
      config: { ...formData.value },
    });
    showToastOk("保存成功，分布式云同步中，6秒后生效");
    timeoutInstance = setTimeout(() => {
      getConfigRequest();
    }, 5000);
  } catch (error: any) {
    console.log(error);
    showToastFail(error?.err_msg || "保存失败");
  }
};

async function getConfigRequest() {
  loading.value = true;
  try {
    const { data: response } = await getSettingConfig(configKey);
    formData.value = normalizeConfig(response.result);
  } catch (error: any) {
    showToastFail(error?.err_msg || "获取配置失败");
  } finally {
    loading.value = false;
  }
}

onUnmounted(() => {
  if (timeoutInstance) {
    clearTimeout(timeoutInstance);
  }
});

getConfigRequest();
</script>

<style lang="scss" scoped>
.form {
  display: flex;
  flex-direction: column;
  width: 100%;

  :deep(.el-tabs__content) {
    overflow: visible;
  }

  .config-form {
    width: 100%;
  }

  .form-section {
    width: 100%;
    row-gap: 10px;
  }

  .item {
    height: 100%;

    .content-item {
      width: 100%;
      display: flex;
      align-items: center;

      .el-input-number {
        width: 100%;
      }
    }

    .challenge-control {
      align-items: flex-start;
      flex-direction: column;
      gap: 6px;
    }

    .duration-presets {
      display: flex;
      align-items: center;
      flex-wrap: wrap;
      gap: 2px;

      .preset-label {
        color: var(--el-text-color-secondary);
        font-size: 12px;
        margin-right: 2px;
      }
    }

    .unit {
      font-size: 13px;
      margin: 0 10px;
    }
  }

  .intro-item {
    .el-form-item {
      margin-bottom: 0;
    }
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
