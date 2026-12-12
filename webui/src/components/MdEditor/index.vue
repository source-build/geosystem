<template>
  <MdEditor
    ref="editorRef"
    v-model="content"
    mode="wysiwyg"
    language="zh-CN"
    preview-theme="default"
    code-theme="github"
    :placeholder="props.placeholder"
    :no-upload-img="true"
    :show-code-row-number="false"
    :toolbars="toolbars"
    :def-toolbars="slots.toolbar?.()"
    :max-length="props.maxLength || undefined"
    :style="{ height: props.height, width: '100%' }"
  />
</template>

<script setup lang="ts">
import {
  MdEditor,
  allToolbar,
  type ExposeParam,
  type ToolbarNames,
} from "md-editor-v3";
import "md-editor-v3/lib/style.css";

const props = withDefaults(
  defineProps<{
    modelValue: string;
    height?: string;
    maxLength?: number;
    placeholder?: string;
  }>(),
  {
    height: "380px",
    maxLength: undefined,
    placeholder: "请输入文章正文",
  },
);
const emit = defineEmits<{ (e: "update:modelValue", val: string): void }>();
defineExpose({ saveSelection, insertText });
const slots = useSlots();

const editorRef = ref<ExposeParam>();
let selection: { anchor: number; head: number } | undefined;

const content = computed({
  get: () => props.modelValue,
  set: (val: string) => emit("update:modelValue", val),
});
const toolbars = computed<ToolbarNames[] | undefined>(() =>
  slots.toolbar
    ? allToolbar.flatMap((toolbar) =>
        toolbar === "image"
          ? slots.toolbar!().map((_, index) => index)
          : [toolbar],
      )
    : undefined,
);

function saveSelection() {
  const range = editorRef.value?.getEditorView()?.state.selection.main;
  if (range) selection = { anchor: range.anchor, head: range.head };
}

function insertText(text: string): boolean {
  const editor = editorRef.value;
  const view = editor?.getEditorView();
  if (!editor || !view) return false;
  const range = selection || view.state.selection.main;
  if (
    props.maxLength &&
    view.state.doc.length - Math.abs(range.head - range.anchor) + text.length >
      props.maxLength
  ) {
    return false;
  }
  view.dispatch({ selection: { anchor: range.anchor, head: range.head } });
  editor.focus();
  editor.insert(() => ({ targetValue: text, select: false }));
  return true;
}
</script>

<style lang="scss" scoped>
:deep(.md-editor) {
  border-radius: 6px;
  border-color: var(--el-border-color);
}
</style>
