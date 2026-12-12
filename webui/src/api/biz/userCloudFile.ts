import Request from "@/utils/request";

interface UserCloudFileListParams {
  directory: string;
  file_name?: string;
  file_ext?: string;
  mime_type?: string;
  cursor?: string;
  limit?: number;
}

interface UserCloudFileCredentialParams {
  file_name: string;
  directory: string;
  content_type?: string;
  acl?: "private" | "public-read";
  name_mode: number;
}

interface UserCloudFileSaveData {
  key: string;
  acl?: "private" | "public-read";
  cover_url?: string;
}

export function getUserCloudFileList(params: UserCloudFileListParams) {
  return Request.GET("/user/material/cloud/file/list", params);
}

export function getUserCloudFileCredential(
  params: UserCloudFileCredentialParams,
) {
  return Request.GET("/user/material/cloud/file/credential", params);
}

export function saveUserCloudFileRecord(data: UserCloudFileSaveData) {
  return Request.POST("/user/material/cloud/file/save", data);
}

export function deleteUserCloudFile(id: string) {
  return Request.DELETE(`/user/material/cloud/file/${id}`);
}
