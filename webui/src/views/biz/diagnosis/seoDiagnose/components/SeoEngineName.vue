<template>
  <span class="seo-engine-name">
    <img v-if="icon" :src="icon" alt="" width="14" height="14" />
    <span>{{ label }}</span>
  </span>
</template>

<script setup lang="ts">
import { computed } from "vue";
import baiduIcon from "@/assets/svg/baidu.svg";
import bingIcon from "@/assets/svg/bing.svg";

const props = defineProps<{ engine: string; label: string }>();
const icons = new Map([
  ["baidu", baiduIcon],
  ["bing", bingIcon],
]);
const icon = computed(() => icons.get(props.engine));
</script>

<style scoped lang="scss">
.seo-engine-name {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  line-height: 1;
  white-space: nowrap;

  img {
    display: block;
    box-sizing: border-box;
    flex: none;
    padding: 1px;
    border-radius: 4px;
    background: #fff;
    object-fit: contain;
  }
}
</style>
