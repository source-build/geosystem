<template>
  <el-dialog
    :model-value="modelValue"
    @update:model-value="emit('update:modelValue', $event)"
    :title="`全屏编辑 - ${label}`"
    fullscreen
    append-to-body
    destroy-on-close
    body-class="kb-fullscreen-body"
  >
    <el-input
      v-model="localValue"
      type="textarea"
      :maxlength="maxlength"
      show-word-limit
      resize="none"
      placeholder="请输入内容"
      class="kb-fullscreen-input"
    />
    <template #footer>
      <el-button @click="emit('update:modelValue', false)">取消</el-button>
      <el-button type="primary" @click="handleConfirm">确定</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts" name="FullscreenEditor">
const props = withDefaults(
  defineProps<{
    modelValue: boolean;
    label: string;
    content: string;
    maxlength?: number;
  }>(),
  { maxlength: 1000 },
);

const emit = defineEmits<{
  (e: "update:modelValue", v: boolean): void;
  (e: "confirm", value: string): void;
}>();

const localValue = ref("");

watch(
  () => props.modelValue,
  (v) => {
    if (v) localValue.value = props.content;
  },
);

const handleConfirm = () => {
  emit("confirm", localValue.value);
  emit("update:modelValue", false);
};
</script>

<style lang="scss">
.el-dialog:has(.kb-fullscreen-body) {
  display: flex;
  flex-direction: column;
}

.kb-fullscreen-body {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
}

.kb-fullscreen-input {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-height: 0;

  .el-textarea__inner {
    flex: 1;
    min-height: 0;
    resize: none;
  }
}
</style>
