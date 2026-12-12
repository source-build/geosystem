<template>
  <nav
    ref="navRef"
    class="report-nav"
    :class="{ 'report-nav--collapsed': collapsed }"
    aria-label="报告章节"
    data-pdf-exclude
  >
    <button
      type="button"
      class="nav-toggle"
      :aria-expanded="!collapsed"
      :title="collapsed ? '展开报告导航' : '收起报告导航'"
      aria-controls="diagnosis-nav-sections"
      @click="collapsed = !collapsed"
    >
      <Compass :size="15" /><span>{{ collapsed ? "导航" : "报告导航" }}</span
      ><ChevronRight v-if="!collapsed" :size="13" />
    </button>
    <div v-show="!collapsed" id="diagnosis-nav-sections" class="nav-sections">
      <button
        v-for="(section, index) in sections"
        :key="section.id"
        type="button"
        :class="{ active: activeSection === section.id }"
        :aria-current="activeSection === section.id ? 'location' : undefined"
        @click="selectSection(section.id)"
      >
        <span
          class="nav-dot"
          :style="{ background: colors[index % colors.length] }"
        ></span
        >{{ section.label }}
      </button>
      <button
        type="button"
        class="nav-top"
        @click="selectSection('report-overview')"
      >
        <ArrowUp :size="12" />回到顶部
      </button>
    </div>
  </nav>
</template>
<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from "vue";
import { ArrowUp, ChevronRight, Compass } from "lucide-vue-next";
defineProps<{
  sections: { id: string; label: string }[];
  activeSection: string;
}>();
const emit = defineEmits<{ (event: "navigate", id: string): void }>();
const collapsed = ref(false);
const navRef = ref<HTMLElement>();
let mobileQuery: MediaQueryList | undefined;
const collapseOnMobile = () => {
  if (mobileQuery?.matches) collapsed.value = true;
};
function selectSection(id: string) {
  emit("navigate", id);
  if (mobileQuery?.matches) collapsed.value = true;
}
function keepFocusVisible(event: FocusEvent) {
  const target = event.target;
  if (
    collapsed.value ||
    !(target instanceof HTMLElement) ||
    navRef.value?.contains(target)
  )
    return;
  const navigation = navRef.value?.getBoundingClientRect();
  const focus = target.getBoundingClientRect();
  if (
    navigation &&
    focus.left < navigation.right &&
    focus.right > navigation.left &&
    focus.top < navigation.bottom &&
    focus.bottom > navigation.top
  )
    collapsed.value = true;
}
onMounted(() => {
  mobileQuery = window.matchMedia("(max-width: 760px)");
  collapseOnMobile();
  mobileQuery.addEventListener("change", collapseOnMobile);
  document.addEventListener("focusin", keepFocusVisible);
});
onBeforeUnmount(() => {
  mobileQuery?.removeEventListener("change", collapseOnMobile);
  document.removeEventListener("focusin", keepFocusVisible);
});
const colors = [
  "var(--report-blue)",
  "var(--report-teal)",
  "var(--report-purple)",
  "var(--report-amber)",
  "var(--report-blue)",
  "var(--report-rose)",
  "var(--report-teal)",
  "var(--report-cyan)",
  "var(--report-purple)",
  "var(--report-cyan)",
];
</script>
<style scoped lang="scss">
.report-nav {
  position: fixed;
  right: 14px;
  top: 50%;
  transform: translateY(-50%);
  z-index: 40;
  width: 114px;
  padding: 8px;
  box-sizing: border-box;
  border-radius: 13px;
  background: #fff;
  box-shadow:
    0 5px 28px rgba(51, 76, 111, 0.14),
    0 0 0 1px rgba(255, 255, 255, 0.9);
}
.nav-toggle {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 4px;
  width: 100%;
  min-height: 30px;
  padding: 3px 4px 7px;
  border: 0;
  background: none;
  font-size: 12px;
  color: var(--report-muted);
  cursor: pointer;
}
.nav-toggle > svg:first-child {
  color: var(--report-blue);
}
.nav-sections {
  display: flex;
  flex-direction: column;
  gap: 3px;
  max-height: calc(100dvh - 120px);
  overflow-y: auto;
  button {
    display: flex;
    align-items: center;
    gap: 8px;
    width: 100%;
    padding: 8px 7px;
    border: 0;
    border-radius: 7px;
    background: transparent;
    color: var(--report-muted);
    text-align: left;
    font-size: 12px;
    cursor: pointer;
    transition:
      background 0.15s,
      color 0.15s;
  }
  button:hover {
    background: var(--report-surface-subtle);
    color: var(--report-blue);
  }
  button.active {
    background: var(--report-blue-soft);
    color: var(--report-blue);
    font-weight: 600;
  }
  .nav-top {
    margin-top: 6px;
    padding-top: 11px;
    border-top: 1px solid #f0f2f7;
    border-radius: 0;
    color: var(--report-note);
    font-size: 12px;
  }
}
.nav-dot {
  flex: none;
  width: 5px;
  height: 5px;
  border-radius: 50%;
  opacity: 0.8;
}
.report-nav--collapsed {
  right: 0;
  width: auto;
  border-radius: 10px 0 0 10px;
  padding: 6px;
  .nav-toggle {
    padding: 5px 3px;
    writing-mode: vertical-rl;
    gap: 7px;
    font-size: 12px;
  }
}
button:focus-visible {
  outline: 2px solid var(--report-blue);
  outline-offset: 2px;
}
@media (max-width: 760px) {
  .report-nav {
    top: auto;
    bottom: calc(18px + env(safe-area-inset-bottom));
    right: 10px;
    transform: none;
    width: 114px;
  }
  .report-nav--collapsed {
    right: 10px;
    width: auto;
    border-radius: 30px;
    .nav-toggle {
      writing-mode: horizontal-tb;
      padding: 5px;
    }
  }
  .nav-sections {
    max-height: 46dvh;
    gap: 8px;
    button {
      min-height: 44px;
    }
  }
  .nav-toggle {
    min-height: 44px;
  }
}
@media (prefers-reduced-motion: reduce) {
  .nav-sections button {
    transition: none;
  }
}
@media print {
  .report-nav {
    display: none;
  }
}
</style>
