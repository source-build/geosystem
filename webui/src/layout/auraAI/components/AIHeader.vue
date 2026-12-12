<template>
  <header class="ai-header">
    <div class="left">
      <button class="menu-toggle desktop-toggle" :aria-label="collapsed ? '展开导航' : '收起导航'" @click="emit('toggle')">
        <el-icon><Fold v-if="!collapsed" /><Expand v-else /></el-icon>
      </button>
      <button class="menu-toggle mobile-toggle" aria-label="打开导航" @click="emit('open-mobile')"><el-icon><Menu /></el-icon></button>
      <div class="title"><h1>{{ pageTitle }}</h1><p>用 AI 把内容洞察变成品牌视觉资产</p></div>
      <label class="search"><el-icon><Search /></el-icon><input v-model="keyword" aria-label="搜索预览内容" placeholder="搜索模板与作品…" @keyup.enter="onSearch" /><kbd>↵</kbd></label>
    </div>
    <div class="right">
      <button class="power" type="button" aria-label="查看演示算力" @click="go('/aura/compute')">
        <span class="power-icon"><el-icon><Lightning /></el-icon></span>
        <span class="power-copy"><strong>{{ formattedBalance }}</strong><small>演示算力</small></span>
      </button>
      <button class="recharge" type="button" @click="requireFullEdition('算力充值', 'recharge')"><el-icon><Plus /></el-icon><span>充值</span></button>
      <el-popover placement="bottom-end" width="min(330px, calc(100vw - 24px))" trigger="click">
        <template #reference>
          <button class="icon-btn" type="button" aria-label="查看演示通知">
            <el-icon class="notice-icon"><Bell /></el-icon>
            <span class="notice-dot" aria-hidden="true"></span>
          </button>
        </template>
        <div class="notice-panel"><header><strong>演示通知</strong><button @click="requireFullEdition('通知中心', 'share')">全部已读</button></header><article v-for="notice in auraNotices" :key="notice.id"><span :class="notice.tone"></span><div><strong>{{ notice.title }}</strong><p>{{ notice.description }}</p><small>{{ notice.time }}</small></div></article></div>
      </el-popover>
      <el-dropdown trigger="click" placement="bottom-end">
        <button class="user" type="button" aria-label="体验用户菜单">
          <span class="avatar" aria-hidden="true">体</span>
          <span class="user-copy"><strong>{{ AURA_PREVIEW_CONFIG.demoUser.name }}</strong><small>{{ AURA_PREVIEW_CONFIG.demoUser.plan }}</small></span>
          <el-icon class="user-caret"><CaretBottom /></el-icon>
        </button>
        <template #dropdown><el-dropdown-menu><el-dropdown-item @click="go('/aura/workspace')"><el-icon><HomeFilled /></el-icon>意境 AI 工作台</el-dropdown-item><el-dropdown-item @click="go('/admin/dashboard')"><el-icon><Back /></el-icon>返回 GEO 控制台</el-dropdown-item><el-dropdown-item divided @click="requireFullEdition('意境 AI 完整版', 'generate')"><el-icon><Promotion /></el-icon>了解完整版</el-dropdown-item></el-dropdown-menu></template>
      </el-dropdown>
    </div>
  </header>
</template>

<script setup lang="ts" name="AuraHeader">
import { showToastOk } from "@/components/f-toast";
import { computed, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { AURA_PREVIEW_CONFIG } from "@/views/auraAI/preview/config";
import { auraNotices } from "@/views/auraAI/preview/fixtures";
import { useAuraPreviewGate } from "@/views/auraAI/preview/useAuraPreviewGate";

defineProps<{ collapsed: boolean }>();
const emit = defineEmits<{ (e: "toggle"): void; (e: "open-mobile"): void }>();
const route = useRoute();
const router = useRouter();
const keyword = ref("");
const { requireFullEdition } = useAuraPreviewGate();
const pageTitle = computed(() => String(route.meta.title || "AI 创作工作台"));
const formattedBalance = computed(() => AURA_PREVIEW_CONFIG.demoUser.balance.toLocaleString());
const go = (path: string) => router.push(path);
const onSearch = () => {
  if (!keyword.value.trim()) return;
  showToastOk(`已在本地演示内容中搜索“${keyword.value.trim()}”`);
};
</script>

<style lang="scss" scoped>
.ai-header {
  position: relative;
  z-index: 3;
  display: flex;
  flex: none;
  min-height: var(--ai-header-h);
  align-items: center;
  gap: 16px;
  padding: 0 22px;
  border-bottom: 1px solid var(--ai-border);
  background: var(--ai-surface);
  backdrop-filter: blur(24px);

  button:focus-visible {
    outline: 2px solid var(--ai-violet-deep);
    outline-offset: 2px;
  }
}
.left, .right { display: flex; min-width: 0; align-items: center; gap: 12px; }
.left { flex: 1 1 0; }
.right { flex: none; }
.right > * { flex-shrink: 0; }
.menu-toggle, .icon-btn, .recharge {
  display: grid;
  width: 38px;
  height: 38px;
  flex-shrink: 0;
  place-items: center;
  padding: 0;
  border: 1px solid var(--ai-border);
  border-radius: 11px;
  color: var(--ai-ink-soft);
  background: #fff;
  cursor: pointer;
  transition: color .18s ease, border-color .18s ease, background-color .18s ease;
  &:hover { color: var(--ai-violet-deep); border-color: var(--ai-border-strong); background: var(--ai-tint); }
}
.mobile-toggle { display: none; }
.title {
  min-width: 0;
  h1, p { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  h1 { margin: 0; font-size: 16px; line-height: 1.3; }
  p { margin: 3px 0 0; color: var(--ai-muted); font-size: 11px; line-height: 1.3; }
}
.search {
  display: flex;
  flex: 0 1 230px;
  min-width: 0;
  height: 38px;
  align-items: center;
  gap: 7px;
  padding: 0 10px;
  border: 1px solid transparent;
  border-radius: 11px;
  color: var(--ai-muted);
  background: var(--ai-tint);
  &:focus-within { border-color: var(--ai-violet); background: #fff; box-shadow: 0 0 0 3px rgba(139,92,246,.1); }
  input { width: 0; min-width: 0; flex: 1; border: 0; outline: 0; color: var(--ai-ink); background: transparent; font-size: 12px; }
  kbd { padding: 1px 5px; border-radius: 5px; color: var(--ai-violet-deep); background: #fff; font-size: 10px; }
}
.power, .user {
  display: flex;
  align-items: center;
  gap: 8px;
  color: var(--ai-ink);
  cursor: pointer;
}
.power { min-height: 40px; padding: 4px 11px 4px 6px; border: 1px solid var(--ai-border); border-radius: 20px; background: #fff; }
.power-icon, .avatar {
  display: grid;
  flex: none;
  place-items: center;
  border-radius: 50%;
  color: #fff;
}
.power-icon { width: 28px; height: 28px; background: var(--ai-grad-pink); }
.power-copy, .user-copy {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 2px;
  white-space: nowrap;
  strong { font-size: 12px; line-height: 16px; }
  small { color: var(--ai-muted); font-size: 10px; line-height: 13px; }
}
.power-copy strong { font-variant-numeric: tabular-nums; }
.recharge { display: inline-flex; width: auto; padding: 0 10px; gap: 4px; color: var(--ai-pink); background: var(--ai-tint-pink); font-size: 11px; white-space: nowrap; }
.icon-btn { position: relative; }
.notice-icon { font-size: 17px; }
.notice-dot {
  position: absolute;
  top: 6px;
  right: 6px;
  width: 7px;
  height: 7px;
  border: 2px solid #fff;
  border-radius: 50%;
  background: var(--ai-pink);
  pointer-events: none;
}
.user { min-height: 42px; padding: 4px 7px 4px 4px; border: 0; border-radius: 12px; background: transparent; &:hover { background: var(--ai-tint); } }
.avatar { width: 32px; height: 32px; background: var(--ai-grad); font-weight: 700; }
.user-caret { flex: none; }
.notice-panel { header { display: flex; align-items: center; justify-content: space-between; padding-bottom: 10px; border-bottom: 1px solid #eee; button { border: 0; color: #7c3aed; background: none; cursor: pointer; font-size: 11px; } } article { display: flex; gap: 10px; padding: 12px 0; border-bottom: 1px solid #f2f2f5; > span { width: 8px; height: 8px; flex-shrink: 0; margin-top: 5px; border-radius: 50%; &.violet { background: #8b5cf6; } &.pink { background: #ec4899; } &.coral { background: #fb7185; } } strong { font-size: 12px; } p { margin: 3px 0; color: #62677a; font-size: 11px; } small { color: #969bad; font-size: 10px; } } }
@media (max-width: 1080px) { .search, .title p { display: none; } }
@media (max-width: 820px) {
  .ai-header { padding: 0 12px; }
  .desktop-toggle { display: none; }
  .mobile-toggle { display: grid; }
  .recharge, .user-copy, .user-caret { display: none; }
}
@media (max-width: 520px) {
  .ai-header, .left, .right { gap: 8px; }
  .power-copy { display: none; }
  .power { padding-inline: 5px; }
  .user { padding-inline: 3px; }
  .title h1 { font-size: 14px; }
}
</style>
