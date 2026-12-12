import Request from "@/utils/request";

export function queryTopicList(params: any) {
  return Request.GET("/geo/material/topic/list", params);
}

export function getTopicDetail(id: string | number) {
  return Request.GET(`/geo/material/topic/${id}`);
}

export function queryTopicsByIds(ids: number[]) {
  const params = new URLSearchParams();
  ids.forEach((id) => params.append("ids", String(id)));
  return Request.GET("/geo/material/topic/by-ids", params);
}

export function createTopic(data: any) {
  return Request.POST("/geo/material/topic", data);
}

export function updateTopic(id: string | number, data: any) {
  return Request.PUT(`/geo/material/topic/${id}`, data);
}

export function deleteTopic(id: string | number) {
  return Request.DELETE(`/geo/material/topic/${id}`);
}

export function queryTopicOptions(params: any) {
  return Request.GET("/geo/material/topic/options", params);
}
