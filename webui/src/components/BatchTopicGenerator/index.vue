<template>
  <el-dialog
    :model-value="modelValue"
    @update:model-value="emit('update:modelValue', $event)"
    title="手动批量新增"
    width="900px"
    append-to-body
    align-center
    destroy-on-close
  >
    <div class="batch-intro">
      <el-icon class="batch-intro-icon"><InfoFilled /></el-icon>
      <span
        >通过 <b>前缀</b> × <b>主词</b> ×
        <b>后缀</b>
        两两/三三组合，批量生成选题文案，每行一条复制到剪切板。</span
      >
    </div>

    <div class="batch-generator">
      <template v-for="(col, idx) in cols" :key="col.key">
        <div class="batch-col" :class="`batch-col--${col.key}`">
          <div class="batch-col-head">
            <span class="batch-col-badge">
              <el-icon><component :is="col.icon" /></el-icon>
            </span>
            <span class="batch-col-title">{{ col.title }}</span>
            <div class="batch-col-actions">
              <el-button
                v-if="col.key !== 'main'"
                class="batch-col-use"
                text
                size="small"
                @click="useExample(col)"
                >使用示例</el-button
              >
              <span
                class="batch-col-count"
                :class="{
                  'is-error': counts[col.key] > col.max || counts[col.key] < 1,
                }"
              >
                <b>{{ counts[col.key] }}</b> / {{ col.max }}
              </span>
            </div>
          </div>
          <div class="batch-col-hint">{{ col.hint }}</div>
          <div
            v-if="col.key === 'main' && keyword"
            class="batch-keyword-req"
            :class="{ 'is-error': !mainContainsKeyword }"
          >
            <el-icon>
              <Check v-if="mainContainsKeyword" />
              <Close v-else />
            </el-icon>
            须包含关键词：<b>{{ keyword }}</b>
          </div>
          <el-input
            v-model="text[col.key]"
            type="textarea"
            :rows="14"
            resize="none"
            :placeholder="col.placeholder"
          />
        </div>
        <div v-if="idx < cols.length - 1" class="batch-arrow">
          <el-icon><ArrowRight /></el-icon>
        </div>
      </template>
    </div>

    <div class="batch-preview">
      <div class="batch-preview-head">
        <span class="batch-preview-title">
          <el-icon><View /></el-icon> 组合预览
        </span>
        <span class="batch-preview-count"
          >共 <b>{{ total }}</b> 条</span
        >
      </div>
      <div class="batch-preview-list">
        <template v-if="preview.length">
          <span
            v-for="(item, i) in preview"
            :key="i"
            class="batch-preview-item"
            >{{ item }}</span
          >
          <span v-if="total > preview.length" class="batch-preview-more"
            >还有 {{ total - preview.length }} 条…</span
          >
        </template>
        <span v-else class="batch-preview-empty"
          >填写前缀 / 主词 / 后缀后，此处实时预览组合结果</span
        >
      </div>
    </div>

    <template #footer>
      <div class="batch-footer">
        <span class="batch-footer-total">
          预计生成
          <b :class="{ 'is-over': total > 1000 }">{{ total }}</b> 条组合
          <span v-if="total > 1000" class="batch-footer-warn"
            >· 超过 1000 条，粘贴时请注意选题上限</span
          >
        </span>
        <div class="batch-footer-actions">
          <el-button @click="close">取消</el-button>
          <el-button type="primary" :loading="copyLoading" @click="handleCopy"
            >生成并复制</el-button
          >
        </div>
      </div>
    </template>
  </el-dialog>
</template>

<script setup lang="ts" name="BatchTopicGenerator">
import { showToastOk, showToastFail } from "@/components/f-toast";

interface ColConfig {
  key: "prefix" | "main" | "suffix";
  title: string;
  icon: string;
  max: number;
  hint: string;
  placeholder: string;
}

const props = defineProps<{
  modelValue: boolean;
  keyword: string;
}>();

const emit = defineEmits<{
  (e: "update:modelValue", value: boolean): void;
}>();

const copyLoading = ref(false);
const text = reactive<{ prefix: string; main: string; suffix: string }>({
  prefix: "",
  main: "",
  suffix: "",
});
const cols: ColConfig[] = [
  {
    key: "prefix",
    title: "前缀",
    icon: "Operation",
    max: 20,
    hint: "每行一个，必填（1-20 个）",
    placeholder: "推荐\n求推荐\n靠谱的",
  },
  {
    key: "main",
    title: "主词",
    icon: "Aim",
    max: 20,
    hint: "每行一个，必须包含关键词（1-20 个）",
    placeholder: "GEO优化\n智能锁\nxxx",
  },
  {
    key: "suffix",
    title: "后缀",
    icon: "Flag",
    max: 20,
    hint: "每行一个，必填（1-20 个）",
    placeholder: "厂家\n生产厂家\n公司\n服务商",
  },
];

const parsed = computed(() => {
  const split = (s: string) =>
    s
      .split(/\r?\n/)
      .map((t) => t.trim())
      .filter(Boolean);
  return {
    prefix: split(text.prefix),
    main: split(text.main),
    suffix: split(text.suffix),
  };
});
const counts = computed(() => ({
  prefix: parsed.value.prefix.length,
  main: parsed.value.main.length,
  suffix: parsed.value.suffix.length,
}));
const mainContainsKeyword = computed(() => {
  if (!props.keyword) return true;
  return parsed.value.main.some((m) => m.includes(props.keyword));
});
const results = computed(() => {
  const { prefix, main, suffix } = parsed.value;
  const set = new Set<string>();
  for (const m of main) {
    for (const p of ["", ...prefix]) {
      for (const s of ["", ...suffix]) {
        if (p === "" && s === "") continue;
        set.add(p + m + s);
      }
    }
  }
  return [...set];
});
const total = computed(() => results.value.length);
const preview = computed(() => results.value.slice(0, 6));

watch(
  () => props.modelValue,
  (v) => {
    if (v) {
      text.prefix = "";
      text.main = props.keyword || "";
      text.suffix = "";
    }
  },
);

const useExample = (col: ColConfig) => {
  text[col.key] = col.placeholder;
};
const close = () => {
  emit("update:modelValue", false);
};
const handleCopy = async () => {
  const { prefix, main, suffix } = parsed.value;
  if (prefix.length < 1) {
    showToastFail("请至少输入 1 个前缀");
    return;
  }
  if (main.length < 1) {
    showToastFail("请至少输入 1 个主词");
    return;
  }
  if (suffix.length < 1) {
    showToastFail("请至少输入 1 个后缀");
    return;
  }
  if (prefix.length > 20) {
    showToastFail("前缀最多 20 个");
    return;
  }
  if (main.length > 20) {
    showToastFail("主词最多 20 个");
    return;
  }
  if (suffix.length > 20) {
    showToastFail("后缀最多 20 个");
    return;
  }
  if (props.keyword && !mainContainsKeyword.value) {
    showToastFail(`主词必须包含关键词「${props.keyword}」`);
    return;
  }
  copyLoading.value = true;
  try {
    await navigator.clipboard.writeText(results.value.join("\n"));
    showToastOk(`已复制 ${results.value.length} 条组合`);
    close();
  } catch (error) {
    showToastFail("复制失败，请检查浏览器剪切板权限");
  } finally {
    copyLoading.value = false;
  }
};
</script>

<style lang="scss" scoped>
.batch-intro {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 12px;
  margin-bottom: 14px;
  border-radius: 6px;
  background-color: var(--el-color-primary-light-9);
  color: var(--el-text-color-regular);
  font-size: 12px;
  line-height: 1.5;

  .batch-intro-icon {
    color: var(--el-color-primary);
    font-size: 16px;
    flex-shrink: 0;
  }

  b {
    color: var(--el-color-primary);
  }
}

.batch-generator {
  display: flex;
  align-items: stretch;
  gap: 8px;

  .batch-col {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    padding: 12px;
    border-radius: 8px;
    background-color: var(--el-fill-color-light);

    &--prefix {
      --col-color: var(--el-color-primary);
    }

    &--main {
      --col-color: var(--el-color-success);
    }

    &--suffix {
      --col-color: var(--el-color-warning);
    }

    .batch-col-head {
      display: flex;
      align-items: center;
      gap: 8px;
      margin-bottom: 6px;

      .batch-col-badge {
        display: flex;
        align-items: center;
        justify-content: center;
        width: 26px;
        height: 26px;
        border-radius: 50%;
        background-color: var(--col-color);
        color: #fff;
        font-size: 15px;
        flex-shrink: 0;
      }

      .batch-col-title {
        font-size: 14px;
        font-weight: 600;
        color: var(--el-text-color-primary);
      }

      .batch-col-actions {
        margin-left: auto;
        display: flex;
        align-items: center;
        gap: 8px;

        .batch-col-count {
          font-size: 12px;
          color: var(--el-text-color-secondary);

          b {
            color: var(--col-color);
            font-weight: 600;
            font-size: 13px;
          }

          &.is-error b {
            color: var(--el-color-danger);
          }
        }
      }
    }

    .batch-col-hint {
      font-size: 12px;
      color: var(--el-text-color-secondary);
      margin-top: 5px;
      margin-bottom: 8px;
      line-height: 1;
    }

    .batch-keyword-req {
      display: flex;
      align-items: center;
      gap: 4px;
      font-size: 12px;
      color: var(--el-color-success);
      margin-bottom: 8px;

      b {
        font-weight: 600;
      }

      &.is-error {
        color: var(--el-color-danger);
      }
    }
  }

  .batch-arrow {
    display: flex;
    align-items: center;
    color: var(--el-text-color-placeholder);
    font-size: 20px;
    flex-shrink: 0;
  }
}

.batch-preview {
  margin-top: 14px;
  padding: 12px;
  border-radius: 8px;
  background-color: var(--el-fill-color-light);

  .batch-preview-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 10px;

    .batch-preview-title {
      display: flex;
      align-items: center;
      gap: 5px;
      font-size: 13px;
      font-weight: 600;
      color: var(--el-text-color-primary);
    }

    .batch-preview-count {
      font-size: 12px;
      color: var(--el-text-color-secondary);

      b {
        color: var(--el-color-primary);
        font-weight: 600;
      }
    }
  }

  .batch-preview-list {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    min-height: 28px;

    .batch-preview-item {
      padding: 3px 9px;
      border-radius: 4px;
      background-color: var(--el-bg-color);
      font-size: 12px;
      color: var(--el-text-color-primary);
      line-height: 1.4;
    }

    .batch-preview-more {
      align-self: center;
      font-size: 12px;
      color: var(--el-text-color-placeholder);
    }

    .batch-preview-empty {
      font-size: 12px;
      color: var(--el-text-color-placeholder);
    }
  }
}

.batch-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;

  .batch-footer-total {
    font-size: 13px;
    color: var(--el-text-color-regular);

    b {
      color: var(--el-color-primary);
      font-weight: 600;
      font-size: 15px;

      &.is-over {
        color: var(--el-color-danger);
      }
    }

    .batch-footer-warn {
      margin-left: 6px;
      font-size: 12px;
      color: var(--el-color-danger);
    }
  }

  .batch-footer-actions {
    display: flex;
    gap: 8px;
  }
}
</style>
