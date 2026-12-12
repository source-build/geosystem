<template>
  <div class="full-layout" style="overflow-y: auto" v-loading="loading">
    <div class="card m-15">
      <div class="container-head">
        <div class="container-head-column">
          <h5 class="container-label">AI 配置</h5>
        </div>
        <el-button type="primary" @click="submitForm">保存</el-button>
      </div>

      <span class="form-item-desc mb-20" style="margin-top: 0"
        >保存配置5秒后生效，5秒后系统自动刷新页面，由于系统需要将配置同步到所有服务节点中，所以建议不要高峰期间频繁更改配置，避免影响业务。</span
      >
      <div class="form">
        <el-tabs v-model="activeValue" class="demo-tabs">
          <el-tab-pane label="Master" :name="1" />
          <el-tab-pane label="Secondary" :name="2" />
          <el-tab-pane label="Pool" :name="3" />
          <el-tab-pane label="专项诊断模型池" :name="5" />
        </el-tabs>

        <el-form
          class="ai-form-block"
          style="width: 450px"
          label-position="right"
          label-width="auto"
          v-if="activeValue === 1"
        >
          <p class="ai-usage-hint"
            >主要用于常规 AI
            可见度诊断，包括问题生成、平台分析、报告汇总和优化报告。</p
          >
          <template v-for="field in aiFields" :key="field.key">
            <el-form-item
              :label="field.label"
              v-if="shouldShowField(formData.master, field)"
            >
              <el-select
                v-if="field.type === 'select'"
                v-model="formData.master[field.key]"
                placeholder="请选择"
                style="width: 100%"
              >
                <el-option
                  v-for="opt in providerOptions"
                  :key="opt.value"
                  :label="opt.label"
                  :value="opt.value"
                />
              </el-select>
              <el-input
                v-else
                v-model="formData.master[field.key]"
                :placeholder="field.placeholder"
              />
            </el-form-item>
          </template>
          <el-form-item>
            <el-button
              :loading="testingKey === 'master'"
              :disabled="testingKey !== ''"
              @click="handleTest(formData.master, 'master')"
              >测试</el-button
            >
            <el-button
              :disabled="testingKey !== ''"
              @click="copyForSpecialPool(formData.master)"
              >复制到专项池</el-button
            >
          </el-form-item>
        </el-form>

        <el-form
          class="ai-form-block"
          style="width: 450px"
          label-position="right"
          label-width="auto"
          v-if="activeValue === 2"
        >
          <p class="ai-usage-hint"
            >主要用于扩展诊断问题和批量润色文章标题。普通 Pool
            未配置时优先使用此模型。</p
          >
          <template v-for="field in aiFields" :key="field.key">
            <el-form-item
              :label="field.label"
              v-if="shouldShowField(formData.secondary, field)"
            >
              <el-select
                v-if="field.type === 'select'"
                v-model="formData.secondary[field.key]"
                placeholder="请选择"
                style="width: 100%"
              >
                <el-option
                  v-for="opt in providerOptions"
                  :key="opt.value"
                  :label="opt.label"
                  :value="opt.value"
                />
              </el-select>
              <el-input
                v-else
                v-model="formData.secondary[field.key]"
                :placeholder="field.placeholder"
              />
            </el-form-item>
          </template>
          <el-form-item>
            <el-button
              :loading="testingKey === 'secondary'"
              :disabled="testingKey !== ''"
              @click="handleTest(formData.secondary, 'secondary')"
              >测试</el-button
            >
            <el-button
              :disabled="testingKey !== ''"
              @click="copyForSpecialPool(formData.secondary)"
              >复制到专项池</el-button
            >
          </el-form-item>
        </el-form>

        <div
          v-if="activeValue === 3 || activeValue === 5"
          class="pool-container"
        >
          <div class="pool-toolbar">
            <span class="ai-usage-hint">{{
              activeValue === 5
                ? "专项诊断首次调用模型时读取配置，订单执行期间复用。"
                : "主要用于文章创作、AI 建站和网页局部优化。配置多个模型时会轮换使用。"
            }}</span>
            <div class="pool-toolbar-actions">
              <el-button
                v-if="activeValue === 5"
                size="small"
                :disabled="!copiedModelConfig || testingKey !== ''"
                @click="pasteToSpecialPool()"
                >粘贴并添加</el-button
              >
              <el-button
                type="primary"
                size="small"
                icon="Plus"
                @click="addPoolItem"
                >添加</el-button
              >
            </div>
          </div>
          <div
            v-for="(item, index) in activePool"
            :key="index"
            class="pool-card"
          >
            <div class="pool-card-head">
              <span class="pool-card-title">{{ poolItemName(index) }}</span>
              <div class="pool-card-actions">
                <el-button
                  text
                  type="primary"
                  size="small"
                  :loading="testingKey === `pool-${index}`"
                  :disabled="testingKey !== ''"
                  @click="handleTest(item, `pool-${index}`)"
                  >测试</el-button
                >
                <el-button
                  text
                  type="primary"
                  size="small"
                  icon="CopyDocument"
                  :disabled="testingKey !== ''"
                  @click="copyPoolItem(index)"
                  >复制</el-button
                >
                <el-button
                  v-if="activeValue === 3"
                  text
                  type="primary"
                  size="small"
                  :disabled="testingKey !== ''"
                  @click="copyForSpecialPool(item)"
                  >复制到专项池</el-button
                >
                <el-button
                  v-else
                  text
                  type="primary"
                  size="small"
                  :disabled="!copiedModelConfig || testingKey !== ''"
                  @click="pasteToSpecialPool(index)"
                  >粘贴配置</el-button
                >
                <el-button
                  text
                  type="danger"
                  size="small"
                  icon="Delete"
                  :disabled="testingKey !== ''"
                  @click="removePoolItem(index)"
                  >移除</el-button
                >
              </div>
            </div>
            <el-form
              label-position="right"
              label-width="auto"
              style="width: 100%"
            >
              <template v-for="field in aiFields" :key="field.key">
                <el-form-item
                  :label="field.label"
                  v-if="shouldShowField(item, field)"
                >
                  <el-select
                    v-if="field.type === 'select'"
                    v-model="item[field.key]"
                    placeholder="请选择"
                    style="width: 100%"
                  >
                    <el-option
                      v-for="opt in providerOptions"
                      :key="opt.value"
                      :label="opt.label"
                      :value="opt.value"
                    />
                  </el-select>
                  <el-input
                    v-else
                    v-model="item[field.key]"
                    :placeholder="field.placeholder"
                  />
                </el-form-item>
              </template>
              <template v-if="activeValue === 5">
                <el-form-item label="单任务并发上限">
                  <el-input-number
                    v-model="item.task_concurrency"
                    :min="1"
                    :max="32"
                    :step-strictly="true"
                  />
                </el-form-item>
                <el-form-item label="模型全局并发上限">
                  <el-input-number
                    v-model="item.global_concurrency"
                    :min="1"
                    :max="32"
                    :step-strictly="true"
                  />
                </el-form-item>
              </template>
            </el-form>
          </div>
          <el-empty
            v-if="!activePool.length"
            description="暂无池配置，点击上方添加"
            :image-size="60"
          />
        </div>
      </div>
    </div>
  </div>
</template>
<script setup lang="ts" name="aiConfig">
import {
  getSettingConfig,
  saveSettingConfig,
  testAIConfig,
  type AIConfigTestRequest,
} from "@/api/settings/config";

type AIConfigForm = Omit<AIConfigTestRequest, "max_tokens"> & {
  max_tokens?: string | number;
};

const testingKey = ref("");
const copiedModelConfig = ref<AIConfigForm | null>(null);

const loading = ref(false);
const formData = ref<any>({
  master: {},
  secondary: {},
  pool: [],
  special_diagnosis_pool: [],
});
let timeoutInstance: any = null;
const configKey = "ai_config";
const activeValue = ref(1);
const activePool = computed(() =>
  activeValue.value === 5
    ? formData.value.special_diagnosis_pool
    : formData.value.pool,
);

const providerOptions = [
  { label: "Anthropic", value: "anthropic" },
  { label: "OpenAI", value: "openai" },
  { label: "Ollama", value: "ollama" },
  { label: "OpenRouter", value: "openrouter" },
];

const aiFields = [
  { key: "provider", label: "提供商", type: "select" },
  {
    key: "api_key",
    label: "APIKey",
    type: "input",
    placeholder: "请输入 APIKey",
    needsProvider: true,
  },
  {
    key: "base_url",
    label: "BaseURL",
    type: "input",
    placeholder: "请输入 BaseURL",
  },
  { key: "model", label: "Model", type: "input", placeholder: "请输入 Model" },
  {
    key: "max_tokens",
    label: "MaxTokens",
    type: "input",
    placeholder: "选填，OpenAI 留空时不发送此参数",
  },
];

const shouldShowField = (obj: any, field: any) => {
  if (field.needsProvider) {
    return ["openai", "openrouter", "anthropic"].includes(obj?.provider);
  }
  return true;
};

function poolItemName(index: number) {
  return `配置 ${index + 1}`;
}

function withPoolItemName(item: AIConfigForm, index: number) {
  return { ...item, name: poolItemName(index) };
}

const createPoolItem = () => ({
  provider: "",
  api_key: "",
  base_url: "",
  model: "",
  max_tokens: "",
});

const isPoolItemComplete = (item: any) => {
  return item.provider && item.base_url && item.model;
};

const addPoolItem = () => {
  const pool = activePool.value;
  if (pool.length > 0 && !isPoolItemComplete(pool[pool.length - 1])) {
    showToastFail("请先完善当前配置项再添加新的");
    return;
  }
  const item = createPoolItem();
  pool.push(
    activeValue.value === 5
      ? { ...item, task_concurrency: 1, global_concurrency: 4 }
      : item,
  );
};

const copyPoolItem = (index: number) => {
  const item = activePool.value[index];
  if (!isPoolItemComplete(item)) {
    showToastFail("请先完善当前配置项再复制");
    return;
  }
  activePool.value.splice(index + 1, 0, { ...item });
};

function copyForSpecialPool(config: AIConfigForm) {
  if (
    !isPoolItemComplete(config) ||
    (config.provider !== "ollama" && !config.api_key)
  ) {
    showToastFail("请先完善模型配置再复制");
    return;
  }
  copiedModelConfig.value = {
    provider: config.provider,
    base_url: config.base_url,
    api_key: config.provider === "ollama" ? "" : config.api_key,
    model: config.model,
    max_tokens: config.max_tokens,
  };
  showToastOk("已复制，切换到专项诊断模型池后粘贴");
}

function pasteToSpecialPool(index?: number) {
  const config = copiedModelConfig.value;
  if (!config) return;

  const pool = formData.value.special_diagnosis_pool;
  if (index === undefined) {
    pool.push({ ...config, task_concurrency: 1, global_concurrency: 4 });
  } else {
    Object.assign(pool[index], config);
  }
  showToastOk("已填充模型配置，保存后生效");
}

const removePoolItem = (index: number) => {
  activePool.value.splice(index, 1);
};

const handleTest = async (config: AIConfigForm, key: string) => {
  if (testingKey.value) return;
  if (!config.provider || !config.base_url || !config.model) {
    showToastFail("请填写提供商、BaseURL 和 Model");
    return;
  }
  if (config.provider !== "ollama" && !config.api_key) {
    showToastFail("请填写 APIKey");
    return;
  }
  const maxTokens = Number(config.max_tokens ?? "");
  if (!Number.isSafeInteger(maxTokens) || maxTokens < 0) {
    showToastFail("MaxTokens 必须为非负整数");
    return;
  }
  testingKey.value = key;
  try {
    await testAIConfig({
      provider: config.provider,
      api_key: config.api_key,
      base_url: config.base_url,
      model: config.model,
      max_tokens: maxTokens,
    });
    showToastOk("测试成功，AI 已正常回复");
  } catch (error: any) {
    showToastFail(error.err_msg);
  } finally {
    testingKey.value = "";
  }
};

const submitForm = async () => {
  for (const [index, item] of formData.value.special_diagnosis_pool.entries()) {
    if (
      !isPoolItemComplete(item) ||
      (item.provider !== "ollama" && !item.api_key)
    ) {
      showToastFail(`请完善专项诊断模型池第 ${index + 1} 项`);
      return;
    }
    if (
      !Number.isSafeInteger(item.task_concurrency) ||
      !Number.isSafeInteger(item.global_concurrency) ||
      item.task_concurrency < 1 ||
      item.global_concurrency < item.task_concurrency ||
      item.global_concurrency > 32
    ) {
      showToastFail(
        `专项诊断模型池第 ${index + 1} 项的全局并发上限须大于或等于单任务上限`,
      );
      return;
    }
    const maxTokens = Number(item.max_tokens ?? "");
    if (!Number.isSafeInteger(maxTokens) || maxTokens < 0) {
      showToastFail(
        `专项诊断模型池第 ${index + 1} 项的 MaxTokens 必须为非负整数`,
      );
      return;
    }
  }

  clearTimeout(timeoutInstance);
  showLoading();
  try {
    await saveSettingConfig({
      key: configKey,
      config: {
        ...formData.value,
        pool: formData.value.pool.map(withPoolItemName),
        special_diagnosis_pool:
          formData.value.special_diagnosis_pool.map(withPoolItemName),
      },
    });
    showToastOk("保存成功");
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
    const { data: response } = await getSettingConfig(configKey);
    if (!response.result || Object.keys(response.result).length === 0) {
      formData.value = {
        master: {},
        secondary: {},
        pool: [],
        special_diagnosis_pool: [],
      };
      return;
    }
    formData.value = {
      master: {},
      secondary: {},
      pool: [],
      special_diagnosis_pool: [],
      ...response.result,
    };
    if (!Array.isArray(formData.value.pool)) formData.value.pool = [];
    const specialPool = formData.value.special_diagnosis_pool;
    formData.value.special_diagnosis_pool = Array.isArray(specialPool)
      ? specialPool.map((item) => ({
          ...item,
          task_concurrency: item.task_concurrency || 1,
          global_concurrency:
            item.global_concurrency || Math.max(4, item.task_concurrency || 1),
        }))
      : [];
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

  .ai-usage-hint {
    margin: 0;
    color: var(--el-text-color-secondary);
    font-size: 12px;
    line-height: 1.5;
  }

  .ai-form-block {
    display: flex;
    flex-direction: column;
    row-gap: 10px;
    width: 450px;
  }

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

.pool-container {
  display: flex;
  flex-direction: column;
  gap: 14px;
  max-width: 560px;

  .pool-toolbar-actions {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }
  .pool-toolbar-actions .el-button + .el-button {
    margin-left: 0;
  }

  .pool-toolbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
  }

  .pool-card {
    padding: 14px 16px;
    border-radius: 8px;
    background-color: var(--el-fill-color-light);

    .pool-card-head {
      display: flex;
      align-items: center;
      justify-content: space-between;
      margin-bottom: 10px;

      .pool-card-title {
        font-size: 13px;
        font-weight: 600;
        color: var(--el-text-color-primary);
      }

      .pool-card-actions {
        display: flex;
        align-items: center;
        gap: 4px;
      }
    }
  }
}
</style>
