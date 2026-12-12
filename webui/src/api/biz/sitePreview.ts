import Request from "@/utils/request";

export interface SitePreviewDocument {
  html: string;
  channel: string;
  module_ids: string[];
  page_id: string;
  revision_id: number;
  pages?: { id: string; name: string }[];
}

export const getSiteBuildPreview = (buildId: number, pageId = "") =>
  Request.GET(`/sitebuilder/tenant-user/site/build/preview/${buildId}`, {
    page_id: pageId,
  });

export const getSiteBuildPreviewModule = (
  buildId: number,
  moduleId: string,
  page: number,
) =>
  Request.GET(`/sitebuilder/tenant-user/site/build/preview-module/${buildId}`, {
    module_id: moduleId,
    page,
  });

export const getSiteRefinementPreviewModule = (
  sessionId: number,
  moduleId: string,
  page: number,
) =>
  Request.GET(
    `/sitebuilder/tenant-user/site/refinement/preview-module/${sessionId}`,
    { module_id: moduleId, page },
  );
