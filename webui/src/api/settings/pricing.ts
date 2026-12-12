import Request from "@/utils/request";

export function syncTenantPricing(data: any) {
  return Request.PUT("/user/adm/tenant-pricing/sync", data);
}

export function getTenantPricing() {
  return Request.GET("/user/tenant/pricing/info");
}

export function getSystemFloorPrice() {
  return Request.GET("/user/tenant/pricing/system");
}

export function updateTenantPricing(data: any) {
  return Request.PUT("/user/tenant/pricing/update", data);
}
