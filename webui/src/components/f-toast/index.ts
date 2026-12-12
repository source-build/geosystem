import { createVNode, nextTick } from "vue";
import gtoast from "./f-toast.vue";
import { render } from "vue";

let loadingSnackbar: any = null;

interface ToastInstance {
  dom: HTMLElement;
  timer: any;
  id: number;
  offsetHeight: number;
}

let toastInstances: ToastInstance[] = [];
let toastIdCounter = 0;
const TOAST_GAP = 16;
const TOAST_INITIAL_TOP = 50;

export function showToast(
  msg: string,
  type: string = "success",
  duration = 1000 * 2,
) {
  if (type === "loading") {
    return showLoadingToast(msg);
  }

  showMultiToast(msg, type, duration);
}

function showLoadingToast(msg: string) {
  clearAllToasts();

  if (loadingSnackbar) {
    render(null, loadingSnackbar);
    loadingSnackbar = null;
  }

  const divVNode = createVNode("div", { class: "f-toast-container" });
  render(divVNode, document.body);
  const div: any = divVNode.el;

  const comVNode = createVNode(gtoast, { msg, type: "loading" });
  render(comVNode, div);

  loadingSnackbar = div;

  return () => {
    render(null, div);
    loadingSnackbar = null;
  };
}

function showMultiToast(msg: string, type: string, duration: number) {
  const id = toastIdCounter++;

  const container = document.createElement("div");
  container.className = "f-toast-container";
  container.style.cssText = "pointer-events: none;";
  document.body.appendChild(container);

  const comVNode = createVNode(gtoast, { msg, type });
  render(comVNode, container);

  if (msg && duration > 0) {
    let dr = (msg.length / 300) * 60 * 1000;
    if (dr > 1000 * 2) {
      duration = dr;
    }
  }

  const instance: ToastInstance = {
    dom: container,
    timer: null,
    id,
    offsetHeight: 0,
  };

  toastInstances.push(instance);

  nextTick(() => {
    const toastElement = container.querySelector(
      ".f-success-toast, .f-fail-toast",
    ) as HTMLElement;
    if (!toastElement) {
      removeToastInstance(id);
      return;
    }

    instance.offsetHeight = toastElement.offsetHeight;

    const topPosition = getToastTop(instance);
    toastElement.style.top = `${topPosition}px`;

    if (duration > 0) {
      instance.timer = setTimeout(() => {
        removeToastInstance(id);
      }, duration);
    }
  });
}

function getToastTop(targetInstance: ToastInstance): number {
  let top = TOAST_INITIAL_TOP;

  for (const instance of toastInstances) {
    if (instance.id === targetInstance.id) {
      break;
    }
    top += instance.offsetHeight + TOAST_GAP;
  }

  return top;
}

function removeToastInstance(id: number) {
  const index = toastInstances.findIndex((item) => item.id === id);
  if (index === -1) return;

  const instance = toastInstances[index];

  if (instance.timer) {
    clearTimeout(instance.timer);
  }

  render(null, instance.dom);
  instance.dom.remove();

  toastInstances.splice(index, 1);

  updateAllToastPositions();
}

function updateAllToastPositions() {
  let top = TOAST_INITIAL_TOP;
  toastInstances.forEach((instance) => {
    const toastElement = instance.dom.querySelector(
      ".f-success-toast, .f-fail-toast",
    ) as HTMLElement;
    if (toastElement) {
      toastElement.style.top = `${top}px`;
      top += instance.offsetHeight + TOAST_GAP;
    }
  });
}

function clearAllToasts() {
  const instances = [...toastInstances];
  instances.forEach((instance) => {
    if (instance.timer) {
      clearTimeout(instance.timer);
    }
    render(null, instance.dom);
    instance.dom.remove();
  });

  toastInstances = [];
}

export function showToastOk(msg: string = "操作成功") {
  hideLoading();
  showToast(msg, "success");
}

export function showToastSuccess(msg: string = "操作成功") {
  hideLoading();
  showToast(msg, "success");
}

export function showToastFail(msg: string = "操作失败") {
  hideLoading();
  showToast(msg, "fail");
}

export function showToastError(msg: string = "操作失败") {
  hideLoading();
  showToast(msg, "fail");
}

export function showLoading(msg: string = "加载中...") {
  showToast(msg, "loading");
}

export function hideLoading() {
  if (loadingSnackbar != null) {
    render(null, loadingSnackbar);
    loadingSnackbar = null;
  }
}
