<template>
  <section id="generated-questions" class="card report-section">
    <div class="section-heading">
      <div>
        <h2
          title="保留原始问题与场景，复测时核对问题、平台、地域和模式是否一致。系统生成场景不代表真实搜索热度或已确认的目标客群。"
        >
          <ReportSectionIcon kind="questions" />本次诊断问题
        </h2>
      </div>
      <span class="question-total">共 {{ questions.length }} 道问题</span>
    </div>
    <div class="questions">
      <article
        v-for="(item, index) in questions"
        :key="`${index}-${item.question}`"
        :style="{ '--question-accent': angleColors[item.angle] || '#005eec' }"
      >
        <header class="question-card-head">
          <span class="question-number">Q{{ index + 1 }}</span
          ><span class="question-category">{{ item.angle }}</span>
        </header>
        <h3>{{ item.question }}</h3>
        <div v-if="item.user_scenario" class="question-scene">
          <span class="scene-label">提问场景</span>
          <p>{{ item.user_scenario }}</p>
        </div>
      </article>
    </div>
  </section>
</template>
<script setup lang="ts">
import ReportSectionIcon from "./ReportSectionIcon.vue";
import type { ReportQuestion } from "./reportTypes";
defineProps<{ questions: ReportQuestion[] }>();
const angleColors: Record<string, string> = {
  通用推荐: "#005eec",
  场景推荐: "#21ba45",
  价位推荐: "#ff8000",
  功能推荐: "#8000ff",
  对比推荐: "#ff2442",
  品牌直问: "#00a8c6",
};
</script>
<style scoped lang="scss">
.question-total {
  font-size: 12px;
  color: var(--report-muted);
}
.questions {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
  article {
    display: flex;
    flex-direction: column;
    min-width: 0;
    padding: 18px;
    background: #fff;
    box-shadow: 0 3px 14px rgba(25, 36, 56, 0.045);
    border-radius: 9px;
  }
  h3 {
    margin: 12px 0 16px;
    color: var(--report-text);
    font-size: 15px;
    font-weight: 600;
    line-height: 1.8;
    overflow-wrap: anywhere;
  }
}
.question-card-head {
  display: flex;
  align-items: center;
  gap: 9px;
}
.question-number {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 35px;
  height: 26px;
  padding: 0 5px;
  box-sizing: border-box;
  background: var(--question-accent);
  color: #fff;
  border-radius: 6px;
  font-size: 11px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}
.question-category {
  color: var(--question-accent);
  font-size: 12px;
  font-weight: 600;
}
.question-scene {
  margin-top: auto;
  padding-top: 10px;
  border-top: 1px solid rgba(36, 42, 56, 0.04);
  display: grid;
  grid-template-columns: auto minmax(0, 1fr);
  gap: 10px;
  align-items: baseline;
  .scene-label {
    color: var(--report-muted);
    font-size: 11px;
  }
  p {
    margin: 0;
    color: var(--report-body);
    font-size: 13px;
    line-height: 1.8;
    overflow-wrap: anywhere;
  }
}
@media (max-width: 760px) {
  .questions {
    grid-template-columns: 1fr;
  }
}
</style>
