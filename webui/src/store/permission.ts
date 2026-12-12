import { defineStore } from "pinia";
import router, { routes } from "../router/index";
import { useMenuStore } from "./menu";
import { queryUserMenuList, queryUserButtons } from "@/api/system/menu";
import { isDynamicPattern, matchPath } from "@/utils/pathMatch";

let _bpPromise: Promise<void> = Promise.resolve();

export function waitForButtonPermissions(): Promise<void> {
  return _bpPromise;
}

function getCurrentRoutePath(): string {
  return router.currentRoute.value.path;
}

export interface ButtonPermission {
  name: string;
  describe: string;
}

export type ButtonPermissionMap = Record<string, ButtonPermission[]>;

export const usePermissionStore = defineStore("permission", {
  state: () => ({
    menuIsPull: false as boolean,
    cacheComponentNameList: [] as Array<string>,
    buttonPermissions: {} as ButtonPermissionMap,
  }),
  getters: {
    isSuperAdmin(): boolean {
      return "*" in this.buttonPermissions;
    },
  },
  actions: {
    async pullMenusRequest() {
      const { data: response } = await queryUserMenuList();
      const rows: Array<any> = response.result || [];
      if (response.code != 0) {
        throw response;
      }

      if (rows.length == 0) {
        this.menuIsPull = true;
        return;
      }

      // 意境 AI 使用独立静态路由，不由后台菜单注册。
      const routeAllPathToCompMap = import.meta.glob(
        ["@/views/**/*.vue", "!@/views/auraAI/**/*.vue"],
        { eager: true },
      );
      const enabled = rows.filter((item) => Number(item.status) !== 2);
      const byId = new Map(enabled.map((item) => [item.id, item]));
      const renderableIds = new Set<number>();
      for (const item of enabled) {
        if (item.type !== 2 || !routeAllPathToCompMap[item.path]) continue;

        const ancestors = new Set<number>();
        let current = item;
        while (current && !ancestors.has(current.id)) {
          ancestors.add(current.id);
          if (!current.parent_id) {
            for (const id of ancestors) renderableIds.add(id);
            break;
          }
          current = byId.get(current.parent_id);
        }
      }
      const menus = enabled
        .filter((item) => renderableIds.has(item.id))
        .map((item) => ({ ...item, children: [] }));

      const rootRouteMap: Record<string, string> = {};
      for (const route of routes) {
        if (route.meta?.root && route.path && route.name) {
          rootRouteMap[route.path.replace(/^\//, "")] = String(route.name);
        }
      }
      const defaultParent = "admin";

      let menuStore = useMenuStore();
      menuStore.menus = this.handleSourceRow(menus);
      this.addRouter(
        routeAllPathToCompMap,
        menuStore.menus,
        rootRouteMap,
        defaultParent,
      );

      router.addRoute({
        path: "/:pathMatch(.*)",
        redirect: "/404",
      });

      this.loadButtonPermissions();

      this.menuIsPull = true;
    },

    async loadButtonPermissions() {
      _bpPromise = (async () => {
        try {
          const { data: res } = await queryUserButtons();
          this.buttonPermissions = res.result || {};
        } catch {}
      })();
      await _bpPromise;
    },

    getButtonsByPath(currentPath: string): ButtonPermission[] {
      if (this.buttonPermissions[currentPath]) {
        return this.buttonPermissions[currentPath];
      }

      const keys = Object.keys(this.buttonPermissions);
      for (const pattern of keys) {
        if (isDynamicPattern(pattern) && matchPath(pattern, currentPath)) {
          return this.buttonPermissions[pattern];
        }
      }

      return [];
    },

    hasPermission(permissionName: string, path?: string): boolean {
      if (this.isSuperAdmin) return true;
      const currentPath = path || getCurrentRoutePath();
      const buttons = this.getButtonsByPath(currentPath);
      return buttons.some((btn) => btn.name === permissionName);
    },

    handleSourceRow(source: Array<any>) {
      let children = [];
      for (let i = 0; i < source.length; i++) {
        const item = source[i];
        if (item.parent_id > 0) {
          this.childToParent(item, source);
        } else {
          children.push(item);
        }
      }
      return children;
    },

    handleSourceEqualRow(source: Array<any>) {
      let children = [];
      for (let i = 0; i < source.length; i++) {
        const item = source[i];
        if (item.parent_id > 0) {
          this.childToParent(item, source);
        }
        children.push(item);
      }
      return children;
    },

    childToParent(item: any, source: Array<any>) {
      for (let i = 0; i < source.length; i++) {
        if (source[i].id == item.parent_id) {
          item.pid = source[i].id;
          source[i].children.push(item);
          return;
        }
      }
    },

    addRouter(
      comPMap: Record<string, unknown>,
      array: Array<any>,
      rootRouteMap: Record<string, string>,
      defaultParent: string,
    ) {
      for (let i = 0; i < array.length; i++) {
        const item = array[i];
        if (item.path) {
          const modu: any = comPMap[item.path];
          if (!modu) continue;
          if (item.cache == 1) {
            this.cacheComponentNameList.push(item.route_name);
          }
          const firstSegment = item.addr?.split("/")[1] || "";
          const parentName = rootRouteMap[firstSegment] || defaultParent;

          router.addRoute(parentName, {
            path: item.addr,
            name: item.id,
            component: modu.default,
            meta: {
              title: item.name,
              pid: item.pid || 0,
              icon: item.icon,
              icon_action: item.icon_action,
              icon_type: item.icon_type,
              show: item.show,
              status: item.status,
            },
          });
        }
        if (item.children && item.children.length > 0) {
          this.addRouter(comPMap, item.children, rootRouteMap, defaultParent);
        }
      }
    },
  },
});
