<template>
  <div v-if="sites" class="site-overview">
    <div class="site-overview-main">
      <div
        class="site-gauge"
        role="img"
        :aria-label="`网站上线比例 ${total > 0 ? `${percent}%` : '暂无项目'}，已上线 ${formatNumber(published)} 个，总计 ${formatNumber(total)} 个`"
      >
        <svg viewBox="0 0 156 156" aria-hidden="true">
          <defs>
            <linearGradient
              :id="gradientId"
              x1="18"
              y1="126"
              x2="138"
              y2="20"
              gradientUnits="userSpaceOnUse"
            >
              <stop stop-color="#81c5ff" />
              <stop offset=".55" stop-color="#3688ff" />
              <stop offset="1" stop-color="#005eec" />
            </linearGradient>
          </defs>
          <g transform="rotate(135 78 78)">
            <circle
              class="gauge-track"
              cx="78"
              cy="78"
              r="60"
              :stroke-dasharray="`${arcLength} ${circumference - arcLength}`"
            />
            <circle
              v-if="published > 0"
              class="gauge-progress"
              :stroke="`url(#${gradientId})`"
              cx="78"
              cy="78"
              r="60"
              :stroke-dasharray="`${arcLength * ratio} ${circumference - arcLength * ratio}`"
            />
          </g>
        </svg>
        <div class="site-gauge-label"
          ><strong
            ><DashboardNumber
              v-if="total > 0"
              :value="percent"
              :decimals="percent % 1 ? 1 : 0"
            /><template v-else>—</template
            ><small v-if="total > 0">%</small></strong
          ><span>上线比例</span></div
        >
      </div>
      <div class="site-project-total"
        ><span class="site-project-label"
          ><DashboardIcon name="site" />网站项目</span
        ><strong><DashboardNumber :value="total" /><small>个</small></strong
        ><span class="site-project-note">{{ note }}</span></div
      >
    </div>
    <div class="site-state-grid">
      <div class="site-state site-state--published"
        ><span><i />已上线</span
        ><strong
          ><DashboardNumber :value="published" /><small>个</small></strong
        ></div
      >
      <div class="site-state site-state--draft"
        ><span><i />未上线</span
        ><strong
          ><DashboardNumber :value="numeric(sites.unpublished)" /><small
            >个</small
          ></strong
        ></div
      >
    </div>
    <p class="site-scope-note">{{
      total > 0
        ? "上线比例按当前项目状态计算"
        : "创建并发布网站后，将在这里展示上线情况"
    }}</p>
  </div>
  <div v-else class="site-empty"
    ><DashboardIcon name="site" /><span>暂无网站统计</span></div
  >
</template>

<script setup lang="ts">
import { computed } from "vue";
import DashboardNumber from "./DashboardNumber.vue";
import DashboardIcon from "./DashboardIcon.vue";
import type { BusinessOverview } from "@/api/dashboard";
import { formatNumber, numeric } from "../composables/useDashboard";

const props = withDefaults(
  defineProps<{
    sites?: BusinessOverview["sites"];
    note?: string;
    gradientId?: string;
  }>(),
  { note: "当前平台项目总量", gradientId: "dashboard-site-progress" },
);
const total = computed(() => Math.max(0, numeric(props.sites?.total)));
const published = computed(() => Math.max(0, numeric(props.sites?.published)));
const ratio = computed(() =>
  total.value > 0 ? Math.min(1, published.value / total.value) : 0,
);
const percent = computed(() => Number((ratio.value * 100).toFixed(1)));
const circumference = Math.PI * 120;
const arcLength = circumference * 0.75;
</script>

<style scoped lang="scss">
.site-overview {
  padding: 0 0 2px;
}
.site-overview-main {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 18px;
  padding: 0 0 8px;
}
.site-gauge {
  width: 142px;
  height: 142px;
  flex: 0 0 142px;
  position: relative;
}
.site-gauge svg {
  width: 100%;
  height: 100%;
}
.site-gauge circle {
  fill: none;
  stroke-width: 10;
  stroke-linecap: round;
}
.gauge-track {
  stroke: var(--db-soft);
}
.site-gauge-label {
  position: absolute;
  inset: 0;
  padding-top: 8px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 4px;
}
.site-gauge-label strong {
  color: var(--db-text);
  font-size: 29px;
  line-height: 1.2;
  font-weight: 650;
  font-variant-numeric: tabular-nums;
  letter-spacing: -1px;
}
.site-gauge-label strong small {
  color: var(--db-muted);
  font-size: 13px;
  font-weight: 400;
  margin-left: 2px;
  letter-spacing: 0;
}
.site-gauge-label > span {
  font-size: 10px;
  color: var(--db-muted);
}
.site-project-total {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  min-width: 0;
}
.site-project-label {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  color: var(--db-muted);
  font-size: 11px;
  white-space: nowrap;
}
.site-project-label svg {
  width: 14px;
  height: 14px;
  color: var(--db-blue);
}
.site-project-total > strong {
  color: var(--db-text);
  font-size: 29px;
  font-weight: 650;
  font-variant-numeric: tabular-nums;
  line-height: 1.35;
  margin: 5px 0;
  overflow-wrap: anywhere;
  max-width: 100%;
}
.site-project-total strong small {
  font-size: 11px;
  font-weight: 400;
  color: var(--db-muted);
  margin-left: 5px;
}
.site-project-note {
  color: var(--db-muted);
  font-size: 10px;
  white-space: nowrap;
}
.site-state-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}
.site-state {
  --site-state-color: var(--db-teal, #10b981);
  padding: 12px 14px;
  border-radius: 10px;
  background: color-mix(in srgb, var(--site-state-color) 6%, var(--db-surface));
}
.site-state--draft {
  --site-state-color: var(--db-orange, #f59e0b);
}
.site-state > span {
  display: flex;
  align-items: center;
  gap: 6px;
  color: var(--db-muted);
  font-size: 11px;
}
.site-state i {
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: var(--site-state-color);
}
.site-state > strong {
  display: block;
  margin-top: 6px;
  color: var(--db-text);
  font-size: 22px;
  line-height: 1.2;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  overflow-wrap: anywhere;
}
.site-state strong small {
  margin-left: 4px;
  color: var(--db-muted);
  font-size: 10px;
  font-weight: 400;
}
.site-scope-note {
  text-align: center;
  padding-top: 12px;
  font-size: 10px;
  color: var(--db-muted);
}
.site-empty {
  min-height: 230px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 12px;
  font-size: 12px;
  color: var(--db-muted);
}
.site-empty svg {
  width: 28px;
  height: 28px;
  opacity: 0.5;
}
@media (max-width: 1350px) and (min-width: 1200px) {
  .site-overview-main {
    gap: 8px;
  }
  .site-gauge {
    width: 122px;
    height: 122px;
    flex-basis: 122px;
  }
  .site-project-total > strong {
    font-size: 25px;
  }
  .site-project-note {
    font-size: 9px;
  }
}
</style>
