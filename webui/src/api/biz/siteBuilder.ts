import Request from "@/utils/request";

export type SiteType = "company" | "product" | "solution";

export type SiteBuildStatus =
  | "preparing"
  | "settling"
  | "cancelling"
  | "queued"
  | "resolving_context"
  | "planning"
  | "generating_spec"
  | "validating_spec"
  | "rendering"
  | "storing_artifact"
  | "completed"
  | "failed"
  | "cancelled";

export type SiteBlockType =
  | "hero"
  | "features"
  | "cta"
  | "richText"
  | "gallery"
  | "video"
  | "cases"
  | "stats"
  | "quote"
  | "logoWall"
  | "team"
  | "timeline"
  | "faq"
  | "contact";

export interface SiteBlock {
  id: string;
  type: SiteBlockType;
  title: string;
  visible: boolean;
  prompt: string;
  theme_color?: string;
  content: Record<string, any>;
}

export interface SitePage {
  id: string;
  name: string;
  path: string;
  prompt: string;
  blocks: SiteBlock[];
}

export interface SiteSpec {
  schema_version: 1;
  theme: {
    primary_color: string;
    style: string;
  };
  pages: SitePage[];
}

export type SiteDynamicModuleType = "carousel" | "article_list";

export interface SiteDynamicModule {
  id: string;
  type: SiteDynamicModuleType;
  visible: boolean;
  prompt: string;
  placement: {
    type: "page_start" | "page_end" | "before_block" | "after_block";
    block_id?: string;
  };
  config: {
    carousel_group_id?: number;
    category_id?: number;
    page_size?: number;
    pagination?: boolean;
  };
}

export interface SiteDynamicData {
  schema_version: 1;
  pages: Array<{ page_id: string; modules: SiteDynamicModule[] }>;
}

export interface SiteProject {
  id: number;
  name: string;
  slug: string;
  site_type: SiteType;
  template_code: string;
  source_template_id?: number;
  template_dynamic_data?: string | SiteDynamicData;
  template_name?: string;
  template_source?: "system" | "user";
  knowledge_base_id?: number;
  root_project_id?: number | null;
  city_station_count?: number;
  published_city_station_count?: number;
  current_revision_id?: number;
  published_revision_id?: number | null;
  publication_url?: string;
  version?: number;
  published_version?: number | null;
  page_count?: number;
  block_count?: number;
  logo_text?: string;
  logo_image_key?: string;
  logo_image_url?: string;
  favicon_key?: string;
  favicon_url?: string;
  media_preview_urls?: Record<string, string>;
  seo_title?: string;
  seo_description?: string;
  contact_button_text?: string;
  primary_color?: string;
  visual_style?: string;
  draft_data?: string | Record<string, any>;
  dynamic_data?: string | SiteDynamicData;
  created_at: string;
  updated_at: string;
}

export interface SiteRevisionSummary {
  id: number;
  build_id: number;
  version: number;
  source_type: string;
  change_summary: string;
  created_at: string;
}

export interface SiteRevision extends SiteRevisionSummary {
  project_id: number;
  site_spec: SiteSpec;
  dynamic_data?: SiteDynamicData;
  site_settings: Record<string, any>;
  source_refs: any[];
}

export interface SiteBuildEvent {
  id: number;
  status: SiteBuildStatus;
  message: string;
  created_at: string;
}

export type SiteBuildBillingStatus =
  | "free"
  | "pre_deducting"
  | "pre_deducted"
  | "settling"
  | "consuming"
  | "consumed"
  | "refunding"
  | "refunded";

export interface SiteBuildProgress {
  total_pages?: number;
  saved_pages?: number;
  current_page?: string;
  current_operation?: string;
  recovery_count?: number;
  resume_expires_at?: string;
  can_resume?: boolean;
  resume_block_reason?: string;
  resume_from_build_id?: number;
}

export interface SiteBuild extends SiteBuildProgress {
  id: number;
  project_id: number;
  status: SiteBuildStatus;
  error_code?: string;
  error_message?: string;
  deduct_amount: number;
  billing_status: SiteBuildBillingStatus;
  billing_error?: string;
  created_at: string;
  updated_at: string;
}

export interface SiteArtifact {
  id: number;
  build_id: number;
  artifact_type: string;
  storage_key: string;
  access_url: string;
  checksum: string;
  created_at: string;
}

export interface CreateSiteProjectPayload {
  name: string;
  slug: string;
  site_type: SiteType;
  template_code?: string;
  knowledge_base_id?: number;
  logo_text?: string;
  logo_image_key?: string;
  favicon_key?: string;
  seo_title?: string;
  seo_description?: string;
  contact_button_text?: string;
  primary_color?: string;
  visual_style?: string;
  draft_data?: Record<string, any>;
  dynamic_data?: SiteDynamicData;
}

export interface UpdateSiteProjectPayload {
  name: string;
  site_type: SiteType;
  template_code: string;
  logo_text: string;
  logo_image_key: string;
  favicon_key: string;
  seo_title: string;
  seo_description: string;
  contact_button_text: string;
  primary_color: string;
  visual_style: string;
  draft_data: Record<string, any>;
  dynamic_data?: SiteDynamicData;
}

export interface CreateSiteBuildPayload {
  knowledge_base_id?: number;
  requested_instructions?: string;
}

export interface CityProfile {
  schema_version?: number;
  positioning?: string;
  overview?: string;
  audience?: string;
  advantages?: string;
  service_areas?: string;
  service_methods?: string;
  service_hours?: string;
  response_time?: string;
  services?: Array<{ name: string; description: string; audience: string }>;
  outlets?: Array<{
    name: string;
    district: string;
    address: string;
    business_hours: string;
    phone: string;
    description: string;
  }>;
  team?: Array<{ name: string; role: string; description: string }>;
  cases?: Array<{
    title: string;
    industry: string;
    background: string;
    approach: string;
    result: string;
  }>;
  events?: Array<{ title: string; date: string; description: string }>;
  certifications?: Array<{ name: string; scope: string; description: string }>;
  contact?: {
    phone: string;
    email: string;
    wechat: string;
    address: string;
    notes: string;
  };
  faqs?: Array<{ question: string; answer: string }>;
}

export function emptyCityProfile(): CityProfile {
  return {
    schema_version: 1,
    services: [],
    outlets: [],
    team: [],
    cases: [],
    events: [],
    certifications: [],
    contact: { phone: "", email: "", wechat: "", address: "", notes: "" },
    faqs: [],
  };
}

export interface CityStation {
  id: number;
  project_id: number;
  project_name: string;
  city_code: number;
  city_name: string;
  city_slug: string;
  profile: CityProfile;
  version?: number | null;
  current_revision_id?: number | null;
  published_revision_id?: number | null;
  build_status?: SiteBuildStatus | null;
  publication_url: string;
}

export function createCityStations(rootProjectId: number, cities: any[]) {
  return Request.POST(
    `/sitebuilder/tenant-user/site/city/create/${rootProjectId}`,
    { cities },
  );
}

export function queryCityStations(rootProjectId: number) {
  return Request.GET(
    `/sitebuilder/tenant-user/site/city/list/${rootProjectId}`,
  );
}

export function updateCityStation(stationId: number, profile: any) {
  return Request.PUT(`/sitebuilder/tenant-user/site/city/edit/${stationId}`, {
    profile,
  });
}

export function createSiteProject(data: CreateSiteProjectPayload) {
  return Request.POST("/sitebuilder/tenant-user/site/project/create", data);
}

export function querySiteProjectList(params: {
  name?: string;
  page?: number;
  page_size?: number;
}) {
  return Request.GET("/sitebuilder/tenant-user/site/project/list", params);
}

export function getSiteProjectDetail(id: number) {
  return Request.GET(`/sitebuilder/tenant-user/site/project/detail/${id}`);
}

export function deleteSiteProject(id: number) {
  return Request.DELETE(`/sitebuilder/tenant-user/site/project/delete/${id}`);
}

export function updateSiteProject(id: number, data: UpdateSiteProjectPayload) {
  return Request.PUT(`/sitebuilder/tenant-user/site/project/edit/${id}`, data);
}

export interface SitePublication {
  published: boolean;
  published_revision_id: number | null;
  published_build_id: number | null;
  published_version: number | null;
  publication_url: string;
}

export function getSitePublication(projectId: number) {
  return Request.GET(
    `/sitebuilder/tenant-user/site/project/publication/${projectId}`,
  );
}

export function publishSiteRevision(projectId: number, revisionId: number) {
  return Request.POST(
    `/sitebuilder/tenant-user/site/project/publish/${projectId}`,
    { revision_id: revisionId },
  );
}

export function unpublishSite(projectId: number) {
  return Request.POST(
    `/sitebuilder/tenant-user/site/project/unpublish/${projectId}`,
  );
}

export function getSiteBuildQuote(projectId: number) {
  return Request.GET(`/sitebuilder/tenant-user/site/build/quote/${projectId}`);
}

export function createSiteBuild(
  projectId: number,
  data: CreateSiteBuildPayload,
  idempotencyKey: string,
) {
  return Request.POST(
    `/sitebuilder/tenant-user/site/build/publish/${projectId}`,
    data,
    undefined,
    {
      "Idempotency-Key": idempotencyKey,
    },
  );
}

export function retrySiteBuild(id: number, idempotencyKey: string) {
  return Request.POST(
    `/sitebuilder/tenant-user/site/build/retry/${id}`,
    undefined,
    undefined,
    {
      "Idempotency-Key": idempotencyKey,
    },
  );
}

export function settleSiteBuild(id: number) {
  return Request.POST(`/sitebuilder/tenant-user/site/build/settle/${id}`);
}

export function cancelSiteBuild(id: number) {
  return Request.POST(`/sitebuilder/tenant-user/site/build/cancel/${id}`);
}

export function querySiteRevisionList(projectId: number) {
  return Request.GET(
    `/sitebuilder/tenant-user/site/revision/list/${projectId}`,
  );
}

export function getSiteRevisionDetail(id: number) {
  return Request.GET(`/sitebuilder/tenant-user/site/revision/detail/${id}`);
}

export function getSiteBuildDetail(id: number) {
  return Request.GET(`/sitebuilder/tenant-user/site/build/detail/${id}`);
}

export function querySiteArtifactList(projectId: number) {
  return Request.GET(
    `/sitebuilder/tenant-user/site/build/artifact/list/${projectId}`,
  );
}

export interface SiteBuildHistoryItem extends SiteBuildProgress {
  id: number;
  status: SiteBuildStatus;
  version?: number;
  revision_id?: number;
  is_published?: boolean;
  deduct_amount: number;
  billing_status: SiteBuildBillingStatus;
  billing_error?: string;
  error_message?: string;
  page_count?: number;
  created_at: string;
}

export function querySiteBuildHistory(projectId: number) {
  return Request.GET(`/sitebuilder/tenant-user/site/build/list/${projectId}`);
}

export function downloadBuildZip(buildId: number) {
  return Request.DOWNLOAD(
    `/sitebuilder/tenant-user/site/build/download/${buildId}`,
  );
}

export interface SiteRefinementPage {
  page_id: string;
  storage_path: string;
  modified: boolean;
  content_checksum: string;
}

export interface SiteRefinementTurn {
  id: number;
  prompt: string;
  response: string;
  status: "queued" | "running" | "completed" | "failed";
  error_message: string;
  created_at: string;
}

export interface SiteRefinementSession {
  id: number;
  project_id: number;
  base_revision_id: number;
  base_is_current: boolean;
  status:
    | "active"
    | "running"
    | "billing_pending"
    | "confirming"
    | "confirming_running"
    | "cleanup_pending"
    | "stale"
    | "confirmed"
    | "discarded";
  prompt_tokens: number;
  completion_tokens: number;
  total_tokens: number;
  deduct_amount: number;
  confirmed_revision_id?: number | null;
  error_message: string;
}

export interface SiteRefinementDetail {
  session: SiteRefinementSession;
  pages: SiteRefinementPage[];
  turns: SiteRefinementTurn[];
}

export interface SiteRefinementHistoryItem {
  id: number;
  status: SiteRefinementSession["status"];
  base_revision_id: number;
  total_tokens: number;
  deduct_amount: number;
  created_at: string;
  updated_at: string;
}

const refinementPath = "/sitebuilder/tenant-user/site/refinement/session";

export function listSiteRefinementSessions(
  projectId: number,
  page: number,
  pageSize = 20,
) {
  return Request.GET(
    `/sitebuilder/tenant-user/site/refinement/history/${projectId}`,
    { page, page_size: pageSize },
  );
}

export function createSiteRefinementSession(projectId: number) {
  return Request.POST(refinementPath, { project_id: projectId });
}

export function getSiteRefinementSession(sessionId: number) {
  return Request.GET(`${refinementPath}/${sessionId}`);
}

export function createSiteRefinementTurn(
  sessionId: number,
  prompt: string,
  idempotencyKey: string,
) {
  return Request.POST(`${refinementPath}/${sessionId}/turn`, {
    prompt,
    idempotency_key: idempotencyKey,
  });
}

export function getSiteRefinementPage(sessionId: number, pageId: string) {
  return Request.GET(
    `${refinementPath}/${sessionId}/page/${encodeURIComponent(pageId)}`,
  );
}

export function confirmSiteRefinement(sessionId: number) {
  return Request.POST(`${refinementPath}/${sessionId}/confirm`);
}

export function settleSiteRefinement(sessionId: number) {
  return Request.POST(`${refinementPath}/${sessionId}/settle`);
}

export function discardSiteRefinement(sessionId: number) {
  return Request.POST(`${refinementPath}/${sessionId}/discard`);
}
