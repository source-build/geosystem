import Request from "@/utils/request";

export function queryIpLocation() {
  return Request.GET("/user/common/utils/ip-location");
}
