import Request from "@/utils/request";

export function queryTenantMediaList(params: any) {
  return Request.GET("/geo/tenant/submission-media/list", params);
}

export function queryTemplateMediaList(params: any) {
  return Request.GET("/geo/tenant/submission-media/template/list", params);
}

export function queryTenantSubmissionOptions() {
  return Request.GET("/geo/tenant/submission-option/options");
}

export function createTenantMedia(data: { media_ids: number[] }) {
  return Request.POST("/geo/tenant/submission-media", data);
}

export function syncTenantMedia() {
  return Request.POST("/geo/tenant/submission-media/sync");
}

export function updateTenantMedia(id: string | number, data: any) {
  return Request.PUT(`/geo/tenant/submission-media/${id}`, data);
}

export function toggleTenantMediaStatus(id: string | number) {
  return Request.PUT(`/geo/tenant/submission-media/${id}/status`);
}

export function batchUpdateTenantMediaStatus(data: {
  ids: number[];
  status: 0 | 1;
}) {
  return Request.PUT("/geo/tenant/submission-media/batch/status", data);
}

export function deleteTenantMedia(id: string | number) {
  return Request.DELETE(`/geo/tenant/submission-media/${id}`);
}
