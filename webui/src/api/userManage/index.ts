import Request from "@/utils/request";

export function queryTenantUserList(params: any) {
  return Request.GET("/user/tenant/tenant-user/list", params);
}

export function createTenantUser(data: any) {
  return Request.POST("/user/tenant/tenant-user/create", data);
}

export function updateTenantUser(userId: any, data: any) {
  return Request.PUT(`/user/tenant/tenant-user/${userId}`, data);
}

export function banTenantUser(data: any) {
  return Request.PUT("/user/tenant/tenant-user/ban", data);
}

export function unbanTenantUser(data: any) {
  return Request.PUT("/user/tenant/tenant-user/unban", data);
}

export function forceLogoutTenantUser(data: any) {
  return Request.PUT("/user/tenant/tenant-user/force-logout", data);
}
