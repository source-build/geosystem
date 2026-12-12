import Request from "../../utils/request";

export function queryAPIResourceList() {
  return Request.GET("/system/api-resource/list");
}

export function queryResourceMappingList(params?: {
  keyword?: string;
  parent_id?: number;
}) {
  return Request.GET("/system/resource-mapping/list", params);
}

export function syncResourceMappings() {
  return Request.POST("/system/resource-mapping/sync");
}

export function createResourceMapping(data: any) {
  return Request.POST("/system/resource-mapping", data);
}

export function editResourceMapping(id: number, data: any) {
  return Request.PUT(`/system/resource-mapping/${id}`, data);
}

export function deleteResourceMapping(id: number) {
  return Request.DELETE(`/system/resource-mapping/${id}`);
}

export function queryResourceMappingDirectoryList() {
  return Request.GET("/system/resource-mapping/dir-list");
}

export function createResourceMappingDirectory(data: any) {
  return Request.POST("/system/resource-mapping/dir", data);
}

export function queryResourceMappingOptions(params: any) {
  return Request.GET("/system/resource-mapping/options", params);
}

export function queryResourceMappingPage(params: any) {
  return Request.GET("/system/resource-mapping/page", params);
}
