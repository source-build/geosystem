import Request from "@/utils/request";

export interface SystemJob {
  id: number;
  service_code: string;
  job_code: string;
  job_name: string;
  cron_spec: string;
  enabled: boolean;
  version: number;
  updated_by?: number;
  description?: string;
  created_at?: string;
  updated_at?: string;
}

export interface SystemJobPageResult {
  rows: SystemJob[];
  total: number;
}

export interface CreateSystemJobRequest {
  service_code: string;
  job_code: string;
  job_name: string;
  cron_spec: string;
  enabled?: boolean;
  description?: string;
}

export interface UpdateSystemJobRequest {
  job_name: string;
  cron_spec: string;
  version: number;
  enabled?: boolean;
  description?: string;
}

export function querySystemJobList(params: {
  page: number;
  page_size: number;
  no_total?: boolean;
  keyword?: string;
  service_code?: string;
  enabled?: boolean;
}) {
  return Request.GET("/system/job/list", params);
}

export function getSystemJobDetail(id: number | string) {
  return Request.GET(`/system/job/detail/${id}`);
}

export function createSystemJob(data: CreateSystemJobRequest) {
  return Request.POST("/system/job/add", data);
}

export function updateSystemJob(
  id: number | string,
  data: UpdateSystemJobRequest,
) {
  return Request.PUT(`/system/job/put/${id}`, data);
}

export function runSystemJob(id: number | string) {
  return Request.POST(`/system/job/run/${id}`);
}

export function startSystemJob(id: number | string) {
  return Request.PUT(`/system/job/start/${id}`);
}

export function stopSystemJob(id: number | string) {
  return Request.PUT(`/system/job/stop/${id}`);
}

export function deleteSystemJob(id: number | string) {
  return Request.DELETE(`/system/job/del/${id}`);
}
