<template>
  <div v-if="entries.length" class="consumption-ranking">
    <div class="ranking-columns"
      ><span>{{ entity }}</span
      ><span>净消耗 / 算力</span></div
    >
    <ol class="ranking-list" :aria-label="`${entity}净消耗排行`">
      <li
        v-for="(row, index) in entries"
        :key="row.entryKey"
        class="ranking-row"
      >
        <span
          class="ranking-position"
          :class="{
            'ranking-position--first': index === 0,
            'ranking-position--second': index === 1,
            'ranking-position--third': index === 2,
          }"
          >{{ String(index + 1).padStart(2, "0") }}</span
        >
        <span
          class="ranking-avatar"
          :class="`ranking-avatar--${avatarTone(row.name)}`"
          aria-hidden="true"
          >{{ initial(row.name) }}</span
        >
        <div class="ranking-detail">
          <div class="ranking-label"
            ><span :title="row.name">{{ row.name || `未命名${entity}` }}</span
            ><strong :title="`${format(row.value)} 算力`"
              ><DashboardNumber
                :value="number(row.value)"
                :decimals="digits" /></strong
          ></div>
          <div class="ranking-track" aria-hidden="true"
            ><span :style="{ width: `${relativeWidth(row.value)}%` }"
          /></div>
        </div>
      </li>
    </ol>
    <div class="ranking-foot"
      ><span class="ranking-foot-mark" />按已结算扣费减退款统计</div
    >
  </div>
  <div v-else class="ranking-empty" role="status"
    ><span><DashboardIcon name="trend" /></span
    ><p>所选期间暂无{{ entity }}消耗</p
    ><small>产生已结算业务消耗后展示排行</small></div
  >
</template>

<script setup lang="ts">
import { computed } from "vue";
import DashboardNumber from "./DashboardNumber.vue";
import DashboardIcon from "./DashboardIcon.vue";

const props = withDefaults(
  defineProps<{
    rows: Array<{ id?: number | string; name: string; value: number | string }>;
    entity?: string;
    digits?: number;
  }>(),
  { entity: "租户", digits: 2 },
);
const number = (value: number | string) => {
  const parsed = Number(value);
  return Number.isFinite(parsed) ? parsed : 0;
};
const entries = computed(() => {
  const names = new Map<string, number>();
  return props.rows.slice(0, 10).map((row) => {
    const occurrence = (names.get(row.name) || 0) + 1;
    names.set(row.name, occurrence);
    return {
      ...row,
      entryKey:
        row.id != null ? `entry:${row.id}` : `name:${row.name}:${occurrence}`,
    };
  });
});
const maximum = computed(() =>
  Math.max(0, ...entries.value.map((row) => number(row.value))),
);
const formatter = new Intl.NumberFormat("zh-CN", { maximumFractionDigits: 2 });
const format = (value: number | string) => formatter.format(number(value));
const relativeWidth = (value: number | string) =>
  maximum.value > 0
    ? Math.min(100, (Math.max(0, number(value)) / maximum.value) * 100)
    : 0;
const initial = (name: string) => Array.from(name.trim())[0] || entityChar;
const entityChar = computed(() => Array.from(props.entity)[0] || "名");
const avatarTone = (name: string) =>
  Array.from(name).reduce(
    (total, character) => total + (character.codePointAt(0) || 0),
    0,
  ) % 4;
</script>

<style scoped lang="scss">
.consumption-ranking {
  display: flex;
  flex-direction: column;
  min-width: 0;
  max-height: 332px;
  color: var(--db-text);
}
.ranking-columns {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 2px 8px 30px;
  color: var(--db-muted);
  font-size: 10px;
}
.ranking-list {
  display: grid;
  flex: 0 1 auto;
  min-height: 0;
  gap: 4px;
  list-style: none;
  margin: 0;
  padding: 0 3px 0 0;
  max-height: 332px;
  overflow-y: auto;
  overscroll-behavior: contain;
  scrollbar-width: thin;
  scrollbar-color: color-mix(in srgb, var(--db-muted) 20%, transparent)
    transparent;
}
.ranking-row {
  display: grid;
  grid-template-columns: 21px 32px minmax(0, 1fr);
  align-items: center;
  gap: 9px;
  min-width: 0;
  padding: 9px 2px;
}
.ranking-position {
  display: grid;
  place-items: center;
  width: 21px;
  height: 23px;
  border-radius: 6px;
  color: var(--db-muted);
  font-size: 11px;
  font-weight: 500;
  font-variant-numeric: tabular-nums;
}
.ranking-position--first {
  color: #b77915;
  background: linear-gradient(
    140deg,
    color-mix(in srgb, #f5bd54 25%, var(--db-surface)),
    color-mix(in srgb, #f5bd54 8%, var(--db-surface))
  );
}
.ranking-position--second {
  color: var(--db-blue);
  background: color-mix(in srgb, var(--db-blue) 7%, var(--db-surface));
}
.ranking-position--third {
  color: var(--db-violet);
  background: color-mix(in srgb, var(--db-violet) 7%, var(--db-surface));
}
.ranking-avatar {
  --avatar-color: var(--db-blue);
  display: grid;
  place-items: center;
  width: 32px;
  height: 32px;
  border-radius: 10px;
  color: var(--avatar-color);
  background: linear-gradient(
    145deg,
    color-mix(in srgb, var(--avatar-color) 12%, var(--db-surface)),
    color-mix(in srgb, var(--avatar-color) 4%, var(--db-surface))
  );
  font-size: 13px;
  font-weight: 600;
}
.ranking-avatar--1 {
  --avatar-color: var(--db-violet);
}
.ranking-avatar--2 {
  --avatar-color: var(--db-teal);
}
.ranking-avatar--3 {
  --avatar-color: var(--db-red);
}
.ranking-detail {
  min-width: 0;
}
.ranking-label {
  display: flex;
  justify-content: space-between;
  align-items: baseline;
  gap: 12px;
  margin-bottom: 8px;
}
.ranking-label > span {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 12px;
  font-weight: 500;
}
.ranking-label strong {
  max-width: 56%;
  overflow-wrap: anywhere;
  flex-shrink: 0;
  font-size: 13px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  line-height: 1.3;
  text-align: right;
}
.ranking-track {
  height: 4px;
  border-radius: 4px;
  background: var(--db-soft);
  overflow: hidden;
}
.ranking-track > span {
  display: block;
  height: 100%;
  border-radius: inherit;
  background: linear-gradient(
    90deg,
    color-mix(in srgb, var(--db-blue) 40%, var(--db-surface)),
    var(--db-blue)
  );
  transition: width 0.8s cubic-bezier(0.25, 0.8, 0.35, 1);
}
.ranking-foot {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  padding: 13px 0 0;
  color: var(--db-muted);
  font-size: 10px;
}
.ranking-foot-mark {
  width: 4px;
  height: 4px;
  border-radius: 50%;
  background: var(--db-muted);
  opacity: 0.55;
}
.ranking-empty {
  display: flex;
  min-height: 285px;
  align-items: center;
  justify-content: center;
  flex-direction: column;
  gap: 10px;
  text-align: center;
  color: var(--db-muted);
}
.ranking-empty > span {
  display: grid;
  place-items: center;
  width: 54px;
  height: 54px;
  border-radius: 18px;
  color: var(--db-blue);
  background: color-mix(in srgb, var(--db-blue) 6%, var(--db-surface));
}
.ranking-empty svg {
  width: 25px;
  height: 25px;
}
.ranking-empty p {
  margin: 2px 0 0;
  font-size: 12px;
}
.ranking-empty small {
  font-size: 10px;
}
@media (max-width: 767px) {
  .ranking-list {
    max-height: 320px;
  }
  .ranking-row {
    padding: 10px 2px;
  }
}
@media (prefers-reduced-motion: reduce) {
  .ranking-track > span {
    transition: none;
  }
}
</style>
