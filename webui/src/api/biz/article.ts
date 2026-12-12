import Request from "@/utils/request";

export function queryArticleList(params: any) {
  return Request.GET("/geo/creation/article/list", params);
}

export function getArticleDetail(id: string | number) {
  return Request.GET(`/geo/creation/article/${id}`);
}

export function getArticleDetailMember(id: string | number) {
  return Request.GET(`/geo/tenant-member/article/${id}`);
}

export function createArticle(data: any) {
  return Request.POST("/geo/creation/article", data);
}

export function updateArticle(id: string | number, data: any) {
  return Request.PUT(`/geo/creation/article/${id}`, data);
}

export function deleteArticle(id: string | number) {
  return Request.DELETE(`/geo/creation/article/${id}`);
}
