<template>
  <section id="platform-overview" class="card report-section">
    <div class="section-heading">
      <div>
        <h2 title="查看本次不同平台的表现。未提及品牌时，平均排位显示为“—”。">
          <ReportSectionIcon kind="platforms" />平台表现与推荐语境
        </h2>
      </div>
      <span class="muted platform-heading-note"
        >对比各平台提及品牌的比例与平均排位，查看品牌是被推荐、对比还是仅被提到。</span
      >
    </div>
    <div class="platform-grid">
      <article
        v-for="(item, index) in platforms"
        :key="item.platform"
        class="platform-item"
        :style="{
          '--platform-accent': colors[index % colors.length][0],
          '--platform-tint': colors[index % colors.length][1],
        }"
      >
        <div class="platform-summary">
          <div class="platform-info">
            <span class="platform"
              ><img
                v-if="platformIcons[item.platform]"
                :src="platformIcons[item.platform]"
                alt=""
              />{{ platformNames[item.platform] || item.platform }}</span
            >
            <span class="muted"
              >{{ item.stats.mentioned }}/{{ item.stats.total }} 条提及 ·
              平均排位 {{ item.stats.avgPosition }}</span
            >
          </div>
          <strong class="platform-rate"
            >{{ item.stats.rate }}<small>%</small></strong
          >
        </div>
        <div class="tags">
          <span v-for="brand in item.brands" :key="brand.brand" class="tag">{{
            brand.brand
          }}</span>
        </div>
      </article>
    </div>
    <p v-if="!platforms.length" class="empty-message">暂无可分析的平台表现。</p>
    <div class="contexts">
      <div v-for="item in contexts" :key="item.key">
        <span>{{ item.label }}</span><strong
          >{{ item.count }}<small> 条</small></strong
        >
      </div>
    </div>
    <p class="report-note">
      语境由系统分析，具体是否构成推荐请核对原文。平台之间的差异不等于已经确认了平台算法或来源偏好。
    </p>
  </section>
</template>
<script setup lang="ts">
import ReportSectionIcon from "./ReportSectionIcon.vue";
import { computed } from "vue";
import {
  competitorCounts,
  contextNames,
  evidenceStats,
  platformIcons,
  platformNames,
} from "./reportData";
import type { QuestionEvidence } from "./reportTypes";
const colors = [
  ["#005eec", "var(--report-blue-soft)"],
  ["#00e600", "var(--report-teal-soft)"],
  ["#8000ff", "var(--report-purple-soft)"],
  ["#ff8000", "var(--report-amber-soft)"],
  ["#00bfff", "var(--report-cyan-soft)"],
  ["#ff0000", "var(--report-rose-soft)"],
];
const props = defineProps<{ groups: QuestionEvidence[]; brandName: string }>();
const platforms = computed(() =>
  evidenceStats(props.groups).platforms.map((platform) => {
    const groups = props.groups.map((group) => ({
      ...group,
      answers: group.answers.filter(
        (item) => item.answer.platform === platform,
      ),
    }));
    return {
      platform,
      stats: evidenceStats(groups),
      brands: competitorCounts(
        groups.flatMap((group) => group.answers),
        props.brandName,
      ).slice(0, 3),
    };
  }),
);
const contexts = computed(() => {
  const answers = props.groups.flatMap((group) => group.answers);
  return [
    ...Object.entries(contextNames).map(([key, label]) => ({
      key,
      label,
      count: answers.filter(
        (item) =>
          item.answer.mentioned && item.answer.mention_context_type === key,
      ).length,
    })),
    {
      key: "not_mentioned",
      label: "未提及",
      count: answers.filter((item) => !item.answer.mentioned).length,
    },
    {
      key: "first",
      label: "排位第一",
      count: answers.filter(
        (item) => item.answer.mentioned && item.answer.mention_position === 1,
      ).length,
    },
    {
      key: "top3",
      label: "排位前三",
      count: answers.filter(
        (item) =>
          item.answer.mentioned &&
          !!item.answer.mention_position &&
          item.answer.mention_position <= 3,
      ).length,
    },
  ];
});
</script>
<style scoped lang="scss">
.platform-heading-note {
  margin-left: auto;
  text-align: right;
}
@media (max-width: 760px) {
  .platform-heading-note {
    margin-left: 0;
    text-align: left;
  }
}

.platform-grid {
  display: flex;
  flex-wrap: nowrap;
  gap: 12px;
  overflow-x: auto;
  padding-bottom: 8px;
  scrollbar-width: thin;
}
.platform-item {
  flex: 1 0 220px;
  box-sizing: border-box;
  position: relative;
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 18px 16px;
  background: #fff;
  border-radius: 10px;
  box-shadow: 0 3px 14px rgba(25, 36, 56, 0.045);
  .platform-rate {
    flex: none;
    color: var(--platform-accent);
    font-size: 28px;
    line-height: 1.2;
    font-weight: 600;
    small {
      font-size: 14px;
      margin-left: 3px;
    }
  }
}
.platform-item .tags {
  gap: 6px;
  .tag {
    padding: 3px 8px;
    font-size: 12px;
    line-height: 1.6;
    border-radius: 4px;
  }
}
.platform-summary {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
}
.platform-info {
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 8px;
  .muted {
    font-size: 11px;
  }
}
.contexts {
  display: grid;
  grid-template-columns: repeat(7, minmax(0, 1fr));
  gap: 16px;
  margin-top: 24px;
  padding-top: 20px;
  border-top: 1px solid var(--report-line);
  div {
    display: flex;
    flex-direction: column;
    align-items: center;
    text-align: center;
    gap: 10px;
  }
  span {
    color: var(--report-body);
    font-size: 12px;
  }
  strong {
    color: var(--report-text);
    font-size: 21px;
    font-weight: 600;
  }
  small {
    color: var(--report-muted);
    font-size: 12px;
    font-weight: 400;
  }
  div:nth-child(1) strong {
    color: #00e600;
  }
  div:nth-child(2) strong {
    color: #005eec;
  }
  div:nth-child(3) strong {
    color: #8000ff;
  }
  div:nth-child(4) strong {
    color: #ff0000;
  }
  div:nth-child(5) strong {
    color: #00bfff;
  }
  div:nth-child(6) strong {
    color: #ff8000;
  }
  div:nth-child(7) strong {
    color: #ff0000;
  }
}
@media (max-width: 760px) {
  .contexts {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}
@media print {
  .platform-grid {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    overflow: visible;
  }
}
</style>
