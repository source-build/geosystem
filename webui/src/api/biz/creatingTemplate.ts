import Request from "@/utils/request";

export function queryCreatingTemplateList(params: any) {
  return Request.GET("/geo/creation/creation-template/list", params);
}

export function getCreatingTemplateDetail(id: string | number) {
  return Request.GET(`/geo/creation/creation-template/${id}`);
}

export function createCreatingTemplate(data: any) {
  return Request.POST("/geo/creation/creation-template", data);
}

export function updateCreatingTemplate(id: string | number, data: any) {
  return Request.PUT(`/geo/creation/creation-template/${id}`, data);
}

export function deleteCreatingTemplate(id: string | number) {
  return Request.DELETE(`/geo/creation/creation-template/${id}`);
}

export function deleteCreatingTemplateBatch(ids: (string | number)[]) {
  return Request.POST("/geo/creation/creation-template/batch/delete", {
    ids,
  });
}

export function queryCreationTemplateOptions() {
  return Request.GET("/geo/creation/creation-template/options");
}
