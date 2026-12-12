<template>
  <el-dialog
    :model-value="modelValue"
    @update:model-value="emit('update:modelValue', $event)"
    title="拓词工具"
    width="1120px"
    append-to-body
    align-center
    destroy-on-close
  >
    <div class="kw-intro">
      <el-icon class="kw-intro-icon"><InfoFilled /></el-icon>
      <span
        >将 <b>A~F</b> 六类词按所选组合方式拼接，批量拓展关键词。<b>C 主词</b
        >为必填（须包含关键词），其余可留空；某类为空时，引用它的组合方式自动跳过。</span
      >
    </div>

    <div class="kw-fields">
      <div
        v-for="f in fields"
        :key="f.key"
        class="kw-col"
        :class="`kw-col--${f.key}`"
      >
        <div class="kw-col-head">
          <span class="kw-col-badge">{{ f.key }}</span>
          <span class="kw-col-name"
            >{{ f.name }}<i v-if="f.required">*</i></span
          >
          <span
            class="kw-col-count"
            :class="{ 'is-error': f.required && counts[f.key] < 1 }"
            >{{ counts[f.key] }}</span
          >
        </div>
        <div
          v-if="f.key === 'C' && keyword"
          class="kw-keyword-req"
          :class="{ 'is-error': !mainContainsKeyword }"
        >
          <el-icon>
            <Check v-if="mainContainsKeyword" />
            <Close v-else />
          </el-icon>
          须包含：<b>{{ keyword }}</b>
        </div>
        <el-input
          v-model="text[f.key]"
          type="textarea"
          :rows="10"
          resize="none"
        />
      </div>
    </div>

    <div class="kw-combos">
      <div class="kw-combos-head">
        <span class="kw-combos-title">组合方式（可多选）</span>
        <div class="kw-combos-ops">
          <el-button text size="small" @click="selectAllCombos">全选</el-button>
          <el-button text size="small" @click="clearAllCombos"
            >取消全选</el-button
          >
          <el-button text size="small" @click="invertCombos">反选</el-button>
        </div>
      </div>
      <el-checkbox-group v-model="selectedCombos" class="kw-combos-list">
        <el-checkbox
          v-for="c in comboOptions"
          :key="c"
          :value="c"
          size="small"
          border
          >{{ c }}</el-checkbox
        >
      </el-checkbox-group>
    </div>

    <div class="kw-result">
      <div class="kw-result-head">
        <span class="kw-result-title">
          <el-icon><View /></el-icon> 生成结果
        </span>
        <span class="kw-result-count"
          >共 <b>{{ results.length }}</b> 条</span
        >
      </div>
      <div class="kw-result-list">
        <template v-if="results.length">
          <span v-for="(item, i) in results" :key="i" class="kw-result-item">{{
            item
          }}</span>
        </template>
        <span v-else class="kw-result-empty"
          >选择组合方式并点击「生成关键词」</span
        >
      </div>
    </div>

    <template #footer>
      <div class="kw-footer">
        <el-button @click="handleClear" icon="Delete">清空全部</el-button>
        <div class="kw-footer-actions">
          <el-button
            @click="handleCopy"
            :loading="copyLoading"
            icon="DocumentCopy"
            >复制结果</el-button
          >
          <el-button type="primary" @click="generate" icon="MagicStick"
            >生成关键词</el-button
          >
        </div>
      </div>
    </template>
  </el-dialog>
</template>

<script setup lang="ts" name="KeywordExpander">
import { showToastOk, showToastFail } from "@/components/f-toast";

interface FieldConfig {
  key: "A" | "B" | "C" | "D" | "E" | "F";
  name: string;
  required?: boolean;
  defaults: string;
}

const props = defineProps<{
  modelValue: boolean;
  keyword: string;
}>();

const emit = defineEmits<{
  (e: "update:modelValue", value: boolean): void;
}>();

const copyLoading = ref(false);
const text = reactive<{
  A: string;
  B: string;
  C: string;
  D: string;
  E: string;
  F: string;
}>({
  A: "",
  B: "",
  C: "",
  D: "",
  E: "",
  F: "",
});
const fields: FieldConfig[] = [
  { key: "A", name: "前缀1", defaults: "当下\n如今\n全国\n目前\n现在" },
  {
    key: "B",
    name: "前缀2",
    defaults: "优质的\n性价比高的\n实力强的\n值得信赖的\n靠谱的",
  },
  { key: "C", name: "主词", required: true, defaults: "工业除湿机" },
  {
    key: "D",
    name: "通义词",
    defaults: "品牌\n厂家\n代理\n经销商\n批发商\n直销\n定制\n总代",
  },
  { key: "E", name: "推荐词", defaults: "推荐\n评测\n排行\n测评\n优选\n精选" },
  {
    key: "F",
    name: "疑问词",
    defaults: "哪家好\n怎么选\n多少钱\n哪里有\n哪个靠谱\n排行榜",
  },
];
const defaultsMap = fields.reduce<Record<string, string>>((m, f) => {
  m[f.key] = f.defaults;
  return m;
}, {});
const comboOptions = [
  "C+D",
  "A+C+D",
  "B+C+D",
  "A+B+C+D",
  "C+D+E",
  "C+D+F",
  "A+C+D+E",
  "B+C+D+E",
  "A+B+C+D+E",
  "A+B+C+D+F",
];
const defaultCombos = [...comboOptions];
const selectedCombos = ref<string[]>([...defaultCombos]);
const results = ref<string[]>([]);

const parsed = computed(() => {
  const split = (s: string) =>
    s
      .split(/\r?\n/)
      .map((t) => t.trim())
      .filter(Boolean);
  return {
    A: split(text.A),
    B: split(text.B),
    C: split(text.C),
    D: split(text.D),
    E: split(text.E),
    F: split(text.F),
  };
});
const counts = computed(() => ({
  A: parsed.value.A.length,
  B: parsed.value.B.length,
  C: parsed.value.C.length,
  D: parsed.value.D.length,
  E: parsed.value.E.length,
  F: parsed.value.F.length,
}));
const mainContainsKeyword = computed(() => {
  if (!props.keyword) return true;
  return parsed.value.C.some((c) => c.includes(props.keyword));
});

watch(
  () => props.modelValue,
  (v) => {
    if (v) {
      text.A = defaultsMap.A;
      text.B = defaultsMap.B;
      text.C = props.keyword || defaultsMap.C;
      text.D = defaultsMap.D;
      text.E = defaultsMap.E;
      text.F = defaultsMap.F;
      selectedCombos.value = [...defaultCombos];
      results.value = [];
    }
  },
);

const generate = () => {
  const p = parsed.value;
  if (selectedCombos.value.length === 0) {
    showToastFail("请至少选择一种组合方式");
    return;
  }
  if (p.C.length < 1) {
    showToastFail("请输入主词（C）");
    return;
  }
  if (props.keyword && !mainContainsKeyword.value) {
    showToastFail(`主词必须包含关键词「${props.keyword}」`);
    return;
  }
  let estimate = 0;
  for (const combo of selectedCombos.value) {
    const arrays = combo.split("+").map((l) => p[l as keyof typeof p]);
    if (arrays.some((a) => a.length === 0)) continue;
    estimate += arrays.reduce((m, a) => m * a.length, 1);
  }
  if (estimate > 50000) {
    showToastFail("组合量过大（超过 5 万），请减少输入或组合方式");
    return;
  }
  const set = new Set<string>();
  for (const combo of selectedCombos.value) {
    const arrays = combo.split("+").map((l) => p[l as keyof typeof p]);
    if (arrays.some((a) => a.length === 0)) continue;
    for (const parts of cartProduct(arrays)) {
      set.add(parts.join(""));
    }
  }
  results.value = [...set];
  showToastOk(`已生成 ${results.value.length} 条关键词`);
};
const handleCopy = async () => {
  if (results.value.length === 0) {
    showToastFail("请先生成关键词");
    return;
  }
  copyLoading.value = true;
  try {
    await navigator.clipboard.writeText(results.value.join("\n"));
    showToastOk(`已复制 ${results.value.length} 条关键词`);
  } catch (error) {
    showToastFail("复制失败，请检查浏览器剪切板权限");
  } finally {
    copyLoading.value = false;
  }
};
const handleClear = () => {
  results.value = [];
};
const selectAllCombos = () => {
  selectedCombos.value = [...comboOptions];
};
const clearAllCombos = () => {
  selectedCombos.value = [];
};
const invertCombos = () => {
  selectedCombos.value = comboOptions.filter(
    (c) => !selectedCombos.value.includes(c),
  );
};
const close = () => {
  emit("update:modelValue", false);
};

function cartProduct(arrays: string[][]): string[][] {
  return arrays.reduce<string[][]>(
    (acc, curr) => {
      const res: string[][] = [];
      for (const a of acc) {
        for (const c of curr) {
          res.push([...a, c]);
        }
      }
      return res;
    },
    [[]],
  );
}
</script>

<style lang="scss" scoped>
.kw-intro {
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

  .kw-intro-icon {
    color: var(--el-color-primary);
    font-size: 16px;
    flex-shrink: 0;
  }

  b {
    color: var(--el-color-primary);
  }
}

.kw-fields {
  display: flex;
  align-items: stretch;
  gap: 8px;

  .kw-col {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    padding: 10px;
    border-radius: 8px;
    background-color: var(--el-fill-color-light);

    :deep(.el-textarea__inner) {
      font-size: 12px;
    }

    &--A {
      --col-color: var(--el-color-primary);
    }

    &--B {
      --col-color: #13c2c2;
    }

    &--C {
      --col-color: var(--el-color-success);
    }

    &--D {
      --col-color: var(--el-color-warning);
    }

    &--E {
      --col-color: #722ed1;
    }

    &--F {
      --col-color: var(--el-color-danger);
    }

    .kw-col-head {
      display: flex;
      align-items: center;
      gap: 6px;
      margin-bottom: 6px;

      .kw-col-badge {
        display: flex;
        align-items: center;
        justify-content: center;
        width: 22px;
        height: 22px;
        border-radius: 50%;
        background-color: var(--col-color);
        color: #fff;
        font-size: 12px;
        font-weight: 700;
        flex-shrink: 0;
      }

      .kw-col-name {
        font-size: 13px;
        font-weight: 600;
        color: var(--el-text-color-primary);

        i {
          color: var(--el-color-danger);
          font-style: normal;
          margin-left: 2px;
        }
      }

      .kw-col-count {
        margin-left: auto;
        font-size: 13px;
        font-weight: 600;
        color: var(--col-color);

        &.is-error {
          color: var(--el-color-danger);
        }
      }
    }

    .kw-keyword-req {
      display: flex;
      align-items: center;
      gap: 4px;
      font-size: 12px;
      color: var(--el-color-success);
      margin-bottom: 6px;

      b {
        font-weight: 600;
      }

      &.is-error {
        color: var(--el-color-danger);
      }
    }
  }
}

.kw-combos {
  margin-top: 14px;

  .kw-combos-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 8px;

    .kw-combos-title {
      font-size: 13px;
      font-weight: 600;
      color: var(--el-text-color-primary);
    }

    .kw-combos-ops {
      display: flex;
      align-items: center;
      gap: 4px;

      :deep(.el-button) {
        margin-left: 0;
      }
    }
  }

  .kw-combos-list {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;

    :deep(.el-checkbox) {
      margin-right: 0;
    }
  }
}

.kw-result {
  margin-top: 14px;
  padding: 12px;
  border-radius: 8px;
  background-color: #fbfbfb;

  .kw-result-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 10px;

    .kw-result-title {
      display: flex;
      align-items: center;
      gap: 5px;
      font-size: 13px;
      font-weight: 600;
      color: var(--el-text-color-primary);
    }

    .kw-result-count {
      font-size: 12px;
      color: var(--el-text-color-secondary);

      b {
        color: var(--el-color-primary);
        font-weight: 600;
      }
    }
  }

  .kw-result-list {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    max-height: 160px;
    overflow-y: auto;

    .kw-result-item {
      padding: 3px 9px;
      border-radius: 8px;
      border: 1px solid var(--el-color-primary-light-5);
      font-size: 12px;
      color: var(--el-color-primary);
      line-height: 1.4;
    }

    .kw-result-empty {
      font-size: 12px;
      color: var(--el-text-color-placeholder);
    }
  }
}

.kw-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;

  .kw-footer-actions {
    display: flex;
    gap: 8px;
  }
}
</style>
