import Request from "@/utils/request";

export function querySubmissionOptionList(params: any) {
  return Request.GET("/geo/admin/submission-option/list", params);
}

export function getSubmissionOptionDetail(id: string | number) {
  return Request.GET(`/geo/admin/submission-option/${id}`);
}

export function createSubmissionOption(data: any) {
  return Request.POST("/geo/admin/submission-option", data);
}

export function updateSubmissionOption(id: string | number, data: any) {
  return Request.PUT(`/geo/admin/submission-option/${id}`, data);
}

export function deleteSubmissionOption(id: string | number) {
  return Request.DELETE(`/geo/admin/submission-option/${id}`);
}

export function queryAllSubmissionOptions() {
  return Request.GET("/geo/admin/submission-option/all");
}

export function queryTenantSubmissionOptions() {
  return Request.GET("/geo/media-release/submission-option/options");
}
