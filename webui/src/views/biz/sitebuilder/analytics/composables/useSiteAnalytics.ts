import {
  computed,
  onActivated,
  onBeforeUnmount,
  onDeactivated,
  ref,
  shallowReactive,
  watch,
  type ComputedRef,
} from "vue";
import {
  getSiteAnalyticsOverview,
  getSiteAnalyticsTrend,
  getSiteAnalyticsBreakdown,
  getSiteAnalyticsQuality,
  getSiteAnalyticsEvents,
  type AnalyticsOverview,
  type AnalyticsTrend,
  type AnalyticsBreakdown,
  type AnalyticsQuality,
  type AnalyticsEvents,
  type AnalyticsDimension,
} from "@/api/biz/siteAnalytics";
import { analyticsToday, offsetDate, recentRange } from "../format";

export interface AnalyticsResource<T> {
  data: T | null;
  loading: boolean;
  error: string;
  key: string;
  sequence: number;
  controller: AbortController | null;
}

function resource<T>() {
  return shallowReactive<AnalyticsResource<T>>({
    data: null,
    loading: false,
    error: "",
    key: "",
    sequence: 0,
    controller: null,
  });
}

export function useSiteAnalytics(projectId: ComputedRef<number>) {
  const range = ref<[string, string]>(recentRange(7));
  const activeTab = ref<"visits" | "quality" | "events">("visits");
  const dimension = ref<Exclude<AnalyticsDimension, "page">>("referrer");
  const overview = resource<AnalyticsOverview>();
  const trend = resource<AnalyticsTrend>();
  const pages = resource<AnalyticsBreakdown>();
  const distribution = resource<AnalyticsBreakdown>();
  const quality = resource<AnalyticsQuality>();
  const events = resource<AnalyticsEvents>();
  const eventsOptions = ref({ page: 1, pageSize: 20, clientIP: "" });
  const eventsPage = computed(() => eventsOptions.value.page);
  const eventsPageSize = computed(() => eventsOptions.value.pageSize);
  const eventsClientIP = computed(() => eventsOptions.value.clientIP);
  const resources = [overview, trend, pages, distribution, quality, events];
  let active = true;

  const validationError = computed(() => {
    if (!Number.isSafeInteger(projectId.value) || projectId.value <= 0)
      return "项目ID无效";
    const [start, end] = range.value || [];
    const validDate = (value: string) => {
      if (!/^\d{4}-\d{2}-\d{2}$/.test(value || "")) return false;
      const date = new Date(`${value}T00:00:00Z`);
      return (
        Number.isFinite(date.getTime()) &&
        date.toISOString().slice(0, 10) === value
      );
    };
    if (!start || !end || !validDate(start) || !validDate(end))
      return "请选择有效的日期范围";
    const today = analyticsToday();
    if (start > end || end > today || start < offsetDate(today, -89))
      return "查询范围须在最近90天内，且开始日期不得晚于结束日期";
    return "";
  });
  const contextKey = computed(
    () => `${projectId.value}:${range.value?.[0]}:${range.value?.[1]}`,
  );
  const eventsKey = computed(() =>
    JSON.stringify([
      contextKey.value,
      eventsOptions.value.page,
      eventsOptions.value.pageSize,
      eventsOptions.value.clientIP,
    ]),
  );
  const loading = computed(() => resources.some((item) => item.loading));

  function reset(state: AnalyticsResource<unknown>) {
    state.sequence++;
    state.controller?.abort();
    state.controller = null;
    state.data = null;
    state.error = "";
    state.loading = false;
    state.key = "";
  }

  async function load<T>(
    state: AnalyticsResource<T>,
    fetcher: (signal: AbortSignal) => Promise<T>,
    key: string,
  ) {
    reset(state);
    if (!active || validationError.value) return;
    const sequence = state.sequence;
    const currentContext = contextKey.value;
    const controller = new AbortController();
    state.controller = controller;
    state.key = key;
    state.loading = true;
    try {
      const data = await fetcher(controller.signal);
      if (
        active &&
        sequence === state.sequence &&
        currentContext === contextKey.value &&
        !controller.signal.aborted
      )
        state.data = data;
    } catch (error: any) {
      if (
        active &&
        sequence === state.sequence &&
        currentContext === contextKey.value &&
        !controller.signal.aborted
      ) {
        state.error =
          error?.err_msg ||
          error?.message ||
          error?.msg ||
          "加载统计失败，请重试";
      }
    } finally {
      if (sequence === state.sequence) {
        state.loading = false;
        state.controller = null;
      }
    }
  }

  const params = () => ({
    start_date: range.value[0],
    end_date: range.value[1],
  });
  const loadOverview = () =>
    load(
      overview,
      (signal) => getSiteAnalyticsOverview(projectId.value, params(), signal),
      contextKey.value,
    );
  const loadTrend = () =>
    load(
      trend,
      (signal) => getSiteAnalyticsTrend(projectId.value, params(), signal),
      contextKey.value,
    );
  const loadPages = () =>
    load(
      pages,
      (signal) =>
        getSiteAnalyticsBreakdown(
          projectId.value,
          { ...params(), dimension: "page", limit: 20 },
          signal,
        ),
      contextKey.value,
    );
  const loadDistribution = () =>
    load(
      distribution,
      (signal) =>
        getSiteAnalyticsBreakdown(
          projectId.value,
          { ...params(), dimension: dimension.value, limit: 20 },
          signal,
        ),
      `${contextKey.value}:${dimension.value}`,
    );
  const loadQuality = () =>
    load(
      quality,
      (signal) =>
        getSiteAnalyticsQuality(
          projectId.value,
          { ...params(), limit: 20 },
          signal,
        ),
      contextKey.value,
    );
  const loadEvents = () =>
    load(
      events,
      (signal) =>
        getSiteAnalyticsEvents(
          projectId.value,
          {
            ...params(),
            page: eventsOptions.value.page,
            page_size: eventsOptions.value.pageSize,
            client_ip: eventsOptions.value.clientIP || undefined,
          },
          signal,
        ),
      eventsKey.value,
    );

  function changeEventsPage(page: number) {
    if (
      !Number.isSafeInteger(page) ||
      page < 1 ||
      page === eventsOptions.value.page
    )
      return;
    eventsOptions.value = { ...eventsOptions.value, page };
  }

  function changeEventsPageSize(pageSize: number) {
    if (
      ![20, 50, 100].includes(pageSize) ||
      pageSize === eventsOptions.value.pageSize
    )
      return;
    eventsOptions.value = { ...eventsOptions.value, page: 1, pageSize };
  }

  function searchEvents(clientIP: string) {
    const value = clientIP.trim();
    if (
      eventsOptions.value.clientIP === value &&
      eventsOptions.value.page === 1
    ) {
      if (activeTab.value === "events") loadEvents();
      return;
    }
    eventsOptions.value = { ...eventsOptions.value, page: 1, clientIP: value };
  }

  function refresh() {
    resources.forEach((state) => reset(state));
    if (!active || validationError.value) return;
    if (activeTab.value === "quality") loadQuality();
    else if (activeTab.value === "events") loadEvents();
    else {
      loadOverview();
      loadTrend();
      loadPages();
      loadDistribution();
    }
  }

  watch(
    contextKey,
    () => {
      if (eventsOptions.value.page !== 1)
        eventsOptions.value = { ...eventsOptions.value, page: 1 };
      refresh();
    },
    { immediate: true, flush: "sync" },
  );
  watch(eventsKey, (key) => {
    if (activeTab.value !== "events") reset(events);
    else if (events.key !== key) loadEvents();
  });
  watch(dimension, () => {
    if (activeTab.value === "visits") loadDistribution();
    else reset(distribution);
  });
  watch(activeTab, (tab) => {
    if (tab === "quality") {
      if (quality.key !== contextKey.value) loadQuality();
    } else if (tab === "events") {
      if (events.key !== eventsKey.value) loadEvents();
    } else {
      if (overview.key !== contextKey.value) loadOverview();
      if (trend.key !== contextKey.value) loadTrend();
      if (pages.key !== contextKey.value) loadPages();
      if (distribution.key !== `${contextKey.value}:${dimension.value}`)
        loadDistribution();
    }
  });

  onDeactivated(() => {
    active = false;
    resources.forEach((state) => reset(state));
  });
  onActivated(() => {
    if (active) return;
    active = true;
    refresh();
  });
  onBeforeUnmount(() => {
    active = false;
    resources.forEach((state) => reset(state));
  });

  return {
    range,
    activeTab,
    dimension,
    overview,
    trend,
    pages,
    distribution,
    quality,
    events,
    loading,
    validationError,
    eventsPage,
    eventsPageSize,
    eventsClientIP,
    changeEventsPage,
    changeEventsPageSize,
    searchEvents,
    refresh,
    loadOverview,
    loadTrend,
    loadPages,
    loadDistribution,
    loadQuality,
    loadEvents,
  };
}
