import type {
  SiteBuildProgress,
  SiteBuildStatus,
  SiteSpec,
} from "@/api/biz/siteBuilder";

export interface EditorSettings {
  logo_text: string;
  logo_image_key: string;
  favicon_key: string;
  seo_title: string;
  seo_description: string;
  contact_button_text: string;
}

export interface BuildStatusView {
  status: SiteBuildStatus;
  label: string;
  type: "info" | "warning" | "success" | "danger";
}

export const buildStatusViews: Record<SiteBuildStatus, BuildStatusView> = {
  preparing: { status: "preparing", label: "准备构建", type: "warning" },
  settling: { status: "settling", label: "结算中", type: "warning" },
  cancelling: { status: "cancelling", label: "正在取消", type: "warning" },
  queued: { status: "queued", label: "等待构建", type: "info" },
  resolving_context: {
    status: "resolving_context",
    label: "冻结建站资料",
    type: "warning",
  },
  planning: { status: "planning", label: "规划全站创意", type: "warning" },
  generating_spec: {
    status: "generating_spec",
    label: "AI 生成页面",
    type: "warning",
  },
  validating_spec: {
    status: "validating_spec",
    label: "校验页面安全性",
    type: "warning",
  },
  rendering: { status: "rendering", label: "生成静态页面", type: "warning" },
  storing_artifact: {
    status: "storing_artifact",
    label: "保存产物",
    type: "warning",
  },
  completed: { status: "completed", label: "构建完成", type: "success" },
  failed: { status: "failed", label: "构建失败", type: "danger" },
  cancelled: { status: "cancelled", label: "已取消", type: "info" },
};

export function buildProgressLabel(
  build?: SiteBuildProgress & { status: SiteBuildStatus },
): string {
  if (!build || ["completed", "failed", "cancelled"].includes(build.status))
    return "";
  if (!build.current_page && !build.current_operation) return "";
  if (build.status === "cancelling") return "正在停止构建并处理账务";
  if (build.status === "settling") return "页面已保存，正在确认账务";
  if (build.current_operation === "waiting_recovery")
    return "执行中断，等待自动恢复";
  if (!["planning", "generating_spec"].includes(build.status))
    return buildStatusViews[build.status]?.label || "正在处理构建任务";

  const isPlan = build.status === "planning";
  if (!isPlan && (!build.current_page || build.current_page === "__plan__"))
    return "正在准备页面生成";
  const target = isPlan
    ? "全站规划"
    : build.current_page === "home"
      ? "首页"
      : "当前页面";
  const operationLabels: Record<string, string> = {
    pending: `正在准备${target}`,
    calling: `正在生成${target}`,
    response_saved: `${target}响应已保存，正在解析与校验`,
    validated: `${target}已校验并保存`,
  };
  return operationLabels[build.current_operation || ""] || `正在生成${target}`;
}

export function createEmptySiteSpec(): SiteSpec {
  return {
    schema_version: 1,
    theme: { primary_color: "#2563eb", style: "商务简约" },
    pages: [
      {
        id: "home",
        name: "首页",
        path: "/",
        prompt: "",
        blocks: [
          {
            id: "hero",
            type: "hero",
            title: "首屏介绍",
            visible: true,
            prompt: "",
            content: {
              headline: "让价值被看见",
              subheadline: "用清晰的网站介绍企业、产品和服务。",
              button_text: "联系我们",
            },
          },
          {
            id: "features",
            type: "features",
            title: "核心优势",
            visible: true,
            prompt: "",
            content: { items: ["专业服务", "可信赖交付", "持续支持"] },
          },
          {
            id: "cases",
            type: "cases",
            title: "客户案例",
            visible: true,
            prompt: "",
            content: {
              items: [
                {
                  title: "项目案例一",
                  client: "客户名称",
                  image_key: "",
                  description: "展示值得信赖的成果与实践。",
                },
                {
                  title: "项目案例二",
                  client: "客户名称",
                  image_key: "",
                  description: "补充第二个具有代表性的客户案例。",
                },
              ],
            },
          },
          {
            id: "faq",
            type: "faq",
            title: "常见问题",
            visible: true,
            prompt: "",
            content: {
              items: [
                {
                  question: "如何开始合作？",
                  answer: "欢迎通过联系方式与我们沟通需求。",
                },
              ],
            },
          },
          {
            id: "contact",
            type: "contact",
            title: "联系我们",
            visible: true,
            prompt: "",
            content: { phone: "", email: "", address: "", qr_image_key: "" },
          },
        ],
      },
    ],
  };
}
