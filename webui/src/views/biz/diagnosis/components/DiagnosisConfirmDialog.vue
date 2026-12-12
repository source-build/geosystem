<template>
  <el-dialog
    :model-value="modelValue"
    title="确认诊断信息"
    width="480px"
    destroy-on-close
    @update:model-value="handleVisibleChange"
  >
    <el-alert
      v-if="notice"
      class="diagnosis-confirm-notice"
      :title="notice"
      type="info"
      show-icon
      :closable="false"
    />
    <div class="diagnosis-confirm-info">
      <div class="diagnosis-confirm-row">
        <span class="diagnosis-confirm-label">品牌名称</span>
        <span class="diagnosis-confirm-value">{{ data.brandName }}</span>
      </div>
      <div class="diagnosis-confirm-row">
        <span class="diagnosis-confirm-label">诊断范围</span>
        <span class="diagnosis-confirm-value">
          {{
            data.cityName
              ? `${data.cityName} · 本地生活诊断`
              : "全国 · 通用诊断"
          }}
        </span>
      </div>
      <div class="diagnosis-confirm-row">
        <span class="diagnosis-confirm-label">行业关键词</span>
        <div class="diagnosis-confirm-tags">
          <el-tag
            v-for="(tag, index) in data.industryKeywords"
            :key="index"
            size="small"
            round
            >{{ tag }}</el-tag
          >
        </div>
      </div>
      <div class="diagnosis-confirm-row">
        <span class="diagnosis-confirm-label">检测平台</span>
        <div class="diagnosis-confirm-tags">
          <el-tag
            v-for="platform in data.platformLabels"
            :key="platform"
            size="small"
            round
            >{{ platform }}</el-tag
          >
        </div>
      </div>
      <div class="diagnosis-confirm-row">
        <span class="diagnosis-confirm-label">消耗算力</span>
        <span class="diagnosis-confirm-amount">{{ data.price }} 算力</span>
      </div>
    </div>
    <template #footer>
      <el-button :disabled="loading" @click="closeDialog">取消</el-button>
      <el-button type="primary" :loading="loading" @click="handleConfirm"
        >确认诊断</el-button
      >
    </template>
  </el-dialog>
</template>

<script setup lang="ts" name="DiagnosisConfirmDialog">
interface DiagnosisConfirmData {
  brandName: string;
  cityName: string | null;
  industryKeywords: string[];
  platformLabels: string[];
  price: number | string;
}

interface Props {
  modelValue: boolean;
  data: DiagnosisConfirmData;
  loading?: boolean;
  notice?: string;
}

const props = withDefaults(defineProps<Props>(), {
  loading: false,
  notice: "",
});
const emit = defineEmits<{
  (e: "update:modelValue", value: boolean): void;
  (e: "confirm"): void;
}>();

const handleVisibleChange = (value: boolean) => {
  if (!value && props.loading) return;
  emit("update:modelValue", value);
};

const closeDialog = () => {
  if (props.loading) return;
  emit("update:modelValue", false);
};

const handleConfirm = () => {
  if (props.loading) return;
  emit("confirm");
};
</script>

<style lang="scss" scoped>
.diagnosis-confirm-notice {
  margin-bottom: 16px;
}

.diagnosis-confirm-info {
  display: flex;
  flex-direction: column;
  gap: 14px;

  .diagnosis-confirm-row {
    display: flex;
    align-items: flex-start;
    gap: 12px;

    .diagnosis-confirm-label {
      flex-shrink: 0;
      width: 72px;
      color: var(--el-text-color-secondary);
      font-size: 13px;
      line-height: 24px;
      text-align: right;
    }

    .diagnosis-confirm-value {
      color: var(--el-text-color-primary);
      font-size: 13px;
      font-weight: 500;
      line-height: 24px;
    }

    .diagnosis-confirm-amount {
      color: var(--el-color-primary);
      font-size: 18px;
      font-weight: 700;
      line-height: 24px;
    }

    .diagnosis-confirm-tags {
      display: flex;
      flex-wrap: wrap;
      gap: 4px;
      line-height: 24px;
    }
  }
}
</style>
