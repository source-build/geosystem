import Request from "@/utils/request";

export function getTenantAccountList(params: any) {
  return Request.GET("/user/adm/tenant-account/list", params);
}

export function adjustTenantBalance(data: any) {
  return Request.PUT("/user/adm/tenant-account/balance", data);
}
