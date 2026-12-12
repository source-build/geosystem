import { computed, onBeforeUnmount, reactive, ref, watch } from "vue";
import { useRouter } from "vue-router";
import { useMenuStore } from "@/store/menu";
import {
  queryAccountDashboard,
  queryBusinessDashboard,
  type AccountOverview,
  type BusinessOverview,
  type ChartSpec,
  type DashboardDays,
  type DashboardType,
  type Numeric,
  type RecentItem,
} from "@/api/dashboard";
import {
  queryServiceStatusOverview,
  type ServiceStatusOverview,
} from "@/api/operation/serviceStatus";

interface Resource<T> {
  data: T | null;
  loading: boolean;
  refreshing: boolean;
  error: string;
  forbidden: boolean;
}

function resource<T>(): Resource<T> {
  return reactive({
    data: null,
    loading: false,
    refreshing: false,
    error: "",
    forbidden: false,
  }) as Resource<T>;
}

export function numeric(value: Numeric | null | undefined): number {
  const number = Number(value ?? 0);
  return Number.isFinite(number) ? number : 0;
}

export function formatNumber(
  value: Numeric | null | undefined,
  digits = 0,
): string {
  if (value == null) return "—";
  const number = Number(value);
  if (!Number.isFinite(number)) return "—";
  return new Intl.NumberFormat("zh-CN", {
    maximumFractionDigits: digits,
  }).format(number);
}

export function errorMessage(error: unknown): string {
  const value = error as { err_msg?: string; msg?: string; message?: string };
  return (
    value?.err_msg || value?.msg || value?.message || "数据加载失败，请重试"
  );
}

export function unwrap<T>(response: {
  data: { code: Numeric; result?: T; msg?: string; err_msg?: string };
}): T {
  const body = response.data;
  if (Number(body.code) !== 0 || body.result == null) throw body;
  return body.result;
}

const states = [
  { key: "running", name: "进行中" },
  { key: "succeeded", name: "已完成" },
  { key: "failed", name: "失败" },
  { key: "cancelled", name: "已取消" },
] as const;

const order = ["diagnosis", "ai_creation", "smart_publish", "site_build"];

export function useDashboard(type: DashboardType) {
  const days = ref<DashboardDays>(30);
  const account = resource<AccountOverview>();
  const geo = resource<BusinessOverview>();
  const site = resource<BusinessOverview>();
  const services = resource<ServiceStatusOverview>();
  let generation = 0;
  let controller: AbortController | null = null;
  const busy = ref(false);
  const displayedDays = ref<DashboardDays>(days.value);

  async function load(supersede = false) {
    if (!supersede && busy.value) return;
    const current = ++generation;
    controller?.abort();
    controller = new AbortController();
    const signal = controller.signal;
    const requestedDays = days.value;
    const samePeriod = displayedDays.value === requestedDays;
    if (!account.data && !geo.data && !site.data)
      displayedDays.value = requestedDays;
    busy.value = true;
    async function fetchResource<T>(
      target: Resource<T>,
      request: () => Promise<unknown>,
      periodDependent = true,
    ): Promise<() => void> {
      const keepData = target.data != null;
      const keepOnFailure = keepData && (!periodDependent || samePeriod);
      target.loading = !keepData;
      target.refreshing = keepData;
      if (!keepData) {
        target.data = null;
        target.error = "";
        target.forbidden = false;
      }
      try {
        const result = unwrap<T>(
          (await request()) as Parameters<typeof unwrap<T>>[0],
        );
        return () => {
          target.data = result;
          target.error = "";
          target.forbidden = false;
          target.loading = false;
          target.refreshing = false;
        };
      } catch (error) {
        const code = Number((error as { code?: Numeric })?.code);
        const forbidden = [10406, 403, 10403].includes(code);
        return () => {
          if (forbidden || !keepOnFailure) target.data = null;
          target.forbidden = forbidden;
          target.error = forbidden
            ? "暂无此模块的查看权限"
            : keepOnFailure
              ? `刷新失败，当前为上次数据：${errorMessage(error)}`
              : errorMessage(error);
          target.loading = false;
          target.refreshing = false;
        };
      }
    }
    const requests = [
      fetchResource(account, () =>
        queryAccountDashboard(requestedDays, signal),
      ),
      fetchResource(geo, () =>
        queryBusinessDashboard("geo", requestedDays, signal),
      ),
      fetchResource(site, () =>
        queryBusinessDashboard("sitebuilder", requestedDays, signal),
      ),
    ];
    if (type === "platform")
      requests.push(
        fetchResource(services, () => queryServiceStatusOverview(), false),
      );
    const updates = await Promise.all(requests);
    if (current !== generation || signal.aborted) return;
    displayedDays.value = requestedDays;
    updates.forEach((update) => update());
    busy.value = false;
  }

  watch(
    days,
    () => {
      void load(true);
    },
    { immediate: true },
  );
  onBeforeUnmount(() => {
    generation++;
    controller?.abort();
  });

  const sources = computed(() => [geo, site]);
  const loading = computed(
    () =>
      account.loading ||
      sources.value.some((item) => item.loading) ||
      services.loading,
  );
  const tasksLoading = computed(() =>
    sources.value.some((item) => item.loading),
  );
  const tasks = computed(() =>
    sources.value
      .flatMap((item) => item.data?.tasks || [])
      .sort((a, b) => order.indexOf(a.key) - order.indexOf(b.key)),
  );
  const taskError = computed(() => {
    const failed = [
      { name: "geo", resource: geo },
      { name: "sitebuilder", resource: site },
    ].filter(({ resource }) => resource.error && !resource.forbidden);
    if (failed.length)
      return failed
        .map(({ name, resource }) => `${name}：${resource.error}`)
        .join("；");
    if (sources.value.every((item) => item.forbidden))
      return "暂无业务统计的查看权限";
    return "";
  });
  const taskCount = computed(() =>
    tasksLoading.value ||
    sources.value.some((item) => item.error && !item.forbidden && !item.data) ||
    sources.value.every((item) => item.forbidden)
      ? undefined
      : tasks.value.reduce((sum, task) => sum + numeric(task.total), 0),
  );
  const dates = computed(
    () => account.data?.dates || geo.data?.dates || site.data?.dates || [],
  );
  const metrics = computed(() => account.data?.metrics);
  const rangeLabel = computed(() => `近 ${displayedDays.value} 天`);
  const recent = computed(() =>
    sources.value
      .flatMap((item) => item.data?.recent || [])
      .sort((a, b) => String(b.created_at).localeCompare(String(a.created_at)))
      .slice(0, 6),
  );
  const serviceList = computed(() => services.data?.services || []);
  const healthyServices = computed(
    () => serviceList.value.filter((item) => item.status === 0).length,
  );
  const runningCount = computed(() =>
    tasks.value.reduce((sum, task) => sum + numeric(task.states.running), 0),
  );
  const successRate = computed(() => {
    const completed = tasks.value.reduce(
      (sum, task) =>
        sum + numeric(task.states.succeeded) + numeric(task.states.failed),
      0,
    );
    if (!completed || taskError.value || tasksLoading.value) return null;
    return (
      (100 *
        tasks.value.reduce(
          (sum, task) => sum + numeric(task.states.succeeded),
          0,
        )) /
      completed
    );
  });

  function growthSpec(
    field: "tenants" | "customers" | "members",
    chartType: "line" | "bar" = "line",
    name?: string,
  ): ChartSpec {
    const names = {
      tenants: "新增租户",
      customers: "新增客户",
      members: "新增管理端人员",
    } as const;
    return {
      type: chartType,
      unit: field === "tenants" ? "个" : "人",
      categories: (account.data?.growth || []).map((item) => item.date),
      series: [
        {
          key: field,
          name: name || names[field],
          values: (account.data?.growth || []).map((item) =>
            numeric(item[field]),
          ),
        },
      ],
    };
  }

  function consumeSpec(field: "tenant" | "user", name?: string): ChartSpec {
    const seriesName =
      name ||
      (field === "tenant"
        ? "租户账户净消耗"
        : type === "tenant"
          ? "客户账户净消耗"
          : "个人账户净消耗");
    return {
      type: "line",
      unit: "算力",
      categories: (account.data?.consumption || []).map((item) => item.date),
      series: [
        {
          key: field === "tenant" ? "tenants" : "customers",
          name: seriesName,
          values: (account.data?.consumption || []).map((item) =>
            numeric(item[field]),
          ),
        },
      ],
    };
  }

  const rankingSpec = computed<ChartSpec>(() => ({
    type: "rank",
    unit: "算力",
    categories: (account.data?.ranking || []).map((item) => item.name),
    series: [
      {
        key: "tenants",
        name: "已结算消耗",
        values: (account.data?.ranking || []).map((item) =>
          numeric(item.value),
        ),
      },
    ],
  }));

  function taskTrendSpec(chartType: "line" | "bar" = "line"): ChartSpec {
    return {
      type: chartType,
      unit: "任务",
      categories: dates.value,
      series: tasks.value.map((task) => {
        const values = new Map(
          task.trend.map((point) => [point.date, numeric(point.value)]),
        );
        return {
          key: task.key,
          name: task.label,
          values: dates.value.map((date) => values.get(date) || 0),
        };
      }),
    };
  }

  const statusSpec = computed<ChartSpec>(() => ({
    type: "stacked",
    unit: "任务",
    categories: tasks.value.map((task) => task.label),
    series: states.map((state) => ({
      key: state.key,
      name: state.name,
      values: tasks.value.map((task) => numeric(task.states[state.key])),
    })),
  }));
  const matrixSpec = computed<ChartSpec>(() => ({
    type: "matrix",
    unit: "任务",
    categories: states.map((state) => state.name),
    rows: tasks.value.map((task) => task.label),
    cells: tasks.value.flatMap((task, row) =>
      states.map((state, column): [number, number, number] => [
        column,
        row,
        numeric(task.states[state.key]),
      ]),
    ),
    series: [],
  }));
  const activitySpec = computed<ChartSpec>(() => {
    const series = taskTrendSpec().series;
    return {
      type: "calendar",
      categories: dates.value,
      dates: dates.value,
      unit: "任务",
      series: [
        {
          key: "tenants",
          name: "创建任务",
          values: dates.value.map((_, index) =>
            series.reduce((sum, item) => sum + (item.values[index] || 0), 0),
          ),
        },
      ],
    };
  });
  const siteSpec = computed<ChartSpec>(() => ({
    type: "stacked",
    unit: "个",
    categories: ["网站项目"],
    series: [
      {
        key: "succeeded",
        name: "已上线",
        values: [numeric(site.data?.sites?.published)],
      },
      {
        key: "cancelled",
        name: "未上线",
        values: [numeric(site.data?.sites?.unpublished)],
      },
    ],
  }));

  return {
    days,
    account,
    geo,
    site,
    services,
    loading,
    busy,
    tasksLoading,
    tasks,
    taskCount,
    taskError,
    metrics,
    rangeLabel,
    recent,
    serviceList,
    healthyServices,
    runningCount,
    successRate,
    growthSpec,
    consumeSpec,
    rankingSpec,
    taskTrendSpec,
    statusSpec,
    matrixSpec,
    activitySpec,
    siteSpec,
    reload: () => load(),
  };
}

const statusLabels: Record<string, string> = {
  running: "进行中",
  succeeded: "已完成",
  failed: "失败",
  cancelled: "已取消",
  published: "已上线",
  unpublished: "未上线",
};

export function statusLabel(status: RecentItem["status"]): string {
  return statusLabels[String(status)] || String(status || "待处理");
}

export function useDashboardLinks() {
  const router = useRouter();
  const menuStore = useMenuStore();
  const candidates = [
    {
      title: "品牌诊断",
      description: "了解品牌 AI 可见度",
      match: "/diagnosis/aiDiagnosis",
      icon: "diagnosis",
    },
    {
      title: "文章发布",
      description: "让内容触达更多渠道",
      match: "/submissionSingleMediaOrder",
      icon: "publish",
    },
    {
      title: "智能建站",
      description: "管理你的网站与内容",
      match: "/sitebuilder/projects",
      icon: "site",
    },
  ];
  const links = computed(() => {
    const flat: Array<{ addr?: string; name?: string; children?: unknown[] }> =
      [];
    function visit(items: typeof menuStore.menus) {
      for (const item of items) {
        flat.push(item);
        if (item.children?.length) visit(item.children);
      }
    }
    visit(menuStore.menus);
    return candidates.flatMap((candidate) => {
      const menu = flat.find(
        (item) =>
          item.addr?.includes(candidate.match) &&
          router.getRoutes().some((route) => route.path === item.addr),
      );
      return menu?.addr ? [{ ...candidate, path: menu.addr }] : [];
    });
  });
  return { links, open: (path: string) => router.push(path) };
}
