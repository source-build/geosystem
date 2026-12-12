<template>
  <div
    class="f-choose-file"
    :style="{ width: props.width, height: props.height }"
  >
    <div
      ref="uploadArea"
      class="upload-area"
      :class="{
        'upload-area-active': isActive,
        'upload-area-disabled': isDisabled,
      }"
      @click="triggerFileSelect"
      @dragover.prevent
      @dragenter.prevent
      @drop="handleDrop"
    >
      <span class="upload-area-icon">
        <svg
          xmlns="http://www.w3.org/2000/svg"
          xmlns:xlink="http://www.w3.org/1999/xlink"
          width="30"
          height="30"
          viewBox="0 0 340.531 419.116"
        >
          <g id="files-new" clip-path="url(#clip-files-new)">
            <path
              id="Union_2"
              data-name="Union 2"
              d="M-2904.708-8.885A39.292,39.292,0,0,1-2944-48.177V-388.708A39.292,39.292,0,0,1-2904.708-428h209.558a13.1,13.1,0,0,1,9.3,3.8l78.584,78.584a13.1,13.1,0,0,1,3.8,9.3V-48.177a39.292,39.292,0,0,1-39.292,39.292Zm-13.1-379.823V-48.177a13.1,13.1,0,0,0,13.1,13.1h261.947a13.1,13.1,0,0,0,13.1-13.1V-323.221h-52.39a26.2,26.2,0,0,1-26.194-26.195v-52.39h-196.46A13.1,13.1,0,0,0-2917.805-388.708Zm146.5,241.621a14.269,14.269,0,0,1-7.883-12.758v-19.113h-68.841c-7.869,0-7.87-47.619,0-47.619h68.842v-18.8a14.271,14.271,0,0,1,7.882-12.758,14.239,14.239,0,0,1,14.925,1.354l57.019,42.764c.242.185.328.485.555.671a13.9,13.9,0,0,1,2.751,3.292,14.57,14.57,0,0,1,.984,1.454,14.114,14.114,0,0,1,1.411,5.987,14.006,14.006,0,0,1-1.411,5.973,14.653,14.653,0,0,1-.984,1.468,13.9,13.9,0,0,1-2.751,3.293c-.228.2-.313.485-.555.671l-57.019,42.764a14.26,14.26,0,0,1-8.558,2.847A14.326,14.326,0,0,1-2771.3-147.087Z"
              transform="translate(2944 428)"
              fill="var(--c-action-primary)"
            ></path>
          </g>
        </svg>
      </span>
      <span class="upload-area-title">将文件拖到此处</span>
      <span class="upload-area-desc">
        或 <strong @click.stop="triggerFileSelect">选择文件</strong>
      </span>
    </div>
    <input
      ref="fileInput"
      type="file"
      style="display: none"
      @change="handleFileSelect"
      :multiple="multiple"
      :accept="accept"
    />
    <div class="toast" :class="{ 'toast-visible': showToast }">
      <svg class="icon" width="60" height="60" viewBox="0 0 24 24" fill="none">
        <path
          d="M9 16.17L4.83 12L3.41 13.41L9 19L21 7L19.59 5.59L9 16.17Z"
          fill="var(--el-color-success)"
        />
      </svg>
    </div>
  </div>
</template>
<script setup lang="ts" name="FChooseFile">
import { ref, computed } from "vue";

const emits = defineEmits(["change"]);
const props = defineProps({
  beforeChange: {
    type: Function as PropType<
      (files: File[]) => Promise<{ msg: string; files: File[] }>
    >,
    default: undefined,
  },
  accept: {
    type: String,
    default: "image/*",
  },
  multiple: {
    type: Boolean,
    default: true,
  },
  width: {
    type: String,
    default: "160px",
  },
  height: {
    type: String,
    default: "160px",
  },
  max: {
    type: Number,
    default: 0,
  },
  count: {
    type: Number,
    default: 0,
  },
});

const isDisabled = computed(() => props.max > 0 && props.count >= props.max);

const fileInput = ref<HTMLInputElement>();
const uploadArea = ref<HTMLElement>();
const showToast = ref(false);
const isActive = ref(false);

const playAnimation = () => {
  isActive.value = true;
  setTimeout(() => (isActive.value = false), 300);
};

const showSuccessToast = () => {
  showToast.value = true;
  setTimeout(() => (showToast.value = false), 1000);
};

const triggerFileSelect = () => {
  if (isDisabled.value) return;
  fileInput.value?.click();
};

const handleDrop = (event: DragEvent) => {
  event.preventDefault();
  if (isDisabled.value) return;
  if (event.dataTransfer?.files.length) {
    handleChange(Array.from(event.dataTransfer.files));
  }
};

const handleFileSelect = (event: Event) => {
  const target = event.target as HTMLInputElement;
  if (target.files?.length) {
    handleChange(Array.from(target.files));
    target.value = "";
  }
};

const handleChange = (files: File[]) => {
  if (props.max > 0) {
    const remain = props.max - props.count;
    if (remain <= 0) return;
    files = files.slice(0, remain);
  }
  if (!files.length) return;
  if (props.beforeChange) {
    props.beforeChange(files).then(({ msg, files: validFiles }) => {
      if (msg) {
        showToastFail(msg);
        return;
      }
      if (!validFiles.length) return;
      playAnimation();
      emits("change", validFiles);
      showSuccessToast();
    });
  } else {
    playAnimation();
    emits("change", files);
    showSuccessToast();
  }
};
</script>
<style lang="scss" scoped>
.f-choose-file {
  display: flex;
  position: relative;
  user-select: none;

  .toast {
    position: absolute;
    inset: 0;
    border-radius: 8px;
    background-color: #ffffff;
    display: flex;
    align-items: center;
    justify-content: center;
    opacity: 0;
    transform: scale(0.8);
    pointer-events: none;
    transition: all 0.3s ease;
    z-index: 10;

    .icon {
      transform: scale(0.3);
      transition: all 0.3s ease;
    }
  }

  .toast.toast-visible {
    opacity: 1;
    transform: scale(1);
    animation: toastAnimation 0.5s ease-out;
    border: 1px dashed var(--el-color-success);

    .icon {
      transform: scale(1);
    }
  }

  @keyframes toastAnimation {
    0% {
      opacity: 0;
      transform: scale(0.8);
    }
    50% {
      opacity: 1;
      transform: scale(1.05);
    }
    100% {
      transform: scale(1);
    }
  }

  .upload-area {
    padding: 20px;
    display: flex;
    flex-direction: column;
    justify-content: center;
    align-items: center;
    border: 1px dashed #6a6b7632;
    border-radius: 8px;
    width: 100%;
    cursor: pointer;
    transition: all 0.3s ease;

    &:hover {
      border-color: var(--el-color-primary);

      .upload-area-icon {
        transform: scale(1.08);
      }
    }
  }

  .upload-area-disabled {
    opacity: 0.4;
    cursor: not-allowed;
    pointer-events: none;
  }

  .upload-area-active {
    animation: uploadAnimation 0.3s ease;
  }

  @keyframes uploadAnimation {
    0% {
      transform: scale(1);
      box-shadow: 0 0 0 0 rgba(64, 158, 255, 0);
    }
    50% {
      transform: scale(1.02);
      box-shadow: 0 0 0 5px rgba(64, 158, 255, 0.1);
    }
    100% {
      transform: scale(1);
      box-shadow: 0 0 0 10px rgba(64, 158, 255, 0);
    }
  }

  .upload-area-icon {
    display: flex;
    fill: var(--el-color-primary);
    margin-bottom: 10px;
    transition: transform 0.3s;
  }

  .upload-area-title {
    font-size: 14px;
    font-weight: 500;
    color: #0d0f21;
  }

  .upload-area-desc {
    font-size: 11px;
    color: #6a6b76;
    text-align: center;
    margin-top: 10px;

    strong {
      color: var(--el-color-primary);
      cursor: pointer;
    }
  }
}
</style>
