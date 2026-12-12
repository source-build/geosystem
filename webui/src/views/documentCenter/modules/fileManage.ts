import {
  getSysFileList,
  getStorageOverview,
  getUploadCredential,
  saveRecord,
  deleteFileManageFile,
  updateFileManageACL,
} from "@/api/documentCenter";
import { ElMessageBox } from "element-plus";
import ImageCompressor from "image-compressor.js";
import { copyTypes, fileIconMap, FileItem } from "./object";
import type { UploadTask } from "./uploadTask";

export const allowFileTypes = [
  "image/jpeg",
  "image/png",
  "image/jpg",
  "image/webp",
  "image/gif",
  "image/svg+xml",
  "video/mp4",
  "video/webm",
  "audio/mpeg",
  "audio/wav",
  "application/pdf",
  "application/msword",
  "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
  "application/vnd.ms-excel",
  "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
  "application/zip",
  "text/plain",
];

export const maxFileCount = 50;

export function useFileManage({ loading }: { loading: Ref }) {
  const curLoading = ref<boolean>(false);
  const loadErrorInfo = ref<string>("");
  const cursor = ref<string>("");
  const lastPrefix = ref<string>("");
  const isContentEmpty = ref<boolean>(false);
  const contents = ref<FileItem[]>([]);
  const isContentChecked = ref<boolean>(false);
  const isCcopyFullPath = ref<boolean>(false);
  const fileBaseUrl = ref<string>("");
  const storageOverview = ref<{
    used_bytes: number;
    file_count: number;
    quota_bytes: number | null;
  } | null>(null);
  const storageOverviewLoading = ref(false);
  const storageOverviewError = ref("");
  let storageOverviewRequest: Promise<void> | null = null;
  let storageOverviewRefreshPending = false;

  const showUploadDialog = ref<boolean>(false);
  const uploadDir = ref<string>("");
  const uploadForm = reactive({
    file_name: "",
    acl: "public-read",
    name_mode: 2,
    cover_enabled: false,
    cover_quality: 0.4,
    cover_to_webp: true,
    image_compress: true,
    image_to_webp: true,
    image_quality: 0.6,
  });

  const mapToFileItem = (data: any): FileItem => {
    const suffix = data.file_ext || "";

    const previewUrl =
      data.acl === "private"
        ? data.presigned_url || ""
        : fileBaseUrl.value + data.storage_key;
    const coverPreviewUrl = data.cover_url
      ? data.acl === "private"
        ? data.presigned_cover_url || ""
        : fileBaseUrl.value + data.cover_url
      : "";

    return {
      data: data,
      suffix: suffix,
      sizeText: formatFileSize(data.file_size),
      previewUrl,
      coverPreviewUrl,
      iconName: fileIconMap[data.mime_type],
      checked: false,
      isCopyable: copyTypes.includes(suffix),
    };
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

  const storageSizeText = computed(() =>
    storageOverview.value
      ? formatFileSize(storageOverview.value.used_bytes)
      : "—",
  );

  const refreshStorageOverview = (afterMutation = false): Promise<void> => {
    if (storageOverviewRequest) {
      if (afterMutation) storageOverviewRefreshPending = true;
      return storageOverviewRequest;
    }

    storageOverviewLoading.value = true;
    storageOverviewError.value = "";
    storageOverviewRequest = getStorageOverview()
      .then(({ data }) => {
        const result = data.result;
        if (
          !result ||
          !Number.isFinite(result.used_bytes) ||
          result.used_bytes < 0 ||
          !Number.isInteger(result.file_count) ||
          result.file_count < 0
        ) {
          throw new Error("统计数据异常");
        }
        storageOverview.value = result;
      })
      .catch((error: any) => {
        storageOverviewError.value = error?.err_msg || "统计加载失败";
      })
      .finally(() => {
        storageOverviewRequest = null;
        if (storageOverviewRefreshPending) {
          storageOverviewRefreshPending = false;
          void refreshStorageOverview();
        } else {
          storageOverviewLoading.value = false;
        }
      });
    return storageOverviewRequest;
  };

  const handlerUpFile = (dir: string) => {
    uploadDir.value = dir;
    uploadForm.file_name = "";
    uploadForm.acl = "public-read";
    uploadForm.name_mode = 2;
    uploadForm.cover_enabled = false;
    uploadForm.cover_quality = 0.4;
    uploadForm.cover_to_webp = true;
    uploadForm.image_compress = true;
    uploadForm.image_to_webp = true;
    uploadForm.image_quality = 0.6;
    showUploadDialog.value = true;
  };

  const uploadToStorage = async (task: UploadTask, signal: AbortSignal) => {
    const { file, params } = task;

    let uploadBody: File | Blob = file;
    if (file.type.startsWith("image/") && params.image_compress) {
      const toWebp = !!params.image_to_webp;
      const canCompress =
        toWebp ||
        ["image/jpeg", "image/jpg", "image/png", "image/webp"].includes(
          file.type,
        );
      if (canCompress) {
        const originalType =
          file.type === "image/jpg" ? "image/jpeg" : file.type;
        uploadBody = await compressImage(
          file,
          params.image_quality ?? 0.6,
          toWebp,
          originalType,
        );
        const outputType =
          uploadBody.type === "image/jpg" ? "image/jpeg" : uploadBody.type;
        if (outputType !== (toWebp ? "image/webp" : originalType)) {
          throw new Error("当前浏览器不支持所选图片格式的压缩，请选择原图上传");
        }
        params.content_type = uploadBody.type;
        if (toWebp && uploadBody.type === "image/webp") {
          const lastDot = params.file_name.lastIndexOf(".");
          params.file_name =
            (lastDot !== -1
              ? params.file_name.substring(0, lastDot)
              : params.file_name) + ".webp";
        }
      }
    }

    const { data: credentialResp } = await getUploadCredential({
      file_name: params.file_name,
      directory: params.directory,
      content_type: params.content_type,
      acl: params.acl,
      name_mode: params.name_mode,
    });
    const credential = credentialResp.result;
    if (credential.object_name) {
      params.file_name = credential.object_name;
    }

    return new Promise<{ credential: any }>((resolve, reject) => {
      const xhr = new XMLHttpRequest();
      xhr.open("PUT", credential.url);
      xhr.setRequestHeader("Content-Type", params.content_type);
      xhr.setRequestHeader("x-amz-acl", params.acl);

      let lastLoaded = 0;
      let lastTime = Date.now();

      xhr.upload.onprogress = (e) => {
        if (e.lengthComputable) {
          task.progress = Math.round((e.loaded / e.total) * 100);
          const now = Date.now();
          const elapsed = (now - lastTime) / 1000;
          if (elapsed > 0.3) {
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
          }
        }
      };

      xhr.onload = () => {
        if (xhr.status >= 200 && xhr.status < 300) {
          resolve({ credential });
        } else {
          reject(new Error(`上传失败: ${xhr.status} ${xhr.statusText}`));
        }
      };

      xhr.onerror = () => reject(new Error("上传失败：网络错误"));
      xhr.onabort = () => reject(new Error("上传已取消"));

      const onAbort = () => {
        xhr.abort();
        cleanup();
      };
      const cleanup = () => signal.removeEventListener("abort", onAbort);
      signal.addEventListener("abort", onAbort, { once: true });

      xhr.send(uploadBody);
    });
  };

  const compressImage = (
    file: File | Blob,
    quality: number,
    toWebp = false,
    originalType = "image/jpeg",
  ): Promise<Blob> => {
    return new Promise((resolve, reject) => {
      new ImageCompressor(file, {
        quality,
        mimeType: toWebp ? "image/webp" : originalType,
        convertSize: Infinity,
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

  const extractVideoFrame = (videoFile: File): Promise<Blob> => {
    return new Promise((resolve, reject) => {
      const video = document.createElement("video");
      video.preload = "auto";
      video.muted = true;
      video.playsInline = true;

      video.onloadeddata = () => {
        video.currentTime = 0.1;
      };

      video.onseeked = () => {
        const canvas = document.createElement("canvas");
        canvas.width = video.videoWidth;
        canvas.height = video.videoHeight;
        const ctx = canvas.getContext("2d")!;
        ctx.drawImage(video, 0, 0);
        canvas.toBlob(
          (blob) => {
            URL.revokeObjectURL(video.src);
            blob ? resolve(blob) : reject(new Error("视频首帧提取失败"));
          },
          "image/jpeg",
          0.8,
        );
      };

      video.onerror = () => reject(new Error("视频加载失败"));
      video.src = URL.createObjectURL(videoFile);
    });
  };

  const uploadCover = async (
    blob: Blob,
    params: any,
    toWebp = false,
  ): Promise<string> => {
    const mimeType = toWebp ? "image/webp" : "image/jpeg";
    const ext = toWebp ? "webp" : "jpg";
    const { data: credResp } = await getUploadCredential({
      file_name: `cover_${Date.now()}.${ext}`,
      directory: params.directory,
      content_type: mimeType,
      acl: params.acl,
      name_mode: 2,
    });
    const cred = credResp.result;

    const resp = await fetch(cred.url, {
      method: "PUT",
      body: blob,
      headers: {
        "Content-Type": mimeType,
        "x-amz-acl": params.acl,
      },
    });
    if (!resp.ok) throw new Error("封面上传失败");
    return cred.key;
  };

  const saveFileRecord = async (credential: any, task: UploadTask) => {
    const { params, file } = task;
    let coverUrl: string | undefined;

    if (file.type.startsWith("video/") && params.cover_enabled) {
      const toWebp = !!params.cover_to_webp;
      const quality = params.cover_quality ?? 0.2;
      let coverBlob: Blob;

      if (params.cover_file) {
        coverBlob = await compressImage(params.cover_file, quality, toWebp);
      } else {
        const frameBlob = await extractVideoFrame(file);
        coverBlob = await compressImage(frameBlob, quality, toWebp);
      }

      coverUrl = await uploadCover(coverBlob, params, toWebp);
    }

    await saveRecord({
      key: credential.key,
      acl: params.acl || "private",
      cover_url: coverUrl,
    });
  };

  const loadMore = async () => {
    if (curLoading.value || contents.value.length == 0) return;
    if (!cursor.value) return;
    await queryFileList(lastPrefix.value, cursor.value);
  };

  const queryFileList = async (
    prefix: string,
    nextCursor: string = "",
    refresh: boolean = false,
  ) => {
    if (refresh) {
      contents.value = [];
      cursor.value = "";
      isContentEmpty.value = false;
      loadErrorInfo.value = "";
    }

    lastPrefix.value = prefix;
    curLoading.value = true;
    loading.value = true;

    try {
      const { data: response } = await getSysFileList({
        directory: prefix,
        cursor: nextCursor || undefined,
        limit: 20,
      });
      const rows = response.result.rows || [];
      fileBaseUrl.value = response.result.base_url || "";
      cursor.value = response.result?.cursor || "";
      contents.value.push(...rows.map(mapToFileItem));
      isContentEmpty.value = contents.value.length == 0;
    } catch (error: any) {
      showToastFail(error.err_msg || error.toString());
      loadErrorInfo.value = error.err_msg || error.toString();
    } finally {
      loading.value = false;
      curLoading.value = false;
    }
  };

  const changeFilePermission = async (
    item: FileItem,
    acl: "private" | "public-read",
  ) => {
    const { data: response } = await updateFileManageACL(item.data.id, acl);
    const result = response.result;
    if (!result || result.id !== item.data.id || result.acl !== acl) {
      throw { err_msg: "权限更新结果异常，请刷新文件列表核对" };
    }
    const mapped = mapToFileItem({
      ...item.data,
      acl: result.acl,
      update_time: result.update_time,
      presigned_url: result.presigned_url,
      presigned_cover_url: result.presigned_cover_url,
    });
    Object.assign(item, {
      data: mapped.data,
      previewUrl: mapped.previewUrl,
      coverPreviewUrl: mapped.coverPreviewUrl,
    });
    const current = contents.value.find(
      (entry) => entry.data.id === item.data.id,
    );
    if (current && current !== item) {
      Object.assign(current, {
        data: mapped.data,
        previewUrl: mapped.previewUrl,
        coverPreviewUrl: mapped.coverPreviewUrl,
      });
    }
  };

  const contentCheckedChange = (item: any) => {
    item.checked = !item.checked;
  };

  const handlerDelContent = async (item: FileItem) => {
    try {
      await ElMessageBox.confirm(
        "删除后文件将被永久删除，如果应用程序中使用了该文件，将导致无法访问，请谨慎操作！",
        "确认删除？",
        {
          confirmButtonText: "确认",
          confirmButtonType: "danger",
          cancelButtonText: "取消",
          type: "warning",
        },
      );
    } catch {
      return;
    }

    showLoading();
    try {
      await deleteFileManageFile(item.data.id);
      const idx = contents.value.findIndex((e) => e.data.id === item.data.id);
      if (idx !== -1) contents.value.splice(idx, 1);
      isContentEmpty.value = contents.value.length === 0;
      void refreshStorageOverview(true);
      showToastOk("删除成功");
    } catch (error: any) {
      showToastFail(error.err_msg || "删除失败");
    } finally {
      hideLoading();
    }
  };

  const handlerBatchDelContent = async () => {
    const items = contents.value.filter((e: any) => e.checked);
    if (items.length == 0) {
      showToastFail("请至少选择一个文件");
      return;
    }

    try {
      await ElMessageBox.confirm(
        "删除后文件将被永久删除，如果应用程序中使用了该文件，将导致无法访问，请谨慎操作！",
        "确认删除？",
        {
          confirmButtonText: "确认",
          confirmButtonType: "danger",
          cancelButtonText: "取消",
          type: "warning",
        },
      );
    } catch {
      return;
    }

    showLoading();
    try {
      const results = await Promise.allSettled(
        items.map((item) => deleteFileManageFile(item.data.id)),
      );
      const deletedIds = new Set(
        items
          .filter((_, index) => results[index].status === "fulfilled")
          .map((item) => item.data.id),
      );
      contents.value = contents.value.filter(
        (item) => !deletedIds.has(item.data.id),
      );
      isContentEmpty.value = contents.value.length === 0;
      const failed = results.find((result) => result.status === "rejected");
      isContentChecked.value = !!failed;
      if (deletedIds.size > 0) void refreshStorageOverview(true);
      if (failed?.status === "rejected") {
        showToastFail(failed.reason?.err_msg || "部分文件删除失败，请重试");
      } else {
        showToastOk("删除成功");
      }
    } catch (error: any) {
      showToastFail(error.err_msg || "删除失败");
    } finally {
      hideLoading();
    }
  };

  const copyFile = async (item: FileItem) => {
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
        canvas.toBlob((b) => resolve(b!), "image/png"),
      );
      await navigator.clipboard.write([
        new ClipboardItem({ "image/png": pngBlob }),
      ]);
      showToastOk("复制成功");
    } catch (err: any) {
      showToastFail("复制失败：" + (err.message || err));
    }
  };

  const copyDir = async (item: FileItem) => {
    let val = item.data.storage_key;

    if (!isCcopyFullPath.value) {
      val = item.previewUrl!;
    }

    try {
      await navigator.clipboard.writeText(val);
      showToastOk("复制成功");
    } catch (err) {
      showToastFail("复制失败" + err);
    }
  };

  const fileDownload = (item: FileItem) => {
    const url = item.previewUrl!;
    const a = document.createElement("a");
    a.href = url;
    a.download = item.data.file_name;
    a.target = "_blank";
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
  };

  const initFileManage = async () => {
    void refreshStorageOverview();
  };

  return {
    isCcopyFullPath,
    contents,
    fileBaseUrl,
    storageOverview,
    storageSizeText,
    storageOverviewLoading,
    storageOverviewError,
    refreshStorageOverview,
    isContentChecked,
    isContentEmpty,
    queryFileList,
    contentCheckedChange,
    handlerDelContent,
    handlerUpFile,
    handlerBatchDelContent,
    changeFilePermission,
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
