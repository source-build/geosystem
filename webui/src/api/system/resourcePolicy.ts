import Request from "../../utils/request";

export function policyList() {
  return Request.GET("/authentication/api-policy/list");
}

export function addPolicy(data: any) {
  return Request.POST("/authentication/api-policy/add", data);
}

export function deletePolicy(data: any) {
  return Request.DELETE(`/authentication/api-policy/del`, data);
}

export function apiResourceList() {
  return Request.GET(`/authentication/api-resource/list`);
}

export function addApiResource(data: any) {
  return Request.POST("/authentication/api-resource/add", data);
}

export function editApiResource(id: any, data: any) {
  return Request.PUT(`/authentication/api-resource/edit/${id}`, data);
}

export function updateApiResourceDescribe(id: any, data: any) {
  return Request.PATCH(
    `/authentication/api-resource/update-describe/${id}`,
    data,
  );
}

export function updateApiResourcePath(id: any, data: any) {
  return Request.PATCH(
    `/authentication/api-resource/update-resource/${id}`,
    data,
  );
}

export function delApiResource(id: any) {
  return Request.DELETE(`/authentication/api-resource/del/${id}`);
}
