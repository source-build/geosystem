import Request from "@/utils/request";

export function querySubmissionOrderList(params: any) {
  return Request.GET(
    "/geo/media-release/submission-single-media-order/list",
    params,
  );
}

export function queryTenantMemberSubmissionOrderList(params: any) {
  return Request.GET(
    "/geo/tenant-member/submission-single-media-order/list",
    params,
  );
}

export function claimSubmissionOrder(id: number | string) {
  return Request.POST(
    `/geo/tenant-member/submission-single-media-order/claim/${id}`,
  );
}

export function publishSubmissionOrder(data: {
  id: number | string;
  publish_url: string;
  publish_account?: string;
}) {
  return Request.POST(
    "/geo/tenant-member/submission-single-media-order/publish",
    data,
  );
}

export function queryOrderCounts() {
  return Request.GET("/geo/tenant-member/submission-single-media-order/counts");
}

export function queryPerformance() {
  return Request.GET(
    "/geo/tenant-member/submission-single-media-order/performance",
  );
}

export function queryOrderUserInfo(id: number | string) {
  return Request.GET(
    `/geo/tenant-member/submission-single-media-order/user-info/${id}`,
  );
}

export function refundSubmissionItem(data: {
  id: number | string;
  refund_remark?: string;
}) {
  return Request.POST(
    "/geo/tenant-member/submission-single-media-order/refund-item",
    data,
  );
}

export function refundSubmissionOrder(id: number | string, remark?: string) {
  return Request.POST(
    `/geo/tenant-member/submission-single-media-order/refund/${id}`,
    remark ? { remark } : {},
  );
}
