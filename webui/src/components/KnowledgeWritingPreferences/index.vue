<template>
  <div class="knowledge-writing-fields">
    <el-form-item label="创作方向" prop="creation_directions" label-position="top">
      <el-select v-model="directions" multiple clearable filterable collapse-tags collapse-tags-tooltip
        :multiple-limit="20" :loading="loading" :disabled="disabled" placeholder="选择创作方向（选填）">
        <el-option v-for="option in availableDirections" :key="option" :label="option" :value="option" />
      </el-select>
    </el-form-item>
    <el-form-item label="文案类型" prop="copywriting_types" label-position="top">
      <el-select v-model="copywritingTypes" multiple clearable filterable collapse-tags collapse-tags-tooltip
        :multiple-limit="10" :loading="loading" :disabled="disabled" placeholder="选择文案类型（选填）">
        <el-option v-for="option in availableTypes" :key="option" :label="option" :value="option" />
      </el-select>
    </el-form-item>
  </div>
</template>

<script setup lang="ts">
import { queryDict } from "@/utils/dict";

const props = defineProps<{ directions: string[]; copywritingTypes: string[]; disabled?: boolean }>();
const emit = defineEmits<{ "update:directions": [string[]]; "update:copywritingTypes": [string[]] }>();
const directions = computed({ get: () => props.directions, set: (value) => emit("update:directions", value) });
const copywritingTypes = computed({ get: () => props.copywritingTypes, set: (value) => emit("update:copywritingTypes", value) });
const directionDictionary = ref<string[]>([]);
const typeDictionary = ref<string[]>([]);
const loading = ref(true);

// 字典变更后，保留已保存的选项以便查看或清除。
const availableDirections = computed(() => [...new Set([...directionDictionary.value, ...directions.value])]);
const availableTypes = computed(() => [...new Set([...typeDictionary.value, ...copywritingTypes.value])]);

onMounted(async () => {
  try {
    const [directionItems, typeItems] = await Promise.all([queryDict("CreationDirections"), queryDict("CopywritingTypes")]);
    directionDictionary.value = directionItems.map(({ label }) => label.trim()).filter(Boolean);
    typeDictionary.value = typeItems.map(({ label }) => label.trim()).filter(Boolean);
  } finally {
    loading.value = false;
  }
});
</script>

<style lang="scss" scoped>
.knowledge-writing-fields {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 4px 16px;
}
.knowledge-writing-fields :deep(.el-form-item) { margin-bottom: 0; }
.knowledge-writing-fields :deep(.el-select) { width: 100%; }
@media (max-width: 640px) {
  .knowledge-writing-fields { grid-template-columns: minmax(0, 1fr); gap: 10px; }
}
</style>
