<template>
  <div v-if="services.length" class="service-health">
    <div class="health-overview">
      <div class="health-total"
        ><span class="health-total-icon"><DashboardIcon name="activity" /></span
        ><div
          ><div class="health-headline"
            ><strong
              ><DashboardNumber :value="summary.healthy" /><small
                >/ {{ services.length }}</small
              ></strong
            ><span>服务运行正常</span></div
          ><div class="health-source"
            ><span><DashboardNumber :value="totalInstances" /> 个注册实例</span
            ><span>状态来自服务注册信息</span></div
          ></div
        ></div
      >
      <div class="health-actions"
        ><div class="health-counts"
          ><span class="health-count health-count--warning"
            ><i />部分离线<strong
              ><DashboardNumber :value="summary.partial" /></strong></span
          ><span class="health-count health-count--offline"
            ><i />离线<strong
              ><DashboardNumber :value="summary.offline" /></strong></span></div
        ><button type="button" class="health-view-all" @click="openDetails()"
          >查看全部 {{ services.length }} 个服务
          <span aria-hidden="true">›</span></button
        ></div
      >
    </div>
    <div class="service-cards" aria-label="服务注册状态">
      <button
        v-for="service in services.slice(0, 6)"
        :key="service.key"
        type="button"
        class="service-card"
        :class="`service-card--${service.status}`"
        :aria-label="`${service.key || service.label}，${stateLabel(service.status)}，查看实例详情`"
        aria-haspopup="dialog"
        @click="openDetails(service.key)"
      >
        <span class="service-card-head"
          ><span class="service-symbol"
            ><DashboardIcon
              :name="service.status === 2 ? 'freeze' : 'activity'" /></span
          ><strong class="service-name" :title="service.key || service.label">{{
            service.key || service.label
          }}</strong
          ><span class="service-state"
            ><i />{{ stateLabel(service.status) }}</span
          ></span
        >
        <span class="service-card-foot"
          ><span class="service-type"
            >API<strong
              ><DashboardNumber
                :value="instanceCount(service, 'api')" /></strong></span
          ><span class="service-type"
            >RPC<strong
              ><DashboardNumber
                :value="instanceCount(service, 'rpc')" /></strong></span
          ><span class="service-instances"
            ><strong
              ><DashboardNumber :value="service.instances.length" /></strong
            >实例 <span aria-hidden="true">›</span></span
          ></span
        >
      </button>
    </div>
  </div>
  <div v-else class="health-empty" role="status"
    ><span><DashboardIcon name="platform" /></span><p>暂无服务实例数据</p
    ><small>服务注册后将在这里展示运行状态</small></div
  >

  <el-dialog
    v-model="dialogOpen"
    title="服务实例详情"
    width="min(1040px, calc(100vw - 32px))"
    append-to-body
    class="dashboard-service-dialog"
  >
    <div class="service-dialog-content">
      <nav class="service-dialog-nav" aria-label="选择服务"
        ><button
          v-for="service in services"
          :key="service.key"
          type="button"
          :class="{ active: selectedService?.key === service.key }"
          :aria-pressed="selectedService?.key === service.key"
          @click="selectedKey = service.key"
          ><span>{{ service.key || service.label }}</span
          ><small>{{ service.instances.length }} 实例</small></button
        ></nav
      >
      <section v-if="selectedService" class="service-detail">
        <div class="service-detail-heading"
          ><div
            ><h3>{{ selectedService.key || selectedService.label }}</h3
            ><p v-if="selectedService.desc">{{ selectedService.desc }}</p></div
          ><el-tag
            :type="
              selectedService.status === 0
                ? 'success'
                : selectedService.status === 1
                  ? 'warning'
                  : 'danger'
            "
            effect="light"
            >{{ stateLabel(selectedService.status) }}</el-tag
          ></div
        >
        <div class="service-detail-summary"
          ><span>{{ selectedService.instances.length }} 个注册实例</span
          ><span>API {{ instanceCount(selectedService, "api") }}</span
          ><span>RPC {{ instanceCount(selectedService, "rpc") }}</span></div
        >
        <p
          v-if="selectedService.shut_down_types?.length"
          class="service-detail-warning"
          >{{
            selectedService.shut_down_types.join("、").toUpperCase()
          }}
          服务未运行</p
        >
        <div v-if="selectedService.instances.length" class="instance-table-wrap"
          ><table class="instance-table"
            ><caption class="instance-caption"
              >实例状态以注册信息为准，不代表额外的连通性检测</caption
            ><thead
              ><tr
                ><th>实例 ID</th><th>类型</th><th>IP</th><th>端口</th
                ><th>命名空间</th><th>服务名称</th><th>注册时间</th
                ><th>注册状态</th></tr
              ></thead
            ><tbody
              ><tr
                v-for="instance in selectedService.instances"
                :key="instance.key"
                ><td>{{ instance.instance_id || "—" }}</td
                ><td>{{ instance.service_type.toUpperCase() }}</td
                ><td>{{ instance.ip || "—" }}</td
                ><td>{{ instance.port || "—" }}</td
                ><td>{{ instance.namespace || "—" }}</td
                ><td>{{ instance.service_name || "—" }}</td
                ><td>{{
                  instance.timestamp
                    ? dayjs(instance.timestamp * 1000).format(
                        "YYYY-MM-DD HH:mm:ss",
                      )
                    : "—"
                }}</td
                ><td>已注册</td></tr
              ></tbody
            ></table
          ></div
        >
        <el-empty v-else :image-size="54" description="当前没有已注册实例" />
      </section>
      <el-empty v-else :image-size="54" description="暂无服务实例数据" />
    </div>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, ref } from "vue";
import dayjs from "dayjs";
import type { ServiceStatusService } from "@/api/operation/serviceStatus";
import DashboardNumber from "../shared/DashboardNumber.vue";
import DashboardIcon from "../shared/DashboardIcon.vue";

const props = defineProps<{ services: ServiceStatusService[] }>();
const dialogOpen = ref(false);
const selectedKey = ref("");
const selectedService = computed(
  () =>
    props.services.find((service) => service.key === selectedKey.value) ||
    props.services[0],
);
const summary = computed(() => ({
  healthy: props.services.filter((service) => service.status === 0).length,
  partial: props.services.filter((service) => service.status === 1).length,
  offline: props.services.filter((service) => service.status === 2).length,
}));
const totalInstances = computed(() =>
  props.services.reduce(
    (total, service) => total + service.instances.length,
    0,
  ),
);
const stateLabel = (status: ServiceStatusService["status"]) =>
  status === 0 ? "正常" : status === 1 ? "部分离线" : "离线";
const instanceCount = (service: ServiceStatusService, type: "api" | "rpc") =>
  service.instances.filter((instance) => instance.service_type === type).length;
function openDetails(key?: string) {
  selectedKey.value = key || selectedService.value?.key || "";
  dialogOpen.value = true;
}
</script>

<style scoped lang="scss">
.service-health {
  min-width: 0;
  color: var(--db-text);
}
.health-overview {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 14px;
}
.health-total {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}
.health-total-icon {
  display: grid;
  place-items: center;
  flex-shrink: 0;
  width: 38px;
  height: 38px;
  border-radius: 12px;
  color: var(--db-teal);
  background: linear-gradient(
    145deg,
    color-mix(in srgb, var(--db-teal) 14%, var(--db-surface)),
    color-mix(in srgb, var(--db-teal) 4%, var(--db-surface))
  );
}
.health-total-icon svg {
  width: 20px;
  height: 20px;
}
.health-headline {
  display: flex;
  align-items: baseline;
  flex-wrap: wrap;
  gap: 5px 8px;
}
.health-headline > strong {
  font-size: 26px;
  line-height: 1;
  font-weight: 600;
  letter-spacing: -0.5px;
  font-variant-numeric: tabular-nums;
}
.health-headline strong small {
  margin-left: 5px;
  color: var(--db-muted);
  font-size: 14px;
  font-weight: 400;
}
.health-headline > span {
  color: var(--db-muted);
  font-size: 11px;
}
.health-source {
  display: flex;
  gap: 4px 10px;
  flex-wrap: wrap;
  margin-top: 7px;
  color: var(--db-muted);
  font-size: 10px;
}
.health-actions {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 8px;
  flex-shrink: 0;
}
.health-counts {
  display: flex;
  flex-wrap: wrap;
  justify-content: flex-end;
  gap: 7px 12px;
}
.health-count {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  color: var(--db-muted);
  font-size: 10px;
  white-space: nowrap;
}
.health-count i {
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: #e6a331;
}
.health-count--offline i {
  background: var(--db-red);
}
.health-count strong {
  color: var(--db-text);
  font-size: 12px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}
.health-view-all {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 0;
  border: 0;
  background: transparent;
  color: var(--db-blue);
  font-size: 11px;
  cursor: pointer;
}
.service-cards {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 8px;
  min-width: 0;
}
.service-card {
  --service-accent: var(--db-teal);
  min-width: 0;
  padding: 10px 11px;
  border: 0;
  border-radius: 10px;
  color: inherit;
  text-align: left;
  background: linear-gradient(
    115deg,
    color-mix(in srgb, var(--service-accent) 5%, var(--db-surface)),
    var(--db-soft)
  );
  cursor: pointer;
  transition:
    box-shadow 0.2s ease,
    background-color 0.2s ease;
}
.service-card:hover {
  box-shadow: inset 0 0 0 1px
    color-mix(in srgb, var(--service-accent) 24%, transparent);
}
.service-card--1 {
  --service-accent: #d49a24;
}
.service-card--2 {
  --service-accent: var(--db-red);
}
.service-card-head {
  display: flex;
  align-items: center;
  gap: 7px;
  min-width: 0;
}
.service-symbol {
  display: grid;
  place-items: center;
  flex-shrink: 0;
  width: 25px;
  height: 25px;
  color: var(--service-accent);
  background: color-mix(in srgb, var(--service-accent) 10%, var(--db-surface));
  border-radius: 8px;
}
.service-symbol svg {
  width: 14px;
  height: 14px;
}
.service-name {
  min-width: 0;
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 12px;
  font-weight: 600;
}
.service-state {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  flex-shrink: 0;
  color: var(--db-muted);
  font-size: 9px;
}
.service-state i {
  width: 4px;
  height: 4px;
  border-radius: 50%;
  background: var(--service-accent);
}
.service-card-foot {
  display: flex;
  align-items: baseline;
  gap: 9px;
  padding-top: 8px;
}
.service-type {
  display: inline-flex;
  gap: 5px;
  align-items: baseline;
  font-size: 9px;
  color: var(--db-muted);
}
.service-type strong {
  font-size: 11px;
  font-weight: 500;
  font-variant-numeric: tabular-nums;
  color: var(--db-text);
}
.service-instances {
  display: inline-flex;
  align-items: baseline;
  gap: 3px;
  margin-left: auto;
  color: var(--db-muted);
  font-size: 9px;
  white-space: nowrap;
}
.service-instances strong {
  color: var(--db-text);
  font-size: 12px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}
.health-empty {
  display: flex;
  min-height: 210px;
  align-items: center;
  justify-content: center;
  flex-direction: column;
  gap: 10px;
  text-align: center;
  color: var(--db-muted);
}
.health-empty > span {
  display: grid;
  place-items: center;
  width: 54px;
  height: 54px;
  border-radius: 18px;
  color: var(--db-teal);
  background: color-mix(in srgb, var(--db-teal) 7%, var(--db-surface));
}
.health-empty svg {
  width: 25px;
  height: 25px;
}
.health-empty p {
  margin: 2px 0 0;
  font-size: 12px;
}
.health-empty small {
  font-size: 10px;
}
.service-dialog-content {
  display: grid;
  grid-template-columns: 180px minmax(0, 1fr);
  gap: 24px;
  color: var(--el-text-color-primary);
}
.service-dialog-nav {
  display: flex;
  flex-direction: column;
  gap: 5px;
  max-height: 480px;
  overflow-y: auto;
}
.service-dialog-nav button {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 12px 10px;
  border: 0;
  border-radius: 8px;
  background: transparent;
  color: var(--el-text-color-regular);
  font-size: 12px;
  cursor: pointer;
}
.service-dialog-nav button.active,
.service-dialog-nav button:hover {
  color: var(--el-color-primary);
  background: var(--el-color-primary-light-9);
}
.service-dialog-nav button > span {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.service-dialog-nav small {
  white-space: nowrap;
  font-size: 10px;
}
.service-detail {
  min-width: 0;
}
.service-detail-heading {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
}
.service-detail-heading h3 {
  margin: 0;
  font-size: 18px;
}
.service-detail-heading p {
  margin: 6px 0 0;
  color: var(--el-text-color-secondary);
  font-size: 12px;
}
.service-detail-summary {
  display: flex;
  flex-wrap: wrap;
  gap: 16px;
  padding: 16px 0;
  color: var(--el-text-color-regular);
  font-size: 12px;
}
.service-detail-warning {
  margin: 0 0 12px;
  padding: 10px 12px;
  color: var(--el-color-warning);
  background: var(--el-color-warning-light-9);
  border-radius: 8px;
  font-size: 12px;
}
.instance-table-wrap {
  overflow: auto;
  max-height: 420px;
}
.instance-table {
  width: 100%;
  border-collapse: collapse;
  text-align: left;
  font-size: 12px;
}
.instance-table th,
.instance-table td {
  padding: 12px;
  white-space: nowrap;
  border-bottom: 1px solid var(--el-border-color-lighter);
}
.instance-table th {
  color: var(--el-text-color-secondary);
  font-weight: 500;
  background: var(--el-fill-color-light);
}
.instance-caption {
  caption-side: bottom;
  text-align: left;
  padding-top: 12px;
  color: var(--el-text-color-secondary);
  font-size: 11px;
}
.service-card:focus-visible,
.health-view-all:focus-visible,
.service-dialog-nav button:focus-visible {
  outline: 2px solid var(--el-color-primary);
  outline-offset: 3px;
}
@media (max-width: 767px) {
  .service-cards {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .health-overview {
    align-items: flex-start;
  }
  .health-total-icon {
    display: none;
  }
  .health-headline {
    align-items: flex-start;
    flex-direction: column;
    gap: 5px;
  }
  .health-counts {
    flex-direction: column;
    gap: 7px;
  }
  .service-card {
    padding: 10px;
  }
  .service-dialog-content {
    grid-template-columns: minmax(0, 1fr);
    gap: 16px;
  }
  .service-dialog-nav {
    flex-direction: row;
    overflow-x: auto;
    max-height: none;
  }
  .service-dialog-nav button {
    flex-shrink: 0;
  }
}
</style>
