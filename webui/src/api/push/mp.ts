import Request from "@/utils/request";

export function queryWechatTemplateList(params: any) {
  return Request.GET("/push/mp/wechat-template", params);
}

export function addWechatTemplate(data: any) {
  return Request.POST("/push/mp/wechat-template", data);
}

export function editWechatTemplate(id: any, data: any) {
  return Request.PUT("/push/mp/wechat-template/" + id, data);
}

export function updateWechatTemplateStatus(id: any, data: any) {
  return Request.PATCH(`/push/mp/wechat-template/${id}/status`, data);
}

export function delWechatTemplate(id: any) {
  return Request.DELETE("/push/mp/wechat-template/" + id);
}

export function queryWechatTrackList(params: any) {
  return Request.GET("/push/mp/track/wechat", params);
}
