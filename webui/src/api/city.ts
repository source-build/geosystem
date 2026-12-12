import Request from "@/utils/request";

export interface OpenCity {
  code: number;
  name: string;
  pinyin: string;
}

export function queryCityListByName(name: string) {
  return Request.GET("/user/adm/city/list/" + name);
}

export function queryCityChildByCode(code: string) {
  return Request.GET("/user/common/biz/city/by-citycode/" + code);
}

export function queryCityListByParentId(code: string) {
  return Request.GET("/user/adm/city/children-list/" + code);
}

export function queryOpenCityList() {
  return Request.GET("/user/common/biz/city/open-list");
}
