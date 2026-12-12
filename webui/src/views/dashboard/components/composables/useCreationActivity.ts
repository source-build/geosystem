import { computed, onBeforeUnmount, reactive, ref } from "vue";
import dayjs from "dayjs";
import {
  queryBusinessDashboard,
  type BusinessOverview,
  type Numeric,
} from "@/api/dashboard";
import { errorMessage, numeric, unwrap } from "./useDashboard";

interface ActivitySource {
  service: "geo" | "sitebuilder";
  data: BusinessOverview | null;
  error: string;
  forbidden: boolean;
}

export function useCreationActivity() {
  const sources = reactive<ActivitySource[]>(
    ["geo", "sitebuilder"].map((service) => ({
      service: service as ActivitySource["service"],
      data: null,
      error: "",
      forbidden: false,
    })),
  );
  const busy = ref(false);
  const endDate = ref(dayjs().format("YYYY-MM-DD"));
  let controller: AbortController | null = null;
  let disposed = false;

  async function reload() {
    if (busy.value || disposed) return;
    busy.value = true;
    controller = new AbortController();
    const signal = controller.signal;
    const results = await Promise.all(
      sources.map(async (source) => {
        try {
          const data = unwrap<BusinessOverview>(
            await queryBusinessDashboard(source.service, 90, signal),
          );
          return { data, error: "", forbidden: false };
        } catch (error) {
          const forbidden = [10406, 403, 10403].includes(
            Number((error as { code?: Numeric })?.code),
          );
          return {
            data: forbidden ? null : source.data,
            error: forbidden
              ? "暂无此模块的查看权限"
              : source.data
                ? `刷新失败，当前为上次数据：${errorMessage(error)}`
                : errorMessage(error),
            forbidden,
          };
        }
      }),
    );
    if (disposed || signal.aborted) return;
    const latest = results.find(
      (result) => !result.error && result.data?.dates.length,
    )?.data?.dates;
    if (latest?.length) endDate.value = latest[latest.length - 1];
    results.forEach((result, index) => Object.assign(sources[index], result));
    busy.value = false;
  }

  const hasData = computed(() => sources.some((source) => source.data != null));
  const loading = computed(() => busy.value && !hasData.value);
  const error = computed(() => {
    const failed = sources.filter(
      (source) => source.error && !source.forbidden,
    );
    if (failed.length)
      return failed
        .map((source) => `${source.service}：${source.error}`)
        .join("；");
    return sources.every((source) => source.forbidden)
      ? "暂无业务统计的查看权限"
      : "";
  });
  const days = computed(() => {
    const tasks = sources.flatMap((source) => source.data?.tasks || []);
    const trends = tasks.map(
      (task) =>
        new Map(task.trend.map((point) => [point.date, numeric(point.value)])),
    );
    return Array.from({ length: 90 }, (_, index) => {
      const date = dayjs(endDate.value)
        .subtract(89 - index, "day")
        .format("YYYY-MM-DD");
      const businesses = tasks.map((task, taskIndex) => ({
        key: task.key,
        label: task.label,
        value: trends[taskIndex].get(date) || 0,
      }));
      return {
        date,
        value: businesses.reduce((sum, business) => sum + business.value, 0),
        businesses,
      };
    });
  });

  void reload();
  onBeforeUnmount(() => {
    disposed = true;
    controller?.abort();
  });
  return { days, busy, loading, hasData, error, reload };
}
