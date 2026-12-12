import Request from "@/utils/request";

export function queryUserList(params: any) {
  return Request.GET("/user/adm/user/list", params);
}

export function queryUserStatusCount(params: any) {
  return Request.GET("/user/adm/user/status-count", params);
}

export function queryUserPlatformTypeCount(params: any) {
  return Request.GET("/user/adm/user/platform-type-count", params);
}

export function queryLoginRecordList(params: any) {
  return Request.GET("/user/adm/user/login-record-list", params);
}

export function queryUserListFromTenant(params: any) {
  return Request.GET("/user/tenant/user/list", params);
}

export function queryUserStatusCountFromTenant(params: any) {
  return Request.GET("/user/tenant/user/status-count", params);
}

export function queryUserPlatformTypeCountFromTenant(params: any) {
  return Request.GET("/user/tenant/user/platform-type-count", params);
}

export function queryLoginRecordListFromTenant(params: any) {
  return Request.GET("/user/tenant/user/login-record-list", params);
}
