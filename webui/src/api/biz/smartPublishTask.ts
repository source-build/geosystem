import Request from "@/utils/request";

export function createSmartPublishTask(data: {
  name: string;
  idempotency_key: string;
  group_id: number;
  article_class_id: number;
  start_time: string;
  end_time: string;
  daily_count: number;
  total_budget: number;
  dedup?: boolean;
  remark?: string;
}) {
  return Request.POST("/geo/media-release/smart-publish-task", data);
}

export function querySmartPublishTaskList(params: {
  page: number;
  page_size: number;
  status?: number;
}) {
  return Request.GET("/geo/media-release/smart-publish-task/list", params);
}

export function getSmartPublishTaskDetail(id: number | string) {
  return Request.GET(`/geo/media-release/smart-publish-task/detail/${id}`);
}

export function cancelSmartPublishTask(
  id: number | string,
  data: { cancel_reason?: string } = {},
) {
  return Request.POST(`/geo/media-release/smart-publish-task/cancel/${id}`, data);
}

export function queryActiveSmartPublishTaskList() {
  return Request.GET("/geo/tenant-member/smart-publish-task/active");
}

export function queryMineSmartPublishTaskList() {
  return Request.GET("/geo/tenant-member/smart-publish-task/mine");
}

export function claimSmartPublishTask(id: number | string) {
  return Request.POST(`/geo/tenant-member/smart-publish-task/claim/${id}`);
}

export function releaseSmartPublishTask(id: number | string) {
  return Request.POST(`/geo/tenant-member/smart-publish-task/release/${id}`);
}

export function getSmartPublishTaskPool(id: number | string) {
  return Request.GET(`/geo/tenant-member/smart-publish-task/pool/${id}`);
}

export function publishSmartPublishTaskItem(
  id: number | string,
  data: {
    article_id: number;
    media_id: number;
    publish_url: string;
    publish_account?: string;
  },
) {
  return Request.POST(
    `/geo/tenant-member/smart-publish-task/publish/${id}`,
    data,
  );
}

export function querySmartPublishTaskItemList(
  id: number | string,
  params: { page: number; page_size: number },
) {
  return Request.GET(
    `/geo/tenant-member/smart-publish-task/items/${id}`,
    params,
  );
}
