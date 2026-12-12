import Request from "@/utils/request";

export interface AIConfigTestRequest {
  provider: string;
  api_key?: string;
  base_url: string;
  model: string;
  max_tokens: number;
}

export function testAIConfig(data: AIConfigTestRequest) {
  return Request.POST("/geo/admin/ai-config/test", data);
}

export function getSettingConfig(key: string) {
  return Request.GET("/system/settings/config?key=" + key);
}

export function saveSettingConfig(data: any) {
  return Request.PUT("/system/settings/config", data);
}
