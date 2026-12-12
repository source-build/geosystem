<template>
  <SystemPricing v-if="isRoot" />
  <TenantPricing v-else-if="checkPermission('tenantPricing')" />
</template>

<script setup lang="ts" name="pricing">
import { checkPermission } from "@/directives/permission";
import SystemPricing from "./components/SystemPricing.vue";
import TenantPricing from "./components/TenantPricing.vue";
import { getLocalStoreUserInfo } from "@/utils/auth";

const userInfo = getLocalStoreUserInfo();
const isRoot = computed(() => userInfo?.roles.includes("root"));
</script>
