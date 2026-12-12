import Request from "../../utils/request";

export function roleInheritanceList() {
  return Request.GET("/system/role-inheritance/list");
}

export function addRoleInheritance(data: {
  child_role: string;
  parent_role: string;
}) {
  return Request.POST("/system/role-inheritance", data);
}

export function removeRoleInheritance(data: {
  child_role: string;
  parent_role: string;
}) {
  return Request.DELETE("/system/role-inheritance", data);
}
