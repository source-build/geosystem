<template>
  <article
    class="project-card"
    :style="{
      '--site-color': siteColor,
      '--site-color-deep': typeMeta.color,
      '--site-preview-text': previewTextColor,
    }"
    tabindex="0"
    role="button"
    :aria-label="`进入站点编辑器：${project.name}`"
    @click="handleCardClick"
    @keyup.enter.self="emit('edit', project.id)"
  >
    <div class="site-preview">
      <div class="preview-topbar">
        <div class="preview-brand">
          <span class="brand-dot" aria-hidden="true"></span>
          <span>{{ previewName }}</span>
        </div>
        <span class="preview-type">
          <el-icon><component :is="typeIcon" /></el-icon>
          {{ typeLabel }}
        </span>
      </div>

      <div class="preview-url">
        <el-icon><Link /></el-icon>
        <span>{{ projectPath }}</span>
      </div>
    </div>

    <div class="card-content">
      <div class="project-heading">
        <div class="heading-copy">
          <h3 :title="project.name">{{ project.name }}</h3>
          <p :title="templateDescription">{{ templateDescription }}</p>
        </div>
        <el-button
          class="manage-content"
          link
          icon="Document"
          :aria-label="`管理站点内容：${project.name}`"
          @click.stop="router.push(`/biz/sitebuilder/content/${project.id}`)"
          @keyup.enter.stop
          >内容管理</el-button
        >
        <el-tooltip content="删除项目">
          <el-button
            class="delete-project"
            link
            icon="Delete"
            :loading="deleting"
            :disabled="deleting"
            :aria-label="`删除项目：${project.name}`"
            @click.stop="emit('delete', project)"
            @keyup.enter.stop
          />
        </el-tooltip>
      </div>

      <div class="project-stats" aria-label="项目概览">
        <span class="stat-item">
          <el-icon><DocumentCopy /></el-icon>
          {{ pageCount }} 个页面
        </span>
        <span class="stat-item">
          <el-icon><Menu /></el-icon>
          {{ blockCount }} 个模块
        </span>
        <span
          class="stat-item publication-status"
          :class="{
            'is-published': isPublished,
            'has-pending-update': hasPendingUpdate,
          }"
          :title="revisionLabel"
        >
          <el-icon><Stamp /></el-icon>
          <span class="publication-label">{{ revisionLabel }}</span>
        </span>
      </div>

      <div class="city-actions">
        <el-button
          v-if="!isCityStation"
          class="action-cities"
          size="small"
          icon="OfficeBuilding"
          @click.stop="emit('cities', project.id)"
          @keyup.enter.stop
          >城市分站</el-button
        >
        <el-tooltip
          content="请先完成构建，再使用 AI 站点优化"
          :disabled="!!project.current_revision_id"
        >
          <span class="refinement-entry" @click.stop @keyup.enter.stop>
            <el-button
              class="action-refine"
              size="small"
              icon="MagicStick"
              :disabled="!project.current_revision_id"
              @click.stop="emit('refine', project.id)"
              @keyup.enter.stop
              >AI优化</el-button
            >
          </span>
        </el-tooltip>
        <el-button
          class="action-builds"
          size="small"
          icon="DocumentCopy"
          @click.stop="emit('builds', project.id)"
          @keyup.enter.stop
          >构建记录</el-button
        >
        <el-button
          v-if="!isCityStation"
          class="action-share"
          size="small"
          icon="Share"
          @click.stop="emit('share', project)"
          @keyup.enter.stop
          >分享</el-button
        >
      </div>
      <div class="card-footer">
        <span
          class="knowledge-status"
          :class="project.knowledge_base_id ? 'is-linked' : 'is-empty'"
        >
          <el-icon><Connection /></el-icon>
          {{ knowledgeLabel }}
        </span>
        <time :datetime="project.updated_at">更新于 {{ updateTime }}</time>
        <span class="footer-actions">
          <el-button
            class="action-analytics"
            link
            @click.stop="emit('analytics', project)"
            @keyup.enter.stop
            >统计</el-button
          >
          <span class="edit-action" aria-hidden="true">
            编辑
            <el-icon><ArrowRight /></el-icon>
          </span>
        </span>
      </div>
      <button
        v-if="!isCityStation"
        type="button"
        class="stations-toggle"
        :class="{ 'is-expanded': expanded }"
        aria-haspopup="dialog"
        :aria-expanded="!!expanded"
        :aria-controls="expanded ? `city-stations-${project.id}` : undefined"
        @click.stop="emit('toggle-stations', project.id)"
        @keyup.enter.stop
      >
        <span class="stations-label"
          ><el-icon><OfficeBuilding /></el-icon>城市分站
          <template v-if="project.city_station_count != null"
            ><strong>{{ project.city_station_count }}</strong> 个</template
          ></span
        >
        <span class="stations-summary">{{
          project.city_station_count &&
          project.published_city_station_count != null
            ? `已发布 ${project.published_city_station_count} 个 · 查看`
            : "查看分站"
        }}</span>
        <el-icon class="toggle-arrow"><ArrowRight /></el-icon>
      </button>
    </div>
  </article>
</template>

<script setup lang="ts">
import dayjs from "dayjs";
import { computed } from "vue";
import { useRouter } from "vue-router";
import type { SiteProject } from "@/api/biz/siteBuilder";
import { getSiteTemplate } from "@/views/biz/sitebuilder/siteTemplates";

const props = defineProps<{
  project: SiteProject;
  expanded?: boolean;
  deleting?: boolean;
}>();
const router = useRouter();
const isCityStation = computed(() => Number(props.project.root_project_id) > 0);
const emit = defineEmits<{
  (event: "edit", id: number): void;
  (event: "cities", id: number): void;
  (event: "refine", id: number): void;
  (event: "builds", id: number): void;
  (event: "toggle-stations", id: number): void;
  (event: "delete", project: SiteProject): void;
  (event: "share", project: SiteProject): void;
  (event: "analytics", project: SiteProject): void;
}>();

function handleCardClick(event: MouseEvent) {
  const target = event.target;
  if (!(target instanceof Element)) return;
  if (target.closest(".stations-toggle, .city-actions, button, a")) return;
  emit("edit", props.project.id);
}

const siteTypeMeta: Record<
  string,
  { label: string; icon: string; color: string; gradient: string }
> = {
  company: {
    label: "企业官网",
    icon: "OfficeBuilding",
    color: "#2563eb",
    gradient: "linear-gradient(135deg, #eff6ff 0%, #bfdbfe 100%)",
  },
  product: {
    label: "产品落地页",
    icon: "Promotion",
    color: "#7c3aed",
    gradient: "linear-gradient(135deg, #f5f3ff 0%, #ddd6fe 100%)",
  },
  solution: {
    label: "解决方案",
    icon: "Connection",
    color: "#0d9488",
    gradient: "linear-gradient(135deg, #f0fdfa 0%, #99f6e4 100%)",
  },
};

const template = computed(() =>
  props.project.source_template_id
    ? undefined
    : getSiteTemplate(props.project.template_code),
);
const typeMeta = computed(
  () => siteTypeMeta[props.project.site_type] || siteTypeMeta.company,
);
const typeLabel = computed(() => typeMeta.value.label);
const typeIcon = computed(() => typeMeta.value.icon);
const siteColor = computed(
  () =>
    props.project.primary_color ||
    template.value?.color ||
    typeMeta.value.color,
);
const previewTextColor = computed(() => {
  const hex = siteColor.value.replace("#", "");
  const red = parseInt(hex.slice(0, 2), 16);
  const green = parseInt(hex.slice(2, 4), 16);
  const blue = parseInt(hex.slice(4, 6), 16);
  return ((red * 299 + green * 587 + blue * 114) / 1000) * 0.88 > 160
    ? "#1f2937"
    : "#ffffff";
});
const previewName = computed(
  () => props.project.logo_text || props.project.name || "Site",
);
const projectPath = computed(() => `/${props.project.slug || "site"}`);
const templateDescription = computed(
  () =>
    props.project.seo_description ||
    props.project.template_name ||
    template.value?.description ||
    "持续完善站点内容与页面体验",
);
const blockCount = computed(
  () => props.project.block_count ?? template.value?.blocks.length ?? 0,
);
const pageCount = computed(
  () => props.project.page_count ?? template.value?.siteSpec.pages.length ?? 0,
);
const isPublished = computed(
  () => Number(props.project.published_revision_id) > 0,
);
const hasPendingUpdate = computed(
  () =>
    isPublished.value &&
    Number(props.project.current_revision_id) > 0 &&
    props.project.current_revision_id !== props.project.published_revision_id,
);
const revisionLabel = computed(() => {
  if (!isPublished.value) return "未上线";
  const version = props.project.published_version;
  const label = version ? `已上线 v${version}` : "已上线";
  return hasPendingUpdate.value
    ? `${version ? `线上 v${version}` : label} 有更新待发布`
    : label;
});
const knowledgeLabel = computed(() =>
  props.project.knowledge_base_id
    ? `已关联知识库 #${props.project.knowledge_base_id}`
    : "未关联知识库",
);
const updateTime = computed(() =>
  props.project.updated_at
    ? dayjs(props.project.updated_at).format("MM-DD HH:mm")
    : "-",
);
</script>

<style lang="scss" scoped>
.project-card {
  overflow: hidden;
  border-radius: 18px;
  background: var(--el-bg-color);
  box-shadow: 0 1px 3px rgba(15, 23, 42, 0.05);
  cursor: pointer;
  transition:
    box-shadow 0.2s ease,
    transform 0.2s ease;

  &:hover,
  &:focus-visible {
    box-shadow: 0 12px 28px rgba(15, 23, 42, 0.1);
    outline: none;
    transform: translateY(-2px);

    .edit-action {
      color: var(--site-color-deep);

      .el-icon {
        transform: translateX(2px);
      }
    }
  }
}

.site-preview {
  position: relative;
  min-height: 72px;
  overflow: hidden;
  padding: 10px 12px;
  background:
    linear-gradient(rgba(0, 0, 0, 0.12), rgba(0, 0, 0, 0.12)), var(--site-color);
  color: var(--site-preview-text);

  &::before,
  &::after {
    position: absolute;
    border-radius: 50%;
    background: rgba(255, 255, 255, 0.1);
    content: "";
  }

  &::before {
    top: -44px;
    right: -28px;
    width: 96px;
    height: 96px;
  }

  &::after {
    right: 92px;
    bottom: -26px;
    width: 52px;
    height: 52px;
  }

  .preview-topbar,
  .preview-url {
    position: relative;
    z-index: 1;
  }

  .preview-topbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;

    .preview-brand,
    .preview-type,
    .preview-url {
      display: inline-flex;
      min-width: 0;
      align-items: center;
    }

    .preview-brand {
      gap: 6px;
      overflow: hidden;
      color: var(--site-preview-text);
      font-size: 11px;
      font-weight: 700;

      > span:last-child {
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
      }
    }

    .brand-dot {
      width: 7px;
      height: 7px;
      flex: 0 0 7px;
      border-radius: 50%;
      background: var(--site-preview-text);
    }

    .preview-type {
      flex: 0 0 auto;
      gap: 3px;
      padding: 4px 8px;
      border-radius: 99px;
      background: rgba(255, 255, 255, 0.16);
      color: var(--site-preview-text);
      font-size: 11px;
      font-weight: 650;

      .el-icon {
        font-size: 12px;
      }
    }
  }

  .preview-url {
    position: absolute;
    left: 12px;
    bottom: 9px;
    display: inline-flex;
    align-items: center;
    max-width: calc(100% - 24px);
    gap: 4px;
    color: var(--site-preview-text);
    font-size: 10px;

    span {
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
  }
}

.card-content {
  padding: 14px 15px 13px;

  .project-heading {
    display: flex;
    align-items: flex-start;
    gap: 10px;

    .heading-copy {
      min-width: 0;
      flex: 1;

      h3 {
        overflow: hidden;
        margin: 0;
        color: var(--el-text-color-primary);
        font-size: 15px;
        font-weight: 700;
        line-height: 1.45;
        text-overflow: ellipsis;
        white-space: nowrap;
      }

      p {
        display: -webkit-box;
        overflow: hidden;
        margin: 4px 0 0;
        color: var(--el-text-color-secondary);
        font-size: 12px;
        line-height: 1.45;
        -webkit-box-orient: vertical;
        -webkit-line-clamp: 2;
      }
    }

    .manage-content {
      flex: none;
      height: 24px;
      margin-left: 0;
      font-size: 12px;
      color: var(--el-color-primary);
      &:focus-visible {
        outline: 2px dotted var(--el-color-primary);
        outline-offset: 2px;
      }
    }

    .delete-project {
      flex: none;
      width: 24px;
      height: 24px;
      margin-left: 0;
      color: var(--el-text-color-placeholder);

      &:hover:not(:disabled) {
        color: var(--el-color-danger);
      }
      &:focus-visible {
        outline: 2px dotted var(--el-color-danger);
        outline-offset: 2px;
      }
    }
  }

  .project-stats {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 1fr) minmax(0, 1.8fr);
    margin-top: 12px;
    padding: 9px 0;
    border-top: 1px solid var(--el-fill-color-light);
    border-bottom: 1px solid var(--el-fill-color-light);

    .stat-item {
      display: flex;
      min-width: 0;
      align-items: center;
      justify-content: center;
      gap: 4px;
      color: var(--el-text-color-secondary);
      font-size: 11px;
      font-variant-numeric: tabular-nums;
      white-space: nowrap;

      + .stat-item {
        border-left: 1px solid var(--el-fill-color);
      }

      &.publication-status {
        padding: 0 6px;

        &.is-published {
          color: var(--el-color-success);
        }
        &.has-pending-update {
          color: var(--el-color-warning);
        }
        .el-icon {
          color: inherit;
        }
      }

      .publication-label {
        min-width: 0;
        overflow: hidden;
        text-overflow: ellipsis;
      }

      .el-icon {
        flex: 0 0 auto;
        color: var(--site-color-deep);
        font-size: 13px;
      }
    }
  }

  .city-actions {
    display: grid;
    grid-auto-flow: column;
    grid-auto-columns: minmax(max-content, 1fr);
    align-items: center;
    gap: 10px;
    margin-top: 12px;
    max-width: 100%;
    overflow-x: auto;

    .refinement-entry {
      display: flex;
      justify-content: center;
    }

    .el-button {
      --action-color: #f97316;
      height: 32px;
      margin-left: 0;
      padding: 0;
      flex: none;
      white-space: nowrap;
      border: 0;
      border-radius: 0;
      background: transparent;
      color: var(--action-color);
      font-weight: 600;
      box-shadow: none;
      transition: color 0.18s ease;

      &.action-cities {
        --action-color: #f97316;
      }
      &.action-refine {
        --action-color: #ff2442;
      }
      &.action-builds {
        --action-color: #3b82f6;
      }

      &.is-disabled {
        color: var(--el-text-color-disabled);
        background: transparent;
        text-decoration: none;
        cursor: not-allowed;
      }

      &:hover:not(:disabled),
      &:focus-visible:not(:disabled) {
        background: transparent;
        color: color-mix(
          in srgb,
          var(--action-color) 85%,
          var(--el-text-color-primary)
        );
        box-shadow: none;
        text-decoration: underline;
        text-underline-offset: 4px;
      }

      &:focus-visible {
        outline: 2px dotted var(--action-color);
        outline-offset: 2px;
      }

      &:active:not(:disabled) {
        background: transparent;
        color: color-mix(
          in srgb,
          var(--action-color) 70%,
          var(--el-text-color-primary)
        );
        box-shadow: none;
      }
    }
  }

  .stations-toggle {
    display: flex;
    align-items: center;
    gap: 8px;
    width: 100%;
    margin-top: 13px;
    padding: 12px 0 0;
    border: 0;
    border-top: 1px solid var(--el-border-color-extra-light);
    background: transparent;
    color: var(--el-text-color-regular);
    font: inherit;
    font-size: 12px;
    cursor: pointer;

    .stations-label {
      display: inline-flex;
      align-items: center;
      gap: 5px;
    }
    strong {
      color: var(--el-text-color-primary);
      font-variant-numeric: tabular-nums;
    }
    .stations-summary {
      margin-left: auto;
      color: var(--el-text-color-secondary);
      font-size: 11px;
    }
    .toggle-arrow {
      flex: none;
      transition: transform 0.18s ease;
    }
    &:hover,
    &.is-expanded {
      color: var(--el-color-primary);
    }
    &:focus-visible {
      outline: 2px dotted var(--el-color-primary);
      outline-offset: 3px;
    }
  }

  .card-footer {
    display: flex;
    min-width: 0;
    align-items: center;
    gap: 7px;
    margin-top: 11px;
    font-size: 11px;

    .knowledge-status {
      display: inline-flex;
      min-width: 0;
      align-items: center;
      gap: 3px;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;

      &.is-linked {
        color: var(--el-color-success);
      }

      &.is-empty {
        color: var(--el-text-color-placeholder);
      }
    }

    time {
      flex: 0 0 auto;
      margin-left: auto;
      color: var(--el-text-color-placeholder);
      font-variant-numeric: tabular-nums;
      white-space: nowrap;
    }

    .footer-actions {
      display: inline-flex;
      flex: 0 0 auto;
      align-items: center;
      gap: 10px;
    }

    .action-analytics {
      padding: 0;
      font-size: inherit;
      color: var(--el-color-primary);
    }

    .edit-action {
      display: inline-flex;
      flex: 0 0 auto;
      align-items: center;
      gap: 2px;
      color: var(--el-text-color-secondary);
      font-weight: 650;
      transition: color 0.2s ease;

      .el-icon {
        transition: transform 0.2s ease;
      }
    }
  }
}

@media (max-width: 680px) {
  .card-content {
    .card-footer {
      flex-wrap: wrap;

      .footer-actions {
        margin-left: auto;
      }
    }
  }
}

@media (prefers-reduced-motion: reduce) {
  .project-card,
  .edit-action,
  .edit-action .el-icon {
    transition: none;
  }
}
</style>
