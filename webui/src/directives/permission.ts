import type { Directive, DirectiveBinding } from "vue";
import {
  usePermissionStore,
  waitForButtonPermissions,
} from "@/store/permission";

export const vPermission: Directive<HTMLElement, string | string[]> = {
  mounted(el, binding) {
    checkAndRemove(el, binding);
  },
  updated(el, binding) {
    checkAndRemove(el, binding);
  },
};

const processedEls = new WeakSet<HTMLElement>();

function checkAndRemove(
  el: HTMLElement,
  binding: DirectiveBinding<string | string[]>,
) {
  if (!binding.value) return;
  if (processedEls.has(el)) return;
  processedEls.add(el);

  el.style.display = "none";

  waitForButtonPermissions().then(() => {
    const store = usePermissionStore();
    const permissions = Array.isArray(binding.value)
      ? binding.value
      : [binding.value];
    const hasAny = permissions.some((name) => store.hasPermission(name));
    if (hasAny) {
      el.style.display = "";
    } else {
      el.parentNode?.removeChild(el);
    }
  });
}

export function checkPermission(value: string | string[]): boolean {
  const store = usePermissionStore();
  const permissions = Array.isArray(value) ? value : [value];
  return permissions.some((name) => store.hasPermission(name));
}

export async function checkPermissionByFullPath(
  value: string | string[],
): Promise<boolean> {
  await waitForButtonPermissions();
  const store = usePermissionStore();
  const permissions = Array.isArray(value) ? value : [value];
  return permissions.some((perm) => {
    const lastColon = perm.lastIndexOf(":");
    if (lastColon === -1) return false;
    const path = perm.substring(0, lastColon);
    const name = perm.substring(lastColon + 1);
    return store.hasPermission(name, path);
  });
}
