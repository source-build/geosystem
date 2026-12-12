<template>
  <template v-for="(item, index) in props.data">
    <el-sub-menu
      :index="`${item.id}`"
      v-if="item.type == 1 && item.show == 1"
      :disabled="item.status == 2"
    >
      <template #title>
        <div class="url_icon" v-if="item.icon_type == 1">
          <f-svg-icon
            :name="item.icon"
            size="18px"
            v-if="item.icon"
            :color="
              isChildActive(item)
                ? props.isCollapse
                  ? 'var(--el-color-primary)'
                  : '#fff'
                : '#dedede'
            "
            style="margin-right: 2px"
          />
        </div>
        <span v-text="item.name" style="font-weight: 400" />
      </template>
      <fit-menu-item
        :data="item.children"
        :parentIndex="`${index + 1}`"
        :currentSelectPath="props.currentSelectPath"
        v-if="item.children && item.children.length > 0"
        :activeStyleMode="activeStyleMode"
      />
    </el-sub-menu>

    <el-menu-item
      :index="item.addr"
      v-else
      :disabled="item.status == 2"
      v-show="item.show == 1"
      :class="{
        [menuItemClass]: isPathMatch(item.addr, props.currentSelectPath),
      }"
    >
      <div class="url_icon" v-if="item.icon_type == 1">
        <f-svg-icon
          :name="item.icon"
          size="18px"
          :color="
            isPathMatch(item.addr, props.currentSelectPath) ? '#fff' : '#dedede'
          "
          v-if="item.icon"
          style="margin-right: 2px"
        />
      </div>
      <template #title>
        <span style="font-weight: 400">{{ item.name }}</span>
      </template>
    </el-menu-item>
  </template>
</template>
<script setup lang="ts" name="fitMenuItem">
const props = defineProps({
  data: {
    type: Array<any>,
    default: [],
  },
  parentIndex: {
    type: String,
    default: "",
  },
  currentSelectPath: {
    type: String,
    default: "",
  },
  isCollapse: {
    type: Boolean,
    default: false,
  },
  activeStyleMode: {
    type: String,
    default: "linear-gradient",
  },
});

const menuItemClass = computed(() => {
  let className = "menu-item-active";
  if (props.activeStyleMode === "linear-gradient") {
    className = "menu-item-linear-gradient-active";
  }
  return className;
});

const isPathMatch = (menuAddr: string, currentPath: string): boolean => {
  if (!menuAddr || !currentPath) return false;

  const cleanPath = currentPath.split("?")[0].split("#")[0];
  const cleanMenuAddr = menuAddr.split("?")[0].split("#")[0];

  if (cleanMenuAddr === cleanPath) {
    return true;
  }

  if (cleanPath.startsWith(cleanMenuAddr + "/")) {
    return true;
  }

  return false;
};

const isChildActive = (menuItem: any): boolean => {
  if (!props.currentSelectPath) return false;

  if (isPathMatch(menuItem.addr, props.currentSelectPath)) return true;

  if (menuItem.children) {
    return menuItem.children.some((child: any) => isChildActive(child));
  }

  return false;
};
</script>
<style lang="scss" scoped>
.url_icon {
  margin-right: 5px;
  display: flex;
  align-items: center;
  & .url_icon_img {
    width: 18px;
    object-fit: cover;
  }
}
.menu-item-active {
  &::after {
    content: "";
    position: absolute;
    top: 0;
    left: 0;
    bottom: 0;
    width: 4px;
    background-color: var(--el-color-primary);
  }
}
.menu-item-linear-gradient-active {
  &::after {
    content: "";
    position: absolute;
    top: 0;
    left: 0;
    bottom: 0;
    width: 1px;
    background: linear-gradient(
      0deg,
      rgba(0, 0, 0, 0) 0%,
      var(--el-color-primary) 50%,
      rgba(0, 0, 0, 0) 100%
    );
  }
}
</style>
