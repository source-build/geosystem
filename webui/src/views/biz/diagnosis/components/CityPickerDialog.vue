<template>
  <el-dialog
    :model-value="modelValue"
    title="选择城市"
    width="min(900px, calc(100vw - 32px))"
    align-center
    append-to-body
    destroy-on-close
    class="city-picker-dialog"
    @update:model-value="emit('update:modelValue', $event)"
  >
    <div class="city-picker">
      <div class="city-picker-toolbar">
        <el-input
          v-model="query"
          class="city-picker-search"
          placeholder="搜索城市名称、拼音或行政代码"
          aria-label="搜索城市名称、拼音或行政代码"
          clearable
          @input="resetSearchPosition"
        >
          <template #prefix
            ><el-icon><Search /></el-icon
          ></template>
        </el-input>
        <button
          v-if="locationName"
          class="city-picker-location"
          type="button"
          :disabled="!locatedCity"
          @click="locatedCity && chooseCity(locatedCity.code)"
        >
          <el-icon><Location /></el-icon>
          <span>当前定位城市：{{ locationName }}</span>
        </button>
        <span class="city-picker-count">{{
          query.trim()
            ? `找到 ${visibleCities.length} 个城市`
            : `共 ${cities.length} 个城市`
        }}</span>
      </div>

      <nav class="city-picker-index" aria-label="城市拼音索引">
        <button
          v-for="letter in letters"
          :key="letter"
          type="button"
          :disabled="!availableLetters.has(letter)"
          :class="{ 'is-active': currentLetter === letter }"
          :aria-current="currentLetter === letter ? 'true' : undefined"
          @click="jumpToLetter(letter)"
          >{{ letter }}</button
        >
      </nav>

      <div
        ref="resultsRef"
        class="city-picker-results"
        @scroll="syncActiveLetter"
      >
        <div v-if="loadError" class="city-picker-empty" role="status">
          城市列表加载失败
          <el-button type="primary" link @click="emit('retry')"
            >重试加载</el-button
          >
        </div>
        <div v-else-if="loading" class="city-picker-empty" role="status"
          >城市加载中...</div
        >
        <div v-else-if="!cities.length" class="city-picker-empty" role="status"
          >暂无可选城市</div
        >
        <div
          v-else-if="!visibleCities.length"
          class="city-picker-empty"
          role="status"
          >没有找到匹配的城市</div
        >
        <div v-else class="city-picker-groups">
          <section
            v-for="group in visibleGroups"
            :key="group.letter"
            class="city-picker-group"
            :data-letter="group.letter"
          >
            <h3>{{ group.letter }}</h3>
            <div class="city-picker-grid">
              <button
                v-for="city in group.cities"
                :key="city.code"
                type="button"
                :class="{ 'is-selected': selectedCode === city.code }"
                :aria-pressed="selectedCode === city.code"
                @click="chooseCity(city.code)"
                >{{ city.name }}</button
              >
            </div>
          </section>
        </div>
      </div>
    </div>
  </el-dialog>
</template>

<script setup lang="ts" name="CityPickerDialog">
import type { OpenCity } from "@/api/city";
import { queryIpLocation } from "@/api/ip";

interface Props {
  modelValue: boolean;
  cities: OpenCity[];
  selectedCode: number | null;
  loading: boolean;
  loadError: boolean;
}

const props = defineProps<Props>();
const emit = defineEmits<{
  (e: "update:modelValue", value: boolean): void;
  (e: "select", code: number): void;
  (e: "retry"): void;
}>();

const letters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ".split("");
const query = ref("");
const activeLetter = ref("");
const resultsRef = ref<HTMLElement | null>(null);
const locationName = ref("");
const ipLoading = ref(false);
const locatedCity = computed(() => {
  const name = locationName.value.replace(/市$/, "");
  if (!name) return null;
  return (
    props.cities.find((city) => city.name.replace(/市$/, "") === name) || null
  );
});

const sortedCities = computed(() =>
  [...props.cities].sort((a, b) => a.pinyin.localeCompare(b.pinyin)),
);
const availableLetters = computed(
  () => new Set(props.cities.map((city) => city.pinyin[0].toUpperCase())),
);
const visibleCities = computed(() => {
  const keyword = query.value.trim().toLowerCase();
  if (!keyword) return sortedCities.value;
  return sortedCities.value.filter(
    (city) =>
      city.name.includes(keyword) ||
      city.pinyin.toLowerCase().includes(keyword) ||
      String(city.code).startsWith(keyword),
  );
});
const visibleGroups = computed(() => {
  const groups = new Map<string, OpenCity[]>();
  for (const city of visibleCities.value) {
    const letter = city.pinyin[0].toUpperCase();
    const group = groups.get(letter);
    if (group) group.push(city);
    else groups.set(letter, [city]);
  }
  return letters.flatMap((letter) => {
    const cities = groups.get(letter);
    return cities ? [{ letter, cities }] : [];
  });
});
const currentLetter = computed(() =>
  query.value.trim()
    ? ""
    : activeLetter.value || visibleGroups.value[0]?.letter || "",
);

watch(
  () => props.modelValue,
  (open) => {
    if (!open) return;
    query.value = "";
    activeLetter.value = "";
    if (resultsRef.value) resultsRef.value.scrollTop = 0;
    if (!locationName.value && !ipLoading.value) loadIpLocation();
  },
);

async function loadIpLocation() {
  ipLoading.value = true;
  try {
    const { data: response } = await queryIpLocation();
    const city =
      response.code === 0 ? String(response.result?.city || "").trim() : "";
    locationName.value = city === "0" ? "" : city;
  } catch {
    locationName.value = "";
  } finally {
    ipLoading.value = false;
  }
}

function resetSearchPosition() {
  activeLetter.value = "";
  if (resultsRef.value) resultsRef.value.scrollTop = 0;
}

async function jumpToLetter(letter: string) {
  query.value = "";
  activeLetter.value = letter;
  await nextTick();
  const list = resultsRef.value;
  const group = list?.querySelector<HTMLElement>(`[data-letter="${letter}"]`);
  if (list && group) {
    list.scrollTo({
      top: group.offsetTop,
      behavior: window.matchMedia("(prefers-reduced-motion: reduce)").matches
        ? "auto"
        : "smooth",
    });
  }
}

function syncActiveLetter() {
  const list = resultsRef.value;
  if (!list || query.value.trim()) return;
  const groups = list.querySelectorAll<HTMLElement>(".city-picker-group");
  let letter = groups[0]?.dataset.letter ?? "";
  for (const group of groups) {
    if (group.offsetTop > list.scrollTop + 16) break;
    letter = group.dataset.letter ?? letter;
  }
  activeLetter.value = letter;
}

function chooseCity(code: number) {
  emit("select", code);
  emit("update:modelValue", false);
}
</script>

<style lang="scss" scoped>
.city-picker {
  display: flex;
  flex-direction: column;
  gap: 14px;
  min-height: 0;

  button {
    font: inherit;
    cursor: pointer;
  }

  .city-picker-toolbar {
    display: flex;
    align-items: center;
    gap: 16px;

    .city-picker-search {
      width: min(360px, 100%);
    }
    .city-picker-location {
      display: inline-flex;
      align-items: center;
      gap: 4px;
      flex: 0 0 auto;
      padding: 4px 0;
      border: 0;
      background: transparent;
      color: var(--el-color-primary);
      font-size: 13px;
      white-space: nowrap;
      transition: color 0.2s ease;

      &:hover:not(:disabled) {
        color: var(--el-color-primary-dark-2);
      }
      &:disabled {
        color: var(--el-text-color-secondary);
        cursor: default;
      }
      &:focus-visible {
        outline: 2px solid var(--el-color-primary);
        outline-offset: 2px;
      }
    }
    .city-picker-count {
      margin-left: auto;
      color: var(--el-text-color-secondary);
      font-size: 12px;
      white-space: nowrap;
    }
  }

  .city-picker-index {
    display: flex;
    gap: 2px;
    overflow-x: auto;
    padding: 3px 0 10px;
    border-bottom: 1px solid var(--el-border-color-lighter);
    scrollbar-width: thin;

    button {
      flex: 1 0 26px;
      min-width: 26px;
      height: 30px;
      padding: 0;
      border: 0;
      border-radius: 6px;
      background: transparent;
      color: var(--el-color-primary);
      font-size: 12px;
      font-weight: 600;

      &:hover:not(:disabled),
      &.is-active {
        background: var(--el-color-primary-light-9);
      }
      &:disabled {
        color: var(--el-text-color-placeholder);
        cursor: default;
        opacity: 0.45;
      }
      &:focus-visible {
        outline: 2px solid var(--el-color-primary);
        outline-offset: 1px;
      }
    }
  }

  .city-picker-results {
    position: relative;
    min-height: 200px;
    max-height: min(58vh, 540px);
    overflow-y: auto;
    scrollbar-width: thin;
    scrollbar-color: var(--el-border-color-darker) transparent;
  }

  .city-picker-empty {
    padding: 64px 12px;
    color: var(--el-text-color-secondary);
    font-size: 13px;
    text-align: center;
  }

  .city-picker-group {
    display: grid;
    grid-template-columns: 28px minmax(0, 1fr);
    gap: 10px;
    padding: 12px 0;
    border-bottom: 1px solid var(--el-border-color-lighter);

    &:first-child {
      padding-top: 2px;
    }
    &:last-child {
      border-bottom: 0;
    }

    h3 {
      margin: 0;
      padding-top: 5px;
      color: var(--el-color-primary);
      font-size: 14px;
      font-weight: 700;
    }
  }

  .city-picker-grid {
    display: flex;
    flex-wrap: wrap;
    align-items: flex-start;
    gap: 3px 12px;

    button {
      max-width: 100%;
      min-height: 30px;
      padding: 4px 7px;
      border: 0;
      background: transparent;
      color: var(--el-text-color-primary);
      font-size: 13px;
      text-align: left;
      overflow-wrap: anywhere;
      white-space: normal;
      transition: color 0.2s ease;

      &:hover,
      &.is-selected {
        color: var(--el-color-primary);
      }
      &.is-selected {
        font-weight: 600;
      }
      &:focus-visible {
        outline: 2px solid var(--el-color-primary);
        outline-offset: 1px;
      }
    }
  }
}

@media (max-width: 600px) {
  .city-picker {
    gap: 10px;
    .city-picker-toolbar {
      flex-wrap: wrap;
      gap: 8px;
      .city-picker-search {
        flex: 1 1 160px;
        min-width: 0;
      }
    }
    .city-picker-index button {
      flex: 0 0 30px;
    }
    .city-picker-results {
      max-height: 60vh;
    }
    .city-picker-grid {
      gap: 2px 8px;
    }
  }
}

@media (prefers-reduced-motion: reduce) {
  .city-picker-grid button,
  .city-picker-location {
    transition: none;
  }
}
</style>
