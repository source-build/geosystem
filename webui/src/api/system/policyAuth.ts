import Request from "../../utils/request";

export function getRoleForUser(id: any) {
  return Request.GET(`/authentication/policy-auth/role-for-user/${id}`);
}

export function addUserGroupingPolicy(data: any) {
  return Request.POST("/authentication/policy-auth/user-policy", data);
}

export function removeUserGroupingPolicy(data: any) {
  return Request.PUT(`/authentication/policy-auth/remove-user-policy`, data);
}
