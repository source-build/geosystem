export type UploadFileStatus = "idle" | "uploading" | "success" | "error";

export interface UploadFileItem {
  file: File;
  url: string;
  status?: UploadFileStatus;
  progress?: number;
  errorMsg?: string;
  meta?: Record<string, any>;
}
