import Request from "@/utils/request";

export function queryUserAccountList(params: any) {
  return Request.GET("/user/tenant/user-account/list", params);
}

export function queryUserAccountRecordList(params: any) {
  return Request.GET("/user/tenant/user-account/record-list", params);
}

export function rechargeTenantUserAccount(data: any) {
  return Request.POST("/user/tenant/user-account/recharge", data);
}
