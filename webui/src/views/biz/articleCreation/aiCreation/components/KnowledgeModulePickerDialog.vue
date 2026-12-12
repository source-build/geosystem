<template>
  <el-dialog v-model="visible" title="选择创作素材" width="min(880px, calc(100vw - 32px))" append-to-body align-center
    @opened="searchInput?.focus()">
    <div class="material-picker-toolbar">
      <el-input ref="searchInput" v-model="search" clearable :prefix-icon="Search" aria-label="搜索资料组或子模块"
        placeholder="搜索资料组或子模块" />
      <el-button class="material-picker-select-all" :disabled="!visibleSelectable.length || allVisibleSelected" @click="selectVisible">
        {{ keyword ? "全选搜索结果" : "全选有正文的模块" }}
      </el-button>
      <el-button text :disabled="!draftIds.size" @click="draftIds = new Set()">清空</el-button>
    </div>

    <div class="material-picker-body">
      <div class="material-picker-options" aria-label="知识库分组">
        <p v-if="!visibleGroups.length" class="material-picker-empty" role="status">
          {{ keyword ? "没有匹配的资料组或子模块" : "此知识库暂无资料模块" }}
        </p>
        <section v-for="group in visibleGroups" :key="group.id" class="material-picker-group">
          <header class="material-picker-group-title">
            <el-checkbox :model-value="group.allSelected" :indeterminate="group.someSelected && !group.allSelected"
              :disabled="!group.selectable.length" :aria-label="`${keyword ? '选择匹配的' : '选择整组'}${group.title}`"
              @change="toggleModules(group.selectable, $event === true)" />
            <button type="button" class="material-picker-fold" :aria-expanded="isExpanded(group.id)"
              :disabled="Boolean(keyword)" @click="toggleGroup(group.id)">
              <el-icon class="material-picker-chevron" :class="{ 'is-expanded': isExpanded(group.id) }" aria-hidden="true"><ArrowRight /></el-icon>
              <span class="material-picker-group-label">{{ group.title }}</span>
              <span class="material-picker-muted">{{ group.selectedCount }}/{{ group.selectable.length }} 已选</span>
            </button>
          </header>
          <Transition name="material-group">
            <div v-show="isExpanded(group.id)" class="material-picker-collapse">
              <div class="material-picker-group-list">
                <div v-for="module in group.modules" :key="module.id" class="material-picker-row"
                  :class="{ 'is-current': activeId === module.id }">
                  <el-checkbox :model-value="draftIds.has(module.id)" :disabled="!hasText(module)"
                    :aria-label="`选择${group.title}的${module.title}`" @change="toggleModules([module], $event === true)" />
                  <button type="button" class="material-picker-label" :aria-pressed="activeId === module.id" @click="activeId = module.id">
                    <span>{{ module.title }}</span>
                    <span v-if="!hasText(module)" class="material-picker-muted">无正文</span>
                  </button>
                </div>
              </div>
            </div>
          </Transition>
        </section>
      </div>

      <aside ref="readingPanel" class="material-picker-reading" aria-label="素材内容">
        <Transition name="material-reading" mode="out-in" @before-enter="resetReadingScroll">
          <div v-if="activeModule" :key="activeModule.id">
            <div class="material-picker-reading-meta material-picker-muted">
              <span>{{ groupTitle(activeModule) }}</span>
              <span class="material-picker-image-count" :class="{ 'has-images': activeModule.images?.length }">{{ activeModule.images?.length ?? 0 }} 张图片</span>
            </div>
            <h3>{{ activeModule.title }}</h3>
            <p v-if="hasText(activeModule)" class="material-picker-content">{{ activeModule.content }}</p>
            <p v-else class="material-picker-muted">此模块没有可用于创作的正文。</p>
            <section v-if="activeModule.images?.length" class="material-picker-images" aria-label="模块图片">
              <h4>模块图片</h4>
              <div class="material-picker-gallery">
                <figure v-for="(image, index) in activeModule.images" :key="image.key">
                  <el-image v-if="image.url" :src="image.url" :alt="image.name || `模块图片 ${index + 1}`"
                    :preview-src-list="[image.url]" preview-teleported fit="cover">
                    <template #error><span class="material-picker-image-fallback">图片无法加载</span></template>
                  </el-image>
                  <div v-else class="material-picker-image-fallback">暂无图片地址</div>
                  <figcaption v-if="image.name">{{ image.name }}</figcaption>
                </figure>
              </div>
            </section>
          </div>
          <p v-else key="empty" class="material-picker-muted">点击左侧的子模块名称查看内容。</p>
        </Transition>
      </aside>
    </div>

    <template #footer>
      <div class="material-picker-footer">
        <span class="material-picker-muted" aria-live="polite">已选 {{ draftIds.size }} 个子模块</span>
        <div>
          <el-button @click="visible = false">取消</el-button>
          <el-button type="primary" @click="confirm">确定</el-button>
        </div>
      </div>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ArrowRight, Search } from "@element-plus/icons-vue";
import { knowledgeModuleTypeLabel, type KnowledgeModuleDetail } from "@/api/biz/knowledgeBase";

const props = defineProps<{ modelValue: boolean; modules: KnowledgeModuleDetail[]; selectedIds: string[] }>();
const emit = defineEmits<{ "update:modelValue": [boolean]; confirm: [string[]] }>();
const visible = computed({ get: () => props.modelValue, set: (value) => emit("update:modelValue", value) });
const searchInput = ref<{ focus: () => void }>();
const search = ref("");
const keyword = computed(() => search.value.trim().toLowerCase());
const draftIds = ref(new Set<string>());
const activeId = ref("");
const collapsedIds = ref(new Set<string>());
const hasText = (module: KnowledgeModuleDetail) => Boolean(module.content?.trim());
const groupTitle = (module: KnowledgeModuleDetail) => module.section?.title || knowledgeModuleTypeLabel(module.type);
const activeModule = computed(() => props.modules.find((module) => module.id === activeId.value));
const readingPanel = ref<HTMLElement>();
const resetReadingScroll = () => {
  if (readingPanel.value) readingPanel.value.scrollTop = 0;
};

const groups = computed(() => {
  const result = new Map<string, { id: string; title: string; modules: KnowledgeModuleDetail[] }>();
  for (const module of props.modules) {
    // 早期平铺的模块用业务类型分组，不需要补数据。
    const id = module.section?.id ? `section:${module.section.id}` : `type:${module.type}`;
    const group = result.get(id) ?? { id, title: groupTitle(module), modules: [] };
    group.modules.push(module);
    result.set(id, group);
  }
  return [...result.values()];
});

const visibleGroups = computed(() => groups.value.flatMap((group) => {
  const modules = !keyword.value || group.title.toLowerCase().includes(keyword.value) ? group.modules
    : group.modules.filter((module) => module.title.toLowerCase().includes(keyword.value));
  if (!modules.length) return [];
  const selectable = modules.filter(hasText);
  const selectedCount = selectable.filter((module) => draftIds.value.has(module.id)).length;
  return [{ ...group, modules, selectable, selectedCount, allSelected: selectable.length > 0 && selectedCount === selectable.length, someSelected: selectedCount > 0 }];
}));
const visibleSelectable = computed(() => visibleGroups.value.flatMap((group) => group.selectable));
const allVisibleSelected = computed(() => visibleSelectable.value.every((module) => draftIds.value.has(module.id)));

const isExpanded = (id: string) => Boolean(keyword.value) || !collapsedIds.value.has(id);
const toggleGroup = (id: string) => {
  const next = new Set(collapsedIds.value);
  if (next.has(id)) next.delete(id);
  else next.add(id);
  collapsedIds.value = next;
};
const toggleModules = (modules: KnowledgeModuleDetail[], checked: boolean) => {
  const next = new Set(draftIds.value);
  for (const module of modules) {
    if (!hasText(module)) continue;
    if (checked) next.add(module.id);
    else next.delete(module.id);
  }
  draftIds.value = next;
};
const selectVisible = () => toggleModules(visibleSelectable.value, true);
const confirm = () => {
  emit("confirm", props.modules.filter((module) => hasText(module) && draftIds.value.has(module.id)).map((module) => module.id));
  visible.value = false;
};

watch(visible, (open) => {
  if (!open) return;
  const eligibleIds = new Set(props.modules.filter(hasText).map((module) => module.id));
  draftIds.value = new Set(props.selectedIds.filter((id) => eligibleIds.has(id)));
  search.value = "";
  collapsedIds.value = new Set();
  activeId.value = [...draftIds.value][0] ?? props.modules[0]?.id ?? "";
}, { immediate: true });
</script>

<style lang="scss" scoped>
.material-picker-toolbar { display: flex; align-items: center; flex-wrap: wrap; gap: 8px; margin-bottom: 14px; }
.material-picker-toolbar .el-input { flex: 1 1 220px; }
.material-picker-toolbar .el-button + .el-button { margin-left: 0; }
.material-picker-select-all { flex: 0 0 144px; }
.material-picker-body {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  grid-template-rows: minmax(0, 1fr);
  gap: 16px;
  height: min(430px, 52vh);
}
.material-picker-options, .material-picker-reading { min-height: 0; overflow-y: auto; scrollbar-gutter: stable; }
.material-picker-group + .material-picker-group { margin-top: 8px; }
.material-picker-group-title, .material-picker-row { display: flex; align-items: center; gap: 8px; min-height: 32px; padding: 0 8px; }
.material-picker-group-title { background: var(--el-fill-color-light); border-radius: 4px; }
.material-picker-collapse { display: grid; grid-template-rows: minmax(0, 1fr); }
.material-picker-group-list { min-height: 0; overflow: hidden; }
.material-group-enter-active, .material-group-leave-active { transition: grid-template-rows 180ms ease, opacity 150ms ease; }
.material-group-enter-from, .material-group-leave-to { grid-template-rows: minmax(0, 0fr); opacity: 0; }
.material-picker-row { padding-inline-start: 24px; transition: background-color 160ms ease; }
.material-picker-row.is-current { background: var(--el-color-primary-light-9); }
.material-picker-row.is-current .material-picker-label { color: var(--el-color-primary); }
.material-picker-fold, .material-picker-label {
  display: flex; flex: 1; align-items: center; gap: 6px; min-width: 0; padding: 6px 0;
  text-align: left; color: var(--el-text-color-primary); background: none; border: 0; cursor: pointer;
}
.material-picker-fold:disabled { cursor: default; }
.material-picker-fold:focus-visible, .material-picker-label:focus-visible { outline: 2px solid var(--el-color-primary); outline-offset: 1px; }
.material-picker-chevron { flex: none; transition: transform 180ms ease; }
.material-picker-chevron.is-expanded { transform: rotate(90deg); }
.material-picker-group-label { flex: 1; min-width: 0; overflow-wrap: anywhere; font-weight: 600; }
.material-picker-label { justify-content: space-between; overflow-wrap: anywhere; transition: color 160ms ease; }
.material-picker-muted { color: var(--el-text-color-secondary); font-size: 12px; }
.material-picker-empty { color: var(--el-text-color-secondary); padding: 16px 8px; }
.material-picker-reading { background: var(--el-fill-color-lighter); border-radius: 6px; padding: 14px 16px; }
.material-picker-reading-meta { display: flex; align-items: baseline; justify-content: space-between; gap: 8px; overflow-wrap: anywhere; }
.material-picker-image-count { flex: none; white-space: nowrap; }
.material-picker-image-count.has-images { color: var(--el-color-primary); font-weight: 600; }
.material-picker-reading h3 { margin: 6px 0 12px; color: var(--el-text-color-primary); font-size: 15px; overflow-wrap: anywhere; }
.material-picker-content { margin: 0; color: var(--el-text-color-regular); line-height: 1.65; white-space: pre-wrap; overflow-wrap: anywhere; }
.material-picker-images { margin-top: 14px; }
.material-picker-images h4 { margin: 0 0 8px; color: var(--el-text-color-primary); font-size: 13px; }
.material-picker-gallery { display: grid; grid-template-columns: repeat(auto-fill, minmax(90px, 1fr)); gap: 10px; }
.material-picker-gallery figure { min-width: 0; margin: 0; }
.material-picker-gallery .el-image, .material-picker-image-fallback {
  width: 100%; height: 88px; border-radius: 4px; background: var(--el-fill-color-light);
}
.material-picker-gallery .el-image { display: block; }
.material-picker-image-fallback { display: grid; place-items: center; color: var(--el-text-color-secondary); font-size: 12px; }
.material-picker-gallery figcaption { margin-top: 4px; color: var(--el-text-color-secondary); font-size: 12px; overflow-wrap: anywhere; }
.material-reading-enter-active { transition: opacity 140ms ease-out; }
.material-reading-leave-active { transition: opacity 100ms ease-in; }
.material-reading-enter-from, .material-reading-leave-to { opacity: 0; }
.material-picker-footer { display: flex; align-items: center; justify-content: space-between; gap: 8px; }
@media (prefers-reduced-motion: reduce) {
  .material-group-enter-active, .material-group-leave-active, .material-reading-enter-active, .material-reading-leave-active,
  .material-picker-chevron, .material-picker-row, .material-picker-label { transition: none; }
}
@media (max-width: 640px) {
  .material-picker-body {
    grid-template-columns: minmax(0, 1fr);
    grid-template-rows: minmax(0, 3fr) minmax(0, 2fr);
    gap: 12px;
    height: min(440px, 56vh);
  }
}
</style>
