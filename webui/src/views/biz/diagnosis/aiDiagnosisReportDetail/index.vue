<template>
  <div
    ref="pageRef"
    class="page-rd"
    v-loading="loading"
    @scroll.passive="updateActiveSection"
  >
    <ReportTaskStatus v-if="task && Number(task.status) !== 7" :task="task" />
    <div
      v-if="report && task"
      ref="reportRef"
      class="rd diagnosis-report-detail"
    >
      <ReportOverview
        :report="report"
        :task="task"
        :groups="groups"
        :exporting="exporting"
        @export="exportPdf"
        @navigate="navigate"
      />
      <ReportModelInsights :report="report" mode="summary" />
      <ReportNextSteps :report="report" :groups="groups" @navigate="navigate" />
      <ReportQuestionAnalysis
        ref="questionAnalysisRef"
        :report="report"
        :groups="groups"
      />
      <ReportSources :groups="groups" />
      <ReportPlatformOverview
        :groups="groups"
        :brand-name="report.brand_name"
      />
      <ReportCompetitors :competitors="report.competitors || []" />
      <section
        v-if="isOwnReport"
        id="optimization-plan"
        class="report-section plan-section"
      >
        <OptimizeSuggestionCard
          :reports="optimizeReports"
          :loading="optimizeReportsLoading"
          :power="optimizeSuanli"
          :priority-focus="report.executive_summary?.priority_focus || []"
          @refresh="refreshActiveOptimizeReports"
          @unlock="handleOptimizeUnlock"
        />
      </section>
      <ReportDirectQuestion
        :report="report"
        :materials="referenceMaterialsData"
      />
      <ReportModelInsights :report="report" mode="details" />
      <ReportQuestions :questions="report.generated_questions || []" />
      <ReportFloatingNav
        v-if="report && task"
        :sections="sections"
        :active-section="activeSection"
        @navigate="navigate"
      />
    </div>

    <div v-else-if="!loading" class="load-empty">
      <h2>{{ loadError || "暂无报告数据" }}</h2>
      <p>可以重新加载报告，或返回诊断列表。</p>
      <el-button type="primary" @click="load">重新加载</el-button
      ><el-button @click="goBack">返回</el-button>
    </div>
  </div>
</template>

<script setup lang="ts" name="aiDiagnosisReportDetail">
import { computed, nextTick, onMounted, ref, watch } from "vue";
import { useRoute } from "vue-router";
import { ElMessage } from "element-plus";
import dayjs from "dayjs";
import { goBack } from "@/utils/route";
import "./components/report-shared.scss";
import ReportOverview from "./components/ReportOverview.vue";
import ReportTaskStatus from "./components/ReportTaskStatus.vue";
import ReportNextSteps from "./components/ReportNextSteps.vue";
import ReportQuestionAnalysis from "./components/ReportQuestionAnalysis.vue";
import ReportSources from "./components/ReportSources.vue";
import ReportPlatformOverview from "./components/ReportPlatformOverview.vue";
import ReportCompetitors from "./components/ReportCompetitors.vue";
import ReportDirectQuestion from "./components/ReportDirectQuestion.vue";
import ReportModelInsights from "./components/ReportModelInsights.vue";
import ReportQuestions from "./components/ReportQuestions.vue";
import ReportFloatingNav from "./components/ReportFloatingNav.vue";
import OptimizeSuggestionCard from "./components/OptimizeSuggestionCard.vue";
import { openReportPrintPreview } from "./components/ReportPrintPreview";
import { questionEvidence } from "./components/reportData";
import { useDiagnosisReport } from "./components/useDiagnosisReport";

const route = useRoute();
const {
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
} = useDiagnosisReport();
const pageRef = ref<HTMLElement>();
const reportRef = ref<HTMLElement>();
const questionAnalysisRef = ref<InstanceType<typeof ReportQuestionAnalysis>>();
const exporting = ref(false);
const activeSection = ref("report-overview");
const groups = computed(() =>
  report.value
    ? questionEvidence(report.value, referenceMaterialsData.value)
    : [],
);
const sectionCandidates = [
  { id: "report-overview", label: "概览" },
  { id: "ai-summary", label: "关键发现" },
  { id: "next-steps", label: "下一步" },
  { id: "question-analysis", label: "业务问题" },
  { id: "reference-materials", label: "内容与来源" },
  { id: "platform-overview", label: "平台表现" },
  { id: "competitor-analysis", label: "竞品" },
  { id: "optimization-plan", label: "优化方案" },
  { id: "direct-question", label: "品牌直问" },
  { id: "deep-insights", label: "待验证假设" },
  { id: "generated-questions", label: "问题记录" },
];
const visibleSectionIds = ref<string[]>([]);
const sections = computed(() =>
  sectionCandidates.filter((section) =>
    visibleSectionIds.value.includes(section.id),
  ),
);

async function navigate(id: string, question?: string) {
  if (id === "question-analysis" && question) {
    questionAnalysisRef.value?.selectQuestion(question);
    await nextTick();
  }
  const container = pageRef.value;
  const section = reportRef.value?.querySelector<HTMLElement>(`#${id}`);
  if (!container || !section) return;
  container.scrollTo({
    top:
      container.scrollTop +
      section.getBoundingClientRect().top -
      container.getBoundingClientRect().top -
      16,
    behavior: window.matchMedia("(prefers-reduced-motion: reduce)").matches
      ? "auto"
      : "smooth",
  });
}

function updateActiveSection() {
  const container = pageRef.value;
  if (!container) return;
  let active = "report-overview";
  sections.value.forEach((section) => {
    const element = reportRef.value?.querySelector<HTMLElement>(
      `#${section.id}`,
    );
    if (
      element &&
      element.getBoundingClientRect().top -
        container.getBoundingClientRect().top <=
        100
    )
      active = section.id;
  });
  activeSection.value = active;
}

function syncVisibleSections() {
  visibleSectionIds.value = sectionCandidates
    .filter((section) => reportRef.value?.querySelector(`#${section.id}`))
    .map((section) => section.id);
  updateActiveSection();
}

async function load() {
  await loadReportDetail(String(route.query.id || ""));
  await nextTick();
  syncVisibleSections();
}

async function exportPdf() {
  if (exporting.value || !reportRef.value || !report.value || !task.value)
    return;
  exporting.value = true;
  try {
    const brand =
      report.value.brand_name.replace(/[\\/:*?"<>|]/g, "").trim() || "品牌";
    const time = dayjs(task.value.finish_time || task.value.submit_time).format(
      "YYYYMMDD-HHmmss",
    );
    await openReportPrintPreview(
      reportRef.value,
      `${brand}-AI诊断报告-${time}.pdf`,
    );
    ElMessage.success("请在打印设置中选择“另存为 PDF”完成下载");
  } catch (error: any) {
    ElMessage.error(error?.err_msg || "PDF导出失败，请稍后重试");
  } finally {
    exporting.value = false;
  }
}

watch(() => route.query.id, load, { immediate: true });
watch(report, syncVisibleSections, { flush: "post" });
onMounted(loadPricing);
</script>

<style scoped lang="scss">
.page-rd {
  height: 100%;
  overflow-y: auto;
  background: transparent;
}
.rd {
  width: 100%;
  box-sizing: border-box;
  padding: 16px 20px 36px;
}
.load-empty {
  text-align: center;
  padding: 100px 20px;
  color: var(--el-text-color-secondary);
  h2 {
    font-size: 18px;
  }
  p {
    font-size: 13px;
    margin: 16px 0 24px;
  }
}
.plan-section :deep(.optimize-card) {
  border: 0;
  box-shadow: 0 2px 12px rgba(38, 60, 94, 0.035);
}
@media (max-width: 700px) {
  .rd {
    padding: 12px 12px 32px;
  }
}
</style>
