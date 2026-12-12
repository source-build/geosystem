import Request from "@/utils/request";

export const knowledgeModuleTypes = {
  brand: "品牌介绍",
  product: "产品服务",
  features: "产品特点",
  story: "品牌故事",
  pain_points: "用户痛点",
  trust: "信任背书",
  case: "客户案例",
  faq: "常见问答",
  directions: "创作方向",
  copywriting: "文案类型",
  custom: "自定义",
} as const;

export function knowledgeModuleTypeLabel(type: string) {
  return knowledgeModuleTypes[type as keyof typeof knowledgeModuleTypes] || type || "知识模块";
}

export const knowledgeBaseEditorPath = "/biz/material/knowledgeBase/editor";

export interface KnowledgeSection {
  id: string;
  kind: "company" | "brand" | "product" | "case" | "custom";
  title: string;
}

export interface KnowledgeImage {
  key: string;
  name: string;
  url?: string;
}

export interface KnowledgeModule {
  id: string;
  type: string;
  title: string;
  content: string;
  images: KnowledgeImage[];
  section?: KnowledgeSection;
}

export type KnowledgeModuleDetail = KnowledgeModule;

export interface KnowledgeBaseWrite {
  name: string;
  company_name: string;
  brand_name: string;
  brand_keywords: string[];
  creation_directions: string[];
  copywriting_types: string[];
  modules: KnowledgeModule[];
}

/** 知识库详情沿用逗号分隔的字段；创作快照及复制内容使用数组。 */
export function parseWritingOptions(input: unknown): string[] {
  const values = typeof input === "string" ? input.split(",") : Array.isArray(input) ? input : [];
  return [...new Set(values.filter((value): value is string => typeof value === "string").map((value) => value.trim()).filter(Boolean))];
}

export interface KnowledgeBaseOption {
  id: number;
  label: string;
}

/** 知识库分页列表 */
export function queryKnowledgeBaseList(params: any) {
  return Request.GET("/geo/material/knowledge-base/list", params);
}

/** 知识库详情 */
export function getKnowledgeBaseDetail(id: string | number) {
  return Request.GET(`/geo/material/knowledge-base/${id}`);
}

/** 新增模块化知识库（品牌命中词传数组） */
export function createKnowledgeBase(data: KnowledgeBaseWrite) {
  return Request.POST("/geo/material/knowledge-base", data);
}

/** 编辑模块化知识库 */
export function updateKnowledgeBase(id: string | number, data: KnowledgeBaseWrite) {
  return Request.PUT(`/geo/material/knowledge-base/${id}`, data);
}

/** 删除知识库 */
export function deleteKnowledgeBase(id: string | number) {
  return Request.DELETE(`/geo/material/knowledge-base/${id}`);
}

/** 知识库选项（id、label，不分页） */
export function queryKnowledgeBaseOptions() {
  return Request.GET("/geo/material/knowledge-base/options");
}
