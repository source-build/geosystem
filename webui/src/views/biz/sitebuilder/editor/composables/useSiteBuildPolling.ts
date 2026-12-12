import { computed, onBeforeUnmount, ref, watch, type Ref } from "vue";
import {
  getSiteBuildDetail,
  type SiteBuild,
  type SiteBuildEvent,
} from "@/api/biz/siteBuilder";

const lastBuildKey = (projectId: number) =>
  `sitebuilder:last-build:${projectId}`;

export function useSiteBuildPolling(
  projectId: Ref<number>,
  onTerminal?: () => void,
) {
  const build = ref<SiteBuild>();
  const events = ref<SiteBuildEvent[]>([]);
  const buildLoading = ref(false);
  const pollingError = ref("");
  const trackedBuildId = ref<number>();
  let timer: number | undefined;
  let generation = 0;
  let failures = 0;
  let notifiedState = "";
  const storageKey = computed(() => lastBuildKey(projectId.value));
  const isTerminal = (status?: string) =>
    ["completed", "failed", "cancelled"].includes(status || "");
  const hasPendingBilling = (value: SiteBuild) =>
    !["free", "consumed", "refunded"].includes(value.billing_status);

  const persist = () => {
    if (!build.value) return;
    try {
      sessionStorage.setItem(
        storageKey.value,
        JSON.stringify({ build: build.value, events: events.value }),
      );
    } catch {}
  };

  const stopPolling = () => {
    generation++;
    if (timer) window.clearTimeout(timer);
    timer = undefined;
    buildLoading.value = false;
  };

  const restore = () => {
    try {
      const raw = sessionStorage.getItem(storageKey.value);
      if (!raw) return false;
      const saved = JSON.parse(raw);
      if (!saved.build?.id || saved.build.project_id !== projectId.value)
        return false;
      build.value = saved.build;
      events.value = Array.isArray(saved.events) ? saved.events : [];
      trackedBuildId.value = saved.build.id;
      return true;
    } catch {
      return false;
    }
  };

  const clear = () => {
    stopPolling();
    try {
      sessionStorage.removeItem(storageKey.value);
    } catch {}
    build.value = undefined;
    events.value = [];
    trackedBuildId.value = undefined;
    pollingError.value = "";
  };

  async function loadBuild(buildId: number, current: number, polling = false) {
    if (current !== generation) return;
    if (!polling) buildLoading.value = true;
    try {
      const { data: response } = await getSiteBuildDetail(buildId);
      if (current !== generation) return;
      if (response.code !== 0 || !response.result?.build?.id) throw response;
      build.value = response.result.build;
      events.value = response.result.events || [];
      failures = 0;
      pollingError.value = "";
      persist();
      const value = build.value!;
      if (isTerminal(value.status) || value.status === "settling") {
        const state = `${value.id}:${value.status}:${value.billing_status}`;
        if (state !== notifiedState) {
          notifiedState = state;
          onTerminal?.();
        }
      }
      if (!isTerminal(value.status) || hasPendingBilling(value)) {
        const delay =
          isTerminal(value.status) || value.status === "settling"
            ? 30000
            : 4000;
        timer = window.setTimeout(
          () => void loadBuild(buildId, current, true),
          delay,
        );
      }
    } catch (error: any) {
      if (current !== generation) return;
      failures++;
      pollingError.value =
        failures <= 4
          ? "状态查询暂时失败，正在自动重连；构建任务仍在后台运行。"
          : error?.err_msg ||
            "暂时无法查询构建状态，请点击重新连接；不会重新提交构建或扣费。";
      if (failures <= 4) {
        timer = window.setTimeout(
          () => void loadBuild(buildId, current, true),
          Math.min(30000, 4000 * 2 ** (failures - 1)),
        );
      }
    } finally {
      if (current === generation) buildLoading.value = false;
    }
  }

  const startPolling = (buildId: number) => {
    stopPolling();
    failures = 0;
    pollingError.value = "";
    if (trackedBuildId.value !== buildId) {
      build.value = undefined;
      events.value = [];
      notifiedState = "";
    }
    trackedBuildId.value = buildId;
    void loadBuild(buildId, generation);
  };

  const resumePolling = () => {
    if (trackedBuildId.value) startPolling(trackedBuildId.value);
  };

  watch(projectId, () => {
    stopPolling();
    build.value = undefined;
    events.value = [];
    trackedBuildId.value = undefined;
    pollingError.value = "";
    notifiedState = "";
  });
  onBeforeUnmount(stopPolling);

  return {
    build,
    events,
    buildLoading,
    pollingError,
    trackedBuildId,
    resumePolling,
    startPolling,
    stopPolling,
    restore,
    clear,
  };
}
