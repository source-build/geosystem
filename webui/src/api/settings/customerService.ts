import Request from "@/utils/request";

export function getCustomerServiceInfo() {
  return Request.GET("/system/customer-service/info");
}

export function saveCustomerServiceInfo(data: any) {
  return Request.POST("/system/customer-service/save", data);
}
