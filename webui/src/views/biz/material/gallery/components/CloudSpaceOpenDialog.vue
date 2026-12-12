<template>
  <el-dialog
    :model-value="props.modelValue"
    title="免费开通云空间"
    width="min(520px, calc(100vw - 32px))"
    append-to-body
    destroy-on-close
    :close-on-click-modal="!props.loading"
    :close-on-press-escape="!props.loading"
    @update:model-value="handleModelValueUpdate"
  >
    <div class="cloud-space-open-dialog">
      <div class="cloud-space-open-card">
        <div class="cloud-space-open-title">免费开通{{ baseCapacityText }}</div>
        <div class="cloud-space-open-desc">
          开通后将立即赠送
          <span class="cloud-space-open-highlight">{{
            baseCapacityText
          }}</span>，用于沉淀企业画像图库中的品牌形象、产品素材、案例图片与视频资料。
        </div>
      </div>
      <div
        v-if="props.showFirstExpansionCoupon"
        class="cloud-space-open-coupon"
        :class="{
          'is-selected': firstExpansionSelected,
          'is-disabled': props.loading,
        }"
        role="checkbox"
        :aria-checked="firstExpansionSelected"
        :aria-disabled="props.loading"
        :aria-label="firstExpansionAriaLabel"
        :aria-describedby="firstExpansionDescId"
        :tabindex="props.loading ? -1 : 0"
        @click="toggleFirstExpansion"
        @keydown.enter.prevent="toggleFirstExpansion"
        @keydown.space.prevent="toggleFirstExpansion"
      >
        <div class="cloud-space-open-coupon-check">
          <span
            class="cloud-space-open-coupon-check-icon"
            :class="{ 'is-checked': firstExpansionSelected }"
          ></span>
        </div>
        <div class="cloud-space-open-coupon-content">
          <div class="cloud-space-open-coupon-top">
            <span class="cloud-space-open-coupon-badge">可选加量</span>
            <div class="cloud-space-open-coupon-price">
              <span class="cloud-space-open-coupon-price-original"
                >原价
                {{ props.firstExpansionOffer?.originalCostPower }} 算力</span
              >
              <strong class="cloud-space-open-coupon-price-current"
                >首开价 {{ props.firstExpansionOffer?.costPower }} 算力</strong
              >
            </div>
          </div>
          <div class="cloud-space-open-coupon-hero">
            <strong class="cloud-space-open-coupon-hero-number"
              >+{{ props.firstExpansionOffer?.expansionCapacity }}</strong
            >
            <span class="cloud-space-open-coupon-hero-unit">永久容量</span>
          </div>
          <div :id="firstExpansionDescId" class="cloud-space-open-coupon-note">
            使用
            {{ props.firstExpansionOffer?.costPower }}
            算力加购，不选择也可免费开通
            {{ props.firstExpansionOffer?.baseCapacity }}
          </div>
        </div>
        <div class="cloud-space-open-coupon-value">
          <span class="cloud-space-open-coupon-value-title">开通后容量</span>
          <strong class="cloud-space-open-coupon-value-total">
            <span class="cloud-space-open-coupon-value-base">{{
              props.firstExpansionOffer?.baseCapacity
            }}</span>
            <span class="cloud-space-open-coupon-value-arrow">→</span>
            <span class="cloud-space-open-coupon-value-upgraded">{{
              props.firstExpansionOffer?.totalCapacity
            }}</span>
          </strong>
          <span class="cloud-space-open-coupon-value-unit">仅首次可享</span>
        </div>
      </div>
      <div class="cloud-space-open-list">
        <div class="cloud-space-open-item">
          <span class="cloud-space-open-dot"></span>
          <span>集中管理企业形象、产品展示、客户案例等图库素材</span>
        </div>
        <div class="cloud-space-open-item">
          <span class="cloud-space-open-dot"></span>
          <span>上传后的素材可在内容生产和营销场景中快速复用</span>
        </div>
      </div>
    </div>
    <template #footer>
      <div class="cloud-space-open-footer">
        <el-button :disabled="props.loading" @click="closeDialog"
          >稍后再说</el-button
        >
        <el-button
          type="primary"
          :loading="props.loading"
          @click="confirmOpen"
          >{{ confirmButtonText }}</el-button
        >
      </div>
    </template>
  </el-dialog>
</template>

<script setup lang="ts" name="CloudSpaceOpenDialog">
interface FirstExpansionOffer {
  costPower: number;
  originalCostPower: number;
  baseCapacity: string;
  expansionCapacity: string;
  totalCapacity: string;
}

interface CloudSpaceOpenConfirmPayload {
  useFirstExpansionOffer: boolean;
}

interface CloudSpaceOpenDialogProps {
  modelValue: boolean;
  loading?: boolean;
  showFirstExpansionCoupon?: boolean;
  firstExpansionOffer?: FirstExpansionOffer;
}

const props = withDefaults(defineProps<CloudSpaceOpenDialogProps>(), {
  loading: false,
  showFirstExpansionCoupon: false,
});

const emit = defineEmits<{
  (e: "update:modelValue", value: boolean): void;
  (e: "confirm", value: CloudSpaceOpenConfirmPayload): void;
}>();

const firstExpansionSelected = ref(false);
const firstExpansionDescId = "cloud-space-open-coupon-desc";

const baseCapacityText = computed(() =>
  props.firstExpansionOffer?.baseCapacity
    ? `${props.firstExpansionOffer.baseCapacity} 云空间`
    : "云空间",
);

const confirmButtonText = computed(() => {
  if (!firstExpansionSelected.value) return `免费开通${baseCapacityText.value}`;
  return `开通并使用 ${props.firstExpansionOffer?.costPower} 算力加量`;
});

const firstExpansionAriaLabel = computed(
  () =>
    `首开加量，使用 ${props.firstExpansionOffer?.costPower} 算力兑换 ${props.firstExpansionOffer?.expansionCapacity} 永久容量，容量从 ${props.firstExpansionOffer?.baseCapacity} 提升至 ${props.firstExpansionOffer?.totalCapacity}`,
);

watch(
  () => [props.modelValue, props.showFirstExpansionCoupon] as const,
  ([modelValue, showFirstExpansionCoupon]) => {
    if (!modelValue || !showFirstExpansionCoupon) {
      firstExpansionSelected.value = false;
    }
  },
);

const handleModelValueUpdate = (value: boolean) => {
  if (props.loading) return;
  emit("update:modelValue", value);
};

const closeDialog = () => {
  handleModelValueUpdate(false);
};

const toggleFirstExpansion = () => {
  if (props.loading) return;
  firstExpansionSelected.value = !firstExpansionSelected.value;
};

const confirmOpen = () => {
  if (props.loading) return;
  emit("confirm", {
    useFirstExpansionOffer:
      props.showFirstExpansionCoupon && firstExpansionSelected.value,
  });
};
</script>

<style lang="scss" scoped>
.cloud-space-open-dialog {
  display: flex;
  flex-direction: column;
  gap: 16px;

  .cloud-space-open-card {
    padding: 18px;
    border: 1px solid var(--el-color-primary-light-8);
    border-radius: 12px;
    background: linear-gradient(
      135deg,
      var(--el-color-primary-light-9),
      var(--el-fill-color-light)
    );

    .cloud-space-open-title {
      margin-bottom: 8px;
      color: var(--el-text-color-primary);
      font-size: 16px;
      font-weight: 600;
      line-height: 24px;
    }

    .cloud-space-open-desc {
      color: var(--el-text-color-regular);
      font-size: 13px;
      line-height: 22px;

      .cloud-space-open-highlight {
        color: var(--el-color-primary);
        font-weight: 600;
      }
    }
  }

  .cloud-space-open-coupon {
    position: relative;
    display: grid;
    min-height: 116px;
    overflow: hidden;
    grid-template-columns: 44px minmax(0, 1fr) 128px;
    border: 1px solid var(--el-color-warning-light-4);
    border-radius: 16px;
    background-color: var(--el-fill-color-blank);
    cursor: pointer;
    isolation: isolate;
    transition:
      border-color 0.18s ease,
      background-color 0.18s ease,
      transform 0.18s ease;

    &:focus-visible {
      outline: 2px solid var(--el-color-danger);
      outline-offset: 3px;
    }

    &:hover {
      border-color: var(--el-color-warning-light-3);
      background-color: var(--el-color-warning-light-9);
      transform: translateY(-1px);
    }

    &.is-selected {
      border-color: var(--el-color-danger-light-3);
      background-color: var(--el-color-danger-light-9);

      .cloud-space-open-coupon-check {
        background: linear-gradient(
          180deg,
          var(--el-color-danger-light-8),
          var(--el-color-warning-light-9)
        );
      }
    }

    &.is-disabled {
      cursor: not-allowed;
      opacity: 0.72;
      transform: none;
    }

    .cloud-space-open-coupon-check {
      display: flex;
      align-items: center;
      justify-content: center;
      background-color: var(--el-color-warning-light-9);
      transition:
        background-color 0.18s ease,
        color 0.18s ease;

      .cloud-space-open-coupon-check-icon {
        position: relative;
        width: 18px;
        height: 18px;
        border: 2px solid var(--el-border-color-darker);
        border-radius: 50%;
        background-color: transparent;
        transition:
          border-color 0.18s ease,
          background-color 0.18s ease;

        &.is-checked {
          border-color: var(--el-color-danger);
          background-color: var(--el-color-danger);

          &::after {
            content: "";
            position: absolute;
            top: 2px;
            left: 5px;
            width: 4px;
            height: 8px;
            border: solid var(--el-color-white);
            border-width: 0 2px 2px 0;
            transform: rotate(45deg);
          }
        }
      }
    }

    .cloud-space-open-coupon-content {
      position: relative;
      z-index: 1;
      display: flex;
      flex-direction: column;
      justify-content: center;
      min-width: 0;
      overflow: hidden;
      gap: 7px;
      padding: 14px 16px;
      background: linear-gradient(
        135deg,
        var(--el-fill-color-blank),
        var(--el-color-warning-light-9)
      );

      .cloud-space-open-coupon-top {
        position: relative;
        z-index: 1;
        display: flex;
        align-items: center;
        flex-wrap: wrap;
        gap: 8px;
      }

      .cloud-space-open-coupon-badge {
        width: fit-content;
        padding: 2px 8px;
        border: 1px solid var(--el-color-danger-light-5);
        border-radius: 999px;
        background-color: var(--el-color-danger-light-9);
        color: var(--el-color-danger);
        font-size: 12px;
        font-weight: 800;
        line-height: 18px;
      }

      .cloud-space-open-coupon-price {
        display: flex;
        align-items: center;
        gap: 6px;
        min-width: 0;

        .cloud-space-open-coupon-price-original {
          color: var(--el-text-color-secondary);
          font-size: 12px;
          font-weight: 600;
          line-height: 18px;
          text-decoration: line-through;
        }

        .cloud-space-open-coupon-price-current {
          padding: 0 2px;
          color: var(--el-color-danger-dark-2);
          font-size: 12px;
          font-weight: 700;
          line-height: 18px;
          white-space: nowrap;
        }
      }

      .cloud-space-open-coupon-hero {
        position: relative;
        z-index: 1;
        display: flex;
        align-items: flex-end;
        gap: 8px;
      }

      .cloud-space-open-coupon-hero-number {
        color: var(--el-color-danger);
        font-size: 34px;
        font-weight: 800;
        line-height: 36px;
        letter-spacing: -1px;
      }

      .cloud-space-open-coupon-hero-unit {
        margin-bottom: 4px;
        padding: 2px 7px;
        border: 1px solid var(--el-color-warning-light-5);
        border-radius: 999px;
        background-color: var(--el-fill-color-blank);
        color: var(--el-color-warning-dark-2);
        font-size: 12px;
        font-weight: 700;
        line-height: 18px;
      }

      .cloud-space-open-coupon-note {
        position: relative;
        z-index: 1;
        width: fit-content;
        color: var(--el-text-color-secondary);
        font-size: 13px;
        font-weight: 500;
        line-height: 19px;
        white-space: nowrap;
      }
    }

    .cloud-space-open-coupon-value {
      position: relative;
      z-index: 1;
      display: flex;
      flex-direction: column;
      align-items: center;
      justify-content: center;
      gap: 8px;
      min-width: 0;
      padding: 14px 12px;
      background:
        radial-gradient(
          circle at 50% 2%,
          rgba(255, 255, 255, 0.45),
          transparent 25%
        ),
        linear-gradient(
          180deg,
          var(--el-color-danger),
          var(--el-color-warning) 86%
        );
      color: var(--el-color-white);
      text-align: center;

      &::before,
      &::after {
        content: "";
        position: absolute;
        left: -9px;
        width: 18px;
        height: 18px;
        border-radius: 50%;
        background-color: var(--el-bg-color);
        pointer-events: none;
      }

      &::before {
        top: -9px;
      }

      &::after {
        bottom: -9px;
      }

      .cloud-space-open-coupon-value-title {
        color: rgba(255, 255, 255, 0.86);
        font-size: 12px;
        font-weight: 600;
        line-height: 16px;
      }

      .cloud-space-open-coupon-value-total {
        display: inline-flex;
        align-items: baseline;
        justify-content: center;
        gap: 4px;
        color: var(--el-color-white);
        font-weight: 800;
        line-height: 24px;
        white-space: nowrap;

        .cloud-space-open-coupon-value-base {
          font-size: 14px;
          font-weight: 700;
          opacity: 0.82;
        }

        .cloud-space-open-coupon-value-arrow {
          font-size: 13px;
          font-weight: 700;
          opacity: 0.72;
        }

        .cloud-space-open-coupon-value-upgraded {
          font-size: 21px;
          font-weight: 900;
          letter-spacing: -0.5px;
        }
      }

      .cloud-space-open-coupon-value-unit {
        padding: 2px 8px;
        border-radius: 999px;
        background-color: rgba(255, 255, 255, 0.2);
        color: var(--el-color-white);
        font-size: 12px;
        font-weight: 700;
        line-height: 16px;
      }
    }
  }

  .cloud-space-open-list {
    display: flex;
    flex-direction: column;
    gap: 10px;

    .cloud-space-open-item {
      display: flex;
      align-items: flex-start;
      gap: 8px;
      color: var(--el-text-color-regular);
      font-size: 13px;
      line-height: 20px;

      .cloud-space-open-dot {
        flex-shrink: 0;
        width: 7px;
        height: 7px;
        margin-top: 6px;
        border-radius: 50%;
        background-color: var(--el-color-primary);
      }
    }
  }
}

.cloud-space-open-footer {
  display: flex;
  justify-content: flex-end;
}

@media (max-width: 520px) {
  .cloud-space-open-dialog {
    .cloud-space-open-coupon {
      grid-template-columns: 44px minmax(0, 1fr);

      .cloud-space-open-coupon-value {
        grid-column: 1 / -1;

        &::before,
        &::after {
          display: none;
        }
      }
    }
  }
}

@media (prefers-reduced-motion: reduce) {
  .cloud-space-open-dialog {
    .cloud-space-open-coupon {
      transition: none;

      &:hover {
        transform: none;
      }
    }
  }
}
</style>
