import Request from "@/utils/request";

export function queryWechatWebMenu() {
  return Request.GET("/system/wechat-web/menus");
}

export function saveWechatWebMenu(data: any) {
  return Request.POST("/system/wechat-web/menus", data);
}

export function releaseWechatWebMenu() {
  return Request.PUT("/system/wechat-web/release-menus");
}
