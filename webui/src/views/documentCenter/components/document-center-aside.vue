<template>
  <div class="aside-item">
    <template v-for="item in children">
      <div
        class="item"
        :class="{ 'item-active': item.id == active }"
        @click.stop="tabChange(item)"
        :style="{ paddingLeft: `${20 * props.level}px` }"
      >
        <el-icon
          class="pull-icon"
          v-if="item.children && item.children.length > 0"
          :style="item.show && 'transform: rotate(90deg)'"
          @click.stop="handlerCaret(item)"
        >
          <CaretRight />
        </el-icon>
        <div class="w-20 h-2" v-else></div>
        <f-svg-icon name="folder" size="20" />
        <span class="label">{{ item.label }}</span>
        <el-dropdown
          trigger="click"
          v-if="item.key != '/' && !props.selectMode"
        >
          <el-icon class="icon" color="#666666" @click.stop
            ><MoreFilled
          /></el-icon>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item @click="handlerAddFolder(item)"
                >添加目录</el-dropdown-item
              >
              <el-dropdown-item @click="handlerEditFolder(item)"
                >命名目录</el-dropdown-item
              >
              <el-dropdown-item @click="handlerDelFolder(item)"
                >删除目录</el-dropdown-item
              >
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </div>
      <div class="children" v-if="item.children" v-show="item.show">
        <documentCenterAside
          :children="item.children"
          @change="tabChange"
          @add="handlerAddFolder"
          @edit="handlerEditFolder"
          @del="handlerDelFolder"
          :active="props.active"
          :parentId="item.id"
          :level="props.level + 1"
          :select-mode="selectMode"
        />
      </div>
    </template>
  </div>
</template>
<script setup lang="ts">
const emits = defineEmits(["change", "add", "edit", "del"]);
const props = defineProps({
  children: {
    type: Array<any>,
    default: [],
  },
  parentId: {
    type: Number,
    default: 0,
  },
  level: {
    type: Number,
    default: 1,
  },
  active: {
    type: Number,
    default: 0,
  },
  selectMode: {
    type: Boolean,
    default: false,
  },
});

const children = computed(() => props.children);

const tabChange = (item: any) => {
  emits("change", item);
};

const handlerCaret = (item: any) => {
  if (!item.show) {
    item.show = true;
    return;
  }

  item.show = !item.show;
};

const handlerAddFolder = (item: any) => {
  emits("add", item);
};

const handlerEditFolder = (item: any) => {
  emits("edit", item);
};

const handlerDelFolder = (item: any) => {
  emits("del", item);
};
</script>
<style lang="scss" scoped>
.aside-item {
  .item {
    display: flex;
    align-items: center;
    padding: 8px 10px;
    cursor: pointer;
    user-select: none;
    transition: all 0.2s;

    &:hover {
      background-color: #f8f8f8;
    }

    &:active {
      opacity: 0.7;
    }

    .label {
      margin-left: 10px;
      font-size: 14px;
      color: #666;
      flex: 1;
      white-space: nowrap;
      overflow: hidden;
      text-overflow: ellipsis;
      padding-right: 10px;
    }

    .pull-icon {
      margin-right: 5px;
      color: #666;
      transition: all 0.3s;
    }

    .icon {
      margin-left: 5px;
    }
  }
  .item-active {
    background-color: #005eec1e;
  }
}
</style>
