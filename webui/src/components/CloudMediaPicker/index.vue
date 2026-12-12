<template>
  <el-dialog
    :model-value="modelValue"
    :title="`选择云空间${mediaLabel}`"
    width="920px"
    align-center
    append-to-body
    destroy-on-close
    class="cloud-media-picker-dialog"
    @update:model-value="emit('update:modelValue', $event)"
  >
    <div class="cloud-media-picker">
      <aside class="picker-aside">
        <div class="aside-title">
          <span>云空间目录</span>
          <el-tooltip content="刷新目录" placement="top">
            <button type="button" class="aside-refresh-button" aria-label="刷新目录" @click="refreshTree">
              <el-icon><Refresh /></el-icon>
            </button>
          </el-tooltip>
        </div>
        <div v-loading="treeLoading" class="tree-wrap">
          <el-tree
            v-if="tree.length"
            ref="treeRef"
            :data="tree"
            node-key="id"
            :props="{ label: 'label', children: 'children' }"
            highlight-current
            default-expand-all
            :expand-on-click-node="false"
            @node-click="handleDirectoryChange"
            @node-contextmenu="handleTreeNodeContextmenu"
          />
          <el-empty v-else-if="!treeLoading" description="暂无云空间目录" :image-size="54" />
        </div>
      </aside>

      <main class="picker-main">
        <div class="picker-toolbar">
          <div class="current-folder" :title="currentDirectory">
            <el-icon><FolderOpened /></el-icon>
            <span>{{ currentNodeLabel }}</span>
          </div>
          <el-button type="primary" size="small" :icon="Upload" @click="openUploadDialog">
            上传{{ mediaLabel }}
          </el-button>
        </div>
        <el-scrollbar v-loading="fileLoading" class="file-scroll" @end-reached="handleEndReached">
          <div class="file-grid">
            <el-empty v-if="loadError" description="素材加载失败" :image-size="54">
              <el-button size="small" type="primary" @click="loadFiles(true)">重新加载</el-button>
            </el-empty>
            <el-empty v-else-if="!fileLoading && !files.length" :description="`当前目录暂无${mediaLabel}`" :image-size="54" />
            <div
              v-for="file in files"
              :key="file.storage_key"
              class="media-item"
              :class="{ checked: checkedKeys.includes(file.storage_key), excluded: excludedKeySet.has(file.storage_key) }"
              :aria-disabled="excludedKeySet.has(file.storage_key)"
              role="button"
              tabindex="0"
              @click="toggleFile(file)"
              @keydown.enter.self="toggleFile(file)"
              @keydown.space.self.prevent="toggleFile(file)"
            >
              <el-image v-if="fileMediaType(file) === 'image'" :src="previewUrl(file)" fit="cover" lazy />
              <el-image v-else-if="videoCoverUrl(file)" :src="videoCoverUrl(file)" fit="cover" lazy />
              <span v-else class="video-placeholder"><el-icon><VideoCameraFilled /></el-icon><small>视频</small></span>
              <span class="checked-mark" :class="{ checked: checkedKeys.includes(file.storage_key) }">
                <el-icon v-if="excludedKeySet.has(file.storage_key)" title="已添加"><Select /></el-icon>
                <el-icon v-else-if="!checkedKeys.includes(file.storage_key)"><Plus /></el-icon>
                <template v-else-if="multiple">{{ selectionOrder(file) }}</template>
                <el-icon v-else><Select /></el-icon>
              </span>
              <div class="file-meta">
                <span v-if="mediaType === 'mixed'" class="file-size">{{ fileMediaType(file) === 'video' ? '视频' : '图片' }}</span>
                <span v-if="formatSize(file.file_size)" class="file-size">{{ formatSize(file.file_size) }}</span>
                <el-tooltip v-if="isPrivate(file)" content="私有" placement="top">
                  <span class="private-badge" aria-label="私有"><el-icon><Lock /></el-icon></span>
                </el-tooltip>
              </div>
              <div class="media-actions" @click.stop>
                <button
                  type="button"
                  class="media-action-button"
                  :aria-label="fileMediaType(file) === 'image' ? '预览图片' : '预览视频'"
                  @click="fileMediaType(file) === 'image' ? openImagePreview(file) : openVideoPreview(file)"
                ><el-icon><component :is="fileMediaType(file) === 'image' ? ZoomIn : CaretRight" /></el-icon></button>
                <el-popover placement="top-end" :width="300" trigger="click">
                  <template #reference>
                    <button type="button" class="media-action-button" aria-label="查看素材信息"><f-svg-icon name="detail" size="14" color="var(--el-color-white)" /></button>
                  </template>
                  <div class="media-info-content" @click.stop>
                    <div><span>文件名</span><strong :title="file.file_name">{{ file.file_name }}</strong></div>
                    <div><span>路径</span><strong :title="file.storage_key">{{ file.storage_key }}</strong></div>
                    <div><span>权限</span><strong>{{ isPrivate(file) ? '私有' : '公开' }}</strong></div>
                    <div><span>类型</span><strong>{{ file.mime_type || '-' }}</strong></div>
                    <div><span>大小</span><strong>{{ formatSize(file.file_size) || '-' }}</strong></div>
                  </div>
                </el-popover>
              </div>
            </div>
          </div>
        </el-scrollbar>
      </main>
    </div>

    <template #footer>
      <div class="picker-footer">
        <span>已选择 {{ checkedKeys.length }}{{ multiple ? `/${max}` : '/1' }} 项{{ mediaLabel }}</span>
        <div>
          <el-button @click="emit('update:modelValue', false)">取消</el-button>
          <el-button type="primary" :disabled="!checkedKeys.length" :loading="confirming" @click="confirmSelection">{{ confirmText }}</el-button>
        </div>
      </div>
    </template>
  </el-dialog>

  <el-dialog v-model="videoPreviewShow" title="预览云空间视频" width="760px" align-center append-to-body destroy-on-close @closed="previewVideo = undefined">
    <video v-if="videoPreviewShow && previewVideo" :src="previewUrl(previewVideo)" :poster="videoCoverUrl(previewVideo)" controls playsinline preload="metadata" class="preview-video" />
  </el-dialog>
  <el-image-viewer v-if="imagePreviewUrl" :url-list="[imagePreviewUrl]" hide-on-click-modal teleported @close="imagePreviewUrl = ''" />

  <el-dialog v-model="uploadDialogShow" :title="`上传${mediaLabel}到云空间`" width="640px" align-center append-to-body>
    <UploadFileSelector ref="uploadSelectorRef" v-model:files="uploadFiles" :accept="uploadAccept"
      :supportExts="uploadExts" :maxCount="uploadMaxCount" :maxFileSize="1024 * 1024 * 1024" boxSize="110px" />
    <el-form label-width="80px" class="upload-options" @submit.prevent>
      <el-row :gutter="16">
        <el-col :span="12">
          <el-form-item label="访问权限">
            <el-select v-model="uploadAcl" style="width: 100%">
              <el-option label="公开" value="public-read" />
              <el-option label="私有读写" value="private" />
            </el-select>
          </el-form-item>
        </el-col>
        <el-col :span="12" v-if="mediaType !== 'video'">
          <el-form-item label="转WebP">
            <el-switch v-model="uploadToWebp" />
          </el-form-item>
        </el-col>
      </el-row>
      <el-alert v-if="uploadAcl === 'private'" class="upload-acl-warning" type="warning" :closable="false" show-icon
        title="私有读写的素材不能通过公开链接访问；用于公开展示或分享的图片、视频可能无法加载。" />
    </el-form>
    <template #footer>
      <el-button :disabled="uploadRunning" @click="uploadDialogShow = false">取消</el-button>
      <el-button type="primary" :loading="uploadRunning" @click="startUpload">
        {{ uploadRunning ? "上传中..." : "开始上传" }}
      </el-button>
    </template>
  </el-dialog>

  <el-dialog v-model="folderDialogShow" title="新增目录" width="420px" align-center append-to-body @closed="onFolderDialogClosed">
    <el-form label-width="80px" @submit.prevent="createFolderSubmit">
      <el-form-item label="目录名">
        <el-input v-model="folderName" placeholder="请输入目录名称" maxlength="30" @keyup.enter="createFolderSubmit" />
      </el-form-item>
      <el-form-item label="创建位置">
        <span class="folder-target">{{ folderTargetLabel }}</span>
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="folderDialogShow = false">取消</el-button>
      <el-button type="primary" :loading="folderCreating" @click="createFolderSubmit">创建</el-button>
    </template>
  </el-dialog>

  <Teleport to="body">
    <div v-if="contextMenuShow" class="picker-context-overlay" @click="closeContextMenu" @contextmenu.prevent="closeContextMenu"></div>
    <div v-if="contextMenuShow" class="picker-context-menu" :style="{ left: `${contextMenuX}px`, top: `${contextMenuY}px` }">
      <button type="button" class="picker-context-menu-item" @click="onContextMenuAddFolder">
        <el-icon><Plus /></el-icon>
        <span>新增目录</span>
      </button>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { CaretRight, FolderOpened, Lock, Plus, Refresh, Select, Upload, VideoCameraFilled, ZoomIn } from "@element-plus/icons-vue";
import { ElMessage, ElMessageBox } from "element-plus";
import { computed, nextTick, onBeforeUnmount, ref, watch } from "vue";
import ImageCompressor from "image-compressor.js";
import { pinyin } from "pinyin-pro";
import UploadFileSelector from "@/components/UploadFileSelector/index.vue";
import type { UploadFileItem } from "@/components/UploadFileSelector/types";
import { getUserCloudFileCredential, getUserCloudFileList, saveUserCloudFileRecord } from "@/api/biz/userCloudFile";
import { createUserCloudFolder, getUserCloudFolderTree } from "@/api/biz/userCloudFolder";
import { listToTreeOptimized } from "@/utils/array";

export type CloudMediaType = "image" | "video";
export type SelectedMedia = { key: string; url: string; mediaType?: CloudMediaType; coverUrl?: string };

type CloudFile = {
  id: string;
  storage_key: string;
  file_name: string;
  file_size?: number;
  mime_type?: string;
  acl?: string;
  presigned_url?: string;
  cover_preview_url?: string;
  cover_presigned_url?: string;
  cover_url?: string;
  resolved_preview_url?: string;
  resolved_cover_url?: string;
};

const props = withDefaults(defineProps<{
  modelValue: boolean;
  mediaType: CloudMediaType | "mixed";
  multiple?: boolean;
  max?: number;
  selectedKeys?: string[];
  excludedKeys?: string[];
  confirmText?: string;
  defaultUploadAcl?: "private" | "public-read";
  privateSelectionMessage?: string;
}>(), {
  multiple: false,
  max: 1,
  selectedKeys: () => [],
  excludedKeys: () => [],
  confirmText: "确认选择",
  defaultUploadAcl: "public-read",
});

const emit = defineEmits<{
  (event: "update:modelValue", value: boolean): void;
  (event: "confirm", records: SelectedMedia[]): void;
}>();

const tree = ref<any[]>([]);
const treeRef = ref<any>();
const treeLoading = ref(false);
const currentDirectory = ref("");
const currentNode = ref<any>(null);
const files = ref<CloudFile[]>([]);
const cursor = ref("");
const baseUrl = ref("");
const fileLoading = ref(false);
const loadError = ref(false);
const checkedKeys = ref<string[]>([]);
const loadedFiles = new Map<string, CloudFile>();
const imagePreviewUrl = ref("");
const previewVideo = ref<CloudFile>();
const videoPreviewShow = ref(false);
/** 上传弹窗显示状态 */
const uploadDialogShow = ref(false);
/** 上传文件选择器实例 */
const uploadSelectorRef = ref<InstanceType<typeof UploadFileSelector>>();
/** 待上传文件列表 */
const uploadFiles = ref<UploadFileItem[]>([]);
/** 上传访问权限 */
const uploadAcl = ref<"private" | "public-read">("public-read");
/** 图片上传后转 WebP */
const uploadToWebp = ref(true);
/** 是否正在上传 */
const uploadRunning = ref(false);
/** 进行中的上传取消控制器 */
const uploadControllers = new Set<AbortController>();
/** 新建文件夹弹窗显示状态 */
const folderDialogShow = ref(false);
/** 新建文件夹名称 */
const folderName = ref("");
/** 新建文件夹提交状态 */
const folderCreating = ref(false);
/** 右键菜单显示状态 */
const contextMenuShow = ref(false);
/** 右键菜单位置 */
const contextMenuX = ref(0);
const contextMenuY = ref(0);
/** 右键菜单对应的目录节点 */
const contextMenuNode = ref<any>(null);
let requestId = 0;
let treeRequestId = 0;
let openEpoch = 0;
let selectionVersion = 0;
let confirmRequestId = 0;
let uploadSession = 0;
const confirming = ref(false);

const excludedKeySet = computed(() => new Set(props.excludedKeys));
const max = computed(() => props.multiple ? props.max : 1);
const mediaLabel = computed(() => props.mediaType === "image" ? "图片" : props.mediaType === "video" ? "视频" : "图片和视频");
const imageUploadAccept = "image/jpeg,image/png,image/jpg,image/webp,image/gif,image/svg+xml,image/x-icon,image/vnd.microsoft.icon,.ico";
const imageUploadExts = ["jpg", "png", "webp", "gif", "svg", "ico"];
/** 上传弹窗支持的 MIME 类型 */
const uploadAccept = computed(() => props.mediaType === "image" ? imageUploadAccept : props.mediaType === "video" ? "video/mp4,video/webm" : `${imageUploadAccept},video/mp4,video/webm`);
/** 上传弹窗展示的支持格式 */
const uploadExts = computed(() => props.mediaType === "image" ? imageUploadExts : props.mediaType === "video" ? ["mp4", "webm"] : [...imageUploadExts, "mp4", "webm"]);
/** 判断文件是否为 ICO 图标 */
const isIcoFile = (file: File) => ["image/x-icon", "image/vnd.microsoft.icon"].includes(file.type) || /\.ico$/i.test(file.name);
/** 单次上传最大文件数 */
const uploadMaxCount = computed(() => (props.mediaType === "video" ? 3 : 9));
/** 当前目录显示名 */
const currentNodeLabel = computed(() => String(currentNode.value?.label || currentDirectory.value || "-"));
/** 新建目录的父级目录（来自右键选中的节点） */
const folderParent = computed(() => (contextMenuNode.value && Number(contextMenuNode.value.id) > 0 ? contextMenuNode.value : null));
/** 新建目录位置文案 */
const folderTargetLabel = computed(() => (folderParent.value ? `「${folderParent.value.label}」内` : "根目录"));

watch(() => [props.modelValue, props.mediaType] as const, ([visible]) => {
  openEpoch++;
  requestId++;
  treeRequestId++;
  confirmRequestId++;
  selectionVersion++;
  confirming.value = false;
  fileLoading.value = false;
  treeLoading.value = false;
  videoPreviewShow.value = false;
  previewVideo.value = undefined;
  imagePreviewUrl.value = "";
  uploadDialogShow.value = false;
  uploadControllers.forEach(controller => controller.abort());
  uploadControllers.clear();
  uploadRunning.value = false;
  folderDialogShow.value = false;
  contextMenuShow.value = false;
  if (!visible) return;
  checkedKeys.value = [...new Set(props.selectedKeys)].filter((key) => !excludedKeySet.value.has(key)).slice(0, max.value);
  if (tree.value.length) {
    loadFiles(true);
  } else {
    loadTree();
  }
}, { immediate: true, flush: "sync" });

onBeforeUnmount(() => {
  openEpoch++;
  requestId++;
  treeRequestId++;
  confirmRequestId++;
  uploadControllers.forEach(controller => controller.abort());
  uploadControllers.clear();
});

/** 加载云空间目录，可指定优先选中的节点 */
async function loadTree(preferredId?: number | string) {
  if (!props.modelValue) return;
  const epoch = openEpoch;
  const currentTreeRequest = ++treeRequestId;
  const current = () => props.modelValue && epoch === openEpoch && currentTreeRequest === treeRequestId;
  treeLoading.value = true;
  try {
    const { data } = await getUserCloudFolderTree();
    if (!current()) return;
    const folders = Array.isArray(data?.result) ? [...data.result] : [];
    if (folders.length) {
      folders.push(
        { id: -1, key: "auraAI", label: "意境AI", dir_path: "auraAI", parent_id: 0, sort: 0 },
        { id: -2, key: "suite", label: "电商专区", dir_path: "auraAI/suite", parent_id: -1, sort: 0 },
      );
    }
    tree.value = listToTreeOptimized(folders) as any[];
    if (!tree.value.length) {
      currentNode.value = null;
      currentDirectory.value = "";
      files.value = [];
      cursor.value = "";
      return;
    }
    const target = (preferredId != null && findTreeNode(tree.value, preferredId)) || tree.value[0];
    currentNode.value = target;
    currentDirectory.value = String(target.dir_path || target.key || "");
    await nextTick();
    if (!current()) return;
    treeRef.value?.setCurrentKey(target.id);
    loadFiles(true);
  } catch {
    if (current()) tree.value = [];
  } finally {
    if (current()) treeLoading.value = false;
  }
}

/** 在目录树中查找指定节点 */
function findTreeNode(list: any[], id: number | string): any | null {
  for (const node of list) {
    if (node.id === id) return node;
    const child = node.children ? findTreeNode(node.children, id) : null;
    if (child) return child;
  }
  return null;
}

/** 切换云空间目录 */
function handleDirectoryChange(node: any) {
  const directory = String(node?.dir_path || node?.key || "").trim();
  if (!directory || directory === currentDirectory.value) return;
  treeRequestId++;
  treeLoading.value = false;
  currentNode.value = node;
  currentDirectory.value = directory;
  loadFiles(true);
}

/** 识别素材类型 */
function fileMediaType(file?: CloudFile): CloudMediaType | undefined {
  const mime = String(file?.mime_type || "").toLowerCase();
  if (mime.startsWith("image/")) return "image";
  if (mime.startsWith("video/")) return "video";
  return undefined;
}

/** 加载云空间素材 */
async function loadFiles(refresh = false) {
  if (!props.modelValue || !currentDirectory.value || (!refresh && (fileLoading.value || !cursor.value))) return;
  const currentRequestId = ++requestId;
  const epoch = openEpoch;
  const directory = currentDirectory.value;
  const mediaType = props.mediaType;
  const nextCursor = refresh ? undefined : cursor.value || undefined;
  const current = () => props.modelValue && epoch === openEpoch && currentRequestId === requestId && directory === currentDirectory.value && mediaType === props.mediaType;
  if (refresh) {
    files.value = [];
    cursor.value = "";
    loadError.value = false;
    const selected = new Set(checkedKeys.value);
    loadedFiles.forEach((_, key) => { if (!selected.has(key)) loadedFiles.delete(key); });
  }
  fileLoading.value = true;
  try {
    const { data } = await getUserCloudFileList({ directory, cursor: nextCursor, limit: 40 });
    if (!current()) return;
    const rows: CloudFile[] = Array.isArray(data?.result?.rows) ? data.result.rows : [];
    baseUrl.value = data?.result?.base_url || baseUrl.value;
    cursor.value = data?.result?.cursor || "";
    const currentFiles = rows.filter(row => {
      const type = fileMediaType(row);
      return !!type && (mediaType === "mixed" || type === mediaType);
    }).map(row => ({
      ...row,
      resolved_preview_url: row.presigned_url || `${baseUrl.value}${row.storage_key}`,
      resolved_cover_url: row.cover_preview_url || row.cover_presigned_url || (row.cover_url ? `${baseUrl.value}${row.cover_url}` : ""),
    }));
    currentFiles.forEach(file => loadedFiles.set(file.storage_key, file));
    files.value = refresh ? currentFiles : [...files.value, ...currentFiles];
  } catch {
    if (current()) {
      files.value = [];
      cursor.value = "";
      loadError.value = true;
    }
  } finally {
    if (current()) fileLoading.value = false;
  }
}

/** 继续加载云空间素材 */
function handleEndReached(direction: string) {
  if (direction === "bottom") loadFiles();
}

/** 打开上传弹窗 */
function openUploadDialog() {
  if (!currentDirectory.value) {
    showToastFail("暂无云空间目录，请先创建文件夹");
    return;
  }
  uploadDialogShow.value = true;
}

/** 关闭上传弹窗时中断上传并清理文件 */
watch(uploadDialogShow, (visible) => {
  uploadSession++;
  uploadRunning.value = false;
  if (visible) {
    uploadAcl.value = props.defaultUploadAcl;
    uploadToWebp.value = true;
    return;
  }
  uploadControllers.forEach((controller) => controller.abort());
  uploadControllers.clear();
  uploadSelectorRef.value?.clear();
}, { flush: "sync" });

/** 压缩图片并转为 WebP */
function compressImage(file: File | Blob, quality: number): Promise<Blob> {
  return new Promise((resolve, reject) => {
    new ImageCompressor(file, {
      quality,
      mimeType: "image/webp",
      checkOrientation: false,
      success: (result) => resolve(result),
      error: (err) => reject(err),
    });
  });
}

/** PUT 上传对象到对象存储 */
function putObject(
  url: string,
  body: File | Blob,
  contentType: string,
  acl: string,
  signal: AbortSignal,
  onProgress: (progress: number) => void,
) {
  return new Promise<void>((resolve, reject) => {
    const xhr = new XMLHttpRequest();
    xhr.open("PUT", url);
    xhr.setRequestHeader("Content-Type", contentType);
    xhr.setRequestHeader("x-amz-acl", acl);
    xhr.upload.onprogress = (e) => {
      if (e.lengthComputable) onProgress(Math.round((e.loaded / e.total) * 100));
    };
    xhr.onload = () => (xhr.status >= 200 && xhr.status < 300 ? resolve() : reject(new Error(`上传失败：${xhr.status}`)));
    xhr.onerror = () => reject(new Error("网络错误"));
    xhr.onabort = () => reject(new Error("上传已取消"));
    signal.addEventListener("abort", () => xhr.abort(), { once: true });
    xhr.send(body);
  });
}

/** 上传单个文件到云空间 */
async function uploadOneFile(item: UploadFileItem) {
  const directory = currentDirectory.value;
  const acl = uploadAcl.value;
  item.status = "uploading";
  item.progress = 0;
  item.errorMsg = undefined;
  const controller = new AbortController();
  uploadControllers.add(controller);
  try {
    let uploadBody: File | Blob = item.file;
    let fileName = item.file.name;
    const isIco = isIcoFile(item.file);
    let contentType = isIco ? "image/x-icon" : item.file.type;
    if (props.mediaType !== "video" && uploadToWebp.value
      && item.file.type.startsWith("image/") && !isIco && !["image/gif", "image/svg+xml"].includes(item.file.type)) {
      uploadBody = await compressImage(item.file, 0.6);
      const lastDot = fileName.lastIndexOf(".");
      fileName = (lastDot !== -1 ? fileName.slice(0, lastDot) : fileName) + ".webp";
      contentType = "image/webp";
    }
    if (controller.signal.aborted) throw new Error("上传已取消");

    const { data } = await getUserCloudFileCredential({
      file_name: fileName,
      directory,
      content_type: contentType,
      acl,
      name_mode: 2,
    });
    const credential = data.result;
    if (controller.signal.aborted) throw new Error("上传已取消");
    await putObject(credential.url, uploadBody, contentType, acl, controller.signal, (progress) => {
      item.progress = progress;
    });
    if (controller.signal.aborted) throw new Error("上传已取消");
    await saveUserCloudFileRecord({ key: credential.key, acl });
    item.status = "success";
    item.progress = 100;
  } catch (error: any) {
    if (!controller.signal.aborted) {
      item.status = "error";
      item.errorMsg = error?.err_msg || error?.msg || error?.message || "上传失败";
    }
  } finally {
    uploadControllers.delete(controller);
  }
}

/** 开始上传已选文件 */
async function startUpload() {
  if (uploadRunning.value) return;
  const pending = uploadFiles.value.filter((item) => item.status !== "success");
  if (!pending.length) {
    showToastFail("请选择文件");
    return;
  }
  if (!currentDirectory.value) {
    showToastFail("暂无云空间目录，请先创建文件夹");
    return;
  }
  const epoch = openEpoch;
  const session = uploadSession;
  uploadRunning.value = true;
  await Promise.allSettled(pending.map((item) => uploadOneFile(item)));
  if (!props.modelValue || epoch !== openEpoch || session !== uploadSession || !uploadDialogShow.value) return;
  uploadRunning.value = false;
  if (uploadFiles.value.some((item) => item.status === "uploading")) return;
  if (uploadFiles.value.some((item) => item.status === "error")) {
    showToastFail("部分文件上传失败");
    return;
  }
  showToastOk("上传成功");
  uploadDialogShow.value = false;
  loadFiles(true);
}

/** 刷新云空间目录（保持当前选中位置） */
function refreshTree() {
  if (treeLoading.value) return;
  loadTree(currentNode.value?.id);
}

/** 目录树节点右键菜单（虚拟目录下新增到根目录） */
function handleTreeNodeContextmenu(event: MouseEvent, data: any) {
  if (!data) return;
  event.preventDefault();
  contextMenuNode.value = data;
  contextMenuX.value = Math.min(event.clientX, window.innerWidth - 140);
  contextMenuY.value = Math.min(event.clientY, window.innerHeight - 60);
  contextMenuShow.value = true;
}

/** 关闭右键菜单 */
function closeContextMenu() {
  contextMenuShow.value = false;
}

/** 右键菜单：新增目录 */
function onContextMenuAddFolder() {
  closeContextMenu();
  folderName.value = "";
  folderDialogShow.value = true;
}

/** 新建目录弹窗关闭后清理 */
function onFolderDialogClosed() {
  folderName.value = "";
  contextMenuNode.value = null;
}

/** 根据文件夹名称生成合法 key（中文转拼音） */
function folderKeyFromName(name: string) {
  const cjk = "[\\u4e00-\\u9fff]";
  const chunks = name.trim().match(new RegExp(`${cjk}+|[a-zA-Z0-9]+`, "g")) || [];
  return chunks
    .flatMap((chunk) => {
      if (!new RegExp(`^${cjk}+$`).test(chunk)) return [chunk.toLowerCase()];
      const value: unknown = pinyin(chunk, { toneType: "none", type: "array" });
      return Array.isArray(value) ? value : String(value).split(/\s+/);
    })
    .filter(Boolean)
    .join("-")
    .replace(/[^a-z0-9_-]+/g, "-")
    .replace(/-+/g, "-")
    .replace(/^[-_]+|[-_]+$/g, "");
}

/** 提交新建文件夹 */
async function createFolderSubmit() {
  if (folderCreating.value) return;
  const name = folderName.value.trim();
  if (!name) {
    showToastFail("请输入文件夹名称");
    return;
  }
  const key = folderKeyFromName(name);
  if (!key) {
    showToastFail("文件夹名称需包含中文、英文或数字");
    return;
  }
  folderCreating.value = true;
  showLoading("创建中...");
  try {
    const { data } = await createUserCloudFolder({
      label: name,
      key,
      ...(folderParent.value ? { parent_id: Number(folderParent.value.id) } : {}),
    });
    folderDialogShow.value = false;
    showToastOk("创建成功");
    await loadTree(data?.result?.id);
  } catch (error: any) {
    showToastFail(error?.err_msg || error?.msg || "创建失败");
  } finally {
    folderCreating.value = false;
    hideLoading();
  }
}

/** 切换素材选择 */
function toggleFile(file: CloudFile) {
  if (!props.modelValue || confirming.value) return;
  const key = String(file.storage_key || "").trim();
  if (!key || excludedKeySet.value.has(key)) return;
  const index = checkedKeys.value.indexOf(key);
  if (index >= 0) {
    selectionVersion++;
    checkedKeys.value.splice(index, 1);
    return;
  }
  if (!props.multiple) {
    selectionVersion++;
    checkedKeys.value = [key];
    return;
  }
  if (checkedKeys.value.length >= max.value) {
    ElMessage.warning(`最多选择 ${max.value} 项${mediaLabel.value}`);
    return;
  }
  selectionVersion++;
  checkedKeys.value.push(key);
}

/** 确认素材选择 */
async function confirmSelection() {
  if (!props.modelValue || confirming.value || !checkedKeys.value.length) return;
  const epoch = openEpoch;
  const version = selectionVersion;
  const mediaType = props.mediaType;
  const keys = [...checkedKeys.value];
  const selected = keys.map(key => ({ key, file: loadedFiles.get(key) }));
  if (mediaType === "mixed" && selected.some(({ file }) => !file || !fileMediaType(file) || !previewUrl(file))) {
    ElMessage.warning("部分素材信息已失效，请取消该项后重新选择");
    return;
  }
  const records: SelectedMedia[] = selected.map(({ key, file }) => ({
    key,
    url: file ? previewUrl(file) : "",
    mediaType: fileMediaType(file) || (mediaType === "mixed" ? undefined : mediaType),
    coverUrl: file ? videoCoverUrl(file) : "",
  }));
  const currentConfirm = ++confirmRequestId;
  const current = () => props.modelValue && epoch === openEpoch && version === selectionVersion && mediaType === props.mediaType && currentConfirm === confirmRequestId && keys.length === checkedKeys.value.length && keys.every((key, index) => key === checkedKeys.value[index]) && selected.every(({ key, file }) => file === loadedFiles.get(key));
  confirming.value = true;
  try {
    const privateCount = selected.filter(({ file }) => isPrivate(file)).length;
    if (privateCount) {
      await ElMessageBox.confirm(
        props.privateSelectionMessage || `已选择 ${privateCount} 个私有素材，发布后可能无法被网站访客访问。是否仍要选择？`,
        "私有素材提示",
        { type: "warning", confirmButtonText: "仍然选择", cancelButtonText: "取消" },
      );
    }
    if (!current()) return;
    emit("confirm", records);
    if (props.modelValue && epoch === openEpoch && currentConfirm === confirmRequestId) emit("update:modelValue", false);
  } catch {
    return;
  } finally {
    if (epoch === openEpoch && currentConfirm === confirmRequestId) confirming.value = false;
  }
}

/** 获取多选素材顺序 */
function selectionOrder(file: CloudFile) {
  return checkedKeys.value.indexOf(file.storage_key) + 1;
}

/** 判断素材是否私有 */
function isPrivate(file?: CloudFile) {
  return file?.acl !== "public-read" && file?.acl !== "public";
}

/** 获取临时预览地址 */
function previewUrl(file: CloudFile) {
  return file.resolved_preview_url || file.presigned_url || `${baseUrl.value}${file.storage_key}`;
}

/** 获取视频封面预览地址 */
function videoCoverUrl(file: CloudFile) {
  return file.resolved_cover_url ?? (file.cover_preview_url || file.cover_presigned_url || (file.cover_url ? `${baseUrl.value}${file.cover_url}` : ""));
}

/** 打开图片预览 */
function openImagePreview(file: CloudFile) {
  imagePreviewUrl.value = previewUrl(file);
}

/** 打开视频预览 */
function openVideoPreview(file: CloudFile) {
  previewVideo.value = file;
  videoPreviewShow.value = true;
}

/** 格式化文件大小 */
function formatSize(value?: number) {
  const bytes = Number(value);
  if (!Number.isFinite(bytes) || bytes < 0) return "";
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 ** 2) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / 1024 ** 2).toFixed(1)} MB`;
}
</script>

<style lang="scss" scoped>
.cloud-media-picker {
  display: grid;
  min-height: 500px;
  grid-template-columns: 230px minmax(0, 1fr);
  gap: 12px;
}

.picker-aside {
  display: flex;
  min-height: 0;
  flex-direction: column;
  overflow: hidden;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 8px;
  background: var(--el-bg-color);

  .aside-title {
    flex-shrink: 0;
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 10px 12px;
    border-bottom: 1px solid var(--el-border-color-lighter);
    background: var(--el-fill-color-extra-light);
    color: var(--el-text-color-primary);
    font-size: 13px;
    font-weight: 600;

    .aside-refresh-button {
      display: flex;
      width: 22px;
      height: 22px;
      align-items: center;
      justify-content: center;
      padding: 0;
      border: none;
      border-radius: 6px;
      background: transparent;
      color: var(--el-color-primary);
      font-size: 14px;
      cursor: pointer;
      transition: background-color 0.2s, transform 0.4s;

      &:hover {
        background: var(--el-color-primary-light-9);
        transform: rotate(180deg);
      }

      &:focus-visible {
        outline: 2px solid var(--el-color-primary);
        outline-offset: -2px;
      }
    }
  }

  .tree-wrap {
    flex: 1;
    min-height: 0;
    overflow: auto;

    :deep(.el-tree) {
      --el-tree-node-hover-bg-color: var(--el-color-primary-light-9);
      padding: 6px;
      background: transparent;

      .el-tree-node.is-current > .el-tree-node__content {
        background: var(--el-color-primary-light-9);
        color: var(--el-color-primary);
      }
    }
  }
}

.picker-main {
  min-width: 0;
  display: flex;
  height: 540px;
  flex-direction: column;
  overflow: hidden;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 8px;
  background: var(--el-bg-color);

  .picker-toolbar {
    flex-shrink: 0;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    padding: 8px 12px;
    border-bottom: 1px solid var(--el-border-color-lighter);
    background: var(--el-fill-color-extra-light);

    .current-folder {
      display: flex;
      min-width: 0;
      align-items: center;
      gap: 6px;
      color: var(--el-text-color-primary);
      font-size: 13px;

      .el-icon {
        flex-shrink: 0;
        color: var(--el-color-primary);
      }

      span {
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
      }
    }
  }
}
.file-scroll { flex: 1; min-height: 0; padding: 14px; }
.file-grid {
  display: grid;
  min-height: 100%;
  align-content: start;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px;

  > .el-empty {
    grid-column: 1 / -1;
    align-self: center;
    justify-self: center;
    margin: auto;
  }
}

.media-item {
  &.excluded { cursor: default; }
  position: relative;
  min-width: 0;
  padding: 0;
  border: 2px solid transparent;
  border-radius: 10px;
  background: var(--el-bg-color);
  overflow: hidden;
  color: inherit;
  text-align: left;
  cursor: pointer;

  transition: box-shadow 280ms ease;

  &:hover, &:focus-within {
    box-shadow: 0 6px 16px rgb(15 23 42 / 10%);

    :deep(.el-image__inner) { transform: scale(1.02); }

    .media-actions { height: 22px; opacity: 1; }
  }

  &.checked { border-color: var(--el-color-primary); }

  :deep(.el-image), .video-placeholder {
    display: flex;
    width: 100%;
    height: 152px;
    align-items: center;
    justify-content: center;
    background: var(--el-fill-color-lighter);
  }

  :deep(.el-image__inner) { transition: transform 360ms cubic-bezier(0.22, 1, 0.36, 1); }

}

.file-meta {
  position: absolute;
  z-index: 2;
  top: 7px;
  left: 7px;
  display: flex;
  align-items: center;
  gap: 5px;
}

.private-badge {
  display: inline-flex;
  width: 20px;
  height: 20px;
  align-items: center;
  justify-content: center;
  border-radius: 4px;
  background: rgb(15 23 42 / 70%);
  color: #fff;
  font-size: 12px;
}

.video-placeholder { flex-direction: column; gap: 5px; color: var(--el-text-color-secondary); }
.checked-mark {
  position: absolute;
  top: 7px;
  right: 7px;
  z-index: 3;
  display: flex;
  width: 20px;
  height: 20px;
  align-items: center;
  justify-content: center;
  border-radius: 50%;
  background: rgb(15 23 42 / 55%);
  color: #fff;
  font-size: 11px;
  line-height: 20px;
  transform: scale(0);
  transition: background-color 280ms ease, transform 280ms cubic-bezier(0.22, 1, 0.36, 1);

  &.checked {
    background: var(--el-color-primary);
    transform: scale(1);
  }
}
.file-size { padding: 2px 5px; border-radius: 4px; background: rgb(15 23 42 / 70%); color: #fff; font-size: 10px; }
.media-actions {
  position: absolute;
  right: 0;
  bottom: 0;
  left: 0;
  z-index: 4;
  display: flex;
  height: 0;
  align-items: center;
  justify-content: center;
  gap: 14px;
  overflow: hidden;
  background: linear-gradient(to bottom, rgb(15 23 42 / 8%), rgb(15 23 42 / 88%));
  opacity: 0;
  transition: height 240ms ease, opacity 240ms ease;
}
.media-action-button {
  display: flex;
  width: 14px;
  height: 22px;
  align-items: center;
  justify-content: center;
  padding: 0;
  border: 0;
  background: transparent;
  color: #fff;
  font-size: 15px;
  cursor: pointer;

  .el-icon { font-size: 14px; }

  &:hover { opacity: .8; }
}
.media-info-content {
  display: grid;
  gap: 8px;

  div { display: grid; grid-template-columns: 44px minmax(0, 1fr); gap: 8px; }
  span { color: var(--el-text-color-secondary); font-size: 12px; }
  strong { color: var(--el-text-color-primary); font-size: 12px; font-weight: 400; line-height: 1.5; word-break: break-all; white-space: normal; }
}
.picker-footer { display: flex; align-items: center; justify-content: space-between; color: var(--el-text-color-secondary); font-size: 12px; }
.preview-video { display: block; width: 100%; max-height: 70vh; background: #000; }
.upload-options {
  margin-top: 12px;

  .upload-acl-warning {
    margin-top: 4px;
  }
}
.folder-target { color: var(--el-text-color-secondary); font-size: 13px; }
.picker-context-overlay {
  position: fixed;
  inset: 0;
  z-index: 3000;
}
.picker-context-menu {
  position: fixed;
  z-index: 3001;
  min-width: 124px;
  padding: 4px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 8px;
  background: var(--el-bg-color);
  box-shadow: var(--el-box-shadow-light);

  .picker-context-menu-item {
    display: flex;
    width: 100%;
    align-items: center;
    gap: 6px;
    padding: 7px 10px;
    border: none;
    border-radius: 6px;
    background: transparent;
    color: var(--el-text-color-primary);
    font-size: 13px;
    cursor: pointer;
    transition: background-color 0.2s, color 0.2s;

    &:hover {
      background: var(--el-color-primary-light-9);
      color: var(--el-color-primary);
    }

    &:focus-visible {
      outline: 2px solid var(--el-color-primary);
      outline-offset: -2px;
    }
  }
}

@media (max-width: 760px) {
  .cloud-media-picker { grid-template-columns: 1fr; }
  .picker-aside { max-height: 160px; border-right: 0; border-bottom: 1px solid var(--el-border-color-lighter); }
  .picker-aside .tree-wrap { height: 110px; }
  .file-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
</style>
