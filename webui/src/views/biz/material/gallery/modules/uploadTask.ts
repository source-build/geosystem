export interface UploadTaskParams {
  file_name: string;
  directory: string;
  content_type: string;
  acl: "private" | "public-read";
  name_mode: number;
  cover_enabled?: boolean;
  cover_quality?: number;
  cover_file?: File;
  cover_to_webp?: boolean;
  image_to_webp?: boolean;
}

export interface UploadTask {
  id: number;
  file: File;
  status: "pending" | "uploading" | "success" | "error";
  progress: number;
  speed: string;
  errorMsg?: string;
  params: UploadTaskParams;
}

export interface UploadBatchResult {
  succeeded: UploadTask[];
  failed: UploadTask[];
}

type UploadFn = (
  task: UploadTask,
  signal: AbortSignal,
) => Promise<{ credential: any }>;

type SaveRecordFn = (
  credential: any,
  task: UploadTask,
  signal: AbortSignal,
) => Promise<void>;

export function useUploadTask() {
  let taskIdCounter = 0;
  const uploadTasks = ref<UploadTask[]>([]);
  const taskControllers = new Map<number, AbortController>();
  const uploadingCount = computed(
    () =>
      uploadTasks.value.filter((task) => task.status === "uploading").length,
  );

  const delay = (ms: number) =>
    new Promise<void>((resolve) => setTimeout(resolve, ms));

  const executeTask = async (
    task: UploadTask,
    uploadFn: UploadFn,
    saveRecordFn?: SaveRecordFn,
  ) => {
    const controller = new AbortController();
    taskControllers.set(task.id, controller);
    task.status = "uploading";

    try {
      const { credential } = await uploadFn(task, controller.signal);
      if (controller.signal.aborted) return;
      if (saveRecordFn) await saveRecordFn(credential, task, controller.signal);
      if (controller.signal.aborted) return;
      task.status = "success";
      task.progress = 100;
    } catch (error: any) {
      if (controller.signal.aborted) return;
      task.status = "error";
      task.errorMsg = error?.err_msg || error?.message || "上传失败";
    } finally {
      taskControllers.delete(task.id);
    }
  };

  const processUploadTasks = async (
    tasks: UploadTask[],
    uploadFn: UploadFn,
    saveRecordFn?: SaveRecordFn,
  ): Promise<UploadBatchResult> => {
    for (let index = 0; index < tasks.length; index++) {
      const task = tasks[index];
      if (uploadTasks.value.some((item) => item.id === task.id)) {
        await executeTask(task, uploadFn, saveRecordFn);
      }
      if (index < tasks.length - 1) await delay(500);
    }

    const result = {
      succeeded: tasks.filter((task) => task.status === "success"),
      failed: tasks.filter((task) => task.status === "error"),
    };

    setTimeout(() => {
      uploadTasks.value = uploadTasks.value.filter(
        (task) => task.status !== "success",
      );
    }, 5000);

    return result;
  };

  const createUploadTasks = (
    items: { file: File; params: UploadTaskParams }[],
    uploadFn: UploadFn,
    saveRecordFn?: SaveRecordFn,
  ) => {
    const newTasks = items.map(({ file, params }) => ({
      id: ++taskIdCounter,
      file,
      status: "pending" as const,
      progress: 0,
      speed: "",
      params,
    }));
    uploadTasks.value.push(...newTasks);
    return processUploadTasks(newTasks, uploadFn, saveRecordFn);
  };

  const removeUploadTask = (id: number) => {
    uploadTasks.value = uploadTasks.value.filter((task) => task.id !== id);
  };

  const cancelUploadTask = (id: number) => {
    const controller = taskControllers.get(id);
    controller?.abort();
    taskControllers.delete(id);
    uploadTasks.value = uploadTasks.value.filter((task) => task.id !== id);
  };

  return {
    uploadTasks,
    uploadingCount,
    createUploadTasks,
    cancelUploadTask,
    removeUploadTask,
  };
}
