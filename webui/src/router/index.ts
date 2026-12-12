import { createRouter, createWebHistory } from "vue-router";
import { hasUserInfo } from "../utils/auth";
import { usePermissionStore } from "../store/permission";
import { useMenuStore } from "@/store/menu";
import nprogress from "nprogress";
import "nprogress/nprogress.css";

nprogress.configure({ showSpinner: false });

export const routes: any = [
  {
    path: "/",
    redirect: "/admin/dashboard",
  },
  {
    path: "/login",
    name: "login",
    meta: { title: "登录" },
    component: async () => await import("@/views/common/tenantLogin/index.vue"),
  },
  {
    path: "/sl",
    name: "sl",
    meta: { title: "登录" },
    component: async () => await import("@/views/common/login/index.vue"),
  },
  {
    path: "/admin",
    name: "admin",
    meta: { title: "后台管理系统", root: true },
    component: async () => await import("@/layout/index.vue"),
    children: [
      {
        path: "media-resources-settings",
        name: "media-resources-settings",
        redirect: "/admin/settings/media-resources",
      },
      {
        path: "dashboard",
        name: "dashboard",
        meta: { title: "仪表盘" },
        component: async () => await import("@/views/dashboard/index.vue"),
      },
    ],
  },
  {
    path: "/biz",
    name: "biz",
    meta: { title: "后台管理系统", root: true },
    component: async () => await import("@/layout/index.vue"),
    children: [
      {
        path: "material/knowledgeBase/editor",
        name: "knowledge-base-editor",
        meta: { title: "知识库编辑" },
        component: () => import("@/views/biz/material/knowledgeBase/editor.vue"),
      },
      {
        path: "media-resources",
        name: "media-resources",
        meta: { title: "媒体资源" },
        component: () => import("@/views/biz/mediaRelease/providerMediaList/index.vue"),
      },
      {
        path: "sitebuilder/content/:projectId",
        name: "sitebuilder-content",
        meta: { title: "站点内容管理" },
        component: async () =>
          await import("@/views/biz/sitebuilder/content/index.vue"),
      },
      {
        path: "sitebuilder/analytics/:projectId",
        name: "sitebuilder-analytics",
        meta: { title: "站点访问统计" },
        component: async () =>
          await import("@/views/biz/sitebuilder/analytics/index.vue"),
      },
      {
        path: "sitebuilder/refinement/:projectId",
        name: "sitebuilder-refinement",
        meta: { title: "AI 站点优化" },
        component: async () =>
          await import("@/views/biz/sitebuilder/refinement/index.vue"),
      },
    ],
  },
  {
    path: "/aura",
    name: "aura",
    meta: { title: "意境 AI" },
    component: () => import("@/layout/auraAI/index.vue"),
    redirect: { name: "aura-workspace" },
    children: [
      {
        path: "workspace",
        name: "aura-workspace",
        meta: { title: "AI 创作工作台" },
        component: () => import("@/views/auraAI/workspace/index.vue"),
      },
      {
        path: "product-showcase",
        name: "aura-product-showcase",
        meta: { title: "AI 商品套图" },
        component: () => import("@/views/auraAI/productShowcase/index.vue"),
      },
      {
        path: "fashion-showcase",
        name: "aura-fashion-showcase",
        meta: { title: "AI 服饰套图" },
        component: () => import("@/views/auraAI/fashionShowcase/index.vue"),
      },
      {
        path: "works",
        name: "aura-works",
        meta: { title: "我的作品" },
        component: () => import("@/views/auraAI/works/index.vue"),
      },
      {
        path: "compute",
        name: "aura-compute",
        meta: { title: "算力中心" },
        component: () => import("@/views/auraAI/compute/index.vue"),
      },
      {
        path: "preview/:capability?",
        name: "aura-preview",
        meta: { title: "完整版能力预览" },
        component: () => import("@/views/auraAI/placeholder.vue"),
      },
    ],
  },
  {
    path: "/404",
    name: "404",
    meta: { title: "" },
    component: () => import("@/views/error/404.vue"),
  },
  {
    path: "/:pathMatch(.*)",
    name: "notFound",
    hidden: true,
    redirect: "/404",
  },
];

const openRouters = ["/login", "/sl"];

const router: any = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes,
});

router.beforeEach(async (to: any, from: any, next: any) => {
  nprogress.start();

  if (openRouters.some((e) => e == to.path)) {
    next();
    document.querySelector(".loader-container")?.remove();
    return;
  }

  if (to.meta?.title && to.name != "404") {
    document.title = import.meta.env.VITE_APP_NAME + "｜" + to.meta.title;
  }

  const paths = to.path.split("/");
  const rootSegment = paths[1] || "";
  const isRootRoute = routes.some(
    (r: any) => r.meta?.root && r.path === `/${rootSegment}`,
  );
  if (isRootRoute) {
    useMenuStore().selectTagHandler(
      to.path,
      to.fullPath,
      to.meta?.title || String(to.name),
      to.meta,
    );
  }

  const store = usePermissionStore();
  try {
    if (!hasUserInfo()) {
      next({ path: `/login?redirect=${to.path}`, replace: true });
      return;
    }

    if (!store.menuIsPull) {
      await store.pullMenusRequest();

      document.querySelector(".loader-container")?.remove();

      if (to.path == "/404" && to.redirectedFrom) {
        next({
          path: to.redirectedFrom.fullPath,
          query: to.redirectedFrom.query,
          replace: true,
        });
      } else {
        next({ ...to, replace: true });
      }
      return;
    }
  } catch (error: any) {
    showToastFail(error.err_msg || error);
    next({ path: `/login`, replace: true });
    return;
  }

  next();
});

router.afterEach(() => {
  nprogress.done();
});

export default router;
