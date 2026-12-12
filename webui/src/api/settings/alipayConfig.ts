import Request from "@/utils/request";

export function getAlipayConfig() {
  return Request.GET("/system/settings/alipay-config");
}

export function saveAlipayConfig(data: any) {
  return Request.PUT("/system/settings/alipay-config", data);
}
