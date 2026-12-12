import Request from "@/utils/request";

export function getRefinementReviewList(params: any) {
  return Request.GET("/sitebuilder/admin/refinement/review/list", params);
}

export function reviewRefinementCall(id: number, data: any) {
  return Request.POST(`/sitebuilder/admin/refinement/review/call/${id}`, data);
}
