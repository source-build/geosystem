import Request from "@/utils/request";

export function addTags(data: any) {
  return Request.POST("/user/adm/tags/add", data);
}

export function editTags(id: any, data: any) {
  return Request.PUT("/user/adm/tags/" + id, data);
}

export function delTags(id: any) {
  return Request.DELETE("/user/adm/tags/" + id);
}

export function queryTags(params: any) {
  return Request.GET("/user/adm/tags/list", params);
}

export function getTagsOptions() {
  return Request.GET("/user/adm/tags/options");
}
