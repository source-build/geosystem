import type { App } from "vue";
import { vPermission } from "./permission";

export function installDirectives(app: App) {
  app.directive("permission", vPermission);
}
