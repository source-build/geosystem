<template>
  <div class="full-layout" style="overflow-y: auto" v-loading="loading">
    <div class="card m-15">
      <div class="container-head">
        <div class="container-head-column">
          <h5 class="container-label">提示词配置</h5>
        </div>
        <div class="header-actions">
          <el-button
            :loading="syncing"
            :disabled="loading || syncing || saving"
            @click="syncPrompts"
            >同步主站配置</el-button
          >
          <el-button
            type="primary"
            :loading="saving"
            :disabled="syncing || loading"
            @click="submitForm"
            >保存</el-button
          >
        </div>
      </div>
      <div class="prompt-config">
        <el-tabs
          v-model="activeTab"
          class="prompt-tabs"
          @tab-change="onTabChange"
        >
          <el-tab-pane
            v-for="item in promptTabs"
            :key="item.key"
            :label="item.label"
            :name="item.key"
          />
        </el-tabs>

        <div class="prompt-editor" v-if="activeTab">
          <el-input
            v-model="formData[activeTab]"
            type="textarea"
            :placeholder="currentPlaceholder"
          />
        </div>

        <div class="to-cache-row">
          <el-switch v-model="toCache" disabled />
          <span class="to-cache-label">同步写入缓存（强制开启）</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts" name="promptConfig">
import { ElMessageBox } from "element-plus";
import {
  getRemoteConfig,
  saveRemoteConfig,
  syncMainStationPrompts,
} from "@/api/settings/remoteConfig";

const loading = ref(false);
const saving = ref(false);
const syncing = ref(false);
const activeTab = ref("");
const toCache = ref(true);
let timeoutInstance: any = null;
const configName = "prompts";

const promptTabs = [
  { key: "ai_diagnosis_brand_prompt", label: "AI诊断品牌名称扩写提示词" },
  { key: "analyze_diagnostic_results_prompt", label: "AI分析诊断结果提示词" },
  {
    key: "diagnosis_reference_enrichment_prompt",
    label: "AI诊断引用来源关联整理提示词",
  },
  { key: "cross_platform_deep_analysis_prompt", label: "跨平台深度分析提示词" },
  { key: "special_diagnosis_platform_prompt", label: "专项诊断 · 逐平台分析" },
  {
    key: "special_diagnosis_platform_batch_prompt",
    label: "专项诊断 · 平台批量分析",
  },
  { key: "special_diagnosis_summary_prompt", label: "专项诊断 · 跨平台研判" },
  {
    key: "diagnosis_direct_question_analysis_prompt",
    label: "品牌直问分析提示词",
  },
  { key: "ai_diagnose_optimize_report_prompt", label: "AI诊断优化报告提示词" },
  { key: "ai_creation_prompt", label: "文章创作提示词" },
  { key: "default_article_creation_prompt", label: "默认文章创作用户提示词" },
];

const placeholderMap: Record<string, string> = {
  ai_diagnosis_brand_prompt: "请输入提示词...",
  special_diagnosis_platform_prompt:
    "变量 {keyword}、{brand_name}、{platform}，JSON 示例括号写成 {{ 和 }}",
  special_diagnosis_platform_batch_prompt:
    "变量 {platform}、{batch}，按关键词 ID 返回 results。JSON 示例括号写成 {{ 和 }}",
  special_diagnosis_summary_prompt:
    "变量 {keyword}、{brand_name}。后端提供证据目录，发现使用 evidence_ids，待核查问题使用 evidence_id。JSON 示例括号写成 {{ 和 }}",
};

const currentPlaceholder = computed(
  () => placeholderMap[activeTab.value] || "请输入提示词内容...",
);

const formData = ref<Record<string, string>>({});

function initFormData() {
  const data: Record<string, string> = {};
  promptTabs.forEach((item) => {
    data[item.key] = "";
  });
  return data;
}

const submitForm = async () => {
  if (syncing.value || saving.value || loading.value) return;
  saving.value = true;
  clearTimeout(timeoutInstance);
  showLoading();
  try {
    const { data } = await saveRemoteConfig({
      name: configName,
      config: { ...formData.value },
      to_cache: toCache.value,
    });
    if (data.code !== 0) throw data;
    showToastOk("保存成功");
    timeoutInstance = setTimeout(() => {
      getConfigRequest();
    }, 5000);
  } catch (error: any) {
    console.log(error);
    showToastFail(error.err_msg);
  } finally {
    saving.value = false;
  }
};

async function syncPrompts() {
  if (syncing.value || saving.value || loading.value) return;
  syncing.value = true;
  try {
    await ElMessageBox.confirm(
      "同步将使用主站的提示词配置覆盖当前配置，未保存的编辑内容也会丢失。确定继续吗？",
      "同步主站配置",
      {
        type: "warning",
        confirmButtonText: "确认同步",
        cancelButtonText: "取消",
      },
    );
  } catch {
    syncing.value = false;
    return;
  }
  clearTimeout(timeoutInstance);
  try {
    const { data: response } = await syncMainStationPrompts();
    if (response.code !== 0) throw response;
    if (await getConfigRequest()) showToastOk("主站提示词已同步");
  } catch (error: any) {
    showToastFail(error?.err_msg || "同步主站提示词失败");
  } finally {
    syncing.value = false;
  }
}

async function getConfigRequest() {
  loading.value = true;
  try {
    const { data: response } = await getRemoteConfig(configName);
    if (response.code !== 0) throw response;
    if (response.result && Object.keys(response.result).length > 0) {
      formData.value = { ...initFormData(), ...response.result };
    } else {
      formData.value = initFormData();
    }
    if (!activeTab.value && promptTabs.length > 0) {
      activeTab.value = promptTabs[0].key;
    }
    return true;
  } catch (error: any) {
    showToastFail(error?.err_msg || "读取提示词配置失败");
    return false;
  } finally {
    loading.value = false;
  }
}

function onTabChange() {}

onUnmounted(() => {
  clearTimeout(timeoutInstance);
});

formData.value = initFormData();
if (promptTabs.length > 0) {
  activeTab.value = promptTabs[0].key;
}
getConfigRequest();
</script>

<style lang="scss" scoped>
.header-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
.header-actions :deep(.el-button + .el-button) {
  margin-left: 0;
}
.prompt-config {
  display: flex;
  flex-direction: column;
  height: calc(100vh - 220px);
  min-height: 400px;
}

.prompt-tabs {
  :deep(.el-tabs__header) {
    margin-bottom: 0;
  }

  :deep(.el-tabs__nav-wrap) {
    &.is-scrollable .el-tabs__nav-next,
    &.is-scrollable .el-tabs__nav-prev {
      font-size: 16px;
    }
  }

  :deep(.el-tabs__nav) {
    white-space: nowrap;
  }
}

.prompt-editor {
  flex: 1;
  margin-top: 16px;
  min-height: 0;

  :deep(.el-textarea) {
    height: 100%;
  }

  :deep(.el-textarea__inner) {
    height: 100% !important;
    resize: none !important;
    overflow-y: auto !important;
    font-size: 14px;
    line-height: 1.8;
  }
}

.to-cache-row {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 16px;
  padding-top: 12px;
  border-top: 1px solid var(--el-border-color-lighter);

  .to-cache-label {
    font-size: 13px;
    color: #a8a8a8;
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
