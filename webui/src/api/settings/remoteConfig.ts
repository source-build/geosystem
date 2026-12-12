import Request from "@/utils/request";

export function getRemoteConfig(name: string) {
  return Request.GET("/system/settings/remote-config?name=" + name);
}

export function saveRemoteConfig(data: any) {
  return Request.PUT("/system/settings/remote-config", data);
}

export function syncMainStationPrompts() {
  return Request.POST("/system/settings/prompts/sync", {});
}
