import Request from "@/utils/request";

export function getUserCloudSpace() {
  return Request.GET("/user/material/cloud/space");
}
