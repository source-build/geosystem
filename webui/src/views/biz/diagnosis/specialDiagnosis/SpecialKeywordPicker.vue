<template>
  <el-dialog
    v-model="open"
    title="选择诊断选词"
    width="min(1080px, 94vw)"
    top="8vh"
    class="special-keyword-dialog"
  >
    <form class="picker-toolbar" @submit.prevent="search">
      <el-select
        v-model="keywordId"
        clearable
        filterable
        remote
        :remote-method="loadMainWords"
        :loading="loadingMain"
        placeholder="全部主关键词"
        aria-label="按主关键词筛选"
        @visible-change="openMainWords"
        @change="search"
      >
        <el-option
          v-for="word in mainOptions"
          :key="word.id"
          :label="word.main_keyword"
          :value="word.id"
        />
      </el-select>
      <el-input
        v-model="query"
        clearable
        :maxlength="255"
        placeholder="搜索选词内容"
        aria-label="搜索选词内容"
        @clear="search"
      />
      <el-button native-type="submit" :icon="Search">搜索</el-button>
      <el-checkbox
        v-if="tenantScope"
        v-model="ownOnly"
        class="picker-own-only"
        size="small"
        @change="changeScope"
      >
        只看自己
      </el-checkbox>
    </form>

    <div class="picker-body">
      <section class="picker-results">
        <div class="picker-results-bar">
          <span
            >可选选词 <b>{{ total.toLocaleString() }}</b> 条</span
          >
        </div>
        <div ref="listViewport" v-loading="loading" class="picker-list">
          <table class="picker-table" aria-label="诊断选词">
            <colgroup
              ><col class="picker-check-column" /><col /><col
                class="picker-meta-column" /><col
                class="picker-meta-column" /><col
                v-if="tenantScope"
                class="picker-owner-column" /><col class="picker-time-column"
            /></colgroup>
            <thead>
              <tr>
                <th scope="col" aria-label="选择状态">
                  <button
                    type="button"
                    role="checkbox"
                    class="picker-check picker-page-check"
                    :aria-checked="
                      allPageSelected
                        ? 'true'
                        : selectedOnPage > 0
                          ? 'mixed'
                          : 'false'
                    "
                    :disabled="
                      loading ||
                      !rows.length ||
                      (draft.size >= 100 && selectedOnPage === 0)
                    "
                    :aria-label="clearPageOnClick ? '取消本页选择' : '选中本页'"
                    @click="togglePage"
                  >
                    <Minus
                      v-if="selectedOnPage > 0 && !allPageSelected"
                      :size="13"
                      :stroke-width="2.8"
                      aria-hidden="true"
                    />
                    <Check
                      v-else
                      :size="13"
                      :stroke-width="2.8"
                      aria-hidden="true"
                    />
                  </button>
                </th>
                <th scope="col">选词</th>
                <th scope="col">所属主关键词</th>
                <th scope="col">目标品牌</th>
                <th v-if="tenantScope" scope="col">归属人</th>
                <th scope="col">创建时间</th>
              </tr>
            </thead>
            <tbody>
              <tr v-if="!rows.length && !loading">
                <td
                  :colspan="tenantScope ? 6 : 5"
                  class="picker-empty"
                  role="status"
                  >{{ error || "没有符合条件的选词" }}</td
                >
              </tr>
              <tr
                v-for="row in rows"
                :key="row.id"
                class="picker-row"
                :class="{ 'is-selected': !!selectedKey(row) }"
                @click="selectRow(row)"
              >
                <td
                  ><span class="picker-check" aria-hidden="true"
                    ><Check :size="13" :stroke-width="2.8" /></span
                ></td>
                <td>
                  <button
                    type="button"
                    class="picker-row-text"
                    :aria-pressed="!!selectedKey(row)"
                    :disabled="
                      loading || (draft.size >= 100 && !selectedKey(row))
                    "
                    :title="row.text"
                    @click.stop="selectRow(row)"
                    >{{ row.text }}</button
                  >
                </td>
                <td class="picker-meta" :title="row.main_keyword">{{
                  row.main_keyword
                }}</td>
                <td class="picker-meta" :title="row.brand_name">{{
                  row.brand_name || "—"
                }}</td>
                <td
                  v-if="tenantScope"
                  class="picker-meta"
                  :title="ownerLabel(row)"
                  >{{ ownerLabel(row) }}</td
                >
                <td class="picker-meta picker-time">{{
                  row.created_at
                    ? dayjs(row.created_at).format("YYYY-MM-DD HH:mm")
                    : "—"
                }}</td>
              </tr>
            </tbody>
          </table>
        </div>
        <div class="picker-pagination">
          <span>第 {{ total ? page : 0 }} / {{ pageCount }} 页</span>
          <el-pagination
            :current-page="page"
            :page-size="pageSize"
            :page-sizes="[10, 20, 50, 100]"
            :total="total"
            :disabled="loading"
            :pager-count="5"
            layout="sizes, prev, pager, next"
            small
            @update:current-page="changePage"
            @update:page-size="changePageSize"
          />
        </div>
      </section>

      <aside class="picker-selected" aria-label="已选词条">
        <div class="picker-results-bar">
          <strong aria-live="polite"
            >已选选词 <b>{{ draft.size }}</b><small> / 100</small></strong
          >
          <el-button
            link
            size="small"
            :disabled="!draft.size"
            @click="draft.clear()"
            >清空</el-button
          >
        </div>
        <el-input
          v-model="selectedQuery"
          class="picker-selected-search"
          size="small"
          clearable
          :prefix-icon="Search"
          placeholder="搜索已选选词"
          aria-label="搜索已选选词"
        />
        <ul v-if="visibleSelected.length">
          <li v-for="row in visibleSelected" :key="choiceKey(row)">
            <span class="picker-selected-copy" :title="row.text">{{
              row.text
            }}</span>
            <el-button
              link
              :aria-label="`移除 ${row.text}`"
              @click="toggle(row)"
              ><X :size="15"
            /></el-button>
          </li>
        </ul>
        <p v-else class="picker-empty picker-selected-empty">{{
          draft.size ? "没有匹配的已选选词" : "尚未选择选词"
        }}</p>
      </aside>
    </div>
    <template #footer>
      <el-button @click="open = false">取消</el-button>
      <el-button type="primary" @click="confirm">确认选择</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import dayjs from "dayjs";
import { getLocalStoreUserInfo } from "@/utils/auth";
import { computed, ref, watch } from "vue";
import { Check, Minus, Search, X } from "lucide-vue-next";
import {
  listSpecialKeywords,
  type SpecialKeywordChoice,
} from "@/api/biz/specialDiagnosis";

const props = defineProps<{
  modelValue: boolean;
  selected: SpecialKeywordChoice[];
}>();
const emit = defineEmits<{
  "update:modelValue": [boolean];
  confirm: [SpecialKeywordChoice[]];
}>();
const open = computed({
  get: () => props.modelValue,
  set: (value: boolean) => emit("update:modelValue", value),
});
const currentUser = getLocalStoreUserInfo();
const tenantScope = ref(false);
const ownOnly = ref(false);
const rows = ref<SpecialKeywordChoice[]>([]);
const listViewport = ref<HTMLElement>();
const draft = ref(new Map<string, SpecialKeywordChoice>());
const selectedQuery = ref("");
const visibleSelected = computed(() => {
  const text = selectedQuery.value.trim().toLowerCase();
  return [...draft.value.values()].filter((row) =>
    row.text.toLowerCase().includes(text),
  );
});
const mainOptions = ref<Array<{ id: number; main_keyword: string }>>([]);
const loadingMain = ref(false);
const loading = ref(false);
const error = ref("");
const keywordId = ref<number>();
const query = ref("");
const appliedQuery = ref("");
const page = ref(1);
const total = ref(0);
const pageSize = ref(100);
const pageCount = computed(() => Math.ceil(total.value / pageSize.value));
let rowsRequest = 0;
let mainRequest = 0;

const choiceKey = (row: SpecialKeywordChoice) => `${row.source}:${row.id}`;
const snapshotMatches = computed(() => {
  const signature = (row: SpecialKeywordChoice) =>
    JSON.stringify([row.text.trim(), row.brand_name?.trim() || ""]);
  const snapshots = new Map<string, string[]>();
  for (const [key, row] of draft.value) {
    if (row.source !== "snapshot") continue;
    const identity = signature(row);
    const keys = snapshots.get(identity) ?? [];
    keys.push(key);
    snapshots.set(identity, keys);
  }
  const matched = new Map<string, string>();
  for (const row of rows.value) {
    const key = choiceKey(row);
    if (draft.value.has(key)) continue;
    const snapshot = snapshots.get(signature(row))?.shift();
    if (snapshot) matched.set(key, snapshot);
  }
  return matched;
});

function selectedKey(row: SpecialKeywordChoice) {
  const key = choiceKey(row);
  return draft.value.has(key) ? key : snapshotMatches.value.get(key);
}

const selectedOnPage = computed(
  () => rows.value.filter((row) => selectedKey(row)).length,
);
const allPageSelected = computed(
  () => rows.value.length > 0 && selectedOnPage.value === rows.value.length,
);
const clearPageOnClick = computed(
  () => allPageSelected.value || draft.value.size >= 100,
);

watch(open, (visible) => {
  if (!visible) {
    ++rowsRequest;
    ++mainRequest;
    loading.value = false;
    loadingMain.value = false;
    return;
  }
  selectedQuery.value = "";
  draft.value = new Map(props.selected.map((row) => [choiceKey(row), row]));
  void loadRows();
});

function search() {
  appliedQuery.value = query.value.trim();
  page.value = 1;
  void loadRows();
}

function changeScope() {
  ++mainRequest;
  loadingMain.value = false;
  keywordId.value = undefined;
  mainOptions.value = [];
  search();
}

function changePage(value: number) {
  if (value === page.value) return;
  page.value = value;
  void loadRows();
}

function changePageSize(value: number) {
  if (value === pageSize.value) return;
  pageSize.value = value;
  page.value = 1;
  void loadRows();
}

async function loadRows() {
  const request = ++rowsRequest;
  loading.value = true;
  error.value = "";
  try {
    const { data } = await listSpecialKeywords({
      page: page.value,
      page_size: pageSize.value,
      source: "topic",
      own_only: ownOnly.value || undefined,
      keyword_id: keywordId.value || undefined,
      content: appliedQuery.value,
    });
    if (!open.value || request !== rowsRequest) return;
    if (data.code !== 0) throw data;

    const items: Array<{
      id: number;
      main_keyword: string;
      brand_name?: string;
      content?: string;
      owner_id?: number;
      owner_name?: string;
      created_at?: string | null;
    }> = data.result.rows;
    if (items.some((item) => typeof item.content !== "string")) {
      rows.value = [];
      total.value = 0;
      error.value = "选词数据暂不可用，请更新 GEO API 后重试";
      return;
    }
    rows.value = items.flatMap((item): SpecialKeywordChoice[] => {
      const text = item.content?.trim();
      if (!text) return [];
      return [
        {
          id: item.id,
          source: "topic",
          text,
          main_keyword: item.main_keyword,
          brand_name: item.brand_name,
          owner_id: item.owner_id,
          owner_name: item.owner_name,
          created_at: item.created_at,
        },
      ];
    });
    tenantScope.value = data.result.tenant_scope === true;
    total.value = data.result.total;
    const lastPage = Math.max(1, pageCount.value);
    if (page.value > lastPage) {
      changePage(lastPage);
      return;
    }
    if (listViewport.value) listViewport.value.scrollTop = 0;
  } catch (failure: any) {
    if (!open.value || request !== rowsRequest) return;
    rows.value = [];
    total.value = 0;
    error.value = failure?.err_msg || "词库加载失败";
  } finally {
    if (request === rowsRequest) loading.value = false;
  }
}

function ownerLabel(row: SpecialKeywordChoice) {
  if (!row.owner_id) return "—";
  if (Number(row.owner_id) === Number(currentUser?.id)) return "我";
  return row.owner_name || `用户 ${row.owner_id}`;
}

function openMainWords(visible: boolean) {
  if (visible) void loadMainWords("");
}

async function loadMainWords(text: string) {
  const request = ++mainRequest;
  loadingMain.value = true;
  try {
    const { data } = await listSpecialKeywords({
      page: 1,
      page_size: 50,
      source: "keyword",
      own_only: ownOnly.value || undefined,
      main_keyword: text.trim(),
    });
    if (!open.value || request !== mainRequest) return;
    if (data.code !== 0) throw data;
    const current = mainOptions.value.find(
      (word) => word.id === keywordId.value,
    );
    mainOptions.value = data.result.rows;
    if (current && !mainOptions.value.some((word) => word.id === current.id)) {
      mainOptions.value.unshift(current);
    }
  } catch (failure: any) {
    if (open.value && request === mainRequest)
      showToastFail(failure?.err_msg || "主词加载失败");
  } finally {
    if (request === mainRequest) loadingMain.value = false;
  }
}

function toggle(row: SpecialKeywordChoice) {
  const key = selectedKey(row);
  if (key) draft.value.delete(key);
  else if (draft.value.size < 100) draft.value.set(choiceKey(row), row);
}

function selectRow(row: SpecialKeywordChoice) {
  if (!loading.value) toggle(row);
}

function togglePage() {
  if (loading.value) return;

  if (clearPageOnClick.value) {
    const keys = rows.value.map(selectedKey);
    for (const key of keys) {
      if (key) draft.value.delete(key);
    }
    return;
  }

  for (const row of rows.value) {
    if (draft.value.size >= 100) break;
    if (!selectedKey(row)) draft.value.set(choiceKey(row), row);
  }
}

function confirm() {
  emit("confirm", [...draft.value.values()]);
  open.value = false;
}
</script>

<style scoped>
.picker-toolbar {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
}
.picker-toolbar :deep(.el-select) {
  flex: 0 1 210px;
}
.picker-own-only {
  margin: 0 0 0 4px;
  white-space: nowrap;
}
.picker-toolbar > :deep(.el-input) {
  flex: 0 1 280px;
  min-width: 0;
}
.picker-body {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(176px, 23%);
  gap: 18px;
}
.picker-results,
.picker-selected {
  min-width: 0;
}
.picker-results-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  min-height: 30px;
  font-size: 13px;
  font-variant-numeric: tabular-nums;
}
.picker-results-bar b {
  color: var(--el-text-color-primary);
  font-weight: 700;
}
.picker-selected strong b {
  color: var(--el-color-primary);
  font-size: 16px;
}
.picker-selected strong small {
  color: var(--el-text-color-secondary);
  font-size: 12px;
  font-weight: 500;
}
.picker-list {
  min-height: 120px;
  max-height: min(55dvh, 620px);
  overflow: auto;
}
.picker-table {
  width: 100%;
  table-layout: fixed;
  border-spacing: 0;
}
.picker-check-column {
  width: 34px;
}
.picker-meta-column {
  width: 17%;
}
.picker-time-column {
  width: 128px;
}
.picker-time {
  font-variant-numeric: tabular-nums;
}
.picker-owner-column {
  width: 14%;
}
.picker-page-check {
  padding: 0;
  border: 0;
  cursor: pointer;
}
.picker-page-check:disabled {
  opacity: 0.55;
  cursor: default;
}
.picker-page-check:focus-visible {
  outline: 2px solid var(--el-color-primary);
  outline-offset: 2px;
}
.picker-table th,
.picker-table td {
  padding: 0 8px;
  text-align: left;
}
.picker-table th {
  position: sticky;
  top: 0;
  z-index: 1;
  height: 30px;
  background: var(--el-bg-color-overlay);
  color: var(--el-text-color-secondary);
  font-size: 12px;
  font-weight: 600;
}
.picker-row td {
  height: 34px;
}
.picker-row {
  cursor: pointer;
}
.picker-row-text {
  display: block;
  width: 100%;
  padding: 4px 0;
  border: 0;
  background: none;
  color: var(--el-text-color-primary);
  cursor: inherit;
  font: inherit;
  text-align: left;
}
.picker-row-text:focus-visible {
  outline: 2px solid var(--el-color-primary);
  outline-offset: 2px;
}
.picker-row-text:disabled {
  color: var(--el-text-color-secondary);
  cursor: default;
}
.picker-row:hover .picker-row-text:not(:disabled),
.picker-row.is-selected .picker-row-text {
  color: var(--el-color-primary);
}
.picker-row-text {
  font-size: 12px;
  line-height: 1.45;
  font-weight: 500;
  overflow-wrap: anywhere;
}
.picker-meta {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.picker-meta {
  color: var(--el-text-color-secondary);
  font-size: 12px;
}
.picker-check {
  display: grid;
  width: 18px;
  height: 18px;
  place-items: center;
  border-radius: 6px;
  background: var(--el-fill-color-dark);
  color: var(--el-color-white);
  transition: background-color 160ms ease;
}
.picker-check :deep(svg) {
  opacity: 0;
}
:is(
  .picker-row.is-selected .picker-check,
  .picker-page-check[aria-checked="true"],
  .picker-page-check[aria-checked="mixed"]
) {
  background: var(--el-color-primary);
  animation: picker-check-pop 220ms ease-out;
}
:is(
    .picker-row.is-selected .picker-check,
    .picker-page-check[aria-checked="true"],
    .picker-page-check[aria-checked="mixed"]
  )
  :deep(svg) {
  opacity: 1;
}
:is(
    .picker-row.is-selected .picker-check,
    .picker-page-check[aria-checked="true"],
    .picker-page-check[aria-checked="mixed"]
  )
  :deep(polyline),
:is(
    .picker-row.is-selected .picker-check,
    .picker-page-check[aria-checked="true"],
    .picker-page-check[aria-checked="mixed"]
  )
  :deep(path) {
  stroke-dasharray: 24;
  animation: picker-check-draw 200ms ease-out;
}
@keyframes picker-check-pop {
  35% {
    transform: scale(0.88);
  }
  70% {
    transform: scale(1.1);
  }
}
@keyframes picker-check-draw {
  from {
    stroke-dashoffset: 24;
  }
  to {
    stroke-dashoffset: 0;
  }
}
@media (prefers-reduced-motion: reduce) {
  .picker-check {
    transition: none;
  }
  :is(
    .picker-row.is-selected .picker-check,
    .picker-page-check[aria-checked="true"],
    .picker-page-check[aria-checked="mixed"]
  ),
  :is(
      .picker-row.is-selected .picker-check,
      .picker-page-check[aria-checked="true"],
      .picker-page-check[aria-checked="mixed"]
    )
    :deep(polyline),
  :is(
      .picker-row.is-selected .picker-check,
      .picker-page-check[aria-checked="true"],
      .picker-page-check[aria-checked="mixed"]
    )
    :deep(path) {
    animation: none;
  }
}
.picker-selected {
  padding-inline-start: 16px;
  border-inline-start: 1px solid var(--el-border-color-extra-light);
}
.picker-selected ul {
  max-height: min(55dvh, 620px);
  overflow: auto;
  margin: 0;
  padding: 0;
  list-style: none;
}
.picker-list,
.picker-selected ul {
  scrollbar-width: none;
}
.picker-list::-webkit-scrollbar,
.picker-selected ul::-webkit-scrollbar {
  display: none;
}
.picker-selected li {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 6px 2px;
  color: var(--el-text-color-primary);
  font-size: 13px;
}
.picker-selected-search {
  margin: 2px 0 4px;
}
.picker-selected-copy {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.picker-selected li :deep(.el-button) {
  min-width: 24px;
  min-height: 24px;
}
.picker-empty {
  margin: 0;
  padding: 10px;
  color: var(--el-text-color-secondary);
  font-size: 13px;
}
.picker-selected-empty {
  padding-inline: 0;
}
.picker-pagination {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  padding: 8px 0 0;
  color: var(--el-text-color-secondary);
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}
@media (max-width: 680px) {
  .picker-body {
    grid-template-columns: minmax(0, 1fr);
    gap: 8px;
  }
  .picker-list {
    max-height: 42dvh;
  }
  .picker-table {
    min-width: 550px;
  }
  .picker-toolbar {
    flex-wrap: wrap;
  }
  .picker-selected {
    padding: 8px 0 0;
    border-inline-start: 0;
    border-block-start: 1px solid var(--el-border-color-extra-light);
  }
  .picker-selected ul {
    max-height: 104px;
  }
}
@media (pointer: coarse) {
  .picker-row td {
    height: 44px;
  }
}
</style>
