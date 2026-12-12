import Request from "@/utils/request";

export function queryWechatH5TemplateList(params: any) {
  return Request.GET("/push/wechat-h5/template", params);
}

export function addWechatH5Template(data: any) {
  return Request.POST("/push/wechat-h5/template", data);
}

export function editWechatH5Template(id: any, data: any) {
  return Request.PUT("/push/wechat-h5/template/" + id, data);
}

export function updateWechatH5TemplateStatus(id: any, data: any) {
  return Request.PATCH(`/push/wechat-h5/template/${id}/status`, data);
}

export function delWechatH5Template(id: any) {
  return Request.DELETE("/push/wechat-h5/template/" + id);
}

export function queryWechatH5TrackList(params: any) {
  return Request.GET("/push/wechat-h5/track/logs", params);
}
