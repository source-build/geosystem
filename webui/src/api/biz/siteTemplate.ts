import Request from "@/utils/request";
import type { SiteDynamicData, SiteSpec, SiteType } from "./siteBuilder";

export type TemplateSource = "system" | "user";
export type TemplateScope =
  "all" | "system" | "user" | "mine" | "favorites" | "manage";
export interface SiteTemplate {
  id: number;
  code: string;
  name: string;
  description: string;
  source: TemplateSource;
  site_type: SiteType;
  primary_color: string;
  visual_style: string;
  status: "draft" | "published" | "offline";
  review_status: "pending" | "approved" | "rejected";
  review_reason?: string;
  version: number;
  cover_url: string;
  screenshots: Array<{ id: number; url: string }>;
  snapshot?: {
    schema_version: number;
    theme: SiteSpec["theme"];
    draft: Pick<SiteSpec, "schema_version" | "pages">;
    dynamic_modules?: SiteDynamicData;
    instructions: string;
  };
  like_count: number;
  favorite_count: number;
  liked: boolean;
  favorited: boolean;
  author?: { id: number; nickname: string; avatar: string };
  creator_user_id: number;
  source_project_id?: number;
  is_owner: boolean;
  available: boolean;
  created_at: string;
  updated_at: string;
}
export interface TemplateQuery {
  page: number;
  page_size: number;
  name?: string;
  site_type?: SiteType | "";
  source?: TemplateSource;
}
export interface SaveTemplatePayload {
  project_id?: number;
  name: string;
  description: string;
  instructions: string;
  cover_key: string;
  screenshot_keys: string[];
  publish: boolean;
  request_key: string;
  version?: number;
}

const base = (admin = false) =>
  `/sitebuilder/${admin ? "admin" : "tenant-user"}/template`;

export function querySiteTemplates(
  query: TemplateQuery,
  scope: TemplateScope = "all",
) {
  const path = scope === "mine" || scope === "favorites" ? scope : "list";
  return Request.GET(`${base(scope === "manage")}/${path}`, {
    ...query,
    source: scope === "system" || scope === "user" ? scope : query.source,
  });
}
export function getSiteTemplate(id: number, admin = false) {
  return Request.GET(`${base(admin)}/detail/${id}`);
}
export function shareSiteTemplate(data: SaveTemplatePayload, admin = false) {
  return Request.POST(`${base(admin)}/share`, data);
}
export function updateSiteTemplate(
  id: number,
  data: SaveTemplatePayload,
  admin = false,
) {
  return Request.PUT(`${base(admin)}/item/${id}`, data);
}
export function setSiteTemplateStatus(
  id: number,
  status: "published" | "offline",
  version: number,
  admin = false,
) {
  return Request.PUT(`${base(admin)}/item/${id}/status`, { status, version });
}
export function importDefaultSiteTemplates() {
  return Request.POST(`${base(true)}/import-defaults`);
}
export function deleteSiteTemplate(id: number, admin = false) {
  return Request.DELETE(`${base(admin)}/item/${id}`);
}
export function setSiteTemplateReaction(
  id: number,
  kind: "like" | "favorite",
  enabled: boolean,
) {
  return enabled
    ? Request.PUT(`${base()}/item/${id}/${kind}`)
    : Request.DELETE(`${base()}/item/${id}/${kind}`);
}
export function useSiteTemplate(
  id: number,
  data: {
    name: string;
    slug: string;
    knowledge_base_id: number;
    request_key: string;
  },
) {
  return Request.POST(`${base()}/item/${id}/use`, data);
}

export function createTemplateRequestKey() {
  return (
    globalThis.crypto?.randomUUID?.() ||
    `template-${Date.now()}-${Math.random().toString(36).slice(2)}`
  );
}
