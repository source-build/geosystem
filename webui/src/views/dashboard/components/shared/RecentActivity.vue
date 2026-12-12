<template>
  <div v-if="items.length" class="db-activity-list">
    <article
      v-for="item in items"
      :key="`${item.kind}-${item.id}`"
      class="db-activity-item"
    >
      <span class="db-activity-icon" :class="`db-activity-icon--${item.kind}`"
        ><DashboardIcon :name="icon(item.kind)"
      /></span>
      <div class="db-activity-info">
        <div class="activity-heading"
          ><span
            class="activity-business"
            :class="`activity-business--${item.kind}`"
            >{{ kindLabel(item) }}</span
          ><h3 :title="item.title">{{
            item.title || `未命名${recordLabel(item.kind)}`
          }}</h3></div
        >
        <span
          ><span>{{ recordLabel(item.kind) }} #{{ item.id }}</span
          ><i /><time :title="item.created_at">{{
            dateLabel(item.created_at)
          }}</time></span
        >
      </div>
      <span class="db-status" :class="`db-status--${item.status}`">{{
        statusLabel(item.status)
      }}</span>
    </article>
  </div>
  <div v-else class="db-small-empty"
    ><DashboardIcon name="activity" /><span
      >所选期间暂无任务与项目记录</span
    ></div
  >
</template>

<script setup lang="ts">
import type { RecentItem } from "@/api/dashboard";
import { statusLabel } from "../composables/useDashboard";
import DashboardIcon from "./DashboardIcon.vue";
defineProps<{ items: RecentItem[] }>();
const kinds: Record<string, string> = {
  diagnosis: "品牌诊断",
  ai_creation: "AI 创作",
  smart_publish: "智能发布",
  site_build: "网站构建",
  site: "网站项目",
};
const records: Record<string, string> = {
  diagnosis: "诊断任务",
  ai_creation: "创作任务",
  smart_publish: "发布任务",
  site_build: "构建任务",
  site: "网站项目",
};
const creationKinds: Record<string, string> = {
  suite: "商品套图",
  fashion: "服饰套图",
};
const icons: Record<string, string> = {
  diagnosis: "diagnosis",
  ai_creation: "image",
  smart_publish: "publish",
  site_build: "site",
  site: "site",
};
const icon = (kind: string) => icons[kind] || "tasks";
const kindLabel = (item: RecentItem) =>
  item.kind === "ai_creation" && item.biz_type
    ? creationKinds[item.biz_type] || kinds.ai_creation
    : kinds[item.kind] || "其他业务";
const recordLabel = (kind: string) => records[kind] || "业务记录";
const dateLabel = (date: string) =>
  date ? date.replace("T", " ").slice(5, 16) : "—";
</script>

<style scoped lang="scss">
.activity-heading {
  display: flex;
  align-items: center;
  gap: 7px;
  min-width: 0;
}
.activity-heading h3 {
  flex: 1;
  min-width: 0;
}
.activity-business {
  --activity-color: var(--db-blue);
  flex-shrink: 0;
  padding: 3px 5px;
  border-radius: 5px;
  color: var(--activity-color);
  background: color-mix(in srgb, var(--activity-color) 7%, var(--db-surface));
  font-size: 10px;
  font-weight: 500;
  line-height: 1.3;
}
.activity-business--ai_creation {
  --activity-color: var(--db-violet);
}
.activity-business--smart_publish {
  --activity-color: var(--db-red, #ff2442);
}
.activity-business--site,
.activity-business--site_build {
  --activity-color: var(--db-orange);
}
.db-activity-info > span {
  flex-wrap: wrap;
}
.db-activity-item {
  border-bottom: 0;
}
</style>
