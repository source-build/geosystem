import Request from "@/utils/request";

export function querySmsBalance() {
  return Request.GET("/system/settings/sms-balance");
}

export function queryTemplateList(params: any) {
  return Request.GET("/push/sms/template", params);
}

export function queryTemplateOptions() {
  return Request.GET("/push/sms/template/options");
}

export function addTemplate(data: any) {
  return Request.POST("/push/sms/template", data);
}

export function editTemplate(id: any, data: any) {
  return Request.PUT("/push/sms/template/" + id, data);
}

export function updateTemplateStatus(id: any, data: any) {
  return Request.PATCH(`/push/sms/template/${id}/status`, data);
}

export function delTemplate(id: any) {
  return Request.DELETE("/push/sms/template/" + id);
}

export function queryTrackList(params: any) {
  return Request.GET("/push/sms/track", params);
}
