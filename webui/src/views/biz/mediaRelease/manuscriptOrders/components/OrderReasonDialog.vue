<template>
  <el-dialog
    :model-value="modelValue"
    :title="title"
    width="480px"
    append-to-body
    align-center
    destroy-on-close
    class="order-reason-dialog"
    @update:model-value="handleVisibleChange"
  >
    <p v-if="notice" class="order-reason-notice">{{ notice }}</p>

    <div v-if="suggestionList.length" class="order-reason-suggestions">
      <button
        v-for="item in suggestionList"
        :key="item"
        type="button"
        class="order-reason-suggestion"
        :class="{ 'is-active': reason === item }"
        @click="handleSelectSuggestion(item)"
      >
        {{ item }}
      </button>
    </div>

    <el-input
      v-model="reason"
      type="textarea"
      :rows="4"
      resize="none"
      :maxlength="1000"
      show-word-limit
      :placeholder="placeholder"
    />

    <template #footer>
      <el-button @click="handleVisibleChange(false)">取消</el-button>
      <el-button type="primary" :disabled="!reason.trim()" @click="handleConfirm">确认提交</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from "vue";

const props = defineProps<{
  modelValue: boolean;
  title: string;
  placeholder?: string;
  notice?: string;
  suggestions?: string[];
}>();

const emit = defineEmits<{
  "update:modelValue": [value: boolean];
  confirm: [reason: string];
}>();

const suggestionList = computed(() => props.suggestions || []);

const reason = ref("");

watch(
  () => props.modelValue,
  (visible) => {
    if (visible) reason.value = "";
  },
);

const handleVisibleChange = (value: boolean) => {
  emit("update:modelValue", value);
};

const handleSelectSuggestion = (item: string) => {
  reason.value = reason.value === item ? "" : item;
};

const handleConfirm = () => {
  const trimmed = reason.value.trim();
  if (!trimmed) return;
  emit("confirm", trimmed);
};
</script>

<style lang="scss" scoped>
.order-reason-dialog {
  .order-reason-notice {
    margin: 0 0 12px;
    color: var(--el-text-color-secondary);
    font-size: 12px;
    line-height: 1.6;
  }

  .order-reason-suggestions {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin-bottom: 12px;

    .order-reason-suggestion {
      padding: 4px 12px;
      border: 1px solid var(--el-border-color);
      border-radius: 14px;
      background: var(--el-bg-color);
      color: var(--el-text-color-regular);
      cursor: pointer;
      font-size: 12px;
      line-height: 18px;
      transition: border-color 0.18s ease, color 0.18s ease, background-color 0.18s ease;

      &:hover {
        border-color: var(--el-color-primary);
        color: var(--el-color-primary);
      }

      &.is-active {
        border-color: var(--el-color-primary);
        background: var(--el-color-primary-light-9);
        color: var(--el-color-primary);
        font-weight: 500;
      }
    }
  }

  :deep(.el-textarea__inner) {
    resize: none;
  }
}
</style>
