<template>
  <el-dialog
    :model-value="modelValue"
    title="云空间扩容"
    width="460px"
    append-to-body
    destroy-on-close
    @update:model-value="emit('update:modelValue', $event)"
  >
    <div class="capacity-expansion-dialog">
      <div class="capacity-expansion-card">
        <div class="capacity-expansion-title">升级云空间容量</div>
        <div class="capacity-expansion-desc"
          >当前空间可按业务素材规模进行扩容，开通后可获得更高容量与更稳定的素材存储服务。</div
        >
      </div>
      <div class="capacity-expansion-list">
        <div class="capacity-expansion-item">
          <span class="capacity-expansion-dot"></span>
          <span>支持图片、视频、文档等素材统一管理</span>
        </div>
        <div class="capacity-expansion-item">
          <span class="capacity-expansion-dot"></span>
          <span>扩容方案可根据团队使用量灵活调整</span>
        </div>
        <div class="capacity-expansion-item">
          <span class="capacity-expansion-dot"></span>
          <span>提交申请后将由管理员协助完成开通</span>
        </div>
      </div>
    </div>
    <template #footer>
      <div class="capacity-expansion-footer">
        <el-button @click="closeDialog">稍后再说</el-button>
        <el-button
          type="warning"
          class="capacity-expansion-submit"
          @click="submitExpansionApplication"
          >提交申请</el-button
        >
      </div>
    </template>
  </el-dialog>
</template>

<script setup lang="ts" name="CapacityExpansionDialog">
defineProps<{ modelValue: boolean }>();

const emit = defineEmits<{ (e: "update:modelValue", value: boolean): void }>();

const closeDialog = () => {
  emit("update:modelValue", false);
};

const submitExpansionApplication = () => {
  showToastFail("扩容申请暂未开放，请联系管理员处理");
};
</script>

<style lang="scss" scoped>
.capacity-expansion-dialog {
  display: flex;
  flex-direction: column;
  gap: 16px;

  .capacity-expansion-card {
    padding: 18px;
    border: 1px solid var(--el-color-warning-light-7);
    border-radius: 12px;
    background: linear-gradient(
      135deg,
      var(--el-color-warning-light-9),
      var(--el-fill-color-light)
    );

    .capacity-expansion-title {
      margin-bottom: 8px;
      color: var(--el-text-color-primary);
      font-size: 16px;
      font-weight: 600;
      line-height: 24px;
    }

    .capacity-expansion-desc {
      color: var(--el-text-color-regular);
      font-size: 13px;
      line-height: 22px;
    }
  }

  .capacity-expansion-list {
    display: flex;
    flex-direction: column;
    gap: 10px;

    .capacity-expansion-item {
      display: flex;
      align-items: flex-start;
      gap: 8px;
      color: var(--el-text-color-regular);
      font-size: 13px;
      line-height: 20px;

      .capacity-expansion-dot {
        flex-shrink: 0;
        width: 7px;
        height: 7px;
        margin-top: 6px;
        border-radius: 50%;
        background-color: var(--el-color-warning);
      }
    }
  }
}

.capacity-expansion-footer {
  display: flex;
  justify-content: flex-end;

  .capacity-expansion-submit {
    border-color: var(--el-color-warning);
    background-color: var(--el-color-warning);
    color: var(--el-color-white);
    font-weight: 600;

    &:hover,
    &:focus {
      border-color: var(--el-color-warning-light-3);
      background-color: var(--el-color-warning-light-3);
      color: var(--el-color-white);
    }

    &:active {
      border-color: var(--el-color-warning-dark-2);
      background-color: var(--el-color-warning-dark-2);
      color: var(--el-color-white);
    }
  }
}
</style>
