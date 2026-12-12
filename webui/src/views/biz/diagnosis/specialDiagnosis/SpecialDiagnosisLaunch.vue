<template>
  <div class="special-launch">
    <header class="launch-hero" aria-labelledby="special-title">
      <span class="hero-mark" aria-hidden="true">GEO</span>
      <div class="hero-top">
        <span class="hero-brand"
          ><ScanLine :size="18" aria-hidden="true" /> AI 可见度</span
        >
        <button
          v-if="reportsAvailable"
          type="button"
          class="report-link"
          @click="emit('reports')"
        >
          专项诊断报告 <ArrowUpRight :size="16" aria-hidden="true" />
        </button>
      </div>
      <div class="hero-main">
        <div class="hero-copy">
          <h1 id="special-title">专项诊断<span>追踪所选词的品牌表现</span></h1>
          <p
            >从词库选词，让多个 AI
            平台回答同一问题，查看品牌是否被推荐、竞品如何出现，以及回答引用了哪些来源。</p
          >
          <button type="button" class="hero-action" @click="openKeywordPicker">
            选择诊断关键词 <ArrowDown :size="17" aria-hidden="true" />
          </button>
        </div>

        <div class="task-preview">
          <div class="preview-head">
            <span>本次诊断</span>
            <span>{{ platforms.length }} 个平台已选</span>
          </div>
          <div class="preview-query" :title="previewKeyword || undefined">
            <Search :size="18" aria-hidden="true" />
            <Transition name="preview-word" mode="out-in">
              <span :key="previewKeyword">{{
                previewKeyword || "从词库选择关键词"
              }}</span>
            </Transition>
            <small v-if="selected.size > 1">+{{ selected.size - 1 }}</small>
          </div>
          <div class="preview-platforms" aria-label="AI 平台选择概览">
            <span
              v-for="platform in platformOptions"
              :key="platform.value"
              :class="{ 'is-selected': platforms.includes(platform.value) }"
              :title="platform.label"
            >
              <img :src="platform.icon" :alt="platform.label" />
            </span>
          </div>
          <dl class="preview-stats">
            <div v-for="stat in previewStats" :key="stat.label">
              <dt>{{ stat.label }}</dt>
              <dd class="preview-counter" :aria-label="String(stat.value)">
                <Transition :name="stat.direction">
                  <span :key="stat.value" aria-hidden="true">{{
                    stat.value
                  }}</span>
                </Transition>
              </dd>
            </div>
          </dl>
        </div>
      </div>
    </header>

    <form class="launch-body" @submit.prevent="openConfirmation">
      <div class="launch-workspace">
        <section
          id="special-keywords"
          class="keyword-workspace"
          :class="{ 'is-empty': !selected.size }"
          aria-labelledby="keyword-heading"
        >
          <div class="workspace-heading">
            <div>
              <h2 id="keyword-heading">选择诊断关键词</h2>
              <p>从已启用的词库选词，最多 100 个。</p>
            </div>
            <div class="keyword-heading-actions">
              <button
                type="button"
                class="open-keyword-picker"
                @click="openKeywordPicker"
              >
                <Search :size="14" aria-hidden="true" />
                <span>{{
                  selected.size ? "调整已选关键词和问题" : "打开词库"
                }}</span>
              </button>
              <span class="selection-count"
                >{{ selected.size }} <span>/ 100</span></span
              >
            </div>
          </div>
          <div
            v-if="selected.size"
            class="selected-keywords"
            aria-label="已选关键词和问题"
          >
            <button
              v-for="[key, word] in selected"
              :key="key"
              type="button"
              :aria-label="`移除 ${word.text}`"
              @click="selected.delete(key)"
            >
              <span>{{ word.text }}</span><X :size="14" aria-hidden="true" />
            </button>
          </div>
          <button
            v-else
            type="button"
            class="keyword-empty-state"
            @click="openKeywordPicker"
          >
            <Search :size="17" aria-hidden="true" />
            <span>还没有选词，<strong>点击打开词库</strong></span>
          </button>
        </section>

        <section class="platform-workspace" aria-labelledby="platform-heading">
          <div class="workspace-heading">
            <div>
              <h2 id="platform-heading">选择 AI 平台</h2>
              <p>已选平台将分别回答每个关键词。</p>
            </div>
            <button
              type="button"
              class="select-platforms"
              @click="toggleAllPlatforms"
            >
              {{
                platforms.length === platformOptions.length
                  ? "取消全选"
                  : "全选"
              }}
            </button>
          </div>
          <div
            class="platform-picker"
            role="group"
            aria-labelledby="platform-heading"
          >
            <label
              v-for="platform in platformOptions"
              :key="platform.value"
              class="platform-option"
              :class="{ 'is-selected': platforms.includes(platform.value) }"
            >
              <input
                v-model="platforms"
                type="checkbox"
                :value="platform.value"
              />
              <img :src="platform.icon" alt="" />
              <span>{{ platform.label }}</span>
              <span class="option-mark"
                ><Check :size="14" aria-hidden="true"
              /></span>
            </label>
          </div>
        </section>
      </div>

      <footer class="submit-row">
        <div class="pricing-summary" aria-live="polite">
          <span v-if="sourceLoading">正在回填原诊断参数</span>
          <span v-else-if="pricingLoading">正在读取算力定价</span>
          <span v-else-if="pricingError" class="error-text">
            {{ pricingError }}
            <el-button link type="primary" @click="loadPricing"
              >重新加载</el-button
            >
          </span>
          <template v-else-if="pricing">
            <strong v-if="pricing.unit_price === 0" class="error-text"
              >免费</strong
            >
            <dl v-else class="pricing-metrics">
              <div>
                <dt>预计预扣</dt>
                <dd class="error-text"
                  ><strong>{{ powerFormatter.format(totalPower) }}</strong>
                  <span>算力</span></dd
                >
              </div>
              <div>
                <dt>每词每平台</dt>
                <dd
                  ><strong>{{
                    powerFormatter.format(pricing.unit_price)
                  }}</strong>
                  <span>算力</span></dd
                >
              </div>
              <div>
                <dt>当前可用</dt>
                <dd :class="{ 'error-text': insufficientPower }">
                  <strong>{{
                    pricing.available_power == null
                      ? "—"
                      : powerFormatter.format(pricing.available_power)
                  }}</strong>
                  <span> 算力</span>
                  <span v-if="insufficientPower" class="balance-warning"
                    >余额不足</span
                  >
                </dd>
              </div>
            </dl>
          </template>
        </div>
        <el-button
          native-type="submit"
          type="primary"
          class="submit-button"
          :loading="creating"
          :disabled="!canCreate"
        >
          发起专项诊断 <ArrowRight :size="17" aria-hidden="true" />
        </el-button>
      </footer>
    </form>
    <el-dialog
      v-model="confirmationOpen"
      title="确认发起专项诊断"
      width="min(560px, 92vw)"
      :close-on-click-modal="false"
      :close-on-press-escape="!creating"
      :show-close="!creating"
    >
      <dl class="confirmation-summary">
        <div
          ><dt>已选关键词</dt><dd>{{ selected.size }} 个</dd></div
        >
        <div
          ><dt>预计采集</dt><dd>{{ captureCount }} 次</dd></div
        >
        <div
          ><dt>预计预扣</dt
          ><dd class="confirmation-power">{{
            !pricing
              ? "—"
              : totalPower > 0
                ? `${powerFormatter.format(totalPower)} 算力`
                : "免费"
          }}</dd></div
        >
        <div v-if="pricing && pricing.unit_price > 0">
          <dt>当前可用</dt
          ><dd
            >{{ powerFormatter.format(pricing.available_power ?? 0) }} 算力</dd
          >
        </div>
      </dl>
      <div class="confirmation-platforms">
        <strong>AI 平台</strong>
        <span
          v-for="platform in platformOptions.filter((item) =>
            platforms.includes(item.value),
          )"
          :key="platform.value"
        >
          <img :src="platform.icon" alt="" />{{ platform.label }}
        </span>
      </div>
      <details class="confirmation-keywords">
        <summary>查看已选关键词（{{ selected.size }}）</summary>
        <ul>
          <li v-for="[key, word] in selected" :key="key">{{ word.text }}</li>
        </ul>
      </details>
      <p
        v-if="pricingError || insufficientPower"
        class="confirmation-power"
        role="status"
      >
        {{ pricingError || "可用算力不足" }}
      </p>
      <template #footer>
        <el-button :disabled="creating" @click="confirmationOpen = false"
          >取消</el-button
        >
        <el-button
          type="primary"
          :loading="creating"
          :disabled="!canCreate"
          @click="createTask"
          >确认发起</el-button
        >
      </template>
    </el-dialog>
    <SpecialKeywordPicker
      v-model="keywordPickerOpen"
      :selected="[...selected.values()]"
      @confirm="applyKeywords"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from "vue";
import {
  ArrowDown,
  ArrowRight,
  ArrowUpRight,
  Check,
  ScanLine,
  Search,
  X,
} from "lucide-vue-next";
import {
  createSpecialTask,
  getSpecialPricing,
  getSpecialTask,
  type SpecialKeywordChoice,
  type SpecialPricing,
  type SpecialWord,
} from "@/api/biz/specialDiagnosis";

import { getLocalStoreUserInfo } from "@/utils/auth";
import SpecialKeywordPicker from "./SpecialKeywordPicker.vue";

const props = defineProps<{
  reportsAvailable: boolean;
  sourceTaskId?: number;
}>();

const emit = defineEmits<{ created: []; reports: [] }>();

const platformOptions = [
  {
    label: "豆包",
    value: "doubao",
    icon: new URL("@/assets/imgs/ai/doubao.png", import.meta.url).href,
  },
  {
    label: "DeepSeek",
    value: "deepseek",
    icon: new URL("@/assets/imgs/ai/deepseek.png", import.meta.url).href,
  },
  {
    label: "文心一言",
    value: "yiyan",
    icon: new URL("@/assets/imgs/ai/yiyan.png", import.meta.url).href,
  },
  {
    label: "通义千问",
    value: "qianwen",
    icon: new URL("@/assets/imgs/ai/qianwen.png", import.meta.url).href,
  },
  {
    label: "腾讯元宝",
    value: "yuanbao",
    icon: new URL("@/assets/imgs/ai/yuanbao.png", import.meta.url).href,
  },
  {
    label: "Kimi",
    value: "kimi",
    icon: new URL("@/assets/imgs/ai/kimi.png", import.meta.url).href,
  },
  {
    label: "智谱清言",
    value: "glm",
    icon: new URL("@/assets/imgs/ai/glm.png", import.meta.url).href,
  },
  {
    label: "纳米 AI",
    value: "nano",
    icon: new URL("@/assets/imgs/ai/nano.png", import.meta.url).href,
  },
];
const selected = ref(new Map<string, SpecialKeywordChoice>());
const platforms = ref<string[]>([]);
const keywordPickerOpen = ref(false);
const confirmationOpen = ref(false);
const sourceLoading = ref(false);
const loadedSourceTask = ref<number>();
const previewKeyword = computed(
  () => selected.value.values().next().value?.text ?? "",
);
const creating = ref(false);
const pricing = ref<SpecialPricing | null>(null);
const pricingLoading = ref(false);
const pricingError = ref("");
const captureCount = computed(
  () => selected.value.size * platforms.value.length,
);
const previewCounters = [
  { label: "关键词", count: computed(() => selected.value.size) },
  { label: "AI 平台", count: computed(() => platforms.value.length) },
  { label: "预计采集", count: captureCount },
].map(({ label, count }) => {
  const direction = ref("count-up");
  watch(
    count,
    (value, previous) => {
      direction.value = value > previous ? "count-up" : "count-down";
    },
    { flush: "sync" },
  );
  return { label, count, direction };
});
const previewStats = computed(() =>
  previewCounters.map(({ label, count, direction }) => ({
    label,
    value: count.value,
    direction: direction.value,
  })),
);
const powerFormatter = new Intl.NumberFormat("zh-CN", {
  maximumFractionDigits: 2,
});
const totalPower = computed(
  () =>
    (Math.round((pricing.value?.unit_price ?? 0) * 100) * captureCount.value) /
    100,
);
const insufficientPower = computed(
  () =>
    totalPower.value > 0 &&
    totalPower.value > (pricing.value?.available_power ?? 0),
);
const canCreate = computed(
  () =>
    !!pricing.value &&
    !sourceLoading.value &&
    !pricingLoading.value &&
    !pricingError.value &&
    captureCount.value > 0 &&
    !insufficientPower.value &&
    totalPower.value <= 99999999.99,
);
let stopped = false;

function openKeywordPicker() {
  if (!sourceLoading.value) keywordPickerOpen.value = true;
}

function toggleAllPlatforms() {
  platforms.value =
    platforms.value.length === platformOptions.length
      ? []
      : platformOptions.map((item) => item.value);
}

function applyKeywords(rows: SpecialKeywordChoice[]) {
  selected.value = new Map(rows.map((row) => [`${row.source}:${row.id}`, row]));
}

async function loadPricing() {
  if (pricingLoading.value || stopped) return;
  pricingLoading.value = true;
  pricingError.value = "";
  try {
    const { data } = await getSpecialPricing();
    if (data.code !== 0) throw data;
    if (!stopped) pricing.value = data.result;
  } catch (error: any) {
    if (!stopped) {
      pricing.value = null;
      pricingError.value = error?.err_msg || "专项诊断定价加载失败";
    }
  } finally {
    pricingLoading.value = false;
  }
}

function openConfirmation() {
  if (canCreate.value && !creating.value) confirmationOpen.value = true;
}

async function createTask() {
  if (
    !confirmationOpen.value ||
    creating.value ||
    !canCreate.value ||
    !pricing.value
  )
    return;
  creating.value = true;
  try {
    const rows = [...selected.value.values()];
    const topicIds = rows
      .filter((item) => item.source === "topic")
      .map((item) => item.id);
    const sourceWordIds = rows
      .filter((item) => item.source === "snapshot")
      .map((item) => item.id);
    const source =
      loadedSourceTask.value && sourceWordIds.length
        ? { taskId: loadedSourceTask.value, wordIds: sourceWordIds }
        : undefined;
    const ownId = Number(getLocalStoreUserInfo()?.id);
    const includeMemberTopics = rows.some(
      (item) => item.owner_id != null && Number(item.owner_id) !== ownId,
    );
    const { data } = await createSpecialTask(
      [],
      platforms.value,
      pricing.value.unit_price,
      topicIds,
      includeMemberTopics,
      source,
    );
    if (data.code !== 0) throw data;
    if (stopped) return;
    confirmationOpen.value = false;
    selected.value.clear();
    showToastOk("专项诊断已发起");
    emit("created");
  } catch (error: any) {
    if (!stopped) showToastFail(error?.err_msg || "发起专项诊断失败");
  } finally {
    creating.value = false;
    void loadPricing();
  }
}

watch(
  () => props.sourceTaskId,
  async (id, _previous, onCleanup) => {
    if (!id) {
      sourceLoading.value = false;
      return;
    }
    let cancelled = false;
    onCleanup(() => {
      cancelled = true;
    });
    sourceLoading.value = true;
    confirmationOpen.value = false;
    keywordPickerOpen.value = false;
    try {
      const { data } = await getSpecialTask(id, true);
      if (data.code !== 0) throw data;
      if (cancelled || stopped) return;
      const words: SpecialWord[] = data.result.words;
      const storedPlatforms: string[] = data.result.platforms ?? [];
      applyKeywords(
        words.map((word) => ({
          id: word.id,
          source: "snapshot",
          text: word.keyword,
          main_keyword: "",
          brand_name: word.brand,
        })),
      );
      loadedSourceTask.value = id;
      platforms.value = storedPlatforms.filter((platform) =>
        platformOptions.some((option) => option.value === platform),
      );
    } catch (error: any) {
      if (!cancelled && !stopped)
        showToastFail(error?.err_msg || "读取原诊断参数失败");
    } finally {
      if (!cancelled && !stopped) sourceLoading.value = false;
    }
  },
  { immediate: true },
);

onMounted(() => {
  void loadPricing();
});
onBeforeUnmount(() => {
  stopped = true;
});
</script>

<style scoped>
.special-launch {
  --launch-gold: #eabb58;
  --launch-gold-hover: #f6cb71;
  --launch-accent: #eabb58;
  --launch-ink: #f8f7f3;
  --launch-muted: #b9b6af;
  --launch-on-gold: #221b10;
  color: var(--launch-ink);
  min-width: 0;
}

.launch-hero {
  position: relative;
  isolation: isolate;
  overflow: hidden;
  padding: 0 clamp(20px, 4vw, 54px);
  border-radius: 20px;
  background: linear-gradient(110deg, #090909 0%, #111110 65%, #1d1a13 100%);
  color: var(--launch-ink);
}

.hero-mark {
  position: absolute;
  z-index: -1;
  inset: auto 5% -12% auto;
  color: transparent;
  font-size: clamp(120px, 22vw, 300px);
  font-weight: 680;
  line-height: 0.95;
  letter-spacing: -0.085em;
  white-space: nowrap;
  -webkit-text-stroke: 1px #eabb586b;
  user-select: none;
  pointer-events: none;
}

.hero-mark::after {
  position: absolute;
  inset: 0;
  content: "GEO";
  -webkit-text-stroke: 1px #f5c46a;
  mask-image: linear-gradient(
    108deg,
    transparent 38%,
    #000 50%,
    transparent 62%
  );
  mask-size: 250% 100%;
  mask-repeat: no-repeat;
  animation: hero-mark-sweep 7.4s linear infinite;
}

.launch-hero:focus-within .hero-mark::after {
  animation-play-state: paused;
}

@keyframes hero-mark-sweep {
  0%,
  40% {
    opacity: 0;
    mask-position: 100% 50%;
  }
  52%,
  68% {
    opacity: 0.85;
  }
  84%,
  100% {
    opacity: 0;
    mask-position: 0 50%;
  }
}

.hero-top,
.preview-head,
.workspace-heading,
.submit-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
}

.hero-top {
  min-height: 64px;
}

.hero-brand,
.report-link,
.hero-action {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}

.hero-brand {
  font-size: 14px;
  font-weight: 600;
}
.hero-brand svg {
  color: var(--launch-accent);
}

.report-link,
.select-platforms {
  padding: 4px;
  border: 0;
  background: transparent;
  font: inherit;
  cursor: pointer;
}

.report-link {
  color: #e6e3db;
  font-size: 14px;
}
.report-link:hover {
  color: var(--launch-accent);
}

.hero-main {
  display: grid;
  grid-template-columns: minmax(0, 1.15fr) minmax(320px, 0.85fr);
  align-items: center;
  gap: clamp(24px, 5vw, 76px);
  min-height: 340px;
  padding: 28px 0 36px;
}

.hero-copy {
  animation: launch-enter 480ms ease-out both;
}
.hero-copy h1 {
  margin: 0;
  font-size: clamp(38px, 4.4vw, 66px);
  font-weight: 720;
  line-height: 1.08;
  letter-spacing: -0.045em;
}

.hero-copy h1 span {
  display: block;
  margin-top: 12px;
  color: var(--launch-accent);
  font-size: clamp(22px, 3vw, 40px);
  letter-spacing: -0.035em;
}

.hero-copy p {
  max-width: 520px;
  margin: 20px 0 24px;
  color: #bcb9b0;
  font-size: 14px;
  line-height: 1.8;
}

.hero-action {
  min-height: 44px;
  border: 0;
  cursor: pointer;
  padding: 0 16px;
  border-radius: 8px;
  background: var(--launch-gold);
  color: var(--launch-on-gold);
  font-size: 14px;
  font-weight: 680;
  text-decoration: none;
  transition:
    background 180ms ease,
    color 180ms ease;
}

.hero-action:hover {
  background: var(--launch-gold-hover);
  color: var(--launch-on-gold);
}

.task-preview {
  margin: 0;
  padding: 20px;
  border-radius: 16px;
  background: rgb(25 25 24 / 96%);
  box-shadow: 0 16px 40px #0005;
  animation: launch-enter 520ms 80ms ease-out both;
}

.preview-head {
  margin-bottom: 12px;
  font-size: 13px;
  font-weight: 650;
}
.preview-head span:last-child {
  color: #bdbbb4;
  font-size: 12px;
  font-weight: 500;
}

.preview-query {
  position: relative;
  overflow: hidden;
  display: flex;
  min-height: 48px;
  align-items: center;
  gap: 10px;
  padding: 0 12px;
  border-radius: 8px;
  background: #242422;
  color: var(--launch-ink);
  font-size: 15px;
  font-weight: 650;
}

.preview-query::after {
  position: absolute;
  inset: 0 auto 0 0;
  width: 48%;
  background: linear-gradient(90deg, transparent, #eabb5826, transparent);
  content: "";
  pointer-events: none;
  animation: preview-scan 5.6s ease-in-out infinite;
}

.preview-word-enter-active,
.preview-word-leave-active {
  transition:
    opacity 140ms ease,
    transform 140ms ease;
}
.preview-word-enter-from {
  opacity: 0;
  transform: translateY(4px);
}
.preview-word-leave-to {
  opacity: 0;
  transform: translateY(-4px);
}

.preview-query svg,
.preview-query small {
  flex: none;
}
.preview-query span {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.preview-query small {
  color: var(--launch-gold);
  font-variant-numeric: tabular-nums;
}

.preview-platforms {
  display: grid;
  grid-template-columns: repeat(8, minmax(0, 1fr));
  gap: 6px;
  margin: 14px 0;
}

.preview-platforms span {
  display: grid;
  min-width: 0;
  min-height: 40px;
  place-items: center;
  border-radius: 7px;
  background: #252524;
  opacity: 0.56;
  transition:
    opacity 180ms ease,
    background 180ms ease,
    transform 180ms ease,
    box-shadow 180ms ease;
}

.preview-platforms span.is-selected {
  transform: translateY(-2px);
  background: #f6d58b;
  opacity: 1;
  --glow-rest: 0 0 12px #f5c45d64;
  --glow-peak: 0 0 22px #f5c45da6;
  box-shadow: var(--glow-rest);
  animation:
    platform-select 440ms cubic-bezier(0.2, 0.75, 0.3, 1) both,
    platform-glow 2.8s 440ms ease-in-out infinite;
}

.preview-platforms img {
  width: 20px;
  height: 20px;
  object-fit: contain;
  border-radius: 4px;
}

.preview-stats {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  margin: 0;
  padding-top: 12px;
}

.preview-stats dt {
  color: #bcb9b0;
  font-size: 12px;
}
.preview-stats dd {
  margin: 2px 0 0;
  color: var(--launch-ink);
  font-size: 25px;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
}

.preview-counter {
  display: grid;
  grid-template-areas: "counter";
  height: 1.25em;
  overflow: hidden;
  line-height: 1.25;
}

.preview-counter span {
  grid-area: counter;
}

.count-up-enter-active,
.count-up-leave-active,
.count-down-enter-active,
.count-down-leave-active {
  transition:
    transform 240ms cubic-bezier(0.22, 0.7, 0.32, 1),
    opacity 180ms ease;
}

.count-up-enter-from,
.count-down-leave-to {
  transform: translateY(100%);
  opacity: 0;
}
.count-down-enter-from,
.count-up-leave-to {
  transform: translateY(-100%);
  opacity: 0;
}

.launch-body {
  --launch-ink: #241d16;
  --launch-muted: #625950;
  --launch-surface: #fff;
  --launch-raised: #f5f5f4;
  --launch-accent: #84570e;
  --launch-selection: #faf2de;
  display: grid;
  gap: 12px;
  margin-top: 12px;
  color: var(--launch-ink);
  animation: launch-enter 400ms 90ms ease-out both;
}

.launch-workspace {
  display: grid;
  grid-template-columns: minmax(0, 1.3fr) minmax(0, 1fr);
  gap: 12px;
}

.keyword-workspace,
.platform-workspace {
  min-width: 0;
  padding: clamp(20px, 2.4vw, 32px);
  border-radius: 16px;
  background: var(--launch-surface);
  box-shadow: 0 3px 12px #18150e08;
}

.workspace-heading {
  align-items: flex-start;
  margin-bottom: 16px;
}
.workspace-heading h2 {
  margin: 0;
  color: var(--launch-ink);
  font-size: 19px;
}
.workspace-heading p {
  margin: 4px 0 0;
  color: var(--launch-muted);
  font-size: 13px;
}

.keyword-workspace,
.platform-workspace {
  padding-block-start: clamp(14px, 1.6vw, 22px);
}
.keyword-workspace .workspace-heading,
.platform-workspace .workspace-heading {
  margin-bottom: 12px;
}
.keyword-workspace .workspace-heading h2,
.platform-workspace .workspace-heading h2 {
  font-size: 17px;
}
.keyword-workspace .workspace-heading p,
.platform-workspace .workspace-heading p {
  margin-top: 3px;
  font-size: 12px;
}

.selection-count {
  flex: none;
  color: var(--launch-accent);
  font-size: 17px;
  font-weight: 650;
  font-variant-numeric: tabular-nums;
}
.selection-count span {
  color: var(--launch-muted);
  font-size: 13px;
  font-weight: 500;
}

.keyword-workspace .workspace-heading {
  flex-wrap: wrap;
  row-gap: 6px;
}
.keyword-heading-actions {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-inline-start: auto;
}
.keyword-heading-actions .selection-count {
  white-space: nowrap;
}
.open-keyword-picker {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  min-height: 28px;
  padding: 3px 8px;
  border: 0;
  border-radius: 6px;
  background: transparent;
  color: var(--launch-accent);
  font: inherit;
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
}
.open-keyword-picker svg {
  flex: none;
}
.open-keyword-picker:hover {
  background: var(--launch-selection);
}
.select-platforms {
  flex: none;
  color: var(--launch-accent);
  font-size: 13px;
}

.platform-option {
  position: relative;
  display: flex;
  align-items: center;
  gap: 8px;
  min-height: 42px;
  box-sizing: border-box;
  border-radius: 8px;
  background: var(--launch-raised);
  color: var(--launch-ink);
  cursor: pointer;
  transition:
    background 160ms ease,
    color 160ms ease,
    transform 160ms ease,
    box-shadow 160ms ease;
}

.platform-option:hover {
  background: #eeedeb;
}
.platform-option:active {
  transform: scale(0.985);
}
.platform-option.is-selected {
  background: var(--launch-selection);
  color: var(--launch-ink);
}

.platform-option::after {
  position: absolute;
  inset: -4px;
  border: 2px solid var(--launch-accent);
  border-radius: 12px;
  clip-path: inset(0 100% 0 0);
  opacity: 0;
  content: "";
  pointer-events: none;
  transition:
    clip-path 320ms cubic-bezier(0.22, 0.7, 0.32, 1),
    opacity 200ms ease;
}

.platform-option.is-selected::after {
  clip-path: inset(0);
  opacity: 1;
}

.platform-option.is-selected {
  background: #ffe8ad;
  --select-start-scale: 0.995;
  --select-peak-scale: 1.02;
  --glow-rest: 0 3px 12px #ebae3f50;
  --glow-peak: 0 3px 20px #ebae3f88;
  box-shadow: var(--glow-rest);
  animation:
    platform-select 440ms cubic-bezier(0.2, 0.75, 0.3, 1) both,
    platform-glow 2.8s 440ms ease-in-out infinite;
}

.platform-option input {
  position: absolute;
  width: 1px;
  height: 1px;
  margin: 0;
  opacity: 0;
}

.platform-option:has(input:focus-visible),
button:focus-visible {
  outline: 2px solid var(--launch-accent);
  outline-offset: 2px;
}

.platform-option:has(input:focus-visible) {
  outline-offset: 6px;
}

.launch-hero button:focus-visible,
.hero-action:focus-visible {
  outline-color: var(--launch-accent);
}

.option-mark {
  display: grid;
  width: 18px;
  height: 18px;
  flex: none;
  place-items: center;
  border-radius: 5px;
  background: #e7e5e1;
  color: transparent;
}

.is-selected > .option-mark {
  background: var(--launch-gold);
  color: var(--launch-on-gold);
  animation: option-check 240ms cubic-bezier(0.2, 0.7, 0.35, 1.35) both;
}

.platform-option > span:not(.option-mark) {
  flex: 1;
  min-width: 0;
  overflow-wrap: anywhere;
}

.confirmation-summary {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px 18px;
  margin: 0 0 16px;
}
.confirmation-summary dt {
  color: var(--el-text-color-secondary);
  font-size: 13px;
}
.confirmation-summary dd {
  margin: 3px 0 0;
  font-size: 16px;
  font-weight: 650;
}
.confirmation-power {
  color: var(--el-color-danger);
}
.confirmation-platforms {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px 12px;
}
.confirmation-platforms span {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}
.confirmation-platforms img {
  width: 16px;
  height: 16px;
  object-fit: contain;
}
.confirmation-keywords {
  margin-top: 14px;
}
.confirmation-keywords summary {
  color: var(--el-color-primary);
  cursor: pointer;
}
.confirmation-keywords ul {
  max-height: min(28dvh, 200px);
  overflow: auto;
  margin: 8px 0 0;
  padding-inline-start: 22px;
}
.confirmation-keywords li {
  padding-block: 2px;
  overflow-wrap: anywhere;
}

.keyword-workspace.is-empty {
  display: flex;
  flex-direction: column;
  min-height: 132px;
}
.keyword-empty-state {
  display: flex;
  align-items: center;
  gap: 6px;
  align-self: center;
  margin: auto 0;
  padding: 0;
  border: 0;
  background: transparent;
  color: var(--launch-muted);
  font: inherit;
  font-size: 13px;
  cursor: pointer;
}
.keyword-empty-state strong,
.keyword-empty-state svg {
  color: var(--launch-accent);
}
.keyword-empty-state:hover strong {
  text-decoration: underline;
  text-underline-offset: 3px;
}

.selected-keywords {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  max-height: 90px;
  overflow: auto;
  margin-top: 10px;
  padding: 2px;
}
.selected-keywords button {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  max-width: 100%;
  padding: 4px 8px;
  border: 0;
  border-radius: 5px;
  background: var(--launch-selection);
  color: var(--launch-accent);
  font: inherit;
  font-size: 12px;
  cursor: pointer;
}
.selected-keywords button span {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.selected-keywords svg {
  flex: none;
}

.platform-picker {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(140px, 1fr));
  gap: 14px;
  padding: 4px;
  margin: -4px;
}
.platform-option {
  min-height: 52px;
  padding: 0 10px;
  font-size: 13px;
  font-weight: 650;
}
.platform-option img {
  width: 25px;
  height: 25px;
  object-fit: contain;
  border-radius: 5px;
}

.submit-row {
  min-height: 76px;
  padding: 14px clamp(20px, 2.4vw, 32px);
  border-radius: 16px;
  background: var(--launch-surface);
  box-shadow: 0 3px 12px #18150e08;
  flex-wrap: wrap;
}
.pricing-summary {
  display: grid;
  gap: 4px;
  font-size: 14px;
}
.pricing-metrics {
  display: flex;
  align-items: flex-start;
  flex-wrap: wrap;
  gap: 10px clamp(22px, 3vw, 46px);
  margin: 0;
}
.pricing-metrics dt {
  color: var(--launch-muted);
  font-size: 12px;
}
.pricing-metrics dd {
  margin: 3px 0 0;
  white-space: nowrap;
}
.pricing-metrics dd strong {
  font-size: 22px;
  line-height: 1.2;
  font-weight: 720;
  font-variant-numeric: tabular-nums;
}
.pricing-metrics dd span {
  font-size: 12px;
}
.pricing-metrics .balance-warning {
  margin-left: 6px;
}
.error-text {
  color: var(--el-color-danger);
}
.submit-button {
  --el-button-text-color: var(--launch-on-gold);
  --el-button-hover-text-color: var(--launch-on-gold);
  --el-button-bg-color: var(--launch-gold);
  --el-button-border-color: var(--launch-gold);
  --el-button-hover-bg-color: var(--launch-gold-hover);
  --el-button-hover-border-color: var(--launch-gold-hover);
  --el-button-disabled-text-color: #786b5a;
  --el-button-disabled-bg-color: #f1ede6;
  --el-button-disabled-border-color: #f1ede6;
  min-height: 42px;
  font-weight: 650;
}
.submit-button svg {
  margin-left: 8px;
}

@keyframes preview-scan {
  0%,
  42% {
    opacity: 0;
    transform: translateX(-105%);
  }
  50% {
    opacity: 1;
  }
  75%,
  100% {
    opacity: 0;
    transform: translateX(235%);
  }
}

@keyframes platform-select {
  0% {
    scale: var(--select-start-scale, 0.96);
    box-shadow: var(--glow-rest);
  }
  36% {
    scale: var(--select-peak-scale, 1.07);
    box-shadow: 0 0 24px #f5c45dde;
  }
  100% {
    scale: 1;
    box-shadow: var(--glow-rest);
  }
}

@keyframes platform-glow {
  0%,
  100% {
    box-shadow: var(--glow-rest);
  }
  50% {
    box-shadow: var(--glow-peak);
  }
}

@keyframes option-check {
  from {
    transform: scale(0.78);
  }
  to {
    transform: scale(1);
  }
}

@keyframes launch-enter {
  from {
    opacity: 0;
    transform: translateY(10px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

@media (max-width: 860px) {
  .hero-main,
  .launch-workspace {
    grid-template-columns: minmax(0, 1fr);
  }
  .hero-main {
    min-height: 0;
    gap: 20px;
  }
  .hero-mark {
    inset-block-end: -7%;
    font-size: clamp(96px, 27vw, 184px);
  }
}

@media (prefers-reduced-motion: reduce) {
  .preview-platforms span.is-selected,
  .platform-option.is-selected {
    animation: none;
  }
  .hero-copy,
  .task-preview,
  .launch-body,
  .preview-query::after,
  .is-selected > .option-mark {
    animation: none;
  }
  .preview-query::after,
  .hero-mark::after {
    display: none;
  }
  .preview-platforms span,
  .hero-action,
  .platform-option,
  .platform-option::after,
  .preview-word-enter-active,
  .preview-word-leave-active,
  .count-up-enter-active,
  .count-up-leave-active,
  .count-down-enter-active,
  .count-down-leave-active {
    transition: none;
  }
  .preview-platforms span.is-selected,
  .platform-option:active {
    transform: none;
  }
}
</style>
