<template>
  <div class="upload-file-wrapper">
    <div class="upload-file-stats">
      <span>已选择 {{ fileList.length }}/{{ props.maxCount }} 个文件</span>
      <span v-if="fileList.length > 1">，共 {{ totalFileSize }}MB</span>
      <span class="upload-file-progress" v-if="isUploading">
        上传 {{ doneCount }}/{{ fileList.length }}
      </span>
    </div>
    <div class="upload-file-row">
      <div class="upload-file-chooser">
        <FChooseFile
          :accept="props.accept"
          :multiple="props.nativeMultiple && props.maxCount > 1"
          :beforeChange="beforeFileChange"
          @change="onFileChange"
          :width="props.boxSize"
          :height="props.boxSize"
          :max="props.maxCount"
          :count="fileList.length"
        />
      </div>
      <div class="upload-file-scroll">
        <div
          class="upload-file-card"
          :class="{
            'upload-file-card-success': item.status === 'success',
            'upload-file-card-error': item.status === 'error',
            'upload-file-card-uploading': item.status === 'uploading',
          }"
          v-for="(item, index) in fileList"
          :key="index"
          :style="{ width: props.boxSize, height: props.boxSize }"
        >
          <template v-if="item.status !== 'error'">
            <img
              v-if="item.file.type.startsWith('image/')"
              :src="item.url"
              class="upload-file-preview upload-file-clickable"
              @click="previewFile(item)"
            />
            <video
              v-else-if="item.file.type.startsWith('video/')"
              :src="item.url"
              class="upload-file-preview upload-file-clickable"
              @click="previewFile(item)"
            />
            <div v-else class="upload-file-type">
              {{ item.file.name.split(".").pop() }}
            </div>
          </template>
          <div v-if="item.status === 'error'" class="upload-file-error">
            <el-icon :size="20" color="var(--el-color-danger)"
              ><WarningFilled
            /></el-icon>
            <span class="upload-file-error-msg">{{ item.errorMsg }}</span>
          </div>
          <span class="upload-file-name">{{ item.file.name }}</span>
          <div
            v-if="item.status === 'uploading'"
            class="upload-file-progress-bar"
          >
            <div
              class="upload-file-progress-inner"
              :style="{ width: (item.progress || 0) + '%' }"
            ></div>
            <span class="upload-file-progress-text"
              >{{ item.progress || 0 }}%</span
            >
          </div>
          <span v-else class="upload-file-size"
            >{{ (item.file.size / 1024 / 1024).toFixed(2) }}MB</span
          >
          <el-icon class="upload-file-remove" @click="removeFile(index)"
            ><Close
          /></el-icon>
          <el-icon
            v-if="item.status === 'success'"
            class="upload-file-success-icon"
            ><Check
          /></el-icon>
        </div>
      </div>
    </div>
    <div class="upload-file-types" v-if="props.supportExts.length > 0">
      <span
        >支持格式：{{ props.supportExts.join("、") }}　　单文件大小：{{
          fileSizeText
        }}</span
      >
    </div>
    <div
      class="upload-file-preview-overlay"
      v-if="previewVisible"
      @click="previewVisible = false"
    >
      <div class="upload-file-preview-content" @click.stop>
        <el-icon
          class="upload-file-preview-close"
          @click="previewVisible = false"
          ><Close
        /></el-icon>
        <img
          v-if="previewItem?.file.type.startsWith('image/')"
          :src="previewItem!.url"
          class="upload-file-preview-img"
        />
        <video
          v-else-if="previewItem?.file.type.startsWith('video/')"
          :src="previewItem!.url"
          controls
          class="upload-file-preview-video"
        />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts" name="UploadFileSelector">
import { computed, ref } from "vue";
import FChooseFile from "@/components/FChooseFile/FChooseFile.vue";
import type { UploadFileItem } from "./types";

export type { UploadFileStatus, UploadFileItem } from "./types";

const props = defineProps({
  accept: {
    type: String,
    default: "image/*",
  },
  supportExts: {
    type: Array as PropType<string[]>,
    default: () => [],
  },
  nativeMultiple: {
    type: Boolean,
    default: true,
  },
  maxCount: {
    type: Number,
    default: 5,
  },
  maxFileSize: {
    type: Number,
    default: 1024 * 1024 * 500,
  },
  boxSize: {
    type: String,
    default: "140px",
  },
});

const fileSizeText = computed(() => {
  const gb = 1024 * 1024 * 1024;
  const mb = 1024 * 1024;
  if (props.maxFileSize >= gb)
    return (props.maxFileSize / gb).toFixed(0) + "GB";
  if (props.maxFileSize >= mb)
    return (props.maxFileSize / mb).toFixed(0) + "MB";
  return (props.maxFileSize / 1024).toFixed(0) + "KB";
});

const fileList = defineModel<UploadFileItem[]>("files", { default: () => [] });

const totalFileSize = computed(() => {
  const total = fileList.value.reduce((sum, item) => sum + item.file.size, 0);
  return (total / 1024 / 1024).toFixed(2);
});

const isUploading = computed(() =>
  fileList.value.some((item) => item.status === "uploading"),
);

const doneCount = computed(
  () =>
    fileList.value.filter(
      (item) =>
        item.status === "success" ||
        (item.status !== "uploading" && item.status !== "error"),
    ).length,
);

const acceptTypes = computed(() =>
  props.accept.split(",").map((s) => s.trim()),
);

const isAcceptedFile = (file: File) => {
  const extension = file.name.includes(".")
    ? `.${file.name.split(".").pop()!.toLowerCase()}`
    : "";
  return acceptTypes.value.some((acceptType) => {
    const type = acceptType.toLowerCase();
    if (type.startsWith(".")) return type === extension;
    if (type.endsWith("/*"))
      return file.type.toLowerCase().startsWith(type.slice(0, -1));
    return type === file.type.toLowerCase();
  });
};

const beforeFileChange = async (files: File[]) => {
  const validFiles: File[] = [];
  const selectedFiles = props.nativeMultiple ? files : files.slice(0, 1);
  for (const file of selectedFiles) {
    if (!isAcceptedFile(file)) {
      const ext = file.name.split(".").pop();
      return { msg: `不支持的文件格式：${ext || file.type}`, files: [] };
    }
    if (file.size > props.maxFileSize) {
      return {
        msg: `文件 ${file.name} 超过${fileSizeText.value}限制`,
        files: [],
      };
    }
    validFiles.push(file);
  }
  return { msg: "", files: validFiles };
};

const onFileChange = (files: File[]) => {
  const remain = Math.max(0, props.maxCount - fileList.value.length);
  for (const file of files.slice(0, remain)) {
    const exists = fileList.value.some(
      (item) => item.file.name === file.name && item.file.size === file.size,
    );
    if (exists) continue;
    fileList.value.push({
      file,
      url: URL.createObjectURL(file),
    });
  }
};

const removeFile = (index: number) => {
  URL.revokeObjectURL(fileList.value[index].url);
  fileList.value.splice(index, 1);
};

const clear = () => {
  fileList.value.forEach((item) => URL.revokeObjectURL(item.url));
  fileList.value = [];
};

const previewVisible = ref(false);
const previewItem = ref<UploadFileItem | null>(null);
const previewFile = (item: UploadFileItem) => {
  if (
    !item.file.type.startsWith("image/") &&
    !item.file.type.startsWith("video/")
  )
    return;
  previewItem.value = item;
  previewVisible.value = true;
};

defineExpose({ clear });
</script>

<style lang="scss" scoped>
.upload-file-wrapper {
  border: 1px dashed #6a6b7632;
  border-radius: 8px;
  padding: 8px;

  .upload-file-stats {
    font-size: 12px;
    color: #666;
    margin-bottom: 6px;
    padding-left: 4px;
    display: flex;
    align-items: center;

    .upload-file-progress {
      margin-left: auto;
      color: var(--el-color-primary);
      font-weight: 500;
    }
  }

  .upload-file-row {
    display: flex;
    align-items: stretch;
    gap: 8px;
  }

  .upload-file-chooser {
    flex-shrink: 0;
  }

  .upload-file-scroll {
    flex: 1;
    display: flex;
    gap: 8px;
    overflow-x: auto;
    scrollbar-width: none;

    &::-webkit-scrollbar {
      display: none;
    }
  }

  .upload-file-card {
    flex-shrink: 0;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    border: 1px dashed #6a6b7632;
    border-radius: 8px;
    position: relative;
    transition: border-color 0.2s;
    padding: 20px;
    box-sizing: border-box;

    &:hover:not(.upload-file-card-success):not(.upload-file-card-error) {
      border-color: var(--el-color-primary);

      .upload-file-remove {
        opacity: 1;
      }
    }

    .upload-file-preview {
      width: 60px;
      height: 60px;
      object-fit: cover;
      border-radius: 4px;
      margin-bottom: 8px;
    }

    .upload-file-type {
      width: 60px;
      height: 60px;
      display: flex;
      align-items: center;
      justify-content: center;
      background-color: #f0f0f0;
      border-radius: 4px;
      margin-bottom: 8px;
      font-size: 12px;
      color: #666;
      text-transform: uppercase;
    }

    .upload-file-name {
      font-size: 12px;
      color: #333;
      max-width: 100%;
      white-space: nowrap;
      overflow: hidden;
      text-overflow: ellipsis;
      text-align: center;
    }

    .upload-file-size {
      font-size: 11px;
      color: #999;
      margin-top: 2px;
    }

    .upload-file-error {
      display: flex;
      flex-direction: column;
      align-items: center;
      margin-bottom: 8px;

      .upload-file-error-msg {
        font-size: 11px;
        color: var(--el-color-danger);
        margin-top: 4px;
        text-align: center;
        max-width: 100%;
        max-height: 28px;
        overflow: hidden;
        text-overflow: ellipsis;
        display: -webkit-box;
        -webkit-line-clamp: 2;
        -webkit-box-orient: vertical;
        line-height: 1.3;
      }
    }

    .upload-file-progress-bar {
      width: 100%;
      height: 14px;
      background-color: #f0f0f0;
      border-radius: 7px;
      margin-top: 4px;
      position: relative;
      overflow: hidden;

      .upload-file-progress-inner {
        height: 100%;
        background-color: var(--el-color-primary);
        border-radius: 7px;
        transition: width 0.3s ease;
      }

      .upload-file-progress-text {
        position: absolute;
        inset: 0;
        display: flex;
        align-items: center;
        justify-content: center;
        font-size: 10px;
        color: #333;
      }
    }

    .upload-file-remove {
      position: absolute;
      top: 5px;
      right: 5px;
      cursor: pointer;
      color: #999;
      opacity: 0;
      transition: all 0.2s;

      &:hover {
        color: var(--el-color-danger);
      }
    }

    .upload-file-success-icon {
      position: absolute;
      top: 4px;
      left: 4px;
      background-color: var(--el-color-success);
      color: #fff;
      border-radius: 50%;
      font-size: 10px;
      font-weight: bold;
      width: 16px;
      height: 16px;
      stroke-width: 3;
    }
  }

  .upload-file-card-success {
    border-color: var(--el-color-success);
    border-style: solid;

    &:hover .upload-file-remove {
      opacity: 1;
    }
  }

  .upload-file-card-error {
    border-color: var(--el-color-danger);
    border-style: solid;
  }

  .upload-file-card-uploading {
    border-color: var(--el-color-primary);
    border-style: solid;
  }

  .upload-file-types {
    margin-top: 6px;
    font-size: 11px;
    color: var(--el-color-warning);
    display: flex;
    flex-wrap: wrap;
    align-items: center;
  }

  .upload-file-clickable {
    cursor: pointer;
  }

  .upload-file-preview-overlay {
    position: fixed;
    inset: 0;
    background-color: rgba(0, 0, 0, 0.6);
    z-index: 9999;
    display: flex;
    align-items: center;
    justify-content: center;

    .upload-file-preview-content {
      position: relative;
      max-width: 90vw;
      max-height: 90vh;

      .upload-file-preview-close {
        position: absolute;
        top: -30px;
        right: 0;
        color: #fff;
        font-size: 22px;
        cursor: pointer;

        &:hover {
          opacity: 0.8;
        }
      }

      .upload-file-preview-img {
        max-width: 90vw;
        max-height: 85vh;
        object-fit: contain;
        border-radius: 4px;
      }

      .upload-file-preview-video {
        max-width: 90vw;
        max-height: 85vh;
        border-radius: 4px;
      }
    }
  }
}
</style>
