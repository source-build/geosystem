<template>
  <el-dialog v-model="pickerShow" title="选择云空间图片"
    width="980px" :show-close="!imageUploading" :close-on-click-modal="!imageUploading"
    :close-on-press-escape="!imageUploading" align-center append-to-body destroy-on-close class="cloud-image-picker-dialog">
    <div class="cloud-image-picker">
      <aside class="cloud-image-picker-aside">
        <div class="cloud-image-picker-aside-head">云空间目录</div>
        <div v-loading="pickerTreeLoading" class="cloud-image-picker-tree">
          <el-tree v-if="pickerTree.length" ref="pickerTreeRef" :data="pickerTree" node-key="id"
            :props="{ label: 'label', children: 'children' }" highlight-current default-expand-all
            @node-click="handlePickerNodeClick" />
          <el-empty v-else-if="!pickerTreeLoading" :description="pickerTreeError ? '目录加载失败' : '暂无云空间目录'" :image-size="54">
            <el-button v-if="pickerTreeError" size="small" @click="loadPickerTree">重新加载</el-button>
            <p v-else class="cloud-image-picker-aside-tip">请先在云空间中整理目录并上传素材</p>
          </el-empty>
        </div>
      </aside>
      <div class="cloud-image-picker-main">
        <el-scrollbar v-loading="pickerLoading" class="cloud-image-picker-scroll" @end-reached="handlePickerEndReached">
          <div class="cloud-image-picker-grid">
            <el-empty v-if="pickerError" description="图片加载失败" :image-size="54">
              <el-button type="primary" size="small" @click="loadPickerFiles(true)">重新加载</el-button>
            </el-empty>
            <el-empty v-else-if="!pickerLoading && !pickerFiles.length"
              :description="pickerCursor ? '当前已加载部分暂无图片，可继续加载' : '当前目录暂无图片'" :image-size="54" />
            <template v-else>
              <div v-for="file in pickerFiles" :key="file.storage_key" role="button" tabindex="0"
                class="cloud-image-picker-card" :class="{ 'is-checked': isPickerFileChecked(file), 'is-excluded': excludedKeys.includes(file.storage_key) }"
                :aria-pressed="isPickerFileChecked(file)" :aria-disabled="excludedKeys.includes(file.storage_key)" @click="togglePickerFile(file)"
                @keydown.enter="togglePickerFile(file)" @keydown.space.prevent="togglePickerFile(file)">
                <el-image :src="file.previewUrl" :alt="file.file_name" fit="cover" lazy />
                <span v-if="!excludedKeys.includes(file.storage_key) && formatPickerFileSize(file.file_size)" class="cloud-image-picker-size">{{ formatPickerFileSize(file.file_size) }}</span>
                <span v-if="excludedKeys.includes(file.storage_key)" class="cloud-image-picker-size">已添加</span>
                <span v-else class="cloud-image-picker-check">
                  <el-icon v-if="!isPickerFileChecked(file)"><Plus /></el-icon>
                  <template v-else>{{ getPickerFileOrder(file) }}</template>
                </span>
                <span class="cloud-image-picker-name" :title="file.file_name">{{ file.file_name }}</span>
              </div>
            </template>
            <el-button v-if="pickerCursor && !pickerError" class="col-span-full" :loading="pickerLoading"
              @click="loadPickerFiles(false)">继续加载</el-button>
          </div>
        </el-scrollbar>
      </div>
    </div>
    <template #footer>
      <div class="cloud-image-picker-footer">
        <span v-if="maxSelection !== undefined">已选 {{ pickerCheckedKeys.length }}/{{ maxSelection }} 张</span>
        <span v-else>已选 {{ pickerCheckedKeys.length }} 张，按选择顺序插入正文</span>
        <div>
          <template v-if="allowUpload">
            <input ref="uploadInput" type="file" hidden :accept="imageTypes.join(',')" @change="uploadImage" />
            <el-button :loading="imageUploading" :disabled="!pickerCurrentDir || selectionFull" @click="uploadInput?.click()">上传图片</el-button>
          </template>
          <el-button :disabled="imageUploading" @click="pickerShow = false">取消</el-button>
          <el-button type="primary" :disabled="imageUploading || !pickerCheckedKeys.length" @click="handlePickerConfirm">
            {{ confirmText }}
          </el-button>
        </div>
      </div>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { Plus } from "@element-plus/icons-vue";
import { computed, nextTick, onBeforeUnmount, ref, watch } from "vue";
import { getUserCloudFileList } from "@/api/biz/userCloudFile";
import { getUserCloudFolderTree } from "@/api/biz/userCloudFolder";
import { showToastFail } from "@/components/f-toast";
import { listToTreeOptimized } from "@/utils/array";
import { allowFileTypes, useGalleryFileManage } from "../../../material/gallery/modules/fileManage";
import type { UploadTask } from "../../../material/gallery/modules/uploadTask";

const props = withDefaults(defineProps<{
  modelValue: boolean;
  maxSelection?: number;
  excludedKeys?: string[];
  confirmText?: string;
  allowUpload?: boolean;
}>(), {
  excludedKeys: () => [],
  confirmText: "插入正文",
});
const emit = defineEmits<{
  (event: "update:modelValue", value: boolean): void;
  (event: "confirm", files: any[]): void;
}>();

/** 云空间目录树及加载状态 */
const pickerTree = ref<any[]>([]);
const pickerTreeLoading = ref(false);
const pickerTreeError = ref(false);
/** 目录树组件引用与当前浏览目录 */
const pickerTreeRef = ref<any>(null);
const pickerCurrentDir = ref("");
/** 当前目录图片列表与分页游标 */
const pickerFiles = ref<any[]>([]);
const pickerCursor = ref("");
/** 素材加载与异常状态 */
const pickerLoading = ref(false);
const pickerError = ref(false);
/** 本次勾选顺序与跨目录文件索引 */
const pickerCheckedKeys = ref<string[]>([]);
const pickerLoadedFiles = new Map<string, any>();
/** 文件与目录请求序列，关闭后使旧响应失效 */
let pickerRequestId = 0;
let pickerTreeRequestId = 0;
const uploadInput = ref<HTMLInputElement>();
const imageUploading = ref(false);
let uploadController: AbortController | undefined;
const imageTypes = allowFileTypes.filter((type) => type.startsWith("image/") && type !== "image/svg+xml");
const { uploadToStorage, saveFileRecord } = useGalleryFileManage({ loading: imageUploading });
const selectionFull = computed(() => props.maxSelection !== undefined && pickerCheckedKeys.value.length >= props.maxSelection);

/** 由调用方控制弹层显隐 */
const pickerShow = computed({ get: () => props.modelValue, set: (value) => emit("update:modelValue", value) });
/** 判断素材是否为本次勾选 */
const isPickerFileChecked = computed(() => (file: any) => pickerCheckedKeys.value.includes(file.storage_key));
/** 本次图片选择序号从 1 开始 */
const getPickerFileOrder = computed(() => (file: any) => pickerCheckedKeys.value.indexOf(file.storage_key) + 1);
/** 格式化云空间文件大小 */
const formatPickerFileSize = computed(() => (value: any) => {
  const bytes = Number(value);
  if (!Number.isFinite(bytes) || bytes < 0) return "";
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 ** 2) return `${(bytes / 1024).toFixed(1)} KB`;
  if (bytes < 1024 ** 3) return `${(bytes / 1024 ** 2).toFixed(1)} MB`;
  return `${(bytes / 1024 ** 3).toFixed(1)} GB`;
});

// 重开清勾选但保留目录上下文，关闭时使旧请求失效
watch(() => props.modelValue, (visible) => {
  invalidateRequests();
  if (!visible) {
    uploadController?.abort();
    return;
  }
  pickerCheckedKeys.value = [];
  pickerLoadedFiles.clear();
  if (!pickerTree.value.length) loadPickerTree();
  else loadPickerFiles(true);
}, { immediate: true });

/** 切换云空间目录，刷新可取代尚未完成的旧请求 */
const handlePickerNodeClick = (data: any) => {
  const directory = String(data?.dir_path || data?.key || "").trim();
  if (!directory || directory === pickerCurrentDir.value) return;
  pickerCurrentDir.value = directory;
  loadPickerFiles(true);
};
/** 滚动到底部时加载下一页 */
const handlePickerEndReached = (direction: string) => {
  if (direction === "bottom") loadPickerFiles(false);
};
/** 切换图片勾选，按点击顺序累加 */
const togglePickerFile = (file: any) => {
  const key = file.storage_key;
  if (imageUploading.value || !key || props.excludedKeys.includes(key)) return;
  const index = pickerCheckedKeys.value.indexOf(key);
  if (index !== -1) {
    pickerCheckedKeys.value.splice(index, 1);
    return;
  }
  if (props.maxSelection !== undefined && pickerCheckedKeys.value.length >= props.maxSelection) {
    showToastFail(`本次最多可选 ${props.maxSelection} 张图片`);
    return;
  }
  if (!file.previewUrl) {
    showToastFail("图片预览地址不可用，无法选择");
    return;
  }
  pickerCheckedKeys.value.push(key);
};
/** 上传到当前云空间目录，并将新图片加入本次选择。 */
async function uploadImage(event: Event) {
  const input = event.target as HTMLInputElement;
  const file = input.files?.[0];
  input.value = "";
  const directory = pickerCurrentDir.value;
  if (!file || !directory || imageUploading.value || selectionFull.value) return;
  if (!imageTypes.includes(file.type)) {
    showToastFail("请选择支持的图片格式");
    return;
  }
  const controller = new AbortController();
  uploadController = controller;
  const task: UploadTask = {
    id: Date.now(),
    file,
    status: "uploading",
    progress: 0,
    speed: "",
    params: { file_name: file.name, directory, content_type: file.type, acl: "private", name_mode: 2 },
  };
  imageUploading.value = true;
  try {
    const { credential } = await uploadToStorage(task, controller.signal);
    await saveFileRecord(credential, task, controller.signal);
    if (controller.signal.aborted || !props.modelValue) return;
    const key = credential.key;
    pickerLoadedFiles.set(key, { storage_key: key, file_name: file.name });
    pickerCheckedKeys.value.push(key);
    if (directory === pickerCurrentDir.value) await loadPickerFiles(true);
  } catch (error) {
    if (!controller.signal.aborted) showToastFail(error instanceof Error ? error.message : "图片上传失败");
  } finally {
    imageUploading.value = false;
    uploadController = undefined;
  }
}
/** 返回本次所选图片及访问地址，由文章编辑器插入正文 */
const handlePickerConfirm = () => {
  const files = pickerCheckedKeys.value.map((key) => pickerLoadedFiles.get(key));
  emit("confirm", files);
  pickerShow.value = false;
};
/** 关闭或卸载时使正在进行的请求失效 */
function invalidateRequests() {
  pickerRequestId += 1;
  pickerTreeRequestId += 1;
  pickerLoading.value = false;
  pickerTreeLoading.value = false;
}

/** 加载云空间目录树，保留原有虚拟目录 */
async function loadPickerTree() {
  const requestId = ++pickerTreeRequestId;
  pickerTreeLoading.value = true;
  pickerTreeError.value = false;
  try {
    const { data } = await getUserCloudFolderTree();
    if (requestId !== pickerTreeRequestId) return;
    const list = Array.isArray(data?.result) ? data.result : [];
    if (list.length > 0) {
      list.push(
        { created_at: new Date().toISOString(), dir_path: "auraAI", id: -1, key: "auraAI", label: "意境AI", parent_id: 0, sort: 0 },
        { created_at: new Date().toISOString(), dir_path: "auraAI/suite", id: -2, key: "suite", label: "电商专区", parent_id: -1, sort: 0 },
      );
    }
    pickerTree.value = listToTreeOptimized(list) as any[];
    if (pickerTree.value.length) {
      pickerCurrentDir.value = String(pickerTree.value[0].dir_path || pickerTree.value[0].key || "");
      await nextTick();
      if (requestId !== pickerTreeRequestId) return;
      pickerTreeRef.value?.setCurrentKey(pickerTree.value[0].id);
      loadPickerFiles(true);
    } else {
      pickerFiles.value = [];
      pickerCursor.value = "";
    }
  } catch {
    if (requestId === pickerTreeRequestId) {
      pickerTree.value = [];
      pickerTreeError.value = true;
    }
  } finally {
    if (requestId === pickerTreeRequestId) pickerTreeLoading.value = false;
  }
}

/** 加载当前目录素材；刷新覆盖旧请求，分页防止重复请求 */
async function loadPickerFiles(refresh = false) {
  if (!refresh && (pickerLoading.value || !pickerCursor.value)) return;
  const requestId = ++pickerRequestId;
  if (refresh) {
    pickerFiles.value = [];
    pickerCursor.value = "";
    pickerError.value = false;
  }
  pickerLoading.value = true;
  try {
    const { data } = await getUserCloudFileList({
      directory: pickerCurrentDir.value,
      cursor: refresh ? undefined : pickerCursor.value || undefined,
      limit: 40,
    });
    if (requestId !== pickerRequestId) return;
    const rows = Array.isArray(data?.result?.rows) ? data.result.rows : [];
    pickerCursor.value = data?.result?.cursor || "";
    // 与云空间一致：私有图片使用签名地址，公开图片使用基础地址和文件 key
    const files = rows.filter((row: any) => String(row?.mime_type || "").startsWith("image/"))
      .map((row: any) => ({ ...row, previewUrl: row.presigned_url || data.result.base_url + row.storage_key }));
    files.forEach((file: any) => pickerLoadedFiles.set(file.storage_key, {
      ...file,
      file_name: pickerLoadedFiles.get(file.storage_key)?.file_name || file.file_name,
    }));
    pickerFiles.value = refresh ? files : [...pickerFiles.value, ...files];
  } catch {
    if (requestId === pickerRequestId) {
      pickerFiles.value = [];
      pickerCursor.value = "";
      pickerError.value = true;
    }
  } finally {
    if (requestId === pickerRequestId) pickerLoading.value = false;
  }
}

onBeforeUnmount(() => {
  uploadController?.abort();
  invalidateRequests();
});
</script>

<style lang="scss" scoped>
.cloud-image-picker-dialog {
  .cloud-image-picker {
    display: grid;
    grid-template-columns: 230px minmax(0, 1fr);
    gap: 12px;
    height: min(58vh, 480px);

    .cloud-image-picker-aside {
      display: flex;
      flex-direction: column;
      min-height: 0;
      overflow: hidden;
      border: 1px solid var(--el-border-color-lighter);
      border-radius: 8px;
      background: var(--el-bg-color);

      .cloud-image-picker-aside-head {
        flex-shrink: 0;
        padding: 10px 12px;
        border-bottom: 1px solid var(--el-border-color-lighter);
        background: var(--el-fill-color-extra-light);
        color: var(--el-text-color-primary);
        font-size: 13px;
        font-weight: 600;
      }

      .cloud-image-picker-tree {
        flex: 1;
        min-height: 0;
        overflow: auto;

        .cloud-image-picker-aside-tip {
          margin: 4px 0 0;
          color: var(--el-text-color-secondary);
          font-size: 11px;
          line-height: 16px;
        }

        :deep(.el-tree) {
          --el-tree-node-hover-bg-color: var(--el-color-primary-light-9);
          background: transparent;
          padding: 6px;

          .el-tree-node.is-current > .el-tree-node__content {
            background: var(--el-color-primary-light-9);
            color: var(--el-color-primary);
          }
        }
      }
    }

    .cloud-image-picker-main {
      display: flex;
      flex-direction: column;
      min-width: 0;
      min-height: 0;
      overflow: hidden;
      border: 1px solid var(--el-border-color-lighter);
      border-radius: 8px;
      background: var(--el-bg-color);

      .cloud-image-picker-scroll {
        flex: 1;
        min-height: 0;

        :deep(.el-scrollbar__wrap) {
          overflow-x: hidden;
        }

        .cloud-image-picker-grid {
          display: grid;
          align-content: start;
          grid-template-columns: repeat(auto-fill, minmax(96px, 1fr));
          gap: 10px;
          min-width: 0;
          min-height: 100%;
          padding: 12px;

          > .el-empty {
            grid-column: 1 / -1;
            align-self: center;
            justify-self: center;
            margin: auto;
          }

          .cloud-image-picker-card {
            position: relative;
            overflow: hidden;
            border: 2px solid transparent;
            border-radius: 8px;
            background: var(--el-fill-color-light);
            min-height: 150px;
            cursor: pointer;
            padding: 0;
            transition: border-color 0.18s ease, box-shadow 0.18s ease, transform 0.18s ease;

            .el-image {
              display: block;
              width: 100%;
              height: 150px;

              :deep(img) {
                width: 100%;
                height: 100%;
                transition: transform 0.18s ease;
              }
            }

            &:hover {
              border-color: var(--el-color-primary-light-8);

              :deep(img) {
                transform: scale(1.04);
              }
            }

            &.is-excluded { cursor: not-allowed; opacity: 0.72; }

            &.is-checked {
              border-color: var(--el-color-primary);
              box-shadow: 0 0 0 3px var(--el-color-primary-light-8);

              .cloud-image-picker-check {
                background: var(--el-color-primary);
                color: #fff;
                transform: scale(1);
              }
            }

            .cloud-image-picker-size {
              position: absolute;
              top: 5px;
              left: 5px;
              z-index: 2;
              max-width: calc(100% - 34px);
              padding: 1px 5px;
              border-radius: 4px;
              background: rgb(0 0 0 / 62%);
              color: #fff;
              font-size: 10px;
              line-height: 15px;
              pointer-events: none;
              white-space: nowrap;
            }

            .cloud-image-picker-check {
              position: absolute;
              top: 5px;
              right: 5px;
              display: flex;
              align-items: center;
              justify-content: center;
              width: 19px;
              height: 19px;
              border-radius: 50%;
              background: rgb(31 41 55 / 55%);
              color: #fff;
              font-size: 11px;
              line-height: 19px;
              transform: scale(0);
              transition: background-color 0.18s ease, transform 0.18s ease;
            }

            .cloud-image-picker-name {
              position: absolute;
              right: 0;
              bottom: 0;
              left: 0;
              z-index: 2;
              display: block;
              overflow: hidden;
              padding: 14px 6px 5px;
              background: linear-gradient(to bottom, transparent, rgb(0 0 0 / 78%));
              color: #fff;
              font-size: 10px;
              line-height: 14px;
              pointer-events: none;
              text-overflow: ellipsis;
              white-space: nowrap;
            }
          }
        }
      }
    }
  }

  .cloud-image-picker-footer {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;

    > span { color: var(--el-text-color-secondary); font-size: 12px; }
    > div { display: flex; gap: 8px; }
  }
}

@media (max-width: 900px) {
  .cloud-image-picker-dialog {
    .cloud-image-picker {
      grid-template-columns: 1fr;
      height: auto;
      .cloud-image-picker-aside { max-height: 200px; }
      .cloud-image-picker-main { height: 320px; }
    }
  }
}
</style>
