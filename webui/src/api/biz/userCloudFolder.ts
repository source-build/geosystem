import Request from "@/utils/request";

interface UserCloudFolderCreateData {
  parent_id?: number;
  key: string;
  label: string;
  sort?: number;
}

interface UserCloudFolderUpdateData {
  label?: string;
  sort?: number;
}

interface UserCloudStorageActivateData {
  use_expansion_package: boolean;
}

interface UserCloudFolderTreeParams {
  with_file_count?: boolean;
}

export function getUserCloudFolderList(params?: { parent_id?: number }) {
  return Request.GET("/user/material/cloud/folder/list", params);
}

export function getUserCloudFolderTree(params?: UserCloudFolderTreeParams) {
  return Request.GET("/user/material/cloud/folder/tree", params);
}

export function createUserCloudFolder(data: UserCloudFolderCreateData) {
  return Request.POST("/user/material/cloud/folder", data);
}

export function updateUserCloudFolder(
  id: number,
  data: UserCloudFolderUpdateData,
) {
  return Request.PUT(`/user/material/cloud/folder/${id}`, data);
}

export function deleteUserCloudFolder(id: number) {
  return Request.DELETE(`/user/material/cloud/folder/${id}`);
}

export function activateUserCloudStorage(data: UserCloudStorageActivateData) {
  return Request.POST("/user/material/cloud/folder/activate", data);
}

export function getUserCloudStorageExpansionPackage() {
  return Request.GET("/user/material/cloud/folder/expansion-package");
}
