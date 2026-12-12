<template>
  <el-dialog
    append-to-body
    v-model="show"
    title="选择文件"
    width="70%"
    draggable
    top="5%"
  >
    <div class="select-document-center-container">
      <documentCenter
        select-mode
        @select="onSelect"
        :select-quantity="selectQuantity"
        :image-card-mode="imageCardMode"
        :media-type="mediaType"
        :update="randomKey"
        :defaultTabKey="defaultTabKey"
      />
    </div>
    <template #footer>
      <div class="dialog-footer">
        <el-button @click="show = false">取消</el-button>
        <el-button type="primary" @click="handlerConfirm"> 确认选择 </el-button>
      </div>
    </template>
  </el-dialog>
</template>
<script setup lang="ts" name="select-document-center">
import type { PropType } from "vue";
import documentCenter from "@/views/documentCenter/index.vue";

const emits = defineEmits(["select"]);
const show = defineModel("show", { type: Boolean, default: false });
defineProps({
  selectQuantity: {
    type: Number,
    default: 1,
  },
  imageCardMode: {
    type: Boolean,
    default: false,
  },
  mediaType: {
    type: String as PropType<"image" | "video">,
    default: "image",
  },
  defaultTabKey: {
    type: String,
    default: "",
  },
});

const randomKey = ref(Math.random());
let selectItems = ref<any[]>([]);

watch(show, (newVal) => {
  if (newVal) {
    selectItems.value = [];
    randomKey.value = Math.random();
  }
});

const onSelect = (items: any) => {
  selectItems.value = items;
};

const handlerConfirm = () => {
  if (selectItems.value.length == 0) return;
  emits("select", selectItems.value);
  show.value = false;
};
</script>
<style lang="scss" scoped>
.select-document-center-container {
  height: 70vh;
}
</style>
