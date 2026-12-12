import Request from "@/utils/request";

export function queryEtcdKeyList(data: any) {
  return Request.POST("/system/etcd/list", data);
}

export function queryEtcdStatus(data: any) {
  return Request.POST("/system/etcd/status", data);
}

export function getEtcdKeyDetail(data: any) {
  return Request.POST("/system/etcd/detail", data);
}

export function updateEtcdKey(data: any) {
  return Request.POST("/system/etcd/update", data);
}
