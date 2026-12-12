import Request from "@/utils/request";

export function getAccountInfo() {
  return Request.GET("/user/tenant-user/account/info");
}

export function getAccountStats() {
  return Request.GET("/user/tenant-user/account/stats");
}

export function getAccountRecordList(params: any) {
  return Request.GET("/user/tenant-user/account/record/list", params);
}

export function getAccountHeatmap(params?: any) {
  return Request.GET("/user/tenant-user/account/heatmap", params);
}

export function exchangeRedemptionCode(code: string) {
  return Request.POST("/user/tenant-user/redemption-code/exchange", { code });
}
