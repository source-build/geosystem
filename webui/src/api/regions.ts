import Request from "@/utils/request";

export function queryRegionsList() {
  return Request.GET("/user/adm/regions/list");
}

export function addRegions(data: any) {
  return Request.POST("/user/adm/regions", data);
}

export function editRegions(data: any) {
  return Request.PUT("/user/adm/regions", data);
}

export function delRegions(id: any) {
  return Request.DELETE(`/user/adm/regions/` + id);
}
