import Request from "@/utils/request";

export function roleOptions() {
  return Request.GET("/system/system-role/options");
}

export function getSystemFixedRoles() {
  return Request.GET("/system/system-role/fixed-roles");
}
