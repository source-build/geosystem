import Request from "@/utils/request";

export function getSysFileList(params: any) {
  return Request.GET("/system/file-manage/list", params);
}

export function getStorageOverview() {
  return Request.GET("/system/file-manage/storage-overview");
}

export function getFileManageDirectory(parentId?: number) {
  const params: any = {};
  if (parentId !== undefined) {
    params.parent_id = parentId;
  }
  return Request.GET("/system/file-manage/directory/list", params);
}

export function getFileManageDirectoryTree() {
  return Request.GET("/system/file-manage/directory/tree");
}

export function deleteFileManageDirectory(id: number) {
  return Request.DELETE(`/system/file-manage/directory/${id}`);
}

export function addFileManageDirectory(data: {
  label: string;
  key: string;
  sort: number;
  parent_id?: number;
}) {
  return Request.POST("/system/file-manage/directory", data);
}

export function editFileManageDirectory(data: any) {
  return Request.PUT("/system/file-manage/directory", data);
}

export function getUploadCredential(params: {
  file_name: string;
  directory: string;
  content_type?: string;
  acl: string;
  name_mode: number;
}) {
  return Request.GET("/system/file-manage/credential", params);
}

export function updateFileManageACL(
  id: string,
  acl: "private" | "public-read",
) {
  return Request.PUT(`/system/file-manage/acl/${id}`, { acl });
}

export function saveRecord(data: any) {
  return Request.POST("/system/file-manage/save", data);
}

export function deleteFileManageFile(id: string) {
  return Request.DELETE(`/system/file-manage/del/${id}`);
}
