<template>
  <svg
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    stroke-width="1.6"
    stroke-linecap="round"
    stroke-linejoin="round"
    aria-hidden="true"
  >
    <path v-for="(path, index) in paths" :key="index" :d="path" />
  </svg>
</template>

<script setup lang="ts">
import { computed } from "vue";
const props = defineProps<{ name: string }>();
const icons: Record<string, string[]> = {
  platform: ["M3 3h7v7H3zM14 3h7v7h-7zM3 14h7v7H3zM14 14h7v7h-7z"],
  users: [
    "M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2M16 3a4 4 0 0 1 0 8M22 21v-2a4 4 0 0 0-3-3.87",
    "M13 7a4 4 0 1 1-8 0 4 4 0 0 1 8 0",
  ],
  wallet: [
    "M20 8V5a2 2 0 0 0-2-2H5a3 3 0 0 0 0 6h15v12H5a3 3 0 0 1-3-3V6",
    "M20 12h-5v5h5M16 14.5h.01",
  ],
  tasks: [
    "M9 5H5a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2V7a2 2 0 0 0-2-2h-4M9 3h6v4H9zM7 12h10M7 17h6",
  ],
  trend: ["M3 3v18h18M7 14l5-5 4 3 5-7M17 5h4v4"],
  tenant: [
    "M4 21V5l8-3 8 3v16M9 21v-5h6v5M8 7h1M15 7h1M8 11h1M15 11h1M2 21h20",
  ],
  freeze: ["M7 10V7a5 5 0 0 1 10 0v3M5 10h14v12H5zM12 15v3"],
  diagnosis: ["M10 3a7 7 0 1 0 0 14 7 7 0 0 0 0-14M15 15l6 6M7 10l2 2 4-4"],
  publish: ["M22 2L9 15M22 2l-8 20-5-7-7-5 20-8Z"],
  site: ["M3 4h18v16H3zM3 9h18M7 6.5h.01M10 6.5h.01M7 13h4M7 16h9"],
  arrow: ["M5 12h14M13 6l6 6-6 6"],
  refresh: ["M20 7A9 9 0 1 0 21 15M20 3v5h-5"],
  image: ["M3 3h18v18H3zM3 17l6-6 4 4 3-3 5 5", "M16 7h.01"],
  activity: ["M2 12h5l3-9 4 18 3-9h5"],
};
const paths = computed(() => icons[props.name] || icons.tasks);
</script>
