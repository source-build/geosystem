<template>
  <span class="section-icon" aria-hidden="true"
    ><component
      :is="icons[kind] || ChartNoAxesCombined"
      :size="16"
      :stroke-width="1.8"
  /></span>
</template>
<script setup lang="ts">
import {
  ChartNoAxesCombined,
  Compass,
  ScanSearch,
  Files,
  Layers,
  Trophy,
  MessagesSquare,
  Sparkles,
  ListChecks,
} from "lucide-vue-next";
import type { Component } from "vue";
defineProps<{ kind: string }>();
const icons: Record<string, Component> = {
  next: Compass,
  question: ScanSearch,
  sources: Files,
  platforms: Layers,
  competitors: Trophy,
  direct: MessagesSquare,
  insights: Sparkles,
  questions: ListChecks,
};
</script>
<style scoped lang="scss">
.section-icon {
  display: inline-flex;
  flex: none;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
  border-radius: 7px;
  color: var(--section-accent, var(--report-blue));
  background: var(--section-tint);
  box-shadow: none;
}
</style>
