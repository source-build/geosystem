<template>
  <main class="special-diagnosis">
    <SpecialDiagnosisLaunch
      :reports-available="reportsAvailable"
      :source-task-id="sourceTaskId"
      @created="goToReports"
      @reports="goToReports"
    />
  </main>
</template>

<script setup lang="ts">
import { computed } from "vue";
import { useRoute, useRouter } from "vue-router";
import SpecialDiagnosisLaunch from "./SpecialDiagnosisLaunch.vue";

defineOptions({ name: "specialDiagnosis" });

const router = useRouter();
const route = useRoute();
const sourceTaskId = computed(() => {
  const value = Number(route.query.prefill_task_id);
  return Number.isSafeInteger(value) && value > 0 ? value : undefined;
});

const reportPath = "/biz/diagnosis/specialDiagnosisReport";
const reportsAvailable = computed(() =>
  router.getRoutes().some((route) => route.path === reportPath),
);

function goToReports() {
  if (reportsAvailable.value) void router.push(reportPath);
}
</script>

<style scoped>
.special-diagnosis {
  height: 100%;
  overflow: auto;
  padding: 12px;
  box-sizing: border-box;
}
</style>
