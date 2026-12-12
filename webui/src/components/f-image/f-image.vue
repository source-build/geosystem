<template>
  <el-image
    :src="src"
    v-if="src"
    @click="previewHandler"
    :fit="fit"
    :lazy="lazy"
    :preview-src-list="previewSrcList"
    show-progress
    preview-teleported
    :style="style"
    @load="(e: any) => emits('load', e)"
  />
</template>
<script setup lang="ts" name="f-image">
import emptyAvatar from "@/assets/imgs/r/empty-avatar.jpg";
import adminEmptyAvatar from "@/assets/svg/empty-avatar.svg";
import { storeConfig } from "@/hooks/config";

const emits = defineEmits(["load"]);
const props = defineProps({
  src: {
    type: String,
  },
  avatar: {
    type: Boolean,
    default: false,
  },
  round: {
    type: Boolean,
    default: false,
  },
  adminAvatar: {
    type: Boolean,
    default: false,
  },
  preview: {
    type: Boolean,
    default: false,
  },
  fit: {
    type: String,
  },
  lazy: {
    type: Boolean,
    default: true,
  },
  srcList: {
    type: Array<string>,
    default: [],
  },
});

const src: any = ref(null);
const previewSrcList = ref<any[]>([]);
const style = computed(() => {
  let obj: { [key: string]: any } = {};
  if (props.round) {
    obj["border-radius"] = "50%";
  }
  return obj;
});

const fit = computed(() => {
  if (props.avatar && !props.fit) {
    return "cover";
  }

  return props.fit;
});

const addParamToUrl = (urlString: string, key: string, value: any) => {
  if (urlString.indexOf("?") === -1) {
    return `${urlString}?${key}=${value}`;
  }

  const separator = urlString.endsWith("?") ? "" : "&";
  return `${urlString}${separator}${key}=${value}`;
};

const pathToSrc = (str: string) => {
  if (str.includes("data:image/")) {
    return str;
  }

  if (str.indexOf("http") == 0) {
    return addParamToUrl(str, "t", new Date().getTime());
  }

  let domain = storeConfig.osdDomain;
  const cleanDomain = domain.endsWith("/") ? domain.slice(0, -1) : domain;
  const cleanSrc = str.startsWith("/") ? str.slice(1) : str;
  return addParamToUrl(`${cleanDomain}/${cleanSrc}`, "t", new Date().getTime());
};

const start = async () => {
  if (!props.src) {
    if (props.adminAvatar) {
      src.value = adminEmptyAvatar;
      return;
    }
    if (props.avatar) {
      src.value = emptyAvatar;
    }
    return;
  }

  src.value = pathToSrc(props.src);
  if (props.preview) {
    let pUrls = [];
    for (let i = 0; i < props.srcList.length; i++) {
      const url = props.srcList[i];
      pUrls.push(pathToSrc(url));
    }
    if (!props.srcList.length) {
      pUrls.push(src.value);
    }
    previewSrcList.value.push(...pUrls);
  }
};

const previewHandler = () => {
  if (!props.preview) return;
};

start();
</script>
<style lang="scss" scoped></style>
