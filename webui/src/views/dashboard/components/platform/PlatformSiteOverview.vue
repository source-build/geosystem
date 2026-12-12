<template>
  <SiteOverview :sites="sites" note="当前平台项目总量" />
</template>

<script setup lang="ts">
import SiteOverview from "../shared/SiteOverview.vue";
import type { BusinessOverview } from "@/api/dashboard";

defineProps<{ sites?: BusinessOverview["sites"] }>();
</script>
