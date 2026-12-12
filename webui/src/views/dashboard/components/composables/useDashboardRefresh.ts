import {
  computed,
  onActivated,
  onBeforeUnmount,
  onDeactivated,
  onMounted,
  ref,
  watch,
  type Ref,
} from "vue";
import dayjs from "dayjs";

export function useDashboardRefresh(
  busy: Ref<boolean>,
  refresh: () => Promise<void>,
) {
  const now = ref(new Date());
  const autoRefresh = ref(false);
  const refreshSeconds = ref(60);
  const nextRefreshAt = ref(0);
  let timer: ReturnType<typeof setInterval> | undefined;
  let active = false;
  const weekdayFormatter = new Intl.DateTimeFormat("zh-CN", {
    weekday: "long",
  });
  const currentTime = computed(
    () =>
      `${dayjs(now.value).format("YYYY-MM-DD HH:mm:ss")} · ${weekdayFormatter.format(now.value)}`,
  );
  const countdown = computed(() =>
    Math.max(0, Math.ceil((nextRefreshAt.value - now.value.getTime()) / 1000)),
  );

  function schedule() {
    nextRefreshAt.value =
      active && autoRefresh.value && !busy.value
        ? Date.now() +
          Math.min(3600, Math.max(10, Number(refreshSeconds.value) || 60)) *
            1000
        : 0;
  }

  function start() {
    if (timer !== undefined) return;
    active = true;
    now.value = new Date();
    schedule();
    timer = setInterval(() => {
      now.value = new Date();
      if (
        document.hidden ||
        busy.value ||
        !autoRefresh.value ||
        !nextRefreshAt.value
      )
        return;
      if (now.value.getTime() >= nextRefreshAt.value) {
        nextRefreshAt.value = 0;
        void refresh();
      }
    }, 1000);
  }

  function stop() {
    active = false;
    if (timer !== undefined) clearInterval(timer);
    timer = undefined;
    nextRefreshAt.value = 0;
  }

  watch([autoRefresh, refreshSeconds, busy], schedule, { flush: "sync" });
  onMounted(start);
  onActivated(start);
  onDeactivated(stop);
  onBeforeUnmount(stop);
  return { now, currentTime, autoRefresh, refreshSeconds, countdown };
}
