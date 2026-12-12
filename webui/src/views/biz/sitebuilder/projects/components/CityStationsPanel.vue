<template>
  <section
    :id="`city-stations-${root.id}`"
    class="stations-panel"
    :aria-label="`${root.name}的城市分站`"
  >
    <header class="stations-head">
      <div class="stations-heading">
        <div>
          <h3>{{
            loading || error ? "城市分站" : `${stations.length} 个城市分站`
          }}</h3>
          <p>各分站可独立编辑、优化和发布</p>
        </div>
      </div>
      <div class="panel-actions">
        <el-button
          link
          icon="Refresh"
          :loading="loading"
          :disabled="loading"
          @click="emit('refresh')"
          >刷新</el-button
        >
        <el-button
          link
          type="primary"
          icon="Setting"
          @click="emit('manage', root.id)"
          >管理分站</el-button
        >
      </div>
    </header>

    <div v-if="loading" class="stations-loading" role="status">
      <el-icon class="is-loading"><Loading /></el-icon> 正在加载城市分站
    </div>
    <div v-else-if="error" class="stations-error" role="alert">
      <span>{{ error }}</span>
      <el-button link type="primary" @click="emit('refresh')"
        >重新加载</el-button
      >
    </div>
    <div v-else-if="!stations.length" class="stations-empty">
      <el-icon><OfficeBuilding /></el-icon>
      <span>这个总站还没有城市分站</span>
      <el-button
        link
        type="primary"
        icon="Plus"
        @click="emit('manage', root.id)"
        >添加城市分站</el-button
      >
    </div>
    <div v-else class="station-grid">
      <article
        v-for="station in stations"
        :key="station.id"
        class="station-card"
      >
        <div class="station-heading">
          <div class="city-name"
            ><el-icon><Location /></el-icon
            ><h4>{{ station.city_name }}站</h4></div
          >
          <div class="station-heading-actions">
            <span class="station-version">{{
              station.version
                ? `v${station.version}`
                : station.current_revision_id
                  ? "已有构建版本"
                  : "未构建"
            }}</span>
            <el-tooltip content="删除分站">
              <el-button
                class="delete-station"
                link
                icon="Delete"
                :loading="deletingId === station.project_id"
                :disabled="deletingId != null"
                :aria-label="`删除分站：${station.project_name}`"
                @click="emit('delete', station)"
              />
            </el-tooltip>
          </div>
        </div>
        <p class="station-name" :title="station.project_name">{{
          station.project_name
        }}</p>
        <div class="station-statuses">
          <span :class="['station-status', publicationStatus(station).tone]">{{
            publicationStatus(station).label
          }}</span>
          <span
            v-if="station.build_status === 'failed'"
            class="station-status danger"
            >最近构建失败</span
          >
          <span v-else-if="isBuilding(station)" class="station-status warning"
            >正在构建</span
          >
        </div>
        <div class="station-actions">
          <el-button link icon="Edit" @click="emit('edit', station.project_id)"
            >编辑</el-button
          >
          <el-tooltip
            content="请先完成构建，再使用 AI 站点优化"
            :disabled="!!station.current_revision_id"
          >
            <span class="refine-entry">
              <el-button
                class="refine-action"
                link
                icon="MagicStick"
                :disabled="!station.current_revision_id"
                @click="emit('refine', station.project_id)"
                >AI 优化</el-button
              >
            </span>
          </el-tooltip>
          <el-button
            link
            icon="DataAnalysis"
            @click="emit('analytics', station)"
            >访问统计</el-button
          >
          <el-button
            class="builds-action"
            link
            icon="DocumentCopy"
            @click="emit('builds', station)"
            >构建记录</el-button
          >
          <a
            v-if="station.published_revision_id && station.publication_url"
            :href="station.publication_url"
            target="_blank"
            rel="noopener noreferrer"
            class="visit-action"
            ><el-icon><TopRight /></el-icon>访问</a
          >
        </div>
      </article>
    </div>
  </section>
</template>

<script setup lang="ts">
import type { CityStation, SiteProject } from "@/api/biz/siteBuilder";

defineProps<{
  root: SiteProject;
  stations: CityStation[];
  loading: boolean;
  error: string;
  deletingId?: number | null;
}>();
const emit = defineEmits<{
  (event: "refresh"): void;
  (event: "manage", rootId: number): void;
  (event: "edit", projectId: number): void;
  (event: "refine", projectId: number): void;
  (event: "builds", station: CityStation): void;
  (event: "analytics", station: CityStation): void;
  (event: "delete", station: CityStation): void;
}>();

function publicationStatus(station: CityStation) {
  if (station.published_revision_id) {
    return station.published_revision_id === station.current_revision_id
      ? { label: "已发布", tone: "success" }
      : { label: "已发布 · 有待发布版本", tone: "warning" };
  }
  return station.current_revision_id
    ? { label: "待发布", tone: "warning" }
    : { label: "尚未上线", tone: "muted" };
}

function isBuilding(station: CityStation) {
  return (
    !!station.build_status &&
    !["completed", "failed", "cancelled"].includes(station.build_status)
  );
}
</script>

<style scoped lang="scss">
.stations-panel {
  min-width: 0;
  max-height: 65vh;
  overflow-y: auto;
  padding: 0 0 4px;
  border: 0;
  background: transparent;
}
.stations-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
  margin-bottom: 14px;
  padding: 0 4px;
}
.stations-heading {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
  flex: 1 1 220px;

  > div {
    min-width: 0;
  }
  h3 {
    margin: 0;
    color: var(--el-text-color-primary);
    font-size: 14px;
    overflow-wrap: anywhere;
    span {
      margin-left: 6px;
      color: var(--el-text-color-regular);
      font-weight: 400;
    }
  }
  p {
    margin: 5px 0 0;
    color: var(--el-text-color-secondary);
    font-size: 12px;
  }
}
.panel-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  .el-button {
    margin-left: 0;
  }
}
.stations-loading,
.stations-error,
.stations-empty {
  display: flex;
  justify-content: center;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
  min-height: 100px;
  color: var(--el-text-color-secondary);
  font-size: 13px;
}
.stations-error {
  color: var(--el-color-danger);
  overflow-wrap: anywhere;
}
.station-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(min(100%, 260px), 1fr));
  gap: 12px;
}
.station-card {
  min-width: 0;
  padding: 18px;
  border: 0;
  border-radius: 12px;
  background: var(--el-fill-color-lighter);
  transition: background-color 0.18s ease;

  &:hover {
    background: var(--el-fill-color-light);
  }
}
.station-heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  .city-name {
    display: flex;
    align-items: center;
    min-width: 0;
    gap: 5px;
    color: var(--el-text-color-primary);
  }
  h4 {
    margin: 0;
    font-size: 14px;
    overflow-wrap: anywhere;
  }
  .el-icon {
    color: var(--el-text-color-secondary);
    flex: none;
  }
}
.station-heading-actions {
  display: flex;
  align-items: center;
  flex: none;
  gap: 8px;
}
.delete-station {
  margin-left: 0;
  color: var(--el-text-color-placeholder);
  &:hover:not(:disabled) {
    color: var(--el-color-danger);
  }
}
.station-version {
  flex: none;
  color: var(--el-text-color-secondary);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
}
.station-name {
  margin: 7px 0 12px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.station-statuses {
  display: flex;
  flex-wrap: wrap;
  gap: 6px 14px;
  min-height: 18px;
}
.station-status {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 11px;
  &::before {
    content: "";
    width: 5px;
    height: 5px;
    flex: none;
    border-radius: 50%;
    background: currentColor;
  }
  &.success {
    color: var(--el-color-success);
  }
  &.warning {
    color: var(--el-color-warning);
  }
  &.danger {
    color: var(--el-color-danger);
  }
  &.muted {
    color: var(--el-text-color-placeholder);
  }
}
.station-actions {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 12px;
  margin-top: 16px;
  padding-top: 0;
  border: 0;
  .el-button {
    margin-left: 0;
    font-size: 12px;
    color: var(--el-color-primary);
  }
  .refine-entry {
    display: inline-flex;
  }
  .refine-action {
    color: #ff2442;
    &:hover:not(:disabled) {
      color: #e51f3b;
    }
    &.is-disabled {
      color: var(--el-text-color-disabled);
    }
  }
  .builds-action {
    color: #3b82f6;
  }
  .visit-action {
    display: inline-flex;
    align-items: center;
    gap: 3px;
    font-size: 12px;
    color: var(--el-text-color-secondary);
    text-decoration: none;
  }
  .visit-action:hover {
    color: var(--el-color-primary);
    text-decoration: underline;
  }
}
@media (max-width: 680px) {
  .stations-panel {
    padding: 8px 0 14px;
  }
  .station-card {
    padding: 16px;
  }
  .panel-actions {
    width: 100%;
    justify-content: flex-end;
  }
}
</style>
