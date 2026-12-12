import { ElMessageBox } from "element-plus";
import ImageCompressor from "image-compressor.js";
import {
  deleteUserCloudFile,
  getUserCloudFileCredential,
  getUserCloudFileList,
  saveUserCloudFileRecord,
} from "@/api/biz/userCloudFile";
import type { UploadTask, UploadTaskParams } from "./uploadTask";

interface GalleryFileData {
  id: string;
  tenant_id: string;
  user_id: number;
  file_name: string;
  file_path: string;
  directory: string;
  file_size: number;
  mime_type: string;
  file_ext: string;
  storage_key: string;
  bucket: string;
  acl: string;
  etag: string;
  upload_by: number;
  cover_url: string;
  presigned_url?: string;
  create_time: string;
  update_time: string;
}

export interface GalleryFileItem {
  data: GalleryFileData;
  suffix?: string;
  sizeText?: string;
  previewUrl?: string;
  iconName?: string;
  checked?: boolean;
  isCopyable?: boolean;
}

export const allowFileTypes = [
  "image/jpeg",
  "image/png",
  "image/jpg",
  "image/webp",
  "image/gif",
  "image/svg+xml",
  "image/x-icon",
  "image/vnd.microsoft.icon",
  ".ico",
  "video/mp4",
  "video/webm",
];

export const maxFileCount = 20;

const copyTypes = ["jpg", "jpeg", "png", "webp"];

const isIcoFile = (file: File) =>
  ["image/x-icon", "image/vnd.microsoft.icon"].includes(file.type) ||
  /\.ico$/i.test(file.name);

const fileIconMap: Record<string, string> = {
  "application/pdf": "PDF",
  "application/msword": "WORD",
  "application/vnd.openxmlformats-officedocument.wordprocessingml.document":
    "WORD",
  "application/vnd.ms-excel": "EXCEL",
  "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet": "EXCEL",
  "application/vnd.ms-powerpoint": "PPT",
  "application/vnd.openxmlformats-officedocument.presentationml.presentation":
    "PPT",
  "audio/mpeg": "MP3",
  "audio/wav": "MP3",
};

export function useGalleryFileManage({ loading }: { loading: Ref }) {
  const curLoading = ref(false);
  const loadErrorInfo = ref("");
  const cursor = ref("");
  const lastPrefix = ref("");
  const isContentEmpty = ref(false);
  const contents = ref<GalleryFileItem[]>([]);
  const isContentChecked = ref(false);
  const isCcopyFullPath = ref(false);
  const fileBaseUrl = ref("");
  const showUploadDialog = ref(false);
  const uploadDir = ref("");
  const uploadForm = reactive({
    file_name: "",
    acl: "public-read" as "private" | "public-read",
    name_mode: 2,
    cover_enabled: false,
    cover_quality: 0.4,
    cover_to_webp: true,
    image_to_webp: true,
  });
  let queryRequestId = 0;

  const throwIfUploadAborted = (signal: AbortSignal) => {
    if (signal.aborted) throw new Error("上传已取消");
  };

  const formatFileSize = (size: number): string => {
    if (size < 1024) return size + " B";
    if (size < 1024 * 1024) return (size / 1024).toFixed(2) + " KB";
    if (size < 1024 * 1024 * 1024)
      return (size / 1024 / 1024).toFixed(2) + " MB";
    if (size < 1024 * 1024 * 1024 * 1024)
      return (size / 1024 / 1024 / 1024).toFixed(2) + " GB";
    return (size / 1024 / 1024 / 1024 / 1024).toFixed(2) + " TB";
  };

  const mapToFileItem = (data: GalleryFileData): GalleryFileItem => {
    const suffix = data.file_ext || "";
    const previewUrl =
      data.presigned_url || fileBaseUrl.value + data.storage_key;
    return {
      data,
      suffix,
      sizeText: formatFileSize(data.file_size),
      previewUrl,
      iconName: fileIconMap[data.mime_type],
      checked: false,
      isCopyable: copyTypes.includes(suffix),
    };
  };

  const handlerUpFile = (dir: string) => {
    uploadDir.value = dir;
    uploadForm.file_name = "";
    uploadForm.acl = "public-read";
    uploadForm.name_mode = 2;
    uploadForm.cover_enabled = false;
    uploadForm.cover_quality = 0.4;
    uploadForm.cover_to_webp = true;
    uploadForm.image_to_webp = true;
    showUploadDialog.value = true;
  };

  const compressImage = (
    file: File | Blob,
    quality: number,
    toWebp = false,
  ): Promise<Blob> => {
    return new Promise((resolve, reject) => {
      new ImageCompressor(file, {
        quality,
        mimeType: toWebp ? "image/webp" : "image/jpeg",
        checkOrientation: false,
        success(result: Blob) {
          resolve(result);
        },
        error(err: Error) {
          reject(err);
        },
      });
    });
  };

  const uploadToStorage = async (task: UploadTask, signal: AbortSignal) => {
    const { file, params } = task;
    let uploadBody: File | Blob = file;
    if (
      file.type.startsWith("image/") &&
      !isIcoFile(file) &&
      params.image_to_webp
    ) {
      uploadBody = await compressImage(file, 0.6, true);
      throwIfUploadAborted(signal);
      params.content_type = "image/webp";
      const lastDot = params.file_name.lastIndexOf(".");
      if (lastDot !== -1) {
        params.file_name = params.file_name.substring(0, lastDot) + ".webp";
      }
    }

    let credential: any;
    try {
      const { data: credentialResp } = await getUserCloudFileCredential({
        file_name: params.file_name,
        directory: params.directory,
        content_type: params.content_type,
        acl: params.acl,
        name_mode: params.name_mode,
      });
      credential = credentialResp.result;
    } catch (error: any) {
      throw new Error(error.msg || "获取上传凭证失败");
    }
    throwIfUploadAborted(signal);
    if (credential.object_name) {
      params.file_name = credential.object_name;
    }

    return new Promise<{ credential: any }>((resolve, reject) => {
      if (signal.aborted) {
        reject(new Error("上传已取消"));
        return;
      }
      const xhr = new XMLHttpRequest();
      xhr.open("PUT", credential.url);
      xhr.setRequestHeader("Content-Type", params.content_type);
      xhr.setRequestHeader("x-amz-acl", params.acl);

      let lastLoaded = 0;
      let lastTime = Date.now();
      xhr.upload.onprogress = (e) => {
        if (!e.lengthComputable) return;
        task.progress = Math.round((e.loaded / e.total) * 100);
        const now = Date.now();
        const elapsed = (now - lastTime) / 1000;
        if (elapsed <= 0.3) return;
        const bytesPerSec = (e.loaded - lastLoaded) / elapsed;
        if (bytesPerSec < 1024) {
          task.speed = bytesPerSec.toFixed(0) + " B/s";
        } else if (bytesPerSec < 1024 * 1024) {
          task.speed = (bytesPerSec / 1024).toFixed(1) + " KB/s";
        } else {
          task.speed = (bytesPerSec / 1024 / 1024).toFixed(1) + " MB/s";
        }
        lastLoaded = e.loaded;
        lastTime = now;
      };

      xhr.onload = () => {
        cleanup();
        if (xhr.status >= 200 && xhr.status < 300) {
          resolve({ credential });
          return;
        }
        reject(new Error(`上传失败: ${xhr.status} ${xhr.statusText}`));
      };
      xhr.onerror = () => {
        cleanup();
        reject(new Error("上传失败：网络错误"));
      };
      xhr.onabort = () => {
        cleanup();
        reject(new Error("上传已取消"));
      };

      function cleanup() {
        signal.removeEventListener("abort", onAbort);
      }
      function onAbort() {
        xhr.abort();
        cleanup();
      }
      signal.addEventListener("abort", onAbort, { once: true });
      xhr.send(uploadBody);
    });
  };

  const extractVideoFrame = (
    videoFile: File,
    signal: AbortSignal,
  ): Promise<Blob> => {
    return new Promise((resolve, reject) => {
      throwIfUploadAborted(signal);
      const video = document.createElement("video");
      const objectUrl = URL.createObjectURL(videoFile);
      function cleanup() {
        video.pause();
        video.removeAttribute("src");
        video.load();
        URL.revokeObjectURL(objectUrl);
        signal.removeEventListener("abort", onAbort);
      }
      function onAbort() {
        cleanup();
        reject(new Error("上传已取消"));
      }
      video.preload = "auto";
      video.muted = true;
      video.playsInline = true;
      signal.addEventListener("abort", onAbort, { once: true });
      video.onloadeddata = () => {
        video.currentTime = 0.1;
      };
      video.onseeked = () => {
        if (signal.aborted) return;
        const canvas = document.createElement("canvas");
        canvas.width = video.videoWidth;
        canvas.height = video.videoHeight;
        const ctx = canvas.getContext("2d")!;
        ctx.drawImage(video, 0, 0);
        canvas.toBlob(
          (blob) => {
            cleanup();
            blob ? resolve(blob) : reject(new Error("视频首帧提取失败"));
          },
          "image/jpeg",
          0.8,
        );
      };
      video.onerror = () => {
        cleanup();
        reject(new Error("视频加载失败"));
      };
      video.src = objectUrl;
    });
  };

  const uploadCover = async (
    blob: Blob,
    params: UploadTaskParams,
    signal: AbortSignal,
    toWebp = false,
  ): Promise<string> => {
    const mimeType = toWebp ? "image/webp" : "image/jpeg";
    const ext = toWebp ? "webp" : "jpg";
    let credential: any;
    try {
      const { data: credentialResp } = await getUserCloudFileCredential({
        file_name: `cover_${Date.now()}.${ext}`,
        directory: params.directory,
        content_type: mimeType,
        acl: params.acl,
        name_mode: 2,
      });
      credential = credentialResp.result;
    } catch (error: any) {
      throw new Error(error.msg || "获取封面上传凭证失败");
    }
    throwIfUploadAborted(signal);

    const response = await fetch(credential.url, {
      method: "PUT",
      body: blob,
      signal,
      headers: {
        "Content-Type": mimeType,
        "x-amz-acl": params.acl,
      },
    });
    if (!response.ok) throw new Error("封面上传失败");
    return credential.key;
  };

  const saveFileRecord = async (
    credential: any,
    task: UploadTask,
    signal: AbortSignal,
  ) => {
    const { params, file } = task;
    let coverUrl: string | undefined;
    throwIfUploadAborted(signal);
    if (file.type.startsWith("video/") && params.cover_enabled) {
      const toWebp = !!params.cover_to_webp;
      const quality = params.cover_quality ?? 0.2;
      let coverBlob: Blob;
      if (params.cover_file) {
        coverBlob = await compressImage(params.cover_file, quality, toWebp);
      } else {
        const frameBlob = await extractVideoFrame(file, signal);
        throwIfUploadAborted(signal);
        coverBlob = await compressImage(frameBlob, quality, toWebp);
      }
      throwIfUploadAborted(signal);
      coverUrl = await uploadCover(coverBlob, params, signal, toWebp);
    }
    throwIfUploadAborted(signal);

    try {
      await saveUserCloudFileRecord({
        key: credential.key,
        acl: params.acl,
        cover_url: coverUrl,
      });
    } catch (error: any) {
      console.log(error);
      throw new Error(error.err_msg || "保存文件记录失败");
    }
  };

  const loadMore = async () => {
    if (curLoading.value || contents.value.length === 0) return;
    if (!cursor.value) return;
    await queryFileList(lastPrefix.value, cursor.value);
  };

  const queryFileList = async (
    directory: string,
    nextCursor = "",
    refresh = false,
  ) => {
    const requestId = ++queryRequestId;
    if (refresh) {
      contents.value = [];
      cursor.value = "";
      isContentEmpty.value = false;
      loadErrorInfo.value = "";
    }

    lastPrefix.value = directory;
    curLoading.value = true;
    loading.value = true;
    try {
      const { data: response } = await getUserCloudFileList({
        directory,
        cursor: nextCursor || undefined,
        limit: 20,
      });
      if (requestId !== queryRequestId || directory !== lastPrefix.value)
        return;
      const rows = response.result.rows || [];
      fileBaseUrl.value = response.result.base_url || "";
      cursor.value = response.result.cursor || "";
      if (refresh) {
        contents.value = rows.map(mapToFileItem);
      } else {
        contents.value.push(...rows.map(mapToFileItem));
      }
      isContentEmpty.value = contents.value.length === 0;
    } catch (error: any) {
      if (requestId !== queryRequestId) return;
      showToastFail(error.msg || "查询失败");
      loadErrorInfo.value = error.msg || "查询失败";
    } finally {
      if (requestId === queryRequestId) {
        loading.value = false;
        curLoading.value = false;
      }
    }
  };

  const handlerDelContent = async (item: GalleryFileItem) => {
    try {
      await ElMessageBox.confirm(
        "删除后文件将被永久删除，如果应用程序中使用了该文件，将导致无法访问，请谨慎操作！",
        "确认删除？",
        {
          confirmButtonText: "确认",
          cancelButtonText: "取消",
          type: "warning",
        },
      );
    } catch {
      return;
    }

    showLoading();
    try {
      await deleteUserCloudFile(item.data.id);
      const idx = contents.value.findIndex(
        (fileItem) => fileItem.data.id === item.data.id,
      );
      if (idx !== -1) contents.value.splice(idx, 1);
      isContentEmpty.value = contents.value.length === 0;
      showToastOk("删除成功");
    } catch (error: any) {
      showToastFail(error.msg || "删除失败");
    } finally {
      hideLoading();
    }
  };

  const handlerBatchDelContent = async () => {
    const items = contents.value.filter((item) => item.checked);
    if (items.length === 0) {
      showToastFail("请至少选择一个文件");
      return;
    }

    try {
      await ElMessageBox.confirm(
        "删除后文件将被永久删除，如果应用程序中使用了该文件，将导致无法访问，请谨慎操作！",
        "确认删除？",
        {
          confirmButtonText: "确认",
          cancelButtonText: "取消",
          type: "warning",
        },
      );
    } catch {
      return;
    }

    showLoading();
    try {
      const ids = items.map((item) => item.data.id);
      await Promise.all(ids.map((id) => deleteUserCloudFile(id)));
      const idSet = new Set(ids);
      contents.value = contents.value.filter(
        (item) => !idSet.has(item.data.id),
      );
      isContentEmpty.value = contents.value.length === 0;
      isContentChecked.value = false;
      showToastOk("删除成功");
    } catch (error: any) {
      showToastFail(error.msg || "删除失败");
    } finally {
      hideLoading();
    }
  };

  const copyFile = async (item: GalleryFileItem) => {
    try {
      const img = new Image();
      img.crossOrigin = "anonymous";
      await new Promise<void>((resolve, reject) => {
        img.onload = () => resolve();
        img.onerror = () => reject(new Error("图片加载失败"));
        img.src = item.previewUrl!;
      });
      const canvas = document.createElement("canvas");
      canvas.width = img.naturalWidth;
      canvas.height = img.naturalHeight;
      const ctx = canvas.getContext("2d")!;
      ctx.drawImage(img, 0, 0);
      const pngBlob = await new Promise<Blob>((resolve) =>
        canvas.toBlob((blob) => resolve(blob!), "image/png"),
      );
      await navigator.clipboard.write([
        new ClipboardItem({ "image/png": pngBlob }),
      ]);
      showToastOk("复制成功");
    } catch (error: any) {
      showToastFail("复制失败：" + (error.message || error));
    }
  };

  const copyDir = async (item: GalleryFileItem) => {
    let val = item.data.storage_key;
    if (!isCcopyFullPath.value) {
      val = item.previewUrl!;
    }

    try {
      await navigator.clipboard.writeText(val);
      showToastOk("复制成功");
    } catch (error) {
      showToastFail("复制失败" + error);
    }
  };

  const fileDownload = (item: GalleryFileItem) => {
    const a = document.createElement("a");
    a.href = item.previewUrl!;
    a.download = item.data.file_name;
    a.target = "_blank";
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
  };

  const initFileManage = async () => {};

  return {
    contents,
    fileBaseUrl,
    isContentChecked,
    isContentEmpty,
    isCcopyFullPath,
    queryFileList,
    handlerDelContent,
    handlerUpFile,
    handlerBatchDelContent,
    copyDir,
    copyFile,
    fileDownload,
    initFileManage,
    loadMore,
    loadErrorInfo,
    showUploadDialog,
    uploadForm,
    uploadToStorage,
    saveFileRecord,
  };
}
