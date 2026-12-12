<template>
  <div class="task-status" data-pdf-exclude>
    <el-alert :type="kind" :closable="false" show-icon>
      <template #title
        >诊断状态：{{
          names[Number(task.status)] || `未知状态（${task.status}）`
        }}</template
      >
      <p v-if="task.exception_reason" class="task-error">{{
        task.exception_reason
      }}</p>
      <p v-else-if="Number(task.status) === 6" class="task-error"
        >本次诊断发生异常，未返回具体错误原因。</p
      >
    </el-alert>
  </div>
</template>
<script setup lang="ts">
import { computed } from "vue";
import type { DiagnosisTask } from "./reportTypes";
const props = defineProps<{ task: DiagnosisTask }>();
const names: Record<number, string> = {
  1: "已提交",
  2: "服务端排队中",
  3: "客户端排队中",
  4: "处理中",
  5: "已取消",
  6: "服务异常",
  7: "报告已生成",
  9: "报告生成中",
};
const kind = computed(() =>
  Number(props.task.status) === 6
    ? "error"
    : props.task.exception_reason
      ? "warning"
      : Number(props.task.status) === 7
        ? "success"
        : Number(props.task.status) === 5
          ? "info"
          : "warning",
);
</script>
<style scoped>
.task-status {
  margin: 16px 20px 0;
}
.task-error {
  margin: 6px 0 0;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  line-height: 1.7;
}
@media (max-width: 760px) {
  .task-status {
    margin: 12px 12px 0;
  }
}
@media print {
  .task-status {
    display: none !important;
  }
}
</style>
