<template>
  <dialog
    ref="dialog"
    class="diagnosis-confirm"
    aria-labelledby="diagnosis-confirm-title"
    @cancel.prevent="closeDialog"
  >
    <div class="diagnosis-confirm-layout">
      <header>
        <h2 id="diagnosis-confirm-title">确认发起 AI 可见度诊断</h2>
        <button
          type="button"
          class="diagnosis-close"
          :disabled="loading"
          aria-label="关闭确认弹窗"
          @click="closeDialog"
        >
          <X :size="18" aria-hidden="true" />
        </button>
      </header>
      <div class="diagnosis-confirm-body">
        <dl>
          <dt>品牌名称</dt><dd>{{ data.brandName }}</dd> <dt>诊断范围</dt
          ><dd>{{ data.cityName ?? "不限" }}</dd> <dt>行业关键词</dt
          ><dd>{{ data.industryKeywords.join("、") }}</dd> <dt>检测平台</dt
          ><dd>{{ data.platformLabels.join("、") }}</dd>
        </dl>
        <div class="diagnosis-confirm-price">
          <span>预计消耗</span>
          <strong
            :class="{
              'diagnosis-confirm-amount': data.price != null && data.price > 0,
            }"
            >{{
              data.price === 0
                ? "免费"
                : data.price == null
                  ? "—"
                  : `${data.price.toLocaleString("zh-CN")} 算力`
            }}</strong
          >
        </div>
        <p v-if="error" class="diagnosis-confirm-error" role="alert">{{
          error
        }}</p>
      </div>
      <footer>
        <button
          type="button"
          class="diagnosis-edit"
          autofocus
          :disabled="loading"
          @click="closeDialog"
          >返回修改</button
        >
        <button
          type="button"
          class="diagnosis-submit"
          :disabled="loading"
          @click="emit('confirm')"
        >
          {{ loading ? "提交中…" : "确认发起" }}
        </button>
      </footer>
    </div>
  </dialog>
</template>

<script setup lang="ts">
import { ref, watch } from "vue";
import { X } from "lucide-vue-next";

const props = defineProps<{
  modelValue: boolean;
  loading: boolean;
  error: string;
  data: {
    brandName: string;
    cityName: string | null;
    industryKeywords: string[];
    platformLabels: string[];
    price: number | null;
  };
}>();
const emit = defineEmits<{
  "update:modelValue": [value: boolean];
  confirm: [];
}>();

const dialog = ref<HTMLDialogElement | null>(null);

function closeDialog() {
  if (!props.loading) emit("update:modelValue", false);
}

watch(
  [() => props.modelValue, dialog],
  ([visible, element]) => {
    if (!element) return;
    if (visible && !element.open) element.showModal();
    if (!visible && element.open) element.close();
  },
  { flush: "post" },
);
</script>

<style scoped lang="scss">
.diagnosis-confirm {
  position: fixed;
  inset: 0;
  width: min(520px, calc(100% - 32px));
  max-width: none;
  max-height: calc(100% - 32px);
  margin: auto;
  padding: 0;
  box-sizing: border-box;
  border: 1px solid var(--el-border-color-light);
  border-radius: 16px;
  background: var(--el-bg-color);
  color: var(--el-text-color-primary);
  box-shadow: 0 18px 60px #0002;
  &::backdrop {
    background: rgb(12 23 39 / 48%);
  }
  &[open] {
    animation: diagnosis-confirm-enter 160ms ease-out;
  }
}
.diagnosis-confirm-layout {
  header,
  footer {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 14px clamp(16px, 4vw, 24px);
  }
  header {
    justify-content: space-between;
    border-bottom: 1px solid var(--el-border-color-light);
  }
  h2 {
    margin: 0;
    font-size: 20px;
    font-weight: 600;
  }
  footer {
    justify-content: flex-end;
    border-top: 1px solid var(--el-border-color-light);
  }
  button {
    display: grid;
    place-items: center;
    min-height: 44px;
    padding: 0 14px;
    border: 1px solid transparent;
    border-radius: 8px;
    background: transparent;
    color: inherit;
    font: inherit;
    font-size: 14px;
    cursor: pointer;
  }
  button:disabled {
    opacity: 0.55;
    cursor: not-allowed;
  }
  button:focus-visible {
    outline: 2px solid var(--el-color-primary);
    outline-offset: 2px;
  }
  .diagnosis-close {
    width: 44px;
    padding: 0;
  }
  .diagnosis-edit {
    border-color: var(--el-border-color);
  }
  .diagnosis-close:hover:enabled,
  .diagnosis-edit:hover:enabled {
    background: var(--el-fill-color-light);
  }
  .diagnosis-submit {
    background: var(--diagnosis-accent, #1956a8);
    color: #fff;
  }
  .diagnosis-submit:hover:enabled {
    background: var(--diagnosis-accent-hover, #16478b);
  }
}
.diagnosis-confirm-body {
  padding: 18px clamp(16px, 4vw, 24px);
  dl {
    display: grid;
    grid-template-columns: max-content minmax(0, 1fr);
    column-gap: 16px;
    row-gap: 12px;
    margin: 0;
    font-size: 14px;
    line-height: 1.6;
  }
  dt {
    color: var(--el-text-color-secondary);
  }
  dd {
    margin: 0;
    overflow-wrap: anywhere;
  }
}
.diagnosis-confirm-price {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-top: 18px;
  padding: 12px;
  border-radius: 8px;
  background: var(--el-fill-color-light);
  font-size: 14px;
  strong {
    color: var(--diagnosis-accent-ink, #76550a);
    font-size: 18px;
    font-weight: 600;
    font-variant-numeric: tabular-nums;
  }
  .diagnosis-confirm-amount {
    color: var(--el-color-danger, #db2828);
  }
}
.diagnosis-confirm-error {
  margin: 12px 0 0;
  color: var(--el-color-danger);
  font-size: 13px;
  overflow-wrap: anywhere;
}
@keyframes diagnosis-confirm-enter {
  from {
    opacity: 0;
    transform: translateY(6px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}
@media (prefers-reduced-motion: reduce) {
  .diagnosis-confirm[open] {
    animation: none;
  }
}
</style>
