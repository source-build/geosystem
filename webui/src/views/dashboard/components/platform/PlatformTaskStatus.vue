<template>
  <TaskStatusOverview :tasks="tasks" />
</template>

<script setup lang="ts">
import type { DashboardTask } from "@/api/dashboard";
import TaskStatusOverview from "../shared/TaskStatusOverview.vue";
defineProps<{ tasks: DashboardTask[] }>();
</script>
