import Request from "../../utils/request";

export function queryRoleMenu(id: any) {
  return Request.GET(`/system/system-menu-role/role-menus/${id}`);
}

export function addMenuRoleAuth(data: any) {
  return Request.POST("/system/system-menu-role/add", data);
}

export function delMenuRoleAuth(data: any) {
  return Request.DELETE("/system/system-menu-role/del", data);
}
