import Request from "@/utils/request";

export function queryDictValuesRquest(label: string) {
  return Request.GET(`/system/common/dict/values?label=${label}`);
}

export function queryDictList(params: any) {
  return Request.GET("/system/dict/list", params);
}

export function queryDictValueList(params: any) {
  return Request.GET("/system/dict/value-list", params);
}

export function createDict(params: any) {
  return Request.POST("/system/dict/add", params);
}

export function updateDict(id: any, params: any) {
  return Request.PUT(`/system/dict/put/${id}`, params);
}

export function deleteDict(id: any) {
  return Request.DELETE(`/system/dict/del/${id}`);
}
