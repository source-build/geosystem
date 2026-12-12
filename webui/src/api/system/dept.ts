import Request from "../../utils/request";

export function deptList() {
  return Request.GET("/user/tenant/dept/list");
}

export function deptOptions() {
  return Request.GET("/user/tenant/dept/options");
}

export function createDept(data: any) {
  return Request.POST("/user/tenant/dept", data);
}

export function editDept(id: any, data: any) {
  return Request.PUT(`/user/tenant/dept/${id}`, data);
}

export function delDept(id: any) {
  return Request.DELETE(`/user/tenant/dept/${id}`);
}

export function deptMemberList(params?: any) {
  return Request.GET("/user/tenant/dept-member/list", params);
}

export function createDeptMember(data: any) {
  return Request.POST("/user/tenant/dept-member", data);
}

export function editDeptMember(id: any, data: any) {
  return Request.PUT(`/user/tenant/dept-member/${id}`, data);
}

export function delDeptMember(id: any) {
  return Request.DELETE(`/user/tenant/dept-member/${id}`);
}

export function grantUserRole(data: any) {
  return Request.PUT(`/user/tenant/dept-member/grant-role`, data);
}

export function revokeUserRole(data: any) {
  return Request.PUT(`/user/tenant/dept-member/revoke-role`, data);
}

export function unboundUserList() {
  return Request.GET("/user/tenant/user/unbound-list");
}

export function banUser(data: {
  user_id: number;
  grade: string;
  describe?: string;
  release_time?: string;
}) {
  return Request.PUT("/user/tenant/dept-member/ban", data);
}

export function unbanUser(data: { user_id: number }) {
  return Request.PUT("/user/tenant/dept-member/unban", data);
}
