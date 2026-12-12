import Request from "@/utils/request";

export function queryAccountPasswordList(params: any) {
  return Request.GET("/geo/tenant/account-password/list", params);
}

export function getAccountPasswordDetail(id: number | string) {
  return Request.GET(`/geo/tenant/account-password/${id}`);
}

export function createAccountPassword(data: any) {
  return Request.POST("/geo/tenant/account-password", data);
}

export function updateAccountPassword(id: number | string, data: any) {
  return Request.PUT(`/geo/tenant/account-password/${id}`, data);
}

export function deleteAccountPassword(id: number | string) {
  return Request.DELETE(`/geo/tenant/account-password/${id}`);
}
