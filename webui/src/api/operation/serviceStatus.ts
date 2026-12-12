import Request from "@/utils/request";

export interface ServiceStatusInstance {
  key: string;
  namespace: string;
  service_type: "api" | "rpc";
  service_name: string;
  instance_id: string;
  ip: string;
  port: string;
  timestamp: number;
}

export interface ServiceStatusService {
  key: string;
  label: string;
  desc: string;
  service_types: Array<"api" | "rpc">;
  status: 0 | 1 | 2;
  shut_down_types: Array<"api" | "rpc">;
  instances: ServiceStatusInstance[];
}

export interface ServiceStatusOverview {
  services: ServiceStatusService[];
}

export function queryServiceStatus() {
  return Request.GET("/system/service-status/list");
}

export function queryServiceStatusOverview() {
  return Request.GET("/system/service-status/overview");
}
