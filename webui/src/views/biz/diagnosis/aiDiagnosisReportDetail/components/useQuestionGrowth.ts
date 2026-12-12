import { onBeforeUnmount, onMounted, ref, watch } from "vue";

type Metrics = Record<string, number>;

export function useQuestionGrowth(source: () => Metrics) {
  const values = ref<Metrics>({});
  const mounted = ref(false);
  let frame: number | undefined;
  let motion: MediaQueryList | undefined;

  function cancel() {
    if (frame !== undefined) cancelAnimationFrame(frame);
    frame = undefined;
  }

  function finish() {
    cancel();
    values.value = { ...source() };
  }

  function animate() {
    cancel();
    const target = { ...source() };
    if (!mounted.value || motion?.matches) {
      values.value = target;
      return;
    }
    const start = Object.fromEntries(
      Object.keys(target).map((key) => [key, values.value[key] ?? 0]),
    );
    values.value = start;
    if (Object.keys(target).every((key) => start[key] === target[key])) return;
    let started: number | undefined;
    function tick(time: number) {
      started ??= time;
      const elapsed = Math.min(1, Math.max(0, (time - started) / 560));
      const eased = 1 - Math.pow(1 - elapsed, 3);
      values.value = Object.fromEntries(
        Object.keys(target).map((key) => [
          key,
          start[key] + (target[key] - start[key]) * eased,
        ]),
      );
      if (elapsed < 1) frame = requestAnimationFrame(tick);
      else {
        values.value = target;
        frame = undefined;
      }
    }
    frame = requestAnimationFrame(tick);
  }

  function onMotionChange() {
    if (motion?.matches) finish();
  }

  watch([mounted, source], animate, { flush: "post" });
  onMounted(() => {
    motion = window.matchMedia("(prefers-reduced-motion: reduce)");
    motion.addEventListener("change", onMotionChange);
    window.addEventListener("beforeprint", finish);
    mounted.value = true;
  });
  onBeforeUnmount(() => {
    cancel();
    motion?.removeEventListener("change", onMotionChange);
    window.removeEventListener("beforeprint", finish);
  });
  return values;
}
