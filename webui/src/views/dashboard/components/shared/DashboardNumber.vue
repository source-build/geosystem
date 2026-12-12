<template>
  <CountTo
    ref="counter"
    :startVal="startVal"
    :endVal="endVal"
    :decimals="decimals"
    :separator="separator"
    :duration="duration"
    :autoplay="false"
    :useEasing="false"
  />
</template>

<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { usePreferredReducedMotion } from "@vueuse/core";
import { CountTo } from "vue3-count-to";
import { numeric } from "../composables/useDashboard";

const props = withDefaults(
  defineProps<{
    value?: number | string | null;
    decimals?: number;
    duration?: number;
    separator?: string;
  }>(),
  { value: 0, decimals: 0, duration: 1000, separator: "," },
);

interface CounterInstance {
  printVal: number | null;
  displayValue: string;
  pause: () => void;
  start: () => void;
  formatNumber: (value: number) => string;
}

const counter = ref<CounterInstance | null>(null);
const startVal = ref(0);
const endVal = ref(numeric(props.value));
const reducedMotion = usePreferredReducedMotion();
let mounted = false;
let revision = 0;

async function update(value: number, previous: number) {
  const current = ++revision;
  const instance = counter.value;
  instance?.pause();
  startVal.value =
    instance?.printVal != null && Number.isFinite(instance.printVal)
      ? instance.printVal
      : previous;
  endVal.value = value;
  await nextTick();
  if (!mounted || current !== revision || !counter.value) return;
  if (
    reducedMotion.value === "reduce" ||
    props.duration <= 0 ||
    startVal.value === value
  ) {
    counter.value.printVal = value;
    counter.value.displayValue = counter.value.formatNumber(value);
    return;
  }
  counter.value.start();
}

watch(
  () =>
    [
      numeric(props.value),
      props.decimals,
      props.duration,
      props.separator,
      reducedMotion.value,
    ] as const,
  ([value], [previous]) => {
    if (mounted) void update(value, previous);
    else endVal.value = value;
  },
);
onMounted(() => {
  mounted = true;
  void update(numeric(props.value), 0);
});
onBeforeUnmount(() => {
  mounted = false;
  revision++;
  counter.value?.pause();
});
</script>
