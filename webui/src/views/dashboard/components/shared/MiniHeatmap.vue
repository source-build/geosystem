<template>
  <div class="mini-heatmap" :aria-busy="loading">
    <div class="mini-heatmap-scroll">
      <div
        class="mini-heatmap-board"
        :style="{ '--hm-weeks': weeks, '--hm-cell': `${cellSize}px` }"
      >
        <div class="mini-heatmap-months" aria-hidden="true"
          ><span
            v-for="month in months"
            :key="month.key"
            :style="{ gridColumn: month.column }"
            >{{ month.label }}</span
          ></div
        >
        <div class="mini-heatmap-weekdays" aria-hidden="true"
          ><span>一</span><span /><span>三</span><span /><span>五</span
          ><span /><span>日</span></div
        >
        <div
          class="mini-heatmap-grid"
          role="group"
          :aria-label="`${label}每日热力图`"
        >
          <template
            v-for="(cell, index) in cells"
            :key="cell?.date || `blank-${index}`"
          >
            <el-tooltip
              v-if="cell"
              :disabled="loading"
              trigger="hover"
              placement="top"
              :show-after="80"
            >
              <template #content
                ><div class="mini-heatmap-tip"
                  ><strong>{{ cell.date }}</strong
                  ><span>{{
                    loading ? "正在加载" : `${label} · ${cell.value} ${unit}`
                  }}</span></div
                ></template
              >
              <span
                class="mini-heatmap-cell"
                :class="`mini-heatmap-level-${loading ? 0 : level(cell.value)}`"
                :aria-label="`${cell.date}，${cell.value} ${unit}`"
              />
            </el-tooltip>
            <span v-else class="mini-heatmap-blank" aria-hidden="true" />
          </template>
        </div>
        <div class="mini-heatmap-legend"
          ><span>少</span
          ><i
            v-for="value in 5"
            :key="value"
            :class="`mini-heatmap-level-${value - 1}`"
            aria-hidden="true"
          /><span>多</span></div
        >
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from "vue";
import dayjs from "dayjs";

const props = withDefaults(
  defineProps<{
    days: Array<{ date: string; value: number }>;
    loading?: boolean;
    label?: string;
    unit?: string;
    cellSize?: number;
  }>(),
  { label: "任务", unit: "个", cellSize: 14 },
);
const offset = computed(() =>
  props.days.length ? (dayjs(props.days[0].date).day() + 6) % 7 : 0,
);
const weeks = computed(() => Math.ceil((offset.value + props.days.length) / 7));
const cells = computed<Array<{ date: string; value: number } | null>>(() => [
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
const peak = computed(() => Math.max(0, ...props.days.map((day) => day.value)));
const level = (value: number) =>
  value <= 0 || !peak.value
    ? 0
    : Math.min(4, Math.ceil((value / peak.value) * 4));
</script>

<style scoped lang="scss">
.mini-heatmap {
  --hm-cell: 14px;
  --hm-accent: var(--db-teal, #0ecb8f);
  min-width: 0;
}
.mini-heatmap-scroll {
  overflow-x: auto;
  padding: 2px;
}
.mini-heatmap-board {
  display: grid;
  grid-template-columns: 14px auto;
  grid-template-rows: 16px auto 18px;
  column-gap: 6px;
  width: max-content;
  margin: 0 auto;
}
.mini-heatmap-months {
  display: grid;
  grid-column: 2;
  grid-template-columns: repeat(var(--hm-weeks), var(--hm-cell));
  column-gap: 5px;
  color: var(--db-muted);
  font-size: 10px;
}
.mini-heatmap-months span {
  white-space: nowrap;
}
.mini-heatmap-weekdays {
  display: grid;
  grid-row: 2;
  grid-template-rows: repeat(7, var(--hm-cell));
  gap: 5px;
  color: var(--db-muted);
  font-size: 9px;
  text-align: center;
  align-items: center;
}
.mini-heatmap-grid {
  display: grid;
  grid-column: 2;
  grid-row: 2;
  grid-auto-flow: column;
  grid-template-columns: repeat(var(--hm-weeks), var(--hm-cell));
  grid-template-rows: repeat(7, var(--hm-cell));
  gap: 5px;
}
.mini-heatmap-cell,
.mini-heatmap-blank {
  display: block;
  width: var(--hm-cell);
  height: var(--hm-cell);
  border-radius: 3px;
}
.mini-heatmap-cell {
  transition: background-color 0.6s ease;
}
.mini-heatmap-level-0 {
  background: color-mix(in srgb, var(--db-muted) 10%, var(--db-surface));
}
.mini-heatmap-level-1 {
  background: color-mix(in srgb, var(--hm-accent) 26%, var(--db-surface));
}
.mini-heatmap-level-2 {
  background: color-mix(in srgb, var(--hm-accent) 50%, var(--db-surface));
}
.mini-heatmap-level-3 {
  background: color-mix(in srgb, var(--hm-accent) 76%, var(--db-surface));
}
.mini-heatmap-level-4 {
  background: var(--hm-accent);
}
.mini-heatmap-legend {
  grid-column: 2;
  display: flex;
  justify-content: flex-end;
  align-items: center;
  gap: 4px;
  color: var(--db-muted);
  font-size: 9px;
}
.mini-heatmap-legend i {
  width: 9px;
  height: 9px;
  border-radius: 2px;
}
.mini-heatmap-tip {
  display: flex;
  flex-direction: column;
  gap: 5px;
  font-size: 12px;
}
.mini-heatmap-tip span {
  font-variant-numeric: tabular-nums;
}
@media (prefers-reduced-motion: reduce) {
  .mini-heatmap-cell {
    transition: none;
  }
}
</style>
