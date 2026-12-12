<template>
  <div
    class="full-layout dashboard-shell"
    :class="{
      'dashboard-shell--platform': context?.dashboard_type === 'platform',
      'dashboard-shell--tenant': context?.dashboard_type === 'tenant',
      'dashboard-shell--user': context?.dashboard_type === 'user',
      'dashboard-shell--welcome': context?.dashboard_type === 'welcome',
    }"
  >
    <div
      v-if="loading"
      class="db-identity-state"
      role="status"
      aria-label="正在加载仪表盘"
    >
      <el-skeleton :rows="8" animated />
    </div>
    <div v-else-if="error || !context" class="db-identity-state">
      <el-result
        icon="warning"
        title="暂时无法打开仪表盘"
        :sub-title="error || '当前账号暂无可用的仪表盘'"
      >
        <template #extra
          ><el-button type="primary" @click="loadContext"
            >重新加载</el-button
          ></template
        >
      </el-result>
    </div>
    <component
      v-else
      :is="views[context.dashboard_type]"
      :scope-label="context.scope_label"
    />
  </div>
</template>

<script setup lang="ts">
import { defineAsyncComponent, onBeforeUnmount, onMounted, ref } from "vue";
import { queryDashboardContext, type DashboardContext } from "@/api/dashboard";
import { errorMessage, unwrap } from "./components/composables/useDashboard";
import "./components/dashboard.scss";

const views = {
  platform: defineAsyncComponent(
    () => import("./components/PlatformDashboard.vue"),
  ),
  tenant: defineAsyncComponent(
    () => import("./components/TenantDashboard.vue"),
  ),
  user: defineAsyncComponent(
    () => import("./components/TenantUserDashboard.vue"),
  ),
  welcome: defineAsyncComponent(
    () => import("./components/WelcomeDashboard.vue"),
  ),
};
const loading = ref(true);
const error = ref("");
const context = ref<DashboardContext | null>(null);
let controller: AbortController | null = null;

async function loadContext() {
  controller?.abort();
  const current = new AbortController();
  controller = current;
  loading.value = true;
  error.value = "";
  context.value = null;
  try {
    const result = unwrap<DashboardContext>(
      await queryDashboardContext(current.signal),
    );
    if (!(result.dashboard_type in views))
      throw new Error("当前账号暂无可用的仪表盘");
    if (!current.signal.aborted) context.value = result;
  } catch (reason) {
    if (!current.signal.aborted) error.value = errorMessage(reason);
  } finally {
    if (!current.signal.aborted) loading.value = false;
  }
}

onMounted(loadContext);
onBeforeUnmount(() => controller?.abort());
</script>
