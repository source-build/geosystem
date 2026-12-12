<template>
  <section class="dynamic-structure">
    <div class="panel-head">
      <h3>动态数据模块</h3>
      <el-button
        text
        type="primary"
        size="small"
        icon="Plus"
        @click="openDialog"
        >添加</el-button
      >
    </div>
    <p class="panel-hint">配置随站点版本发布，内容在「内容管理」中独立更新。</p>
    <div
      v-for="(module, index) in modules"
      :key="module.id"
      class="module-row"
      :class="{ active: selectedId === module.id }"
    >
      <button
        type="button"
        class="module-select"
        :aria-pressed="selectedId === module.id"
        @click="emit('select', module.id)"
      >
        <span class="module-index">{{
          String(index + 1).padStart(2, "0")
        }}</span>
        <el-icon class="module-icon"
          ><Picture v-if="module.type === 'carousel'" /><Document v-else
        /></el-icon>
        <span class="module-name">{{
          module.type === "carousel" ? "轮播展示" : "文章列表"
        }}</span>
        <small v-if="!module.visible" class="module-status">已隐藏</small>
      </button>
      <div class="module-actions">
        <el-button
          text
          size="small"
          icon="ArrowUp"
          :disabled="index === 0"
          aria-label="上移动态数据模块"
          @click="emit('move', module.id, -1)"
        />
        <el-button
          text
          size="small"
          icon="ArrowDown"
          :disabled="index === modules.length - 1"
          aria-label="下移动态数据模块"
          @click="emit('move', module.id, 1)"
        />
        <el-button
          text
          size="small"
          type="danger"
          icon="Delete"
          aria-label="删除动态数据模块"
          @click="emit('remove', module.id)"
        />
      </div>
    </div>
    <el-empty
      v-if="!modules.length"
      description="此页面没有动态数据模块"
      :image-size="48"
    />
    <el-dialog
      v-model="dialogShow"
      title="选择动态数据模块"
      width="min(600px, 92vw)"
      append-to-body
    >
      <div class="option-grid">
        <button
          v-for="option in moduleOptions"
          :key="option.type"
          type="button"
          class="option-card"
          :class="{ 'is-checked': selectedTypes.includes(option.type) }"
          :style="{ '--module-color': option.color }"
          :aria-pressed="selectedTypes.includes(option.type)"
          @click="toggleType(option.type)"
        >
          <span class="option-icon"
            ><el-icon
              ><Picture v-if="option.type === 'carousel'" /><Document
                v-else /></el-icon
          ></span>
          <span class="option-copy">
            <strong>{{ option.label }}</strong>
            <span>{{ option.description }}</span>
          </span>
          <span
            v-if="selectedTypes.includes(option.type)"
            class="option-order"
            >{{ selectedTypes.indexOf(option.type) + 1 }}</span
          >
        </button>
      </div>
      <template #footer>
        <div class="dialog-footer">
          <span
            >已选择 {{ selectedTypes.length }} 个模块，将按选择顺序添加</span
          >
          <div>
            <el-button @click="dialogShow = false">取消</el-button>
            <el-button
              type="primary"
              :disabled="!selectedTypes.length"
              @click="confirmModules"
              >确认添加</el-button
            >
          </div>
        </div>
      </template>
    </el-dialog>
  </section>
</template>

<script setup lang="ts">
import { ref } from "vue";
import type {
  SiteDynamicModule,
  SiteDynamicModuleType,
} from "@/api/biz/siteBuilder";
defineProps<{ modules: SiteDynamicModule[]; selectedId: string }>();
const emit = defineEmits<{
  (event: "add", type: SiteDynamicModuleType): void;
  (event: "select", id: string): void;
  (event: "move", id: string, direction: -1 | 1): void;
  (event: "remove", id: string): void;
}>();

const dialogShow = ref(false);
const selectedTypes = ref<SiteDynamicModuleType[]>([]);
const moduleOptions: {
  type: SiteDynamicModuleType;
  label: string;
  description: string;
  color: string;
}[] = [
  {
    type: "carousel",
    label: "轮播展示",
    description: "图片轮播，内容独立更新",
    color: "#8b5cf6",
  },
  {
    type: "article_list",
    label: "新闻 / 文章列表",
    description: "文章列表、分页与详情",
    color: "#0891b2",
  },
];

function openDialog() {
  selectedTypes.value = [];
  dialogShow.value = true;
}

function toggleType(type: SiteDynamicModuleType) {
  const index = selectedTypes.value.indexOf(type);
  if (index >= 0) selectedTypes.value.splice(index, 1);
  else selectedTypes.value.push(type);
}

function confirmModules() {
  for (const type of selectedTypes.value) emit("add", type);
  dialogShow.value = false;
}
</script>

<style scoped lang="scss">
.dynamic-structure {
  padding: 16px;
  border-radius: 16px;
  background: var(--el-bg-color);
}
.panel-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}
h3 {
  margin: 0;
  font-size: 14px;
}
.panel-hint {
  color: var(--el-text-color-secondary);
  font-size: 12px;
  line-height: 1.6;
}
.module-row {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 9px 10px;
  margin-top: 6px;
  border: 1px solid transparent;
  border-radius: 10px;
  background: var(--el-fill-color-lighter);
  transition:
    border-color 0.18s ease,
    background-color 0.18s ease;

  &:hover {
    background: var(--el-fill-color-light);
  }
  &.active {
    border-color: var(--el-color-primary-light-5);
    background: var(--el-color-primary-light-9);
    .module-index {
      background: var(--el-color-primary);
      color: var(--el-color-white);
    }
    .module-name {
      color: var(--el-color-primary);
      font-weight: 650;
    }
    .module-icon {
      color: var(--el-color-primary);
    }
  }
}
.module-select {
  display: flex;
  flex: 1;
  align-items: center;
  gap: 7px;
  min-width: 0;
  padding: 0;
  border: 0;
  background: transparent;
  color: var(--el-text-color-primary);
  font: inherit;
  font-size: 13px;
  text-align: left;
  cursor: pointer;
}
.module-index {
  display: inline-flex;
  flex: 0 0 26px;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
  border-radius: 8px;
  background: var(--el-fill-color);
  color: var(--el-text-color-secondary);
  font-size: 11px;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
  transition:
    background-color 0.18s ease,
    color 0.18s ease;
}
.module-icon {
  flex-shrink: 0;
  color: var(--el-text-color-secondary);
  font-size: 15px;
}
.module-name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.module-status {
  flex-shrink: 0;
  padding: 2px 5px;
  border-radius: 4px;
  background: var(--el-fill-color);
  color: var(--el-text-color-secondary);
  font-size: 10px;
  white-space: nowrap;
}
.module-select:focus-visible {
  outline: 2px solid var(--el-color-primary);
  outline-offset: 3px;
  border-radius: 6px;
}
.module-actions {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  gap: 2px;
}
.module-actions .el-button {
  width: 24px;
  height: 24px;
  margin-left: 0;
  padding: 0;
  border-radius: 6px;
}
.option-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}
.option-card {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
  padding: 14px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 10px;
  background: var(--el-bg-color);
  color: var(--el-text-color-primary);
  font: inherit;
  text-align: left;
  cursor: pointer;
  transition:
    border-color 0.18s ease,
    background-color 0.18s ease;

  &:hover {
    border-color: color-mix(
      in srgb,
      var(--module-color) 45%,
      var(--el-border-color-lighter)
    );
    background: var(--el-fill-color-lighter);
  }
  &.is-checked {
    border-color: var(--module-color);
    background: color-mix(in srgb, var(--module-color) 5%, var(--el-bg-color));
  }
  &:focus-visible {
    outline: 2px solid var(--module-color);
    outline-offset: 2px;
  }
}
.option-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: 0 0 34px;
  width: 34px;
  height: 34px;
  border-radius: 9px;
  background: color-mix(in srgb, var(--module-color) 10%, var(--el-bg-color));
  color: var(--module-color);
  font-size: 18px;
}
.option-copy {
  display: grid;
  flex: 1;
  min-width: 0;
  gap: 4px;
}
.option-copy strong {
  font-size: 13px;
  font-weight: 600;
}
.option-copy > span {
  color: var(--el-text-color-secondary);
  font-size: 11px;
  line-height: 1.5;
}
.option-order {
  display: grid;
  flex: 0 0 18px;
  width: 18px;
  height: 18px;
  place-items: center;
  border-radius: 50%;
  background: var(--module-color);
  color: var(--el-color-white);
  font-size: 10px;
  font-weight: 600;
}
.dialog-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
}
.dialog-footer > span {
  color: var(--el-text-color-secondary);
  font-size: 12px;
}
@media (max-width: 540px) {
  .option-grid {
    grid-template-columns: 1fr;
  }
}
</style>
