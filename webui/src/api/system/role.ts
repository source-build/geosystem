import Request from "../../utils/request";

export function roleList(params: any) {
  return Request.GET("/system/system-role/list", params);
}

export function roleTree() {
  return Request.GET("/system/system-role/tree");
}

export function addRole(data: any) {
  return Request.POST("/system/system-role", data);
}

export function editRole(id: any, data: any) {
  return Request.PUT(`/system/system-role/${id}`, data);
}

export function delRole(id: any) {
  return Request.DELETE(`/system/system-role/${id}`);
}

export function queryRolePermissions(params: { role_name: string }) {
  return Request.GET("/system/system-role/permissions", params);
}

export function removeRolePermission(data: any) {
  return Request.DELETE("/system/system-role/permission", data);
}

export function removeRolePermissions(data: {
  role_name: string;
  resource_names: string[];
}) {
  return Request.POST("/system/system-role/remove-permissions", data);
}

export function addRolePermissions(data: any) {
  return Request.POST("/system/system-role/assign-permissions", data);
}
