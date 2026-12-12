import Request from "@/utils/request";

export function submitAiDistillation(data: {
  keyword: string;
  brand_name: string;
}) {
  return Request.POST("/geo/material/ai-distillation-extension", data);
}

export function queryAiDistillationResult(task_id: string) {
  return Request.GET("/geo/material/ai-distillation-extension/result", {
    task_id,
  });
}
