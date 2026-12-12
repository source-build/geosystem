export const imageTypes = ["jpg", "jpeg", "png", "gif", "svg", "webp"];

export const compressTypes = [
  "image/jpeg",
  "image/png",
  "image/jpg",
  "image/webp",
];

export const copyTypes = ["jpg", "jpeg", "png", "webp"];

export interface FileData {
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
  upload_name: string;
  cover_url: string;
  create_time: string;
  update_time: string;
}

export const fileIconMap: Record<string, string> = {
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

export interface FileItem {
  data: FileData;
  suffix?: string;
  sizeText?: string;
  previewUrl?: string;
  iconName?: string;
  coverPreviewUrl?: string;
  checked?: boolean;
  isCopyable?: boolean;
}

export interface GetSysFileListParams {
  directory: string;
  file_name?: string;
  file_ext?: string;
  mime_type?: string;
  cursor?: string;
  limit?: number;
}
