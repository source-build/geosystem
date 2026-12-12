import { computed, onBeforeUnmount, ref } from "vue";
import { ElMessage, ElMessageBox } from "element-plus";
import {
  getActiveDiagnoseOptimizeReports,
  getDiagnoseOptimizeReportList,
  getDiagnoseReportDetail,
  queryTenantPricingInfo,
  unlockDiagnoseOptimizeReport,
} from "@/api/biz/diagnosis";
import { showLoading, showToastFail, showToastOk } from "@/components/f-toast";
import { getLocalStoreUserInfo } from "@/utils/auth";
import bus from "@/utils/bus";
import type {
  DiagnosisReport,
  DiagnosisTask,
  ReferenceMaterial,
} from "./reportTypes";

export function useDiagnosisReport() {
  const loading = ref(false);
  const loadError = ref("");
  const report = ref<DiagnosisReport | null>(null);
  const task = ref<DiagnosisTask | null>(null);
  const referenceMaterialsData = ref<ReferenceMaterial[]>([]);
  const currentUserId = getLocalStoreUserInfo()?.id;
  const isOwnReport = computed(
    () => task.value && Number(task.value.user_id) === Number(currentUserId),
  );
  const optimizePrice = ref("0.00");
  const optimizeReports = ref<any[]>([]);
  const optimizeReportsLoading = ref(false);
  const optimizeReportsRequesting = ref(false);
  let optimizeReportPollTimer: ReturnType<typeof setInterval> | undefined;
  let disposed = false;
  let loadVersion = 0;
  let corePollTimer: ReturnType<typeof setTimeout> | undefined;

  function stopCorePolling() {
    if (corePollTimer) clearTimeout(corePollTimer);
    corePollTimer = undefined;
  }

  function scheduleCorePolling(id: string, version: number, deadline: number) {
    stopCorePolling();
    if (
      disposed ||
      version !== loadVersion ||
      report.value?.core_diagnosis_status !== "pending" ||
      Date.now() >= deadline
    )
      return;
    corePollTimer = setTimeout(async () => {
      corePollTimer = undefined;
      if (disposed || version !== loadVersion) return;
      try {
        const { data: response } = await getDiagnoseReportDetail(id);
        if (disposed || version !== loadVersion) return;
        if (response.result?.report) report.value = response.result.report;
        if (response.result?.task) task.value = response.result.task;
        if (Array.isArray(response.result?.reference_materials)) {
          referenceMaterialsData.value = response.result.reference_materials;
        }
      } catch {
      } finally {
        if (!disposed && version === loadVersion)
          scheduleCorePolling(id, version, deadline);
      }
    }, 5000);
  }

  const optimizeSuanli = computed(() => Number(optimizePrice.value) || 0);

  function stopOptimizeReportPolling() {
    if (optimizeReportPollTimer) {
      clearInterval(optimizeReportPollTimer);
      optimizeReportPollTimer = undefined;
    }
  }

  function syncOptimizeReportPolling() {
    stopOptimizeReportPolling();
    if (disposed) return;
    if (
      optimizeReports.value.some((item) => [1, 2].includes(Number(item.status)))
    ) {
      optimizeReportPollTimer = setInterval(refreshActiveOptimizeReports, 5000);
    }
  }

  async function loadOptimizeReports(refreshActive = true) {
    const taskId = task.value?.id;
    if (!taskId || optimizeReportsRequesting.value || disposed) return;

    optimizeReportsRequesting.value = true;
    optimizeReportsLoading.value = true;
    try {
      const { data: response } = await getDiagnoseOptimizeReportList({
        diagnose_task_id: taskId,
        page: 1,
        page_size: 100,
      });
      if (!disposed && task.value?.id === taskId) {
        optimizeReports.value = Array.isArray(response.result?.rows)
          ? response.result.rows
          : [];
      }
    } catch (error: any) {
      ElMessage.error(error?.err_msg || "优化方案列表加载失败");
    } finally {
      optimizeReportsRequesting.value = false;
      optimizeReportsLoading.value = false;
    }

    if (disposed) return;
    if (task.value?.id !== taskId) {
      if (isOwnReport.value) await loadOptimizeReports();
      return;
    }
    if (refreshActive) await refreshActiveOptimizeReports();
    else syncOptimizeReportPolling();
  }

  async function refreshActiveOptimizeReports() {
    const taskId = task.value?.id;
    if (!taskId || optimizeReportsRequesting.value || disposed) return;

    optimizeReportsRequesting.value = true;
    const hadActiveReport = optimizeReports.value.some((item) =>
      [1, 2].includes(Number(item.status)),
    );
    try {
      const { data: response } = await getActiveDiagnoseOptimizeReports();
      if (disposed || task.value?.id !== taskId) return;
      const activeReports = (
        Array.isArray(response.result) ? response.result : []
      ).filter((item: any) => {
        return Number(item.diagnose_task_id) === Number(taskId);
      });

      if (activeReports.length) {
        optimizeReports.value = [
          ...activeReports,
          ...optimizeReports.value.filter(
            (item) => ![1, 2].includes(Number(item.status)),
          ),
        ];
      } else if (hadActiveReport) {
        optimizeReportsRequesting.value = false;
        await loadOptimizeReports(false);
        return;
      }
    } catch (error: any) {
      console.error("优化方案生成进度查询失败", error);
    } finally {
      optimizeReportsRequesting.value = false;
      if (!disposed && task.value?.id !== taskId && isOwnReport.value) {
        await loadOptimizeReports();
      } else {
        syncOptimizeReportPolling();
      }
    }
  }

  async function handleOptimizeUnlock(isRegenerate = false) {
    if (!task.value?.id) return;

    try {
      await ElMessageBox.confirm(
        isRegenerate
          ? `重新生成将创建新的优化报告，并再次消耗 ${optimizeSuanli.value} 算力，是否继续？`
          : `解锁优化建议将消耗 ${optimizeSuanli.value} 算力，是否确认解锁？`,
        isRegenerate ? "确认重新生成" : "确认解锁",
        {
          confirmButtonText: isRegenerate ? "继续生成" : "确认解锁",
          cancelButtonText: "取消",
          type: "warning",
        },
      );
    } catch {
      return;
    }

    try {
      showLoading(isRegenerate ? "正在创建新版方案..." : "正在解锁方案...");
      const { data: response } = await unlockDiagnoseOptimizeReport({
        diagnose_task_id: task.value.id,
      });
      showToastOk(
        `方案已创建，消耗 ${response.result?.amount ?? optimizeSuanli.value} 算力`,
      );
      bus.emit("refresh-account-balance");
      await loadOptimizeReports();
    } catch (error: any) {
      showToastFail(error?.err_msg || "方案创建失败");
    }
  }

  async function loadReportDetail(id: string) {
    const version = ++loadVersion;
    stopCorePolling();
    stopOptimizeReportPolling();
    report.value = null;
    task.value = null;
    optimizeReports.value = [];
    referenceMaterialsData.value = [];
    if (!id) {
      loading.value = false;
      loadError.value = "缺少诊断任务编号";
      return;
    }
    loading.value = true;
    loadError.value = "";
    try {
      const { data: response } = await getDiagnoseReportDetail(id);
      if (disposed || version !== loadVersion) return;
      report.value = response.result.report;
      task.value = response.result.task;
      referenceMaterialsData.value = Array.isArray(
        response.result.reference_materials,
      )
        ? response.result.reference_materials
        : [];
      scheduleCorePolling(id, version, Date.now() + 15 * 60 * 1000);
      if (isOwnReport.value) await loadOptimizeReports();
    } catch (error: any) {
      if (disposed || version !== loadVersion) return;
      loadError.value = error?.err_msg || "报告加载失败，请稍后重试";
    } finally {
      if (!disposed && version === loadVersion) loading.value = false;
    }
  }
  async function loadPricing() {
    try {
      const { data: response } = await queryTenantPricingInfo();
      optimizePrice.value =
        response.result?.ai_diagnose_task_optimize_price ?? "0.00";
    } catch {}
  }

  onBeforeUnmount(() => {
    disposed = true;
    stopCorePolling();
    stopOptimizeReportPolling();
  });
  return {
    loading,
    loadError,
    report,
    task,
    referenceMaterialsData,
    isOwnReport,
    optimizeReports,
    optimizeReportsLoading,
    optimizeSuanli,
    refreshActiveOptimizeReports,
    handleOptimizeUnlock,
    loadReportDetail,
    loadPricing,
  };
}
