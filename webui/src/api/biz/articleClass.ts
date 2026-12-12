import Request from "@/utils/request";

export function queryArticleClassList(params: any) {
  return Request.GET("/geo/creation/article-class/list", params);
}

export function getArticleClassDetail(id: string | number) {
  return Request.GET(`/geo/creation/article-class/${id}`);
}

export function createArticleClass(data: any) {
  return Request.POST("/geo/creation/article-class", data);
}

export function updateArticleClass(id: string | number, data: any) {
  return Request.PUT(`/geo/creation/article-class/${id}`, data);
}

export function deleteArticleClass(id: string | number) {
  return Request.DELETE(`/geo/creation/article-class/${id}`);
}

export function queryArticleClassOptions() {
  return Request.GET("/geo/creation/article-class/options");
}
