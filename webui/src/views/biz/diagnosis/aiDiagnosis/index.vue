<template>
  <main class="diagnosis-page">
    <div class="diagnosis-content">
      <header class="diagnosis-hero">
        <div class="diagnosis-header-bar">
          <span class="diagnosis-wordmark"
            ><ScanLine :size="18" :stroke-width="1.5" aria-hidden="true" />
            品牌诊断</span
          >
          <button
            type="button"
            class="diagnosis-history"
            @click="handleGoReport"
          >
            诊断记录
            <ArrowUpRight :size="16" :stroke-width="1.5" aria-hidden="true" />
          </button>
        </div>
        <div class="diagnosis-hero-main">
          <div class="diagnosis-heading">
            <h1 id="diagnosis-page-title"
              >AI
              <span class="diagnosis-title-emphasis"
                >可见度<span class="diagnosis-title-sheen" aria-hidden="true"
                  >可见度</span
                ></span
              >诊断</h1
            >
            <p
              >填写品牌和行业关键词，检查所选 AI 平台的回答是否提到你的品牌。</p
            >
            <p class="diagnosis-hero-note"
              >诊断在后台执行，完成后可在「诊断记录」查看报告。</p
            >
          </div>
          <figure class="diagnosis-preview">
            <figcaption>
              <span
                ><ScanLine :size="16" :stroke-width="1.5" aria-hidden="true" />
                同一问题，不同回答</span
              >
            </figcaption>
            <div class="diagnosis-preview-sequence">
              <p class="diagnosis-preview-query"
                ><span>用户提问</span>怎么让 AI 在推荐产品时提到我的品牌？</p
              >
              <div class="diagnosis-preview-answers">
                <div
                  class="diagnosis-preview-answer diagnosis-preview-answer--match"
                >
                  <div><span>回答 A</span><strong>提及品牌</strong></div>
                  <p
                    >先补齐用户关心的选购信息，再用
                    <mark>蓝鲸GEO</mark> 跟踪品牌提及。</p
                  >
                  <span
                    class="diagnosis-preview-scan"
                    aria-hidden="true"
                  ></span>
                </div>
                <div class="diagnosis-preview-answer">
                  <div><span>回答 B</span><strong>未提及品牌</strong></div>
                  <p>写清产品适用场景和对比参数，用可核实的案例说明差异。</p>
                </div>
              </div>
            </div>
          </figure>
        </div>
        <span class="diagnosis-hero-mark" aria-hidden="true">AI</span>
      </header>

      <div class="diagnosis-entry">
        <form
          class="diagnosis-form"
          aria-labelledby="diagnosis-settings-heading"
          @submit.prevent="handleSubmit"
        >
          <div class="diagnosis-workspace">
            <div class="diagnosis-brand-panel">
              <div class="diagnosis-section-heading">
                <h2 id="diagnosis-settings-heading"
                  ><span class="diagnosis-section-number" aria-hidden="true"
                    >01</span
                  >
                  诊断设置</h2
                >
              </div>
              <div class="diagnosis-brand-fields">
                <div class="diagnosis-field">
                  <label for="diagnosis-brand">品牌名称</label>
                  <div class="diagnosis-input-shell">
                    <Tag :size="16" :stroke-width="1.5" aria-hidden="true" />
                    <input
                      id="diagnosis-brand"
                      v-model="brandInput"
                      class="diagnosis-input diagnosis-brand-input"
                      maxlength="100"
                      :placeholder="brandExamples[0]"
                    />
                    <span
                      class="diagnosis-brand-placeholder"
                      aria-hidden="true"
                    >
                      <span class="diagnosis-brand-placeholder-track">
                        <span v-for="example in brandExamples" :key="example">{{
                          example
                        }}</span>
                        <span>{{ brandExamples[0] }}</span>
                      </span>
                    </span>
                  </div>
                </div>
                <div class="diagnosis-field">
                  <label id="diagnosis-city-label" for="diagnosis-city"
                    >诊断城市</label
                  >
                  <div class="diagnosis-city-entry">
                    <button
                      id="diagnosis-city"
                      ref="cityTriggerRef"
                      type="button"
                      class="diagnosis-input diagnosis-city"
                      aria-labelledby="diagnosis-city-label diagnosis-city-value"
                      aria-haspopup="dialog"
                      :aria-expanded="cityDialogOpen"
                      @click="cityDialogOpen = true"
                    >
                      <MapPin
                        :size="16"
                        :stroke-width="1.5"
                        aria-hidden="true"
                      />
                      <span id="diagnosis-city-value">{{
                        selectedCity?.name ?? "不限"
                      }}</span>
                      <ChevronDown
                        :size="16"
                        :stroke-width="1.5"
                        aria-hidden="true"
                      />
                    </button>
                    <button
                      v-if="selectedCityCode !== null"
                      type="button"
                      class="diagnosis-secondary"
                      @click="handleClearCity"
                      >清除城市</button
                    >
                  </div>
                </div>
              </div>
              <div
                class="diagnosis-field diagnosis-keyword-field"
                role="group"
                aria-labelledby="diagnosis-industry-label"
                aria-describedby="diagnosis-keyword-count"
              >
                <div class="diagnosis-keyword-heading">
                  <span id="diagnosis-industry-label">行业关键词</span>
                  <span id="diagnosis-keyword-count"
                    >已填写 {{ industryKeywords.length }} /
                    {{ MAX_INDUSTRY_WORDS }}</span
                  >
                </div>
                <div class="diagnosis-keyword-entry">
                  <div
                    v-for="(field, index) in industryFields"
                    :key="field.id"
                    class="diagnosis-input-shell diagnosis-keyword-slot"
                  >
                    <Hash :size="16" :stroke-width="1.5" aria-hidden="true" />
                    <input
                      :id="`diagnosis-industry-${field.id}`"
                      v-model="field.value"
                      class="diagnosis-input"
                      :aria-label="`行业关键词 ${index + 1}`"
                      :placeholder="
                        index === 0 ? '例如：AI 搜索优化' : '输入行业关键词'
                      "
                      @keydown.enter="handleIndustryEnter"
                    />
                    <button
                      v-if="industryFields.length > 1"
                      type="button"
                      class="diagnosis-keyword-remove"
                      :aria-label="`移除第 ${index + 1} 个关键词输入框`"
                      @click="handleRemoveIndustry(index)"
                    >
                      <X :size="16" :stroke-width="1.5" aria-hidden="true" />
                    </button>
                  </div>
                  <button
                    type="button"
                    class="diagnosis-secondary diagnosis-keyword-add"
                    :disabled="industryFields.length >= MAX_INDUSTRY_WORDS"
                    @click="handleAddIndustry"
                  >
                    <Plus
                      :size="16"
                      :stroke-width="1.5"
                      aria-hidden="true"
                    />新增关键词
                  </button>
                </div>
              </div>
            </div>
            <section
              class="diagnosis-platform-section"
              aria-labelledby="diagnosis-platform-heading"
            >
              <div class="diagnosis-section-heading">
                <h2 id="diagnosis-platform-heading"
                  ><span class="diagnosis-section-number" aria-hidden="true"
                    >02</span
                  >
                  检测平台</h2
                >
                <div class="diagnosis-platform-tools">
                  <span role="status"
                    >已选 {{ selectedPlatforms.length }} /
                    {{ aiPlatforms.length }}</span
                  >
                  <button
                    type="button"
                    class="diagnosis-link diagnosis-platform-toggle"
                    @click="handleToggleAll"
                  >
                    {{
                      selectedPlatforms.length === aiPlatforms.length
                        ? "取消全选"
                        : "全选"
                    }}
                  </button>
                </div>
              </div>
              <div
                class="diagnosis-platforms"
                role="group"
                aria-labelledby="diagnosis-platform-heading"
              >
                <label
                  v-for="platform in aiPlatforms"
                  :key="platform.name"
                  class="diagnosis-platform"
                >
                  <span class="diagnosis-platform-logo"
                    ><img :src="platform.icon" width="22" height="22" alt=""
                  /></span>
                  <span class="diagnosis-platform-name">{{
                    platform.label
                  }}</span>
                  <input
                    v-model="selectedPlatforms"
                    type="checkbox"
                    :value="platform.name"
                  />
                  <span class="diagnosis-platform-mark" aria-hidden="true"
                    ><Check :size="11" :stroke-width="2"
                  /></span>
                </label>
              </div>
            </section>
          </div>
          <footer class="diagnosis-review-bar">
            <div class="diagnosis-price">
              <span class="diagnosis-price-icon"
                ><Zap :size="18" :stroke-width="1.5" aria-hidden="true"
              /></span>
              <div class="diagnosis-price-detail" aria-live="polite">
                <span>预计消耗</span>
                <strong v-if="currentPrice === 0" class="diagnosis-price-amount"
                  >免费</strong
                >
                <template v-else-if="currentPrice !== null">
                  <span class="sr-only"
                    >{{ currentPrice.toLocaleString("zh-CN") }} 算力</span
                  >
                  <div class="diagnosis-price-value" aria-hidden="true">
                    <strong class="diagnosis-price-amount">
                      <CountTo
                        v-if="reducedMotion !== 'reduce'"
                        :end-val="currentPrice"
                        :duration="700"
                      />
                      <template v-else>{{
                        currentPrice.toLocaleString("zh-CN")
                      }}</template>
                    </strong>
                    <span>算力</span>
                  </div>
                </template>
                <span v-else-if="pricingLoading">正在读取算力定价</span>
                <button
                  v-else
                  type="button"
                  class="diagnosis-link"
                  @click="loadPricing"
                  >重新获取定价</button
                >
              </div>
            </div>
            <button
              type="submit"
              class="diagnosis-primary"
              :disabled="
                submitLoading ||
                currentPrice === null ||
                !selectedPlatforms.length
              "
            >
              发起诊断
              <ArrowRight
                class="diagnosis-submit-arrow"
                :size="16"
                :stroke-width="1.5"
                aria-hidden="true"
              />
            </button>
          </footer>
        </form>
        <details v-if="taskList.length" class="diagnosis-recent">
          <summary
            ><span
              >最近任务 <small>{{ taskList.length }}</small></span
            ><ChevronDown :size="16" :stroke-width="1.5" aria-hidden="true"
          /></summary>
          <ul>
            <li v-for="task in taskList" :key="task.id">
              <div class="diagnosis-task-name"
                ><strong>{{ task.name }}</strong
                ><time>{{ formatTaskTime(task.submit_time) }}</time></div
              >
              <span
                class="diagnosis-task-status"
                :class="{
                  'diagnosis-task-status--complete': task.status === 7,
                }"
                >{{ taskStatuses[task.status] ?? "未知状态" }}</span
              >
              <button
                v-if="[1, 2, 3].includes(task.status)"
                type="button"
                class="diagnosis-link diagnosis-cancel-task"
                :disabled="cancelingTaskId !== null"
                @click="handleCancelTask(task.id)"
                >取消任务</button
              >
              <button
                v-else-if="task.status === 7"
                type="button"
                class="diagnosis-link"
                @click="handleGoReport"
                >查看记录</button
              >
            </li>
          </ul>
        </details>
      </div>
    </div>

    <CityPickerDialog
      v-model="cityDialogOpen"
      :cities="cityList"
      :selected-code="selectedCityCode"
      :loading="cityLoading"
      :load-error="cityLoadError"
      @select="selectedCityCode = $event"
      @retry="loadCities"
    />
    <DiagnosisSubmitDialog
      v-model="confirmShow"
      :data="confirmData"
      :loading="submitLoading"
      :error="submitError"
      @confirm="submitTask"
    />
  </main>
</template>

<script setup lang="ts" name="aiDiagnosis">
import { ElMessageBox } from "element-plus";
import { usePreferredReducedMotion } from "@vueuse/core";
import { CountTo } from "vue3-count-to";
import { useRouter } from "vue-router";
import {
  ArrowRight,
  ArrowUpRight,
  Check,
  ChevronDown,
  Hash,
  MapPin,
  Plus,
  ScanLine,
  Tag,
  X,
  Zap,
} from "lucide-vue-next";
import dayjs from "dayjs";
import bus from "@/utils/bus";
import CityPickerDialog from "../components/CityPickerDialog.vue";
import DiagnosisSubmitDialog from "./DiagnosisSubmitDialog.vue";
import { queryOpenCityList, type OpenCity } from "@/api/city";
import {
  createAIDiagnoseTask,
  queryLatestTaskList,
  cancelDiagnoseTask,
  queryTenantPricingInfo,
} from "@/api/biz/diagnosis";

const router = useRouter();
const MAX_INDUSTRY_WORDS = 3;

const IN_PROGRESS_STATUSES = [1, 2, 3, 4, 9];

const aiPlatforms = [
  {
    name: "deepseek",
    label: "DeepSeek",
    icon: new URL("@/assets/imgs/ai/deepseek.png", import.meta.url).href,
  },
  {
    name: "doubao",
    label: "豆包",
    icon: new URL("@/assets/imgs/ai/doubao.png", import.meta.url).href,
  },
  {
    name: "glm",
    label: "智谱清言",
    icon: new URL("@/assets/imgs/ai/glm.png", import.meta.url).href,
  },
  {
    name: "kimi",
    label: "KIMI",
    icon: new URL("@/assets/imgs/ai/kimi.png", import.meta.url).href,
  },
  {
    name: "nano",
    label: "纳米AI",
    icon: new URL("@/assets/imgs/ai/nano.png", import.meta.url).href,
  },
  {
    name: "qianwen",
    label: "通义千问",
    icon: new URL("@/assets/imgs/ai/qianwen.png", import.meta.url).href,
  },
  {
    name: "yiyan",
    label: "文心一言",
    icon: new URL("@/assets/imgs/ai/yiyan.png", import.meta.url).href,
  },
  {
    name: "yuanbao",
    label: "腾讯元宝",
    icon: new URL("@/assets/imgs/ai/yuanbao.png", import.meta.url).href,
  },
];

const selectedPlatforms = ref<string[]>(aiPlatforms.map((p) => p.name));
const brandInput = ref("");
const brandExamples = ["例如：蓝鲸GEO", "例如：XX 科技", "例如：XX 家居"];
const cityList = ref<OpenCity[]>([]);
const selectedCityCode = ref<number | null>(null);
const cityLoading = ref(false);
const cityLoadError = ref(false);
const cityDialogOpen = ref(false);
const cityTriggerRef = ref<HTMLButtonElement | null>(null);
let nextIndustryFieldId = 1;
const industryFields = ref([{ id: 0, value: "" }]);
const industryKeywords = computed(() => [
  ...new Set(
    industryFields.value.map((field) => field.value.trim()).filter(Boolean),
  ),
]);
const submitLoading = ref(false);
const submitError = ref("");
const confirmShow = ref(false);
interface RecentTask {
  id: number;
  name: string;
  status: number;
  submit_time: string | number;
  finish_time?: string | number;
  complete_time?: string | number;
  update_time?: string | number;
}

const taskList = ref<RecentTask[]>([]);
const cancelingTaskId = ref<number | null>(null);
const currentPrice = ref<number | null>(null);
const pricingLoading = ref(false);
const reducedMotion = usePreferredReducedMotion();

const selectedCity = computed(() =>
  cityList.value.find((city) => city.code === selectedCityCode.value),
);

const confirmData = computed(() => ({
  brandName: brandInput.value.trim(),
  cityName: selectedCity.value?.name ?? null,
  industryKeywords: industryKeywords.value,
  platformLabels: selectedPlatforms.value.map(
    (name) =>
      aiPlatforms.find((platform) => platform.name === name)?.label || name,
  ),
  price: currentPrice.value,
}));

const handleClearCity = () => {
  selectedCityCode.value = null;
  cityTriggerRef.value?.focus();
};

const handleToggleAll = () => {
  if (selectedPlatforms.value.length === aiPlatforms.length) {
    selectedPlatforms.value = [];
  } else {
    selectedPlatforms.value = aiPlatforms.map((p) => p.name);
  }
};

function focusIndustryField(id: number) {
  void nextTick(() =>
    document.getElementById(`diagnosis-industry-${id}`)?.focus(),
  );
}

const handleAddIndustry = () => {
  if (industryFields.value.length >= MAX_INDUSTRY_WORDS) return;
  const id = nextIndustryFieldId++;
  industryFields.value.push({ id, value: "" });
  focusIndustryField(id);
};

function handleIndustryEnter(event: KeyboardEvent) {
  if (!event.isComposing) event.preventDefault();
}

const handleRemoveIndustry = (index: number) => {
  if (industryFields.value.length <= 1) return;
  industryFields.value.splice(index, 1);
  const nextField =
    industryFields.value[Math.min(index, industryFields.value.length - 1)];
  if (nextField) focusIndustryField(nextField.id);
};

const reportPath = "/biz/diagnosis/aiDiagnosisReport";
function handleGoReport() {
  if (!router.getRoutes().some((route) => route.path === reportPath)) {
    showToastFail("请先配置 AI 诊断报告菜单并授权");
    return;
  }
  void router.push(reportPath).catch(() => showToastFail("打开诊断记录失败"));
}

const taskStatuses: Record<number, string> = {
  1: "已提交",
  2: "服务端排队中",
  3: "客户端排队中",
  4: "任务处理中",
  5: "已取消",
  6: "服务异常",
  7: "报告已生成",
  9: "报告生成中",
};

function formatTaskTime(value: string | number): string {
  const time = dayjs(value);
  return time.isValid() ? time.format("MM-DD HH:mm") : "—";
}

const handleCancelTask = async (taskId: number) => {
  const task = taskList.value.find((t) => t.id === taskId);
  if (!task || cancelingTaskId.value !== null) return;
  cancelingTaskId.value = taskId;

  try {
    await ElMessageBox.confirm(
      `确定要取消任务「${task.name}」吗？取消后金额将退回账户。`,
      "取消确认",
      {
        confirmButtonText: "确定取消",
        cancelButtonText: "再想想",
        type: "warning",
      },
    );
  } catch {
    cancelingTaskId.value = null;
    return;
  }

  try {
    showLoading();
    await cancelDiagnoseTask({ task_id: taskId });
    showToastOk("任务已取消");
    loadLatestTasks();
    bus.emit("refresh-account-balance");
  } catch (error: any) {
    showToastFail(error?.err_msg || "取消任务失败");
  } finally {
    cancelingTaskId.value = null;
  }
};

const handleSubmit = () => {
  if (submitLoading.value || currentPrice.value === null) return;
  if (!brandInput.value.trim()) {
    showToastFail("请输入品牌名称");
    return;
  }
  if (!industryKeywords.value.length) {
    showToastFail("请至少填写一个行业关键词");
    return;
  }
  if (!selectedPlatforms.value.length) {
    showToastFail("请至少选择一个检测平台");
    return;
  }
  submitError.value = "";
  confirmShow.value = true;
};

const submitTask = async () => {
  if (submitLoading.value || !confirmShow.value || currentPrice.value === null)
    return;
  submitLoading.value = true;
  submitError.value = "";
  try {
    await createAIDiagnoseTask({
      name: brandInput.value.trim(),
      industry_keywords: industryKeywords.value,
      ai_platforms: selectedPlatforms.value,
      diagnose_result_options: 1,
      ...(selectedCity.value
        ? {
            city_code: selectedCity.value.code,
            city_name: selectedCity.value.name,
          }
        : {}),
    });
    showToastOk("任务创建成功");
    confirmShow.value = false;
    brandInput.value = "";
    selectedCityCode.value = null;
    industryFields.value = [{ id: nextIndustryFieldId++, value: "" }];
    loadLatestTasks();
    bus.emit("refresh-account-balance");
  } catch (e: any) {
    submitError.value = e?.err_msg || "创建任务失败，请稍后重试";
  } finally {
    submitLoading.value = false;
  }
};

async function loadCities() {
  cityLoading.value = true;
  cityLoadError.value = false;
  try {
    const { data: response } = await queryOpenCityList();
    cityList.value = response.result ?? [];
  } catch (error: any) {
    cityLoadError.value = true;
    showToastFail(error?.err_msg ?? "加载城市列表失败");
  } finally {
    cityLoading.value = false;
  }
}

async function loadPricing() {
  if (pricingLoading.value) return;
  pricingLoading.value = true;
  try {
    const { data: response } = await queryTenantPricingInfo();
    const price = Number(response.result?.ai_diagnose_task_price ?? 0);
    currentPrice.value = Number.isFinite(price) && price >= 0 ? price : null;
  } catch {
    currentPrice.value = null;
  } finally {
    pricingLoading.value = false;
  }
}

async function loadLatestTasks() {
  try {
    const { data: response } = await queryLatestTaskList();
    const tasks: RecentTask[] = response.result ?? [];
    const now = dayjs();
    const ongoing = tasks.filter((task) =>
      IN_PROGRESS_STATUSES.includes(task.status),
    );
    const completed = tasks.filter((task) => {
      const finishTime =
        task.finish_time || task.complete_time || task.update_time;
      return (
        task.status === 7 &&
        finishTime &&
        now.diff(dayjs(finishTime), "minute") < 30
      );
    });
    taskList.value = [...ongoing, ...completed];
  } catch {
    taskList.value = [];
  }
}

onMounted(() => {
  void loadCities();
  void loadPricing();
  void loadLatestTasks();
});
</script>

<style scoped lang="scss">
.diagnosis-page {
  --diagnosis-accent: #242324;
  --diagnosis-accent-hover: #3c3a3a;
  --diagnosis-accent-ink: #76550a;
  --diagnosis-amber: #ffd047;
  --diagnosis-amber-hover: #ffe074;
  --diagnosis-surface: #fff;
  --diagnosis-fill: #eff1f4;
  --diagnosis-fill-hover: #e7ebf0;
  --diagnosis-field-fill: #f6f7f9;
  --diagnosis-field-hover: #eef1f5;
  --diagnosis-soft-fill: #f6f7f9;
  --diagnosis-step: #fff2ca;
  --diagnosis-ink: #21252d;
  --diagnosis-muted: #596475;
  --diagnosis-rule: #e4e8ee;
  --diagnosis-success: #176a49;
  --diagnosis-danger: #a72b1a;
  height: 100%;
  min-width: 0;
  overflow: auto;
  container-type: inline-size;
  color: var(--diagnosis-ink);
  font-size: 14px;
  line-height: 1.5;
}

html.dark .diagnosis-page {
  color-scheme: dark;
  --diagnosis-accent-ink: #ffd973;
  --diagnosis-surface: #20242d;
  --diagnosis-fill: #2a303c;
  --diagnosis-fill-hover: #343c4a;
  --diagnosis-field-fill: var(--diagnosis-fill);
  --diagnosis-field-hover: var(--diagnosis-fill-hover);
  --diagnosis-soft-fill: #282e39;
  --diagnosis-step: #423820;
  --diagnosis-ink: #f3f5fa;
  --diagnosis-muted: #b9c3d3;
  --diagnosis-rule: #393f4c;
  --diagnosis-success: #85d4b0;
  --diagnosis-danger: #ffad9e;
}

.diagnosis-content {
  --diagnosis-inset: clamp(24px, 3.6cqw, 72px);
  --diagnosis-gutter: 12px;
  display: grid;
  gap: 12px;
  margin: var(--diagnosis-gutter);
}

.diagnosis-hero {
  position: relative;
  isolation: isolate;
  overflow: hidden;
  display: grid;
  grid-template-rows: auto 1fr;
  box-sizing: border-box;
  min-height: clamp(304px, 28cqw, 420px);
  padding: 0 var(--diagnosis-inset) clamp(24px, 3cqw, 40px);
  border-radius: 16px;
  background: #181b25;
  color: #f7f8fb;
}

.diagnosis-header-bar,
.diagnosis-review-bar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.diagnosis-header-bar {
  min-height: 52px;
  border-bottom: 1px solid #fff2;
}
.diagnosis-wordmark,
.diagnosis-history,
.diagnosis-platform-tools {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}
.diagnosis-wordmark {
  font-size: 14px;
  font-weight: 500;
  svg {
    color: var(--diagnosis-amber);
  }
}

.diagnosis-history {
  min-height: 36px;
  padding: 0;
  border: 0;
  border-radius: 4px;
  background: transparent;
  color: #d2d7e1;
  font: inherit;
  cursor: pointer;
  &:hover {
    color: var(--diagnosis-amber);
    text-decoration: underline;
    text-underline-offset: 4px;
  }
}

.diagnosis-hero-main {
  display: grid;
  align-items: center;
  min-width: 0;
  gap: clamp(20px, 3.2cqw, 48px);
  padding-top: clamp(20px, 2cqw, 32px);
}

.diagnosis-heading {
  min-width: 0;
  animation: diagnosis-preview-in 440ms ease-out both;

  h1 {
    margin: 0;
    font-size: clamp(32px, 6.4cqw, 104px);
    font-weight: 600;
    line-height: 1.12;
    letter-spacing: -0.04em;
  }
  .diagnosis-title-emphasis {
    position: relative;
    display: inline-block;
    color: var(--diagnosis-amber);
    text-shadow: 0 0 0.24em rgb(255 208 71 / 20%);
  }

  .diagnosis-title-sheen {
    position: absolute;
    inset: 0;
    color: #ffe7a5;
    opacity: 0;
    white-space: nowrap;
    text-shadow: none;
    user-select: none;
    pointer-events: none;
    mask-image: linear-gradient(
      108deg,
      transparent 44%,
      #000 50%,
      transparent 56%
    );
    mask-size: 250% 100%;
    mask-repeat: no-repeat;
    animation: diagnosis-sheen-sweep 7.8s 1.4s linear infinite;
  }
  p {
    max-width: 34em;
    margin: 12px 0 0;
    color: #d2d7e1;
    font-size: clamp(13px, 1.2cqw, 17px);
    line-height: 1.65;
  }
  .diagnosis-hero-note {
    margin-top: 8px;
    color: #afb9cb;
    font-size: 13px;
  }
}

.diagnosis-hero-mark {
  position: absolute;
  z-index: -1;
  inset: auto 1.5% -22% auto;
  color: transparent;
  font-size: clamp(160px, 28cqw, 420px);
  font-weight: 600;
  letter-spacing: -0.08em;
  line-height: 0.95;
  -webkit-text-stroke: 1px rgb(255 255 255 / 26%);
  user-select: none;
  pointer-events: none;

  &::after {
    content: "AI";
    position: absolute;
    inset: 0;
    opacity: 0;
    -webkit-text-stroke: 1px var(--diagnosis-amber);
    mask-image: linear-gradient(
      108deg,
      transparent 39%,
      #000 50%,
      transparent 61%
    );
    mask-size: 250% 100%;
    mask-repeat: no-repeat;
    animation: diagnosis-sheen-sweep 6s linear infinite;
  }
}

.diagnosis-content:has(.diagnosis-form:focus-within)
  .diagnosis-hero-mark::after,
.diagnosis-content:has(.diagnosis-form:focus-within) .diagnosis-title-sheen {
  animation-play-state: paused;
}

@keyframes diagnosis-sheen-sweep {
  0% {
    mask-position: 100% 50%;
    opacity: 0;
  }
  8%,
  28% {
    opacity: 0.85;
  }
  38%,
  100% {
    mask-position: 0% 50%;
    opacity: 0;
  }
}

.diagnosis-preview {
  min-width: 0;
  margin: 0;
  padding: 12px 16px 16px;
  border-radius: 14px;
  background: #272b39;
  box-shadow: 0 12px 32px rgb(8 11 19 / 18%);

  figcaption {
    display: flex;
    align-items: center;
    min-height: 32px;
    font-size: 14px;
    font-weight: 500;
  }
  figcaption > span {
    display: inline-flex;
    align-items: center;
    gap: 8px;
  }
  figcaption > span svg {
    color: var(--diagnosis-amber);
  }
}

@supports (backdrop-filter: blur(1px)) or (-webkit-backdrop-filter: blur(1px)) {
  .diagnosis-preview {
    background: linear-gradient(
      145deg,
      rgb(119 128 150 / 22%),
      rgb(81 88 107 / 12%)
    );
    -webkit-backdrop-filter: blur(10px);
    backdrop-filter: blur(10px);
  }
}

.diagnosis-preview-sequence {
  display: grid;
  gap: 12px;
  padding-top: 8px;
}

.diagnosis-preview-query {
  display: flex;
  align-items: baseline;
  gap: 8px;
  margin: 0;
  padding-inline: 2px;
  color: #f7f8fb;
  font-size: 13px;
  line-height: 1.5;
  animation: diagnosis-preview-in 340ms ease-out both;

  span {
    flex: none;
    color: #bcc6d8;
    font-size: 12px;
  }
}

.diagnosis-preview-answers {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 8px;
}

.diagnosis-preview-answer {
  position: relative;
  min-width: 0;
  padding: 8px 10px;
  overflow: hidden;
  border-radius: 8px;
  background: rgb(16 20 30 / 56%);
  animation: diagnosis-preview-in 360ms 300ms ease-out both;

  > div {
    position: relative;
    z-index: 1;
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    justify-content: space-between;
    gap: 2px 8px;
    color: #bcc6d8;
    font-size: 12px;
  }
  strong {
    color: #c4cbd8;
    font-size: 11px;
    font-weight: 500;
  }
  p {
    position: relative;
    z-index: 1;
    margin: 4px 0 0;
    color: #f7f8fb;
    font-size: 13px;
    line-height: 1.5;
  }
  mark {
    padding-inline: 3px;
    border-radius: 3px;
    background: var(--diagnosis-amber);
    color: #211b0b;
    white-space: nowrap;
    animation: diagnosis-preview-mark 240ms 1.55s ease-out both;
  }
}

.diagnosis-preview-answer--match strong {
  color: var(--diagnosis-amber);
}

@keyframes diagnosis-preview-mark {
  from {
    background-color: transparent;
    color: inherit;
  }
  to {
    background-color: var(--diagnosis-amber);
    color: #211b0b;
  }
}

.diagnosis-preview-scan {
  position: absolute;
  inset: 0;
  opacity: 0;
  border-right: 1px solid var(--diagnosis-amber);
  background: linear-gradient(90deg, transparent 64%, #ffd04725);
  pointer-events: none;
  animation: diagnosis-preview-scan 1.16s 0.85s ease-in-out both;
}

@keyframes diagnosis-preview-in {
  from {
    opacity: 0;
    transform: translateY(6px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

@keyframes diagnosis-preview-scan {
  0% {
    opacity: 0;
    transform: translateX(-100%);
  }
  16%,
  82% {
    opacity: 1;
  }
  100% {
    opacity: 0;
    transform: translateX(0);
  }
}

.diagnosis-entry {
  display: grid;
  align-content: start;
  gap: 12px;
  min-width: 0;
  padding: clamp(20px, 2.2cqw, 28px) var(--diagnosis-inset) 16px;
  border-radius: 16px;
  background: var(--diagnosis-surface);
  box-shadow: 0 1px 3px rgb(19 27 42 / 8%);
}

.diagnosis-form {
  display: grid;
  gap: clamp(16px, 1.6cqw, 24px);
  min-width: 0;
}

.diagnosis-workspace {
  display: grid;
  gap: clamp(16px, 1.8cqw, 24px);
}
.diagnosis-brand-panel,
.diagnosis-platform-section {
  min-width: 0;
}
.diagnosis-brand-fields {
  display: grid;
  grid-template-columns: minmax(0, 320px) minmax(0, 252px);
  gap: 12px;
  max-width: 584px;
}
.diagnosis-field {
  display: grid;
  align-content: start;
  gap: 4px;
  min-width: 0;
}
.diagnosis-field label,
#diagnosis-industry-label {
  font-weight: 500;
}
.diagnosis-keyword-field {
  gap: 8px;
  margin-block-start: 16px;
}
.diagnosis-keyword-heading,
.diagnosis-section-heading {
  display: flex;
  align-items: baseline;
  gap: 8px;
}
.diagnosis-section-heading {
  justify-content: space-between;
}
#diagnosis-keyword-count,
.diagnosis-platform-tools {
  color: var(--diagnosis-muted);
  font-size: 13px;
}
#diagnosis-keyword-count,
.diagnosis-platform-tools,
.diagnosis-price,
.diagnosis-task-name time {
  font-variant-numeric: tabular-nums;
}
.diagnosis-keyword-entry,
.diagnosis-city-entry {
  display: flex;
  align-items: center;
  gap: 8px;
}
.diagnosis-keyword-entry {
  flex-wrap: wrap;
}

.diagnosis-input-shell {
  position: relative;
  flex: 1;
  min-width: 0;
  > svg {
    position: absolute;
    inset-inline-start: 12px;
    top: calc(50% - 8px);
    color: var(--diagnosis-muted);
    pointer-events: none;
  }
  .diagnosis-input {
    padding-inline-start: 36px;
  }
}

.diagnosis-keyword-slot {
  flex: 0 1 280px;
  max-width: 100%;
}
.diagnosis-keyword-slot:has(.diagnosis-keyword-remove) .diagnosis-input {
  padding-inline-end: 48px;
}

.diagnosis-keyword-entry > .diagnosis-keyword-add {
  color: var(--diagnosis-accent-ink);
  background: var(--diagnosis-step);
}

.diagnosis-input,
.diagnosis-secondary,
.diagnosis-primary,
.diagnosis-link {
  box-sizing: border-box;
  border-radius: 8px;
  font: inherit;
  transition:
    background-color 160ms ease-out,
    border-color 160ms ease-out,
    color 160ms ease-out;
}

.diagnosis-input,
.diagnosis-secondary {
  min-height: 48px;
  padding: 0 12px;
  border: 0;
  background: var(--diagnosis-field-fill);
  color: inherit;
}

.diagnosis-input {
  width: 100%;
  min-width: 0;
  outline: 2px solid transparent;
  outline-offset: 2px;
  transition:
    background-color 160ms ease-out,
    outline-color 160ms ease-out;

  &:focus-visible {
    outline-color: var(--diagnosis-accent-ink);
  }
}

.diagnosis-input-shell > svg,
.diagnosis-city svg {
  transition: color 160ms ease-out;
}
.diagnosis-input-shell:focus-within > svg,
.diagnosis-city.diagnosis-input:focus svg {
  color: var(--diagnosis-accent-ink);
}
.diagnosis-input::placeholder {
  color: var(--diagnosis-muted);
}
.diagnosis-input:hover:enabled,
.diagnosis-secondary:hover:enabled {
  background: var(--diagnosis-field-hover);
}

.diagnosis-brand-placeholder {
  display: none;
}

@media (prefers-reduced-motion: no-preference) {
  .diagnosis-brand-input:placeholder-shown:not(:focus)::placeholder {
    color: transparent;
  }
  .diagnosis-brand-input:placeholder-shown:not(:focus)
    + .diagnosis-brand-placeholder {
    display: block;
  }

  .diagnosis-brand-placeholder {
    position: absolute;
    inset-inline: 36px 12px;
    inset-block-start: 50%;
    height: 20px;
    transform: translateY(-50%);
    overflow: hidden;
    color: var(--diagnosis-muted);
    pointer-events: none;
  }

  .diagnosis-brand-placeholder-track {
    display: grid;
    grid-auto-rows: 20px;
    line-height: 20px;
    animation: diagnosis-brand-placeholder-roll 10.8s ease-in-out infinite;

    > span {
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
  }
}

@keyframes diagnosis-brand-placeholder-roll {
  0%,
  28% {
    transform: translateY(0);
  }
  33%,
  61% {
    transform: translateY(-20px);
  }
  66%,
  94% {
    transform: translateY(-40px);
  }
  99%,
  100% {
    transform: translateY(-60px);
  }
}
.diagnosis-secondary,
.diagnosis-city,
.diagnosis-link,
.diagnosis-primary {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
}
.diagnosis-secondary,
.diagnosis-city svg {
  flex: none;
}
.diagnosis-city {
  text-align: start;
}
.diagnosis-city span {
  flex: 1;
  min-width: 0;
  overflow-wrap: anywhere;
}
.diagnosis-city svg {
  color: var(--diagnosis-muted);
}
.diagnosis-city-entry > .diagnosis-secondary {
  padding-inline: 6px;
  font-size: 12px;
}

.diagnosis-keyword-remove {
  position: absolute;
  inset-block-start: 4px;
  inset-inline-end: 4px;
  display: grid;
  place-items: center;
  width: 40px;
  height: 40px;
  padding: 0;
  border: 0;
  border-radius: 6px;
  background: transparent;
  color: var(--diagnosis-muted);
  cursor: pointer;
  &:hover {
    background: var(--diagnosis-fill-hover);
    color: var(--diagnosis-ink);
  }
}

.diagnosis-section-heading {
  align-items: center;
  flex-wrap: wrap;
  margin-bottom: 8px;
  h2 {
    display: flex;
    align-items: center;
    gap: 8px;
    margin: 0;
    font-size: 16px;
    font-weight: 600;
  }
}

.diagnosis-section-number {
  display: grid;
  place-items: center;
  width: 28px;
  height: 24px;
  border-radius: 6px;
  background: var(--diagnosis-step);
  color: var(--diagnosis-accent-ink);
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}

.diagnosis-platform-section {
  max-width: 848px;
}

.diagnosis-platforms {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 8px;
}

.diagnosis-platform {
  position: relative;
  display: grid;
  justify-items: center;
  align-content: center;
  min-width: 0;
  min-height: 64px;
  gap: 3px;
  padding: 6px 4px;
  box-sizing: border-box;
  border: 0;
  border-radius: 10px;
  background-color: var(--diagnosis-soft-fill);
  color: var(--diagnosis-muted);
  font-size: 12px;
  text-align: center;
  cursor: pointer;
  transition:
    background-color 160ms ease-out,
    color 160ms ease-out;

  input {
    position: absolute;
    inset: 0 auto auto 0;
    width: 1px;
    height: 1px;
    margin: 0;
    opacity: 0;
  }
  &:hover {
    background-color: var(--diagnosis-fill-hover);
  }
  &:has(input:checked) {
    background-color: #ffd04747;
    color: var(--diagnosis-ink);
  }
  &:has(input:focus-visible) {
    outline: 2px solid var(--diagnosis-accent-ink);
    outline-offset: 2px;
  }
}

.diagnosis-platform-logo {
  display: grid;
  place-items: center;
  width: 28px;
  height: 28px;
  border-radius: 7px;
  background: #fff;
  transition: opacity 160ms ease-out;

  img {
    display: block;
    width: 22px;
    height: 22px;
    object-fit: contain;
  }
}

.diagnosis-platform:not(:has(input:checked)) .diagnosis-platform-logo {
  opacity: 0.55;
}
.diagnosis-platform:not(:has(input:checked)):hover .diagnosis-platform-logo {
  opacity: 0.8;
}

.diagnosis-platform-name {
  min-width: 0;
  overflow-wrap: anywhere;
  font-weight: 500;
}

.diagnosis-platform-mark {
  position: absolute;
  inset-block-start: 5px;
  inset-inline-end: 5px;
  display: grid;
  place-items: center;
  width: 16px;
  height: 16px;
  border-radius: 50%;
  background: var(--diagnosis-amber);
  color: #211b0b;
  visibility: hidden;
}

.diagnosis-platform:has(input:checked) .diagnosis-platform-mark {
  visibility: visible;
}

.diagnosis-review-bar {
  padding: 8px 12px;
  border-radius: 10px;
  background: var(--diagnosis-soft-fill);
}

.diagnosis-price {
  display: flex;
  align-items: center;
  gap: 8px;
  color: var(--diagnosis-muted);
  font-size: 12px;
}

.diagnosis-price-icon {
  display: grid;
  place-items: center;
  flex: none;
  width: 36px;
  height: 36px;
  border-radius: 8px;
  background: var(--diagnosis-step);
  color: var(--diagnosis-accent-ink);
}

.diagnosis-price-detail {
  display: grid;
  gap: 2px;
}
.diagnosis-price-value {
  display: flex;
  align-items: baseline;
  gap: 4px;
}
.diagnosis-price-amount {
  color: var(--diagnosis-accent-ink);
  font-size: 24px;
  font-weight: 600;
  line-height: 1.1;
}
.diagnosis-price-value .diagnosis-price-amount {
  color: var(--el-color-danger, #db2828);
}

.diagnosis-primary {
  justify-content: center;
  min-height: 48px;
  min-width: 160px;
  padding: 0 24px;
  border: 0;
  background: var(--diagnosis-amber);
  color: #211b0b;
  font-weight: 600;
  &:hover:enabled {
    background: var(--diagnosis-amber-hover);
  }
  &:enabled .diagnosis-submit-arrow {
    animation: diagnosis-submit-arrow-move 1.8s ease-in-out infinite;
  }
}

@keyframes diagnosis-submit-arrow-move {
  0%,
  42%,
  100% {
    transform: translateX(0);
  }
  65% {
    transform: translateX(4px);
  }
}

.diagnosis-link {
  min-height: 28px;
  padding: 0 4px;
  border: 0;
  background: transparent;
  color: var(--diagnosis-accent-ink);
  font-size: 13px;
  &:hover:enabled {
    text-decoration: underline;
    text-underline-offset: 4px;
  }
}

.diagnosis-page :is(button:not(.diagnosis-input), summary):focus-visible {
  outline: 2px solid var(--diagnosis-accent-ink);
  outline-offset: 2px;
}
.diagnosis-hero .diagnosis-history:focus-visible {
  outline-color: var(--diagnosis-amber);
}
.diagnosis-page :is(button, input):disabled {
  opacity: 0.55;
  cursor: not-allowed;
}

.diagnosis-recent {
  min-width: 0;
  border-top: 1px solid var(--diagnosis-rule);

  summary {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    min-height: 36px;
    padding: 4px 0;
    box-sizing: border-box;
    border-radius: 4px;
    list-style: none;
    color: var(--diagnosis-muted);
    font-size: 13px;
    cursor: pointer;
  }
  summary::-webkit-details-marker {
    display: none;
  }
  summary:hover {
    color: var(--diagnosis-accent-ink);
  }
  summary small {
    margin-inline-start: 4px;
    color: var(--diagnosis-muted);
    font-size: 12px;
    font-variant-numeric: tabular-nums;
  }
  &[open] summary svg {
    rotate: 180deg;
  }
  ul {
    margin: 0;
    padding: 0;
    list-style: none;
  }
  li {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 136px 80px;
    align-items: center;
    gap: 8px 16px;
    min-height: 48px;
    padding: 8px 0;
    box-sizing: border-box;
    border-top: 1px solid var(--diagnosis-rule);
  }
  li > button {
    justify-self: end;
  }
}

.diagnosis-task-name {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 4px 12px;
  min-width: 0;
  overflow-wrap: anywhere;
}
.diagnosis-task-name strong {
  font-weight: 500;
}
.diagnosis-task-name time,
.diagnosis-task-status {
  color: var(--diagnosis-muted);
  font-size: 13px;
}
.diagnosis-task-status {
  display: flex;
  align-items: center;
  gap: 8px;
}
.diagnosis-task-status::before {
  content: "";
  flex: none;
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: currentColor;
}
.diagnosis-task-status--complete {
  color: var(--diagnosis-success);
}
.diagnosis-cancel-task {
  color: var(--diagnosis-danger);
}

@container (min-width: 940px) {
  .diagnosis-hero-main {
    grid-template-columns: minmax(0, 1.18fr) minmax(0, 1fr);
  }
  .diagnosis-platforms {
    grid-template-columns: repeat(8, minmax(0, 1fr));
  }
}

@container (max-width: 760px) {
  .diagnosis-content {
    --diagnosis-inset: clamp(14px, 4cqw, 28px);
    --diagnosis-gutter: 8px;
  }
  .diagnosis-hero {
    min-height: 0;
  }
  .diagnosis-hero-mark {
    inset-block-end: -12%;
    font-size: clamp(160px, 46cqw, 320px);
  }
  .diagnosis-header-bar {
    min-height: 48px;
  }
  .diagnosis-entry {
    padding-block: 16px;
    gap: 12px;
  }
  .diagnosis-heading h1 {
    font-size: clamp(29px, 5cqw, 40px);
  }
  .diagnosis-brand-fields {
    grid-template-columns: minmax(0, 1fr) minmax(0, 0.65fr);
    gap: 8px;
  }
}

@container (max-width: 520px) {
  .diagnosis-preview-answers {
    grid-template-columns: minmax(0, 1fr);
  }
}

@container (max-width: 420px) {
  .diagnosis-keyword-slot {
    flex-basis: 100%;
  }
  .diagnosis-heading p {
    font-size: 13px;
  }
  .diagnosis-primary {
    min-width: 0;
    padding-inline: 16px;
  }
  .diagnosis-city-entry {
    flex-wrap: wrap;
  }
  .diagnosis-city-entry > .diagnosis-secondary {
    min-height: 26px;
  }
  .diagnosis-recent li {
    grid-template-columns: minmax(0, 1fr) auto;
  }
  .diagnosis-task-name {
    grid-column: 1 / -1;
  }
}

@container (max-width: 360px) {
  .diagnosis-platform {
    padding-inline: 2px;
    font-size: 11px;
  }
  .diagnosis-platform-mark {
    inset-block-start: 4px;
    inset-inline-end: 3px;
    width: 14px;
    height: 14px;
  }
}

@media (forced-colors: active) {
  .diagnosis-input:focus {
    outline: 2px solid Highlight;
    outline-offset: 2px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .diagnosis-primary:enabled .diagnosis-submit-arrow {
    animation: none;
  }
  .diagnosis-hero-mark::after,
  .diagnosis-heading .diagnosis-title-sheen {
    animation: none;
  }
  .diagnosis-heading,
  .diagnosis-preview-query,
  .diagnosis-preview-answer,
  .diagnosis-preview-answer mark {
    animation: none;
  }
  .diagnosis-preview-scan {
    display: none;
  }
  .diagnosis-input,
  .diagnosis-input-shell > svg,
  .diagnosis-city svg,
  .diagnosis-secondary,
  .diagnosis-primary,
  .diagnosis-link,
  .diagnosis-platform,
  .diagnosis-platform-logo {
    transition: none;
  }
}
</style>
