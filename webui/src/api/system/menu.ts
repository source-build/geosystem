import Request from "../../utils/request";

export function allMenu() {
  return Request.GET("/system/system-menu/menu-all");
}

export function queryUserMenuList() {
  return Request.GET("/system/system-menu/user-menus");
}

export function addMenu(data: any) {
  return Request.POST("/system/system-menu/menu", data);
}

export function editMenu(id: any, data: any) {
  return Request.PUT(`/system/system-menu/menu/${id}`, data);
}

export function delMenu(id: any) {
  return Request.DELETE(`/system/system-menu/menu/${id}`);
}

export function updateMenuNumber(id: any, data: any) {
  return Request.PATCH(`/system/system-menu/menu/${id}/number`, data);
}

export function queryUserButtons() {
  return Request.GET("/system/system-menu/user-buttons");
}
