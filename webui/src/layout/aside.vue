<template>
  <div class="aside">
    <asideLeftHorizontal v-if="menuShowType == 'left-horizontal'" />
    <asideLeftSubmenuHorizontal
      v-if="menuShowType == 'left-submenu-horizontal'"
    />
  </div>
</template>
<script setup lang="ts">
import { systemConfig } from "@/hooks/config";
import asideLeftHorizontal from "./components/asideLeftHorizontal.vue";
import asideLeftSubmenuHorizontal from "./components/asideLeftSubmenuHorizontal.vue";

const systemConf = systemConfig;
const defaultMenuType = "left-submenu-horizontal";

const menuShowType = computed(() => {
  if (!systemConf.menuType) {
    return defaultMenuType;
  }

  if (
    !["left-submenu-horizontal", "left-horizontal"].includes(
      systemConf.menuType,
    )
  ) {
    return defaultMenuType;
  }

  return systemConf.menuType;
});
</script>
<style lang="scss" scoped>
.aside {
  display: flex;
}
</style>
