import Request from "@/utils/request";

export function queryCityList(params: any) {
  return Request.GET("/user/adm/city/list", params);
}

export function createCityList(params: any) {
  return Request.POST("/user/adm/city", params);
}

export function updateCityList(params: any) {
  return Request.PUT("/user/adm/city", params);
}

export function setDefaultCity(params: { id: number }) {
  return Request.POST("/user/adm/city/default", params);
}
