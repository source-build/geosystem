import { onBeforeUnmount, ref } from "vue";
import { queryCityStations, type CityStation } from "@/api/biz/siteBuilder";

export function useCityStations() {
  const expandedRootId = ref<number | null>(null);
  const stations = ref<CityStation[]>([]);
  const loading = ref(false);
  const error = ref("");
  const cache = new Map<number, CityStation[]>();
  let requestSequence = 0;

  async function loadStations(force = false) {
    const rootId = expandedRootId.value;
    if (!rootId || loading.value) return;
    if (!force && cache.has(rootId)) {
      stations.value = cache.get(rootId)!;
      return;
    }
    const sequence = ++requestSequence;
    loading.value = true;
    error.value = "";
    try {
      const { data: response } = await queryCityStations(rootId);
      if (sequence !== requestSequence || expandedRootId.value !== rootId)
        return;
      if (response.code !== 0) throw response;
      stations.value = response.result || [];
      cache.set(rootId, stations.value);
    } catch (failure: any) {
      if (sequence === requestSequence && expandedRootId.value === rootId) {
        error.value = failure?.err_msg || "加载城市分站失败";
      }
    } finally {
      if (sequence === requestSequence) loading.value = false;
    }
  }

  function collapse() {
    requestSequence++;
    expandedRootId.value = null;
    stations.value = [];
    loading.value = false;
    error.value = "";
  }

  function toggle(rootId: number) {
    if (expandedRootId.value === rootId) {
      collapse();
      return;
    }
    collapse();
    expandedRootId.value = rootId;
    void loadStations();
  }

  function invalidate(rootId?: number) {
    if (rootId === undefined) cache.clear();
    else cache.delete(rootId);
    if (rootId === undefined || expandedRootId.value === rootId) {
      requestSequence++;
      stations.value = [];
      loading.value = false;
      error.value = "";
    }
  }

  onBeforeUnmount(() => {
    requestSequence++;
  });
  return {
    expandedRootId,
    stations,
    loading,
    error,
    loadStations,
    toggle,
    collapse,
    invalidate,
  };
}
