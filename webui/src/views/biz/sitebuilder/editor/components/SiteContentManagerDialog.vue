<template>
  <el-dialog
    :model-value="modelValue"
    title="管理轮播和文章内容"
    width="min(1200px, 96vw)"
    align-center
    append-to-body
    destroy-on-close
    :show-close="!closeBlocked"
    :close-on-click-modal="!closeBlocked"
    :close-on-press-escape="!closeBlocked"
    :before-close="beforeClose"
    @update:model-value="updateVisible"
    @closed="emit('closed')"
  >
    <div class="manager-body">
      <SiteContentManager
        v-if="modelValue"
        :key="projectId"
        :project-id="projectId"
        :initial-tab="initialTab"
        @close-blocked="closeBlocked = $event"
      />
    </div>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, watch } from "vue";
import SiteContentManager from "./SiteContentManager.vue";
const props = defineProps<{
  modelValue: boolean;
  projectId: number;
  initialTab?: "carousel" | "article";
}>();
const emit = defineEmits<{
  (event: "update:modelValue", visible: boolean): void;
  (event: "closed"): void;
}>();
const closeBlocked = ref(false);

function updateVisible(visible: boolean) {
  if (!visible && closeBlocked.value) return;
  emit("update:modelValue", visible);
}

function beforeClose(done: () => void) {
  if (!closeBlocked.value) done();
}
watch(
  () => props.modelValue,
  (visible) => {
    if (visible) closeBlocked.value = false;
  },
);
watch(
  () => props.projectId,
  () => {
    closeBlocked.value = false;
    emit("update:modelValue", false);
  },
);
</script>

<style scoped lang="scss">
.manager-body {
  height: calc(88vh - 72px);
  height: calc(88dvh - 72px);
  overflow: hidden;
  min-width: 0;
}
.manager-body :deep(.site-content-manager) {
  height: 100%;
}
.manager-body :deep(.content-tabs) {
  display: flex;
  flex-direction: column;
  height: 100%;
}
.manager-body :deep(.el-tabs__header) {
  flex-shrink: 0;
}
.manager-body :deep(.el-tabs__content) {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  scrollbar-gutter: stable;
}
.manager-body :deep(.el-tab-pane) {
  height: 100%;
}
.manager-body :deep(.content-layout) {
  min-height: 100%;
}
@media (max-width: 800px) {
  .manager-body :deep(.content-layout) {
    min-height: 0;
  }
}
</style>
