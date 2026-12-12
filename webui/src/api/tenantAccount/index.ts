import Request from "@/utils/request";

export function getTenantAccountInfo() {
  return Request.GET("/user/tenant/account/info");
}

export function getTenantUserAccountInfo() {
  return Request.GET("/user/tenant-user/account/info");
}

export function getTenantAccountRecords(params: any) {
  return Request.GET("/user/tenant/account/record-list", params);
}
