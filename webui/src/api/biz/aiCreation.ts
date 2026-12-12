import Request from "@/utils/request";

export function createAICreationTask(data: any) {
  return Request.POST("/geo/creation/ai-creation/task", data);
}

export function queryAICreationPricing() {
  return Request.GET("/geo/creation/ai-creation/pricing");
}

export function queryAICreationTaskList(params: any) {
  return Request.GET("/geo/creation/ai-creation/task/list", params);
}

export function queryAICreationTaskOptions() {
  return Request.GET("/geo/creation/ai-creation/task/options");
}
