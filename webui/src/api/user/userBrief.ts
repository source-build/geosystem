import Request from "@/utils/request";

export function batchUserInfo(ids: number[]) {
  return Request.GET("/user/adm/user/batch-info", { ids: ids.join(",") });
}

export function searchAdminUser(params: {
  account?: string;
  page: number;
  page_size: number;
}) {
  return Request.GET("/user/adm/user/search", params);
}

export function getUserTenantDept() {
  return Request.GET("/user/tenant-user/user/dept");
}
