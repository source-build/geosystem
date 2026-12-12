import Request from "@/utils/request";

export function createAIDiagnoseTask(data: any) {
  return Request.POST("/geo/ai-diagnose-task/add", data);
}

export function queryPricingInfo() {
  return Request.GET("/user/tenant-user/pricing/info");
}

export function queryTenantPricingInfo() {
  return Request.GET("/user/pricing/info");
}

export function queryLatestTaskList() {
  return Request.GET("/geo/ai-diagnose-task/latest-list");
}

export function cancelDiagnoseTask(data: any) {
  return Request.PUT("/geo/ai-diagnose-task/cancel", data);
}

export function adminCancelDiagnoseTask(data: {
  task_id: number | string;
  refund: boolean;
  reason?: string;
}) {
  return Request.PUT("/geo/ai-diagnose-task/admin-cancel", data);
}

export function getDiagnoseReportDetail(id: string | number) {
  return Request.GET("/geo/ai-diagnose-task/report-detail/" + id);
}

export function getDiagnoseReportList(params: {
  page: number;
  page_size: number;
  name?: string;
  status?: number;
  own_only?: boolean;
}) {
  return Request.GET("/geo/ai-diagnose-task/report-list", params);
}

export function unlockDiagnoseOptimizeReport(data: any) {
  return Request.POST("/geo/ai-diagnose-task/optimize-report/unlock", data);
}

export function getDiagnoseOptimizeReportList(params: any) {
  return Request.GET("/geo/ai-diagnose-task/optimize-report/list", params);
}

export function getActiveDiagnoseOptimizeReports() {
  return Request.GET("/geo/ai-diagnose-task/optimize-report/active");
}

export function getDiagnoseOptimizeReportDetail(id: string | number) {
  return Request.GET(`/geo/ai-diagnose-task/optimize-report/detail/${id}`);
}
