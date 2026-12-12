import Request from "@/utils/request";

export function getLoginCaptchaEnabled() {
  return Request.GET("/user/common/captcha/enabled");
}

export function initLoginCaptcha(params: any) {
  return Request.POST("/user/common/captcha/init", params);
}

export function verifyLoginCaptcha(params: any) {
  return Request.POST("/user/common/captcha/verify", params);
}

export function adminLogin(params: any) {
  return Request.POST("/user/common/login/admin", params);
}

export function tenantLogin(params: any) {
  return Request.POST("/user/common/login/tenant", params);
}

export function createRootAdminWxAuthQrcode() {
  return Request.POST("/user/adm/admin-wx-auth/bind/root-qrcode");
}

export function createAdminWxAuthQrcode() {
  return Request.POST("/user/adm/admin-wx-auth/bind/qrcode");
}

export function checkRootAdminWxAuthBind() {
  return Request.GET("/user/adm/admin-wx-auth/is-bind/root");
}

export function queryAdminWxAuthLis() {
  return Request.GET("/user/adm/admin-wx-auth/admin-list");
}

export function confirmAdminWxAuthBind(id: any) {
  return Request.PUT("/user/adm/admin-wx-auth/confirm/" + id);
}

export function deleteAdminWxAuth(id: any) {
  return Request.DELETE("/user/adm/admin-wx-auth/delete/" + id);
}

export function createTenantAdminWxAuthQrcode() {
  return Request.POST("/user/tenant/admin-wx-auth/bind/qrcode");
}

export function checkTenantAdminWxAuthBind() {
  return Request.GET("/user/tenant/admin-wx-auth/is-bind");
}

export function getTenantAdminWxAuthLoginQrCode() {
  return Request.GET("/user/common/login/tenant/wx-qrcode");
}

export function checkTenantLoginWxQrCodeStatus(id: string) {
  return Request.GET("/user/common/login/tenant/wx-qrcode-check/" + id);
}

export function tenantWxQrCodeLogin(id: string, data: any) {
  return Request.POST("/user/common/login/tenant/wx-qrcode/" + id, data);
}

export function getRootAdminWxAuthLoginQrCode() {
  return Request.GET("/user/common/login/admin/wx-qrcode");
}

export function checkRootLoginWxQrCodeStatus(id: string) {
  return Request.GET("/user/common/login/admin/wx-qrcode-check/" + id);
}

export function rootWxQrCodeLogin(id: string, data: any) {
  return Request.POST("/user/common/login/admin/wx-qrcode/" + id, data);
}
