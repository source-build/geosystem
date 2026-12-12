import Request from "@/utils/request";

export function queryKeywordList(params: any) {
  return Request.GET("/geo/material/keyword/list", params);
}

export function getKeywordDetail(id: string | number) {
  return Request.GET(`/geo/material/keyword/${id}`);
}

export function createKeyword(data: any) {
  return Request.POST("/geo/material/keyword", data);
}

export function updateKeyword(id: string | number, data: any) {
  return Request.PUT(`/geo/material/keyword/${id}`, data);
}

export function deleteKeyword(id: string | number) {
  return Request.DELETE(`/geo/material/keyword/${id}`);
}

export function updateKeywordStatus(id: string | number, status: number) {
  return Request.PATCH(`/geo/material/keyword/${id}/status`, { status });
}

export function queryKeywordOptions() {
  return Request.GET("/geo/material/keyword/options");
}
