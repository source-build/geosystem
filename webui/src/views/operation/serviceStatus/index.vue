<template>
  <div class="service-status-page vertical-layout">
    <section class="status-header">
      <div class="header-main">
        <div class="header-copy">
          <div class="header-title-row">
            <h5 class="container-label !mb-0">服务状态监控</h5>
            <span class="status-tag" :class="getStatusClass(overallStatus)">
              {{ getStatusLabel(overallStatus) }}
            </span>
          </div>
          <p>实时查看微服务及其 API、RPC 实例的注册状态（不含网关服务）</p>
        </div>
        <div class="header-actions">
          <span v-if="lastUpdateTime" class="last-update">
            <el-icon><Clock /></el-icon>
            更新于 {{ lastUpdateTime }}
          </span>
          <el-button
            link
            :loading="loading"
            type="primary"
            @click="queryServiceStatusRequest"
          >
            刷新状态
          </el-button>
        </div>
      </div>

      <div class="overview-grid">
        <div class="overview-item overview-service">
          <div class="overview-icon"
            ><el-icon><Grid /></el-icon
          ></div>
          <div>
            <div class="overview-label">监控服务</div>
            <strong>{{ services.length }}</strong>
            <span>个微服务</span>
          </div>
        </div>
        <div class="overview-item overview-healthy">
          <div class="overview-icon"
            ><el-icon><CircleCheckFilled /></el-icon
          ></div>
          <div class="overview-label">运行正常</div>
          <strong>{{ healthyServiceCount }}</strong>
          <span>/ {{ services.length }} 个服务</span>
          <el-progress
            :percentage="healthPercentage"
            :show-text="false"
            :stroke-width="5"
            :color="getProgressColor(healthPercentage)"
          />
        </div>
        <div class="overview-item overview-warning">
          <div class="overview-icon"
            ><el-icon><WarningFilled /></el-icon
          ></div>
          <div>
            <div class="overview-label">需关注服务</div>
            <strong>{{ abnormalServiceCount }}</strong>
            <span>部分异常或离线</span>
          </div>
        </div>
        <div class="overview-item overview-instance">
          <div class="overview-icon"
            ><el-icon><Connection /></el-icon
          ></div>
          <div>
            <div class="overview-label">注册实例</div>
            <strong>{{ totalInstanceCount.total }}</strong>
            <span
              >API {{ totalInstanceCount.api_total }} · RPC
              {{ totalInstanceCount.rpc_total }}</span
            >
          </div>
        </div>
      </div>
    </section>

    <section v-loading="loading" class="service-content">
      <div class="content-heading">
        <div>
          <h6>服务清单</h6>
          <span
            >共 {{ services.length }} 项，{{
              healthyServiceCount
            }}
            项状态正常</span
          >
        </div>
        <div class="status-legend" aria-label="服务状态说明">
          <span class="legend-item is-healthy"><i></i>正常</span>
          <span class="legend-item is-partial"><i></i>部分离线</span>
          <span class="legend-item is-offline"><i></i>离线</span>
        </div>
      </div>

      <div v-if="services.length" class="service-grid">
        <article
          v-for="item in services"
          :key="item.key"
          class="service-card"
          :class="[getStatusClass(item.status), { 'is-expanded': item.show }]"
        >
          <div class="service-card-main">
            <div class="service-heading">
              <span class="service-status-dot" aria-hidden="true"></span>
              <div class="service-name">
                <div>
                  <h3>{{ item.label }}</h3>
                  <span
                    v-for="typeStr in item.service_types"
                    :key="typeStr"
                    class="service-type"
                  >
                    {{ typeStr.toUpperCase() }}
                  </span>
                </div>
                <p>{{ item.desc }}</p>
              </div>
              <span class="status-tag" :class="getStatusClass(item.status)">
                {{ getStatusLabel(item.status) }}
              </span>
            </div>

            <div class="service-summary">
              <div class="summary-block">
                <span>在线实例</span>
                <strong>{{ item.instances.length }}</strong>
              </div>
              <div class="summary-block">
                <span>服务类型</span>
                <strong>{{ item.service_types.length }}</strong>
              </div>
              <div v-if="item.shut_down_types?.length" class="service-alert">
                <el-icon><WarningFilled /></el-icon>
                {{ item.shut_down_types.join("、").toUpperCase() }} 服务未运行
              </div>
            </div>

            <button
              type="button"
              class="detail-toggle"
              :aria-expanded="item.show === true"
              :aria-label="`${item.label}${item.show ? '收起' : '展开'}实例详情`"
              @click="item.show = !item.show"
            >
              <span>{{ item.show ? "收起实例" : "查看实例" }}</span>
              <el-icon :class="{ 'is-expanded': item.show }"
                ><ArrowDown
              /></el-icon>
            </button>
          </div>

          <transition name="instance-expand">
            <div v-if="item.show" class="instance-panel">
              <div class="instance-panel-title">
                <div>
                  <h4>服务实例</h4>
                  <span>{{ item.instances.length }} 个已注册实例</span>
                </div>
              </div>

              <div
                v-if="item.api_instances?.length || item.rpc_instances?.length"
                class="instance-groups"
              >
                <div v-if="item.api_instances?.length" class="instance-group">
                  <div class="instance-group-heading">
                    <span
                      ><el-icon><Monitor /></el-icon> API 服务</span
                    >
                    <span class="instance-count">{{
                      item.api_instances.length
                    }}</span>
                  </div>
                  <div class="instance-list">
                    <div
                      v-for="instance in item.api_instances"
                      :key="instance.key"
                      class="instance-row"
                    >
                      <span class="instance-dot" aria-hidden="true"></span>
                      <div class="instance-primary">
                        <strong>{{ instance.ip }}:{{ instance.port }}</strong>
                        <span>{{ instance.namespace || "-" }}</span>
                      </div>
                      <div class="instance-meta">
                        <span
                          >注册：{{
                            formatInstanceTime(instance.timestamp)
                          }}</span
                        >
                        <span>实例 ID：{{ instance.instance_id || "-" }}</span>
                      </div>
                    </div>
                  </div>
                </div>

                <div v-if="item.rpc_instances?.length" class="instance-group">
                  <div class="instance-group-heading">
                    <span
                      ><el-icon><Connection /></el-icon> RPC 服务</span
                    >
                    <span class="instance-count">{{
                      item.rpc_instances.length
                    }}</span>
                  </div>
                  <div class="instance-list">
                    <div
                      v-for="instance in item.rpc_instances"
                      :key="instance.key"
                      class="instance-row"
                    >
                      <span class="instance-dot" aria-hidden="true"></span>
                      <div class="instance-primary">
                        <strong>{{ instance.ip }}:{{ instance.port }}</strong>
                        <span>{{ instance.namespace || "-" }}</span>
                      </div>
                      <div class="instance-meta">
                        <span
                          >注册：{{
                            formatInstanceTime(instance.timestamp)
                          }}</span
                        >
                        <span>实例 ID：{{ instance.instance_id || "-" }}</span>
                      </div>
                    </div>
                  </div>
                </div>
              </div>
              <el-empty
                v-else
                :image-size="54"
                description="当前没有已注册实例"
              />
            </div>
          </transition>
        </article>
      </div>

      <el-empty v-else :image-size="76" description="未配置服务状态目录">
        <template #default>
          <p class="empty-description">请检查系统服务的状态目录配置</p>
        </template>
      </el-empty>
    </section>
  </div>
</template>

<script setup lang="ts">
import {
  queryServiceStatusOverview,
  type ServiceStatusInstance,
  type ServiceStatusService,
} from "@/api/operation/serviceStatus";
import dayjs from "dayjs";

type ServiceStatusViewItem = ServiceStatusService & {
  show: boolean;
  api_instances: ServiceStatusInstance[];
  rpc_instances: ServiceStatusInstance[];
};

const services = ref<ServiceStatusViewItem[]>([]);
const lastUpdateTime = ref("");
const loading = ref(false);

const healthyServiceCount = computed(
  () => services.value.filter((item) => item.status === 0).length,
);
const abnormalServiceCount = computed(
  () => services.value.filter((item) => item.status !== 0).length,
);
const healthPercentage = computed(() =>
  calculatePercentage(healthyServiceCount.value, services.value.length),
);
const isAllServiceShutDown = computed(
  () =>
    services.value.length > 0 &&
    services.value.every((item) => item.status === 2),
);
const overallStatus = computed(() => {
  if (!services.value.length || isAllServiceShutDown.value) return 2;
  return abnormalServiceCount.value ? 1 : 0;
});

const totalInstanceCount = computed(() => {
  return services.value.reduce(
    (total, item) => {
      total.total += item.instances.length;
      total.api_total += item.api_instances.length;
      total.rpc_total += item.rpc_instances.length;
      return total;
    },
    { total: 0, api_total: 0, rpc_total: 0 },
  );
});

const calculatePercentage = (current: number, total: number) =>
  total ? (current / total) * 100 : 0;

const getStatusClass = (status: ServiceStatusService["status"]) => {
  if (status === 0) return "is-healthy";
  if (status === 1) return "is-partial";
  return "is-offline";
};

const getStatusLabel = (status: ServiceStatusService["status"]) => {
  if (status === 0) return "运行正常";
  if (status === 1) return "部分离线";
  return "服务离线";
};

const getProgressColor = (percentage: number) => {
  if (percentage === 100) return "var(--el-color-success)";
  if (percentage > 0) return "var(--el-color-warning)";
  return "var(--el-color-danger)";
};

const formatInstanceTime = (timestamp?: number) =>
  timestamp ? dayjs(timestamp * 1000).format("YYYY-MM-DD HH:mm:ss") : "-";

async function queryServiceStatusRequest() {
  loading.value = true;
  showLoading();
  try {
    const expandedKeys = new Set(
      services.value.filter((item) => item.show).map((item) => item.key),
    );
    const { data: response } = await queryServiceStatusOverview();
    const serviceRows: ServiceStatusService[] = Array.isArray(
      response?.result?.services,
    )
      ? response.result.services
      : [];

    services.value = serviceRows.map((item) => {
      const instances = Array.isArray(item.instances) ? item.instances : [];
      return {
        ...item,
        instances,
        service_types: Array.isArray(item.service_types)
          ? item.service_types
          : [],
        shut_down_types: Array.isArray(item.shut_down_types)
          ? item.shut_down_types
          : [],
        show: expandedKeys.has(item.key),
        api_instances: instances.filter(
          (instance) => instance.service_type === "api",
        ),
        rpc_instances: instances.filter(
          (instance) => instance.service_type === "rpc",
        ),
      };
    });
    lastUpdateTime.value = dayjs().format("YYYY-MM-DD HH:mm:ss");
  } catch (error: any) {
    showToastFail(error?.err_msg);
  } finally {
    loading.value = false;
    hideLoading();
  }
}

queryServiceStatusRequest();
</script>

<style scoped lang="scss">
.service-status-page {
  display: flex;
  height: 100%;
  min-height: 0;
  flex-direction: column;
  overflow: hidden;
  background: var(--el-fill-color-extra-light);

  .status-tag {
    display: inline-flex;
    flex: none;
    align-items: center;
    min-height: 22px;
    padding: 0 8px;
    border-radius: 5px;
    font-size: 12px;
    font-weight: 500;
    line-height: 20px;
    white-space: nowrap;

    &.is-healthy {
      color: var(--el-color-success);
      background: var(--el-color-success-light-9);
    }

    &.is-partial {
      color: var(--el-color-warning);
      background: var(--el-color-warning-light-9);
    }

    &.is-offline {
      color: var(--el-color-danger);
      background: var(--el-color-danger-light-9);
    }
  }

  .status-header,
  .service-content {
    margin: 12px;
    background: var(--el-bg-color);
    border-radius: 8px;
  }

  .status-header {
    flex: none;
    margin-bottom: 6px;
    padding: 18px 20px;

    .header-main {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 20px;

      .header-copy {
        min-width: 0;

        .header-title-row {
          display: flex;
          align-items: center;
          gap: 8px;
        }

        p {
          margin: 7px 0 0;
          color: var(--el-text-color-secondary);
          font-size: 13px;
        }
      }

      .header-actions {
        display: flex;
        flex: none;
        align-items: center;
        gap: 14px;

        .last-update {
          display: inline-flex;
          align-items: center;
          gap: 4px;
          color: var(--el-text-color-secondary);
          font-size: 12px;
          white-space: nowrap;
        }

        :deep(.el-button) {
          height: auto;
          padding: 0;
          font-size: 12px;
          font-weight: 400;
        }
      }
    }

    .overview-grid {
      display: grid;
      grid-template-columns: repeat(4, minmax(0, 1fr));
      gap: 10px;
      margin-top: 16px;

      .overview-item {
        position: relative;
        display: flex;
        align-items: center;
        min-height: 80px;
        gap: 10px;
        padding: 12px;
        overflow: hidden;
        border-radius: 6px;
        background: var(--el-fill-color-extra-light);

        .overview-icon {
          display: inline-flex;
          flex: none;
          align-items: center;
          justify-content: center;
          width: 32px;
          height: 32px;
          border-radius: 6px;
          font-size: 17px;
        }

        .overview-label,
        span {
          color: var(--el-text-color-secondary);
          font-size: 12px;
        }

        strong {
          margin-right: 4px;
          color: var(--el-text-color-primary);
          font-size: 22px;
          line-height: 1.15;
        }

        :deep(.el-progress) {
          position: absolute;
          right: 12px;
          bottom: 10px;
          left: 12px;
        }

        &.overview-service .overview-icon {
          color: var(--el-color-primary);
          background: var(--el-color-primary-light-9);
        }

        &.overview-healthy {
          padding-bottom: 18px;

          .overview-icon {
            color: var(--el-color-success);
            background: var(--el-color-success-light-9);
          }
        }

        &.overview-warning .overview-icon {
          color: var(--el-color-warning);
          background: var(--el-color-warning-light-9);
        }

        &.overview-instance .overview-icon {
          color: #7c5ce2;
          background: #f1edff;
        }
      }
    }
  }

  .service-content {
    min-height: 0;
    flex: 1;
    margin-top: 6px;
    overflow-y: auto;
    padding: 0 20px 20px;
    scrollbar-gutter: stable;

    .content-heading {
      position: sticky;
      top: 0;
      z-index: 2;
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 16px;
      margin: 0 -20px 14px;
      padding: 16px 20px 12px;
      background: var(--el-bg-color);

      h6 {
        margin: 0 0 3px;
        color: var(--el-text-color-primary);
        font-size: 14px;
      }

      > div > span {
        color: var(--el-text-color-secondary);
        font-size: 12px;
      }

      .status-legend {
        display: flex;
        flex-wrap: wrap;
        gap: 12px;

        .legend-item {
          display: inline-flex;
          align-items: center;
          gap: 4px;
          color: var(--el-text-color-secondary);
          font-size: 12px;

          i,
          &::before {
            width: 6px;
            height: 6px;
            border-radius: 50%;
            background: currentColor;
          }

          i {
            display: block;
          }

          &.is-healthy {
            color: var(--el-color-success);
          }

          &.is-partial {
            color: var(--el-color-warning);
          }

          &.is-offline {
            color: var(--el-color-danger);
          }
        }
      }
    }

    .service-grid {
      display: grid;
      grid-template-columns: repeat(2, minmax(0, 1fr));
      gap: 12px;
    }

    .service-card {
      position: relative;
      overflow: visible;
      border: 1px solid var(--el-border-color-extra-light);
      border-radius: 8px;
      background: var(--el-bg-color);
      box-shadow: 0 1px 3px rgb(31 41 55 / 5%);
      transition: box-shadow 0.2s ease;

      &:hover,
      &.is-expanded {
        box-shadow: 0 5px 16px rgb(31 41 55 / 9%);
      }

      &.is-expanded {
        z-index: 3;
      }

      &.is-healthy {
        .service-status-dot,
        .instance-dot {
          background: var(--el-color-success);
        }
      }

      &.is-partial {
        .service-status-dot {
          background: var(--el-color-warning);
        }
      }

      &.is-offline {
        .service-status-dot {
          background: var(--el-color-danger);
        }
      }

      .service-card-main {
        position: relative;
        padding: 15px 16px 34px;

        .service-heading {
          display: flex;
          align-items: flex-start;
          gap: 8px;

          .service-status-dot {
            flex: none;
            width: 8px;
            height: 8px;
            margin-top: 7px;
            border-radius: 50%;
          }

          .service-name {
            flex: 1;
            min-width: 0;

            > div {
              display: flex;
              flex-wrap: wrap;
              align-items: center;
              gap: 6px;

              h3 {
                margin: 0;
                color: var(--el-text-color-primary);
                font-size: 15px;
                font-weight: 600;
              }

              .service-type {
                color: var(--el-text-color-secondary);
                font-size: 11px;
                font-weight: 500;

                & + .service-type::before {
                  margin-right: 6px;
                  color: var(--el-border-color);
                  content: "/";
                }
              }
            }

            p {
              margin: 5px 0 0;
              overflow: hidden;
              color: var(--el-text-color-secondary);
              font-size: 12px;
              text-overflow: ellipsis;
              white-space: nowrap;
            }
          }
        }

        .service-summary {
          display: flex;
          align-items: center;
          gap: 18px;
          min-height: 43px;
          margin: 13px 0 0 16px;

          .summary-block {
            display: flex;
            flex-direction: column;
            gap: 2px;

            span {
              color: var(--el-text-color-secondary);
              font-size: 11px;
            }

            strong {
              color: var(--el-text-color-primary);
              font-size: 16px;
              line-height: 1.2;
            }
          }

          .service-alert {
            display: inline-flex;
            align-items: center;
            gap: 4px;
            min-width: 0;
            overflow: hidden;
            color: var(--el-color-danger);
            font-size: 12px;
            text-overflow: ellipsis;
            white-space: nowrap;
          }
        }
      }

      .detail-toggle {
        position: absolute;
        right: 14px;
        bottom: 10px;
        display: inline-flex;
        align-items: center;
        gap: 2px;
        padding: 0;
        border: 0;
        color: var(--el-text-color-secondary);
        background: transparent;
        cursor: pointer;
        font-size: 11px;
        transition: color 0.2s ease;

        &:hover {
          color: var(--el-color-primary);
        }

        &:focus-visible {
          outline: 2px solid var(--el-color-primary-light-5);
          outline-offset: 3px;
        }

        .el-icon {
          transition: transform 0.2s ease;

          &.is-expanded {
            transform: rotate(180deg);
          }
        }
      }

      .instance-panel {
        position: absolute;
        top: calc(100% + 6px);
        right: 0;
        left: 0;
        z-index: 4;
        padding: 14px 16px 16px;
        border-radius: 8px;
        background: var(--el-fill-color-extra-light);
        box-shadow: 0 8px 20px rgb(31 41 55 / 12%);

        .instance-panel-title {
          display: flex;
          align-items: center;
          justify-content: space-between;
          margin-bottom: 12px;

          h4 {
            margin: 0 0 2px;
            color: var(--el-text-color-primary);
            font-size: 13px;
          }

          span {
            color: var(--el-text-color-secondary);
            font-size: 11px;
          }
        }

        .instance-groups {
          display: grid;
          gap: 12px;

          .instance-group {
            .instance-group-heading {
              display: flex;
              align-items: center;
              justify-content: space-between;
              margin-bottom: 7px;
              color: var(--el-text-color-regular);
              font-size: 12px;
              font-weight: 600;

              > span {
                display: inline-flex;
                align-items: center;
                gap: 5px;
              }

              .instance-count {
                min-width: 22px;
                padding: 1px 6px;
                border-radius: 4px;
                color: var(--el-text-color-secondary);
                background: var(--el-fill-color);
                font-size: 11px;
                font-weight: 500;
                line-height: 17px;
                text-align: center;
              }
            }

            .instance-list {
              display: grid;
              gap: 6px;

              .instance-row {
                display: grid;
                grid-template-columns: 7px minmax(140px, 0.7fr) minmax(
                    180px,
                    1.3fr
                  );
                align-items: center;
                gap: 9px;
                padding: 8px 10px;
                border-radius: 4px;
                background: var(--el-bg-color);

                .instance-dot {
                  width: 6px;
                  height: 6px;
                  border-radius: 50%;
                  background: var(--el-color-success);
                }

                .instance-primary {
                  display: flex;
                  min-width: 0;
                  flex-direction: column;
                  gap: 2px;

                  strong {
                    overflow: hidden;
                    color: var(--el-text-color-primary);
                    font-family: var(--el-font-family);
                    font-size: 12px;
                    text-overflow: ellipsis;
                    white-space: nowrap;
                  }

                  span {
                    overflow: hidden;
                    color: var(--el-text-color-secondary);
                    font-size: 11px;
                    text-overflow: ellipsis;
                    white-space: nowrap;
                  }
                }

                .instance-meta {
                  display: flex;
                  flex-wrap: wrap;
                  justify-content: flex-end;
                  gap: 5px 12px;
                  color: var(--el-text-color-secondary);
                  font-size: 11px;
                  text-align: right;
                }
              }
            }
          }
        }

        :deep(.el-empty) {
          padding: 8px 0 0;
        }
      }
    }

    :deep(.el-empty) {
      padding: 52px 0;

      .empty-description {
        margin: 5px 0 0;
        color: var(--el-text-color-secondary);
        font-size: 12px;
      }
    }
  }

  .instance-expand-enter-active,
  .instance-expand-leave-active {
    overflow: hidden;
    transition:
      opacity 0.2s ease,
      transform 0.2s ease;
  }

  .instance-expand-enter-from,
  .instance-expand-leave-to {
    opacity: 0;
    transform: translateY(-4px);
  }

  @media (max-width: 1100px) {
    .status-header .overview-grid {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }

    .service-content .service-grid {
      grid-template-columns: 1fr;
    }
  }

  @media (max-width: 720px) {
    .status-header,
    .service-content {
      margin: 8px;
    }

    .status-header {
      padding: 15px;

      .header-main {
        align-items: flex-start;
        flex-direction: column;

        .header-actions {
          width: 100%;
          justify-content: space-between;
        }
      }

      .overview-grid {
        grid-template-columns: 1fr;
      }
    }

    .service-content {
      padding: 14px;

      .content-heading {
        align-items: flex-start;
        flex-direction: column;
      }

      .service-card
        .instance-panel
        .instance-groups
        .instance-group
        .instance-list
        .instance-row {
        grid-template-columns: 7px 1fr;

        .instance-meta {
          grid-column: 2;
          justify-content: flex-start;
          text-align: left;
        }
      }
    }
  }

  @media (prefers-reduced-motion: reduce) {
    *,
    *::before,
    *::after {
      transition-duration: 0.01ms !important;
    }
  }
}
</style>
