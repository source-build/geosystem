<template>
  <ConsumptionRanking :rows="rows" entity="租户" />
</template>

<script setup lang="ts">
import ConsumptionRanking from "../shared/ConsumptionRanking.vue";

defineProps<{
  rows: Array<{ id?: number | string; name: string; value: number | string }>;
}>();
</script>
