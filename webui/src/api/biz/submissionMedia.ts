import Request from "@/utils/request";

export function querySubmissionMediaList(params: any) {
  return Request.GET("/geo/admin/submission-media/list", params);
}

export function queryTenantSubmissionMediaList(params: any) {
  return Request.GET("/geo/media-release/submission-media/list", params);
}

export function submitSubmissionMedia(data: {
  media_id: number | string;
  article_ids: (number | string)[];
}) {
  return Request.POST("/geo/media-release/submission-media/submit", data);
}

export function getSubmissionMediaDetail(id: string | number) {
  return Request.GET(`/geo/admin/submission-media/${id}`);
}

export function createSubmissionMedia(data: any) {
  return Request.POST("/geo/admin/submission-media", data);
}

export function updateSubmissionMedia(id: string | number, data: any) {
  return Request.PUT(`/geo/admin/submission-media/${id}`, data);
}

export function toggleSubmissionMediaStatus(id: string | number) {
  return Request.PUT(`/geo/admin/submission-media/${id}/status`);
}

export function batchUpdateSubmissionMediaStatus(data: {
  ids: number[];
  status: 0 | 1;
}) {
  return Request.PUT("/geo/admin/submission-media/batch/status", data);
}

export function deleteSubmissionMedia(id: string | number) {
  return Request.DELETE(`/geo/admin/submission-media/${id}`);
}
