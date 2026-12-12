import Request from "@/utils/request";

export function getWechatConfig() {
  return Request.GET("/system/settings/wechat-config");
}

export function saveWechatConfig(data: any) {
  return Request.PUT("/system/settings/wechat-config", data);
}
