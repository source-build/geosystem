<template>
  <div class="full-layout seo-settings">
    <div class="card m-15" v-loading="loading">
      <div class="container-head settings-header">
        <h5 class="container-label">SEO 检测配置</h5>
        <el-button
          type="primary"
          :loading="saving"
          :disabled="loading || loadFailed"
          @click="saveConfig"
        >
          保存
        </el-button>
      </div>

      <div v-if="loadFailed" class="load-error" role="alert">
        配置加载失败。
        <el-button link type="primary" @click="loadConfig">重新加载</el-button>
      </div>

      <el-form
        v-else
        label-position="top"
        :disabled="loading || saving"
        @submit.prevent="saveConfig"
      >
        <section class="settings-section">
          <h6>搜索服务</h6>
          <el-form-item label="OpenSERP 服务地址" required :error="urlError">
            <el-input
              v-model.trim="serviceURL"
              placeholder="http://openserp:7000"
              @input="urlError = ''"
            />
            <div class="form-item-desc"
              >填写 GEO API 能访问的 HTTP(S) 地址。</div
            >
          </el-form-item>
        </section>

        <section
          v-for="section in sections"
          :key="section.title"
          class="settings-section"
        >
          <h6>{{ section.title }}</h6>
          <p v-if="section.description" class="form-item-desc">{{
            section.description
          }}</p>
          <div class="settings-grid">
            <el-form-item
              v-for="field in section.fields"
              :key="field.key"
              :label="field.label"
            >
              <el-input-number
                v-model="limits[field.key]"
                :min="1"
                :max="field.max"
                :precision="0"
                controls-position="right"
              />
              <span class="unit">{{ field.unit }}</span>
            </el-form-item>
          </div>
        </section>
      </el-form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref } from "vue";
import { getSettingConfig, saveSettingConfig } from "@/api/settings/config";

defineOptions({ name: "seoConfig" });

const configKey = "seo";
const sections = [
  {
    title: "超时与间隔",
    description: "",
    fields: [
      {
        key: "query_timeout_seconds",
        label: "搜索请求超时",
        initial: 60,
        max: 120,
        unit: "秒",
      },
      {
        key: "task_timeout_seconds",
        label: "检测任务超时",
        initial: 1800,
        max: 3600,
        unit: "秒",
      },
      {
        key: "query_interval_ms",
        label: "搜索请求间隔",
        initial: 1500,
        max: 30000,
        unit: "毫秒",
      },
    ],
  },
  {
    title: "待处理任务上限",
    description: "统计排队中和执行中的任务。",
    fields: [
      {
        key: "global_pending_limit",
        label: "全站",
        initial: 100,
        max: 1000,
        unit: "条",
      },
      {
        key: "tenant_pending_limit",
        label: "每个租户",
        initial: 10,
        max: 100,
        unit: "条",
      },
      {
        key: "user_pending_limit",
        label: "每个用户",
        initial: 2,
        max: 10,
        unit: "条",
      },
    ],
  },
  {
    title: "每小时创建上限",
    description: "统计最近一小时内创建的任务。",
    fields: [
      {
        key: "global_hourly_limit",
        label: "全站",
        initial: 300,
        max: 3000,
        unit: "条",
      },
      {
        key: "tenant_hourly_limit",
        label: "每个租户",
        initial: 50,
        max: 500,
        unit: "条",
      },
      {
        key: "user_hourly_limit",
        label: "每个用户",
        initial: 10,
        max: 100,
        unit: "条",
      },
    ],
  },
];

const fields = sections.flatMap((section) => section.fields);
const limits = reactive<Record<string, number | undefined>>({});
const serviceURL = ref("");
const urlError = ref("");
const loading = ref(false);
const saving = ref(false);
const loadFailed = ref(false);

async function loadConfig() {
  loading.value = true;
  loadFailed.value = false;
  try {
    const { data } = await getSettingConfig(configKey);
    if (data.code !== 0) throw data;

    const config = data.result ?? {};
    serviceURL.value =
      typeof config.openserp_url === "string" ? config.openserp_url : "";
    for (const field of fields) {
      const stored = Number(config[field.key]);
      limits[field.key] =
        Number.isInteger(stored) && stored > 0
          ? Math.min(stored, field.max)
          : field.initial;
    }
  } catch {
    loadFailed.value = true;
  } finally {
    loading.value = false;
  }
}

async function saveConfig() {
  if (loading.value || loadFailed.value || saving.value) return;

  try {
    const url = new URL(serviceURL.value);
    if (
      !/^https?:\/\/[^/?#]+/i.test(serviceURL.value) ||
      /[?#\s\\]/.test(serviceURL.value) ||
      url.username ||
      url.password
    )
      throw new Error();
  } catch {
    urlError.value =
      "请输入有效的 HTTP(S) 地址，地址中不能包含账号、查询参数或片段。";
    return;
  }

  for (const field of fields) {
    const value = limits[field.key];
    if (
      value === undefined ||
      !Number.isInteger(value) ||
      value < 1 ||
      value > field.max
    ) {
      showToastFail(`请检查参数，${field.label}的范围为 1–${field.max}`);
      return;
    }
  }

  saving.value = true;
  try {
    const { data } = await saveSettingConfig({
      key: configKey,
      config: { ...limits, openserp_url: serviceURL.value },
    });
    if (data.code !== 0) throw data;

    showToastOk("SEO 检测配置已保存，约 5 秒后生效");
  } catch {
    showToastFail("SEO 检测配置保存失败");
  } finally {
    saving.value = false;
  }
}

loadConfig();
</script>

<style scoped lang="scss">
.seo-settings {
  overflow-y: auto;
}

.settings-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.settings-section {
  padding: 18px 0;
  border-top: 1px solid var(--el-border-color-lighter);

  h6 {
    margin: 0 0 10px;
    font-size: 15px;
  }

  p {
    margin: 0 0 12px;
  }

  :deep(.el-form-item) {
    margin-bottom: 0;
  }

  :deep(.el-input) {
    max-width: 480px;
  }
}

.settings-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
  gap: 12px 24px;
  max-width: 760px;
}

.unit {
  margin-left: 8px;
  color: var(--el-text-color-secondary);
}

.load-error {
  padding: 16px 0;
}
</style>
