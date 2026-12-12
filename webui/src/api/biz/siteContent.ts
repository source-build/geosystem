import Request from "@/utils/request";

const base = "/sitebuilder/tenant-user/site";

export interface SiteContentOption {
  id: number;
  name: string;
}
export interface SiteContentGroup extends SiteContentOption {
  sort_order: number;
  archived?: boolean;
  created_at?: string;
}
export interface SiteCarouselItem {
  id?: number;
  title: string;
  image_key: string;
  image_url?: string;
  media_type?: "image" | "video";
  video_key?: string;
  video_url?: string;
  media_state?: string;
  link_url: string;
  sort_order: number;
  enabled: boolean;
}
export interface SiteArticlePayload {
  id?: number;
  category_id: number;
  title: string;
  summary: string;
  cover_key: string;
  markdown: string;
  seo_title: string;
  seo_description: string;
}
export interface SiteArticle extends SiteArticlePayload {
  id: number;
  cover_url?: string;
  media_state?: string;
  status: "draft" | "published" | "offline";
  published_snapshot?: Record<string, any>;
  published_at?: string;
  updated_at?: string;
}

export function listCarouselGroups(projectId: number, page = 1, pageSize = 20) {
  return Request.GET(`${base}/carousel/group/list/${projectId}`, {
    page,
    page_size: pageSize,
  });
}
export function carouselGroupOptions(projectId: number) {
  return Request.GET(`${base}/carousel/group/options/${projectId}`);
}
export function saveCarouselGroup(
  projectId: number,
  data: { id?: number; name: string; sort_order: number },
) {
  return Request.POST(`${base}/carousel/group/save/${projectId}`, data);
}
export function archiveCarouselGroup(id: number) {
  return Request.PUT(`${base}/carousel/group/archive/${id}`);
}
export function listCarouselItems(groupId: number, page = 1, pageSize = 20) {
  return Request.GET(`${base}/carousel/item/list/${groupId}`, {
    page,
    page_size: pageSize,
  });
}
export function saveCarouselItem(groupId: number, data: SiteCarouselItem) {
  return Request.POST(`${base}/carousel/item/save/${groupId}`, data);
}
export function sortCarouselItems(
  groupId: number,
  beforeIds: number[],
  afterIds: number[],
) {
  return Request.PUT(`${base}/carousel/item/sort/${groupId}`, {
    before_ids: beforeIds,
    after_ids: afterIds,
  });
}
export function deleteCarouselItem(id: number) {
  return Request.PUT(`${base}/carousel/item/delete/${id}`);
}
export function listArticleCategories(
  projectId: number,
  page = 1,
  pageSize = 20,
) {
  return Request.GET(`${base}/article/category/list/${projectId}`, {
    page,
    page_size: pageSize,
  });
}
export function articleCategoryOptions(projectId: number) {
  return Request.GET(`${base}/article/category/options/${projectId}`);
}
export function saveArticleCategory(
  projectId: number,
  data: { id?: number; name: string; sort_order: number },
) {
  return Request.POST(`${base}/article/category/save/${projectId}`, data);
}
export function archiveArticleCategory(id: number) {
  return Request.PUT(`${base}/article/category/archive/${id}`);
}
export function listSiteArticles(
  projectId: number,
  params: {
    page: number;
    page_size: number;
    title?: string;
    category_id?: number;
    status?: string;
  },
) {
  const { title, ...query } = params;
  return Request.GET(`${base}/article/list/${projectId}`, {
    ...query,
    name: title,
  });
}
export function getSiteArticle(id: number) {
  return Request.GET(`${base}/article/detail/${id}`);
}
export function saveSiteArticle(projectId: number, data: SiteArticlePayload) {
  return Request.POST(`${base}/article/save/${projectId}`, data);
}
export function publishSiteArticle(id: number) {
  return Request.POST(`${base}/article/publish/${id}`);
}
export function reconcileCarouselMedia(id: number) {
  return Request.POST(`${base}/carousel/item/media/reconcile/${id}`);
}
export function reconcileArticleMedia(id: number) {
  return Request.POST(`${base}/article/media/reconcile/${id}`);
}
export function unpublishSiteArticle(id: number) {
  return Request.POST(`${base}/article/unpublish/${id}`);
}
