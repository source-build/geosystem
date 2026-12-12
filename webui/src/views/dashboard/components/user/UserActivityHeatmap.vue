<template>
  <div class="creation-activity" :aria-busy="loading">
    <div class="activity-summary">
      <p class="activity-range">{{ rangeLabel }}<span>每日创建任务量</span></p>
      <div class="activity-metrics">
        <div
          ><span>{{ partial ? "已加载任务" : "累计任务" }}</span
          ><strong
            ><DashboardNumber :value="loading ? 0 : total" separator="" /><small
              >个</small
            ></strong
          ></div
        >
        <div
          ><span>活跃天数</span
          ><strong
            ><DashboardNumber
              :value="loading ? 0 : activeDays"
              separator=""
            /><small>天</small></strong
          ></div
        >
        <div
          ><span>单日最高</span
          ><strong
            ><DashboardNumber :value="loading ? 0 : peak" separator="" /><small
              >个</small
            ></strong
          ></div
        >
      </div>
      <p class="activity-note">{{
        loading
          ? "正在汇总近 90 天的创作记录"
          : partial
            ? "部分业务更新失败，当前仅展示已加载数据"
            : total
              ? "颜色越深，当天创建的任务越多"
              : "近 90 天暂无创建任务，下一次创作从这里留下足迹"
      }}</p>
    </div>
    <div class="activity-calendar">
      <div class="activity-scroll">
        <div class="activity-board" :style="{ '--activity-weeks': weeks }">
          <div class="activity-months" aria-hidden="true"
            ><span
              v-for="month in months"
              :key="month.key"
              :style="{ gridColumn: month.column }"
              >{{ month.label }}</span
            ></div
          >
          <div class="activity-weekdays" aria-hidden="true"
            ><span>一</span><span /><span>三</span><span /><span>五</span
            ><span /><span>日</span></div
          >
          <div
            class="activity-grid"
            role="group"
            aria-label="近90天每日创建任务热力图"
          >
            <template
              v-for="(cell, index) in cells"
              :key="cell?.date || `blank-${index}`"
            >
              <el-tooltip
                v-if="cell"
                :disabled="loading"
                :trigger="['hover', 'focus']"
                placement="top"
                :show-after="80"
              >
                <template #content>
                  <div class="activity-tooltip"
                    ><strong>{{ cell.date }}</strong
                    ><span
                      >{{ partial ? "已加载业务" : "创建任务" }} ·
                      {{ cell.value }} 个</span
                    ><span
                      v-for="business in cell.businesses"
                      :key="business.key"
                      >{{ business.label }}<b>{{ business.value }} 个</b></span
                    ><small v-if="partial"
                      >部分业务更新失败，含上次数据或缺失业务</small
                    ></div
                  >
                </template>
                <button
                  class="activity-cell"
                  :class="`activity-level-${loading ? 0 : level(cell.value)}`"
                  type="button"
                  :disabled="loading"
                  :aria-label="`${cell.date}，${partial ? '已加载业务' : '创建任务'} ${cell.value} 个`"
                />
              </el-tooltip>
              <span v-else class="activity-placeholder" aria-hidden="true" />
            </template>
          </div>
          <div
            class="activity-legend"
            aria-label="颜色由浅到深表示每日任务量由少到多"
            ><span>较少</span
            ><i
              v-for="value in 5"
              :key="value"
              :class="`activity-level-${value - 1}`"
            /><span>较多</span></div
          >
        </div>
      </div>
      <details
        class="activity-data"
        :open="detailsOpen"
        :inert="loading"
        :style="{ visibility: loading ? 'hidden' : undefined }"
        @toggle="detailsOpen = ($event.target as HTMLDetailsElement).open"
      >
        <summary>查看每日数据</summary>
        <div v-if="!loading" class="activity-table-wrap"
          ><table
            ><caption class="activity-table-caption"
              >近90天{{
                partial ? "已加载业务" : "可见业务"
              }}创建任务数量</caption
            ><thead
              ><tr
                ><th scope="col">日期</th
                ><th
                  v-for="business in days[0]?.businesses || []"
                  :key="business.key"
                  scope="col"
                  >{{ business.label }}</th
                ><th scope="col">合计</th></tr
              ></thead
            ><tbody
              ><tr v-for="day in days" :key="day.date"
                ><th scope="row">{{ day.date }}</th
                ><td v-for="business in day.businesses" :key="business.key">{{
                  business.value
                }}</td
                ><td>{{ day.value }}</td></tr
              ></tbody
            ></table
          ></div
        >
      </details>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from "vue";
import dayjs from "dayjs";
import DashboardNumber from "../shared/DashboardNumber.vue";

const detailsOpen = ref(false);

interface ActivityDay {
  date: string;
  value: number;
  businesses: Array<{ key: string; label: string; value: number }>;
}

const props = defineProps<{
  days: ActivityDay[];
  loading?: boolean;
  partial?: boolean;
}>();
const total = computed(() =>
  props.days.reduce((sum, day) => sum + day.value, 0),
);
const activeDays = computed(
  () => props.days.filter((day) => day.value > 0).length,
);
const peak = computed(() => Math.max(0, ...props.days.map((day) => day.value)));
const offset = computed(() =>
  props.days.length ? (dayjs(props.days[0].date).day() + 6) % 7 : 0,
);
const weeks = computed(() => Math.ceil((offset.value + props.days.length) / 7));
const cells = computed<Array<ActivityDay | null>>(() => [
  ...Array.from({ length: offset.value }, () => null),
  ...props.days,
  ...Array.from(
    { length: weeks.value * 7 - offset.value - props.days.length },
    () => null,
  ),
]);
const months = computed(() =>
  props.days.flatMap((day, index) => {
    const date = dayjs(day.date);
    if (date.date() !== 1 && (index !== 0 || date.date() > 24)) return [];
    return [
      {
        key: day.date,
        label: `${date.month() + 1}月`,
        column: Math.floor((offset.value + index) / 7) + 1,
      },
    ];
  }),
);
const rangeLabel = computed(() =>
  props.days.length
    ? `${dayjs(props.days[0].date).format("YYYY.MM.DD")} — ${dayjs(props.days[props.days.length - 1].date).format("YYYY.MM.DD")}`
    : "近 90 天",
);
const level = (value: number) =>
  value <= 0 || !peak.value
    ? 0
    : Math.min(4, Math.ceil((value / peak.value) * 4));
</script>

<style scoped lang="scss">
.creation-activity {
  --activity-cell: 16px;
  --activity-empty: color-mix(in srgb, var(--db-muted) 10%, var(--db-surface));
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 16px;
  padding: 4px 0 0;
}
.activity-summary {
  grid-row: 2;
  min-width: 0;
}
.activity-range {
  margin: 0;
  color: var(--db-text);
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}
.activity-range > span {
  display: block;
  margin-top: 7px;
  color: var(--db-muted);
  font-size: 11px;
}
.activity-metrics {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12px;
  margin-top: 14px;
}
.activity-metrics > div {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.activity-metrics > div > span {
  font-size: 11px;
  color: var(--db-muted);
}
.activity-metrics strong {
  color: var(--db-text);
  font-size: 28px;
  line-height: 1.2;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  overflow-wrap: anywhere;
}
.activity-metrics small {
  margin-left: 5px;
  color: var(--db-muted);
  font-size: 11px;
  font-weight: 400;
}
.activity-note {
  margin: 18px 0 0;
  color: var(--db-muted);
  font-size: 11px;
  line-height: 1.6;
}
.activity-calendar {
  grid-row: 1;
  min-width: 0;
  width: 100%;
  max-width: 100%;
}
.activity-scroll {
  overflow-x: auto;
  padding: 3px;
}
.activity-board {
  display: grid;
  grid-template-columns: 18px auto;
  grid-template-rows: 20px auto 26px;
  column-gap: 8px;
  width: max-content;
  margin: 0 0 0 auto;
}
.activity-months {
  display: grid;
  grid-column: 2;
  grid-template-columns: repeat(var(--activity-weeks), var(--activity-cell));
  column-gap: 5px;
  color: var(--db-muted);
  font-size: 10px;
}
.activity-months span {
  white-space: nowrap;
}
.activity-weekdays {
  display: grid;
  grid-row: 2;
  grid-template-rows: repeat(7, var(--activity-cell));
  gap: 5px;
  color: var(--db-muted);
  font-size: 10px;
  text-align: center;
  align-items: center;
}
.activity-grid {
  display: grid;
  grid-column: 2;
  grid-row: 2;
  grid-auto-flow: column;
  grid-template-columns: repeat(var(--activity-weeks), var(--activity-cell));
  grid-template-rows: repeat(7, var(--activity-cell));
  gap: 5px;
}
.activity-cell,
.activity-placeholder {
  display: block;
  width: var(--activity-cell);
  height: var(--activity-cell);
  padding: 0;
  border: 0;
  border-radius: 3px;
}
.activity-cell {
  cursor: pointer;
  transition: background-color 0.6s ease;
}
.activity-cell:disabled {
  cursor: default;
  opacity: 1;
}
.activity-cell:hover:not(:disabled),
.activity-cell:focus-visible {
  outline: 2px solid var(--db-violet);
  outline-offset: 2px;
}
.activity-level-0 {
  background: var(--activity-empty);
}
.activity-level-1 {
  background: color-mix(in srgb, var(--db-violet) 24%, var(--db-surface));
}
.activity-level-2 {
  background: color-mix(in srgb, var(--db-violet) 48%, var(--db-surface));
}
.activity-level-3 {
  background: color-mix(in srgb, var(--db-violet) 74%, var(--db-surface));
}
.activity-level-4 {
  background: var(--db-violet);
}
.activity-legend {
  grid-column: 2;
  display: flex;
  justify-content: flex-end;
  align-items: center;
  gap: 5px;
  color: var(--db-muted);
  font-size: 10px;
}
.activity-legend i {
  width: 10px;
  height: 10px;
  border-radius: 2px;
}
.activity-legend span:first-child {
  margin-right: 3px;
}
.activity-legend span:last-child {
  margin-left: 3px;
}
.activity-data {
  margin: 0 3px;
  font-size: 11px;
  color: var(--db-muted);
}
.activity-data summary {
  width: fit-content;
  margin-left: auto;
  padding: 5px 0;
  cursor: pointer;
}
.activity-table-wrap {
  max-height: 280px;
  overflow: auto;
  margin-top: 8px;
}
.activity-table-wrap table {
  width: 100%;
  border-collapse: collapse;
  white-space: nowrap;
  font-size: 11px;
}
.activity-table-wrap th,
.activity-table-wrap td {
  padding: 8px;
  text-align: right;
  border-bottom: 1px solid var(--db-grid);
}
.activity-table-wrap th {
  color: var(--db-text);
  font-weight: 500;
}
.activity-table-wrap th:first-child {
  text-align: left;
}
.activity-table-caption {
  text-align: left;
  padding: 6px 8px;
}
.activity-tooltip {
  display: flex;
  flex-direction: column;
  gap: 6px;
  min-width: 160px;
  font-size: 12px;
}
.activity-tooltip strong {
  font-weight: 600;
}
.activity-tooltip > span {
  display: flex;
  justify-content: space-between;
  gap: 20px;
}
.activity-tooltip b {
  font-weight: 400;
  font-variant-numeric: tabular-nums;
}
.activity-tooltip small {
  max-width: 220px;
  font-size: 10px;
  opacity: 0.8;
}
@media (max-width: 480px) {
  .activity-metrics strong {
    font-size: 23px;
  }
}
@media (prefers-reduced-motion: reduce) {
  .activity-cell {
    transition: none;
  }
}
@media (forced-colors: active) {
  .activity-cell {
    border: 1px solid CanvasText;
  }
  .activity-cell:not(.activity-level-0) {
    background: Highlight;
    forced-color-adjust: none;
  }
}
</style>
