export interface UploadTaskParams {
  file_name: string;
  directory: string;
  content_type: string;
  acl: string;
  name_mode: number;
  cover_enabled?: boolean;
  cover_quality?: number;
  cover_file?: File;
  cover_to_webp?: boolean;
  image_compress?: boolean;
  image_to_webp?: boolean;
  image_quality?: number;
}

export interface UploadTask {
  id: number;
  file: File;
  status: "uploading" | "success" | "error";
  progress: number;
  speed: string;
  errorMsg?: string;
  params: UploadTaskParams;
}

type UploadFn = (
  task: UploadTask,
  signal: AbortSignal,
) => Promise<{ credential: any }>;

type SaveRecordFn = (credential: any, task: UploadTask) => Promise<void>;

let taskIdCounter = 0;

const uploadTasks = ref<UploadTask[]>([]);

const taskControllers = new Map<number, AbortController>();

const uploadingCount = computed(
  () => uploadTasks.value.filter((t) => t.status === "uploading").length,
);

const executeTask = async (
  task: UploadTask,
  uploadFn: UploadFn,
  saveRecordFn?: SaveRecordFn,
) => {
  const controller = new AbortController();
  taskControllers.set(task.id, controller);

  try {
    const { credential } = await uploadFn(task, controller.signal);
    if (saveRecordFn) await saveRecordFn(credential, task);
    task.status = "success";
    task.progress = 100;
  } catch (error: any) {
    if (controller.signal.aborted) return;
    task.status = "error";
    task.errorMsg = error?.err_msg || error?.message || "上传失败";
  }

  taskControllers.delete(task.id);
};

const processUploadTasks = async (
  tasks: UploadTask[],
  uploadFn: UploadFn,
  saveRecordFn: SaveRecordFn | undefined,
  onComplete?: () => void,
) => {
  for (const task of tasks) {
    if (!uploadTasks.value.find((t) => t.id === task.id)) continue;
    await executeTask(task, uploadFn, saveRecordFn);
  }

  onComplete?.();

  const stillUploading = uploadTasks.value.some(
    (t) => t.status === "uploading",
  );
  if (!stillUploading && uploadTasks.value.length > 0) {
    const hasError = uploadTasks.value.some((t) => t.status === "error");
    if (hasError) {
      showToastFail("部分文件上传失败");
    } else {
      showToastOk("全部上传成功");
    }
    setTimeout(() => {
      uploadTasks.value = uploadTasks.value.filter(
        (t) => t.status === "uploading",
      );
    }, 5000);
  }
};

export function useUploadTask() {
  const createUploadTasks = (
    items: { file: File; params: UploadTaskParams }[],
    uploadFn: UploadFn,
    saveRecordFn: SaveRecordFn | undefined,
    onComplete?: () => void,
  ) => {
    const newTasks: UploadTask[] = [];
    for (const { file, params } of items) {
      uploadTasks.value.push({
        id: ++taskIdCounter,
        file,
        status: "uploading",
        progress: 0,
        speed: "",
        params,
      });
      newTasks.push(uploadTasks.value[uploadTasks.value.length - 1]);
    }
    processUploadTasks(newTasks, uploadFn, saveRecordFn, onComplete);
  };

  const removeUploadTask = (id: number) => {
    uploadTasks.value = uploadTasks.value.filter((t) => t.id !== id);
  };

  const cancelUploadTask = (id: number) => {
    const controller = taskControllers.get(id);
    controller?.abort();
    taskControllers.delete(id);
    uploadTasks.value = uploadTasks.value.filter((t) => t.id !== id);
  };

  return {
    uploadTasks,
    uploadingCount,
    createUploadTasks,
    cancelUploadTask,
    removeUploadTask,
  };
}
