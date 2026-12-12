import Request from "@/utils/request";

export function queryTenantOptions() {
  return Request.GET("/user/common/tenant/options");
}

export function queryTenantList(params: any) {
  return Request.GET("/user/adm/tenant/list", params);
}

export function createTenant(data: any) {
  return Request.POST("/user/adm/tenant", data);
}

export function updateTenant(id: string, data: any) {
  return Request.PUT(`/user/adm/tenant/${id}`, data);
}

export function updateTenantStatus(id: string, status: number) {
  return Request.PUT(`/user/adm/tenant/status/${id}?status=${status}`);
}

export function deleteTenant(id: string) {
  return Request.DELETE(`/user/adm/tenant/${id}`);
}

export function getTenantDetail(id: string) {
  return Request.GET(`/user/adm/tenant/${id}`);
}
