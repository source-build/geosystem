<template>
  <iframe
    ref="frame"
    :key="channel"
    :srcdoc="document"
    title="隔离站点预览"
    sandbox="allow-scripts"
    referrerpolicy="no-referrer"
  />
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from "vue";

const props = defineProps<{
  document: string;
  channel: string;
  moduleIds: string[];
  requestModule: (moduleId: string, page: number) => Promise<unknown>;
}>();
const frame = ref<HTMLIFrameElement>();
let generation = 0;
let windowStart = 0;
let requests = 0;
const pending = new Set<string>();

function revoke() {
  generation++;
  pending.clear();
  windowStart = Date.now();
  requests = 0;
}

async function onMessage(event: MessageEvent) {
  const source = frame.value?.contentWindow;
  const value = event.data;
  if (
    !source ||
    event.source !== source ||
    event.origin !== "null" ||
    !props.channel
  )
    return;
  if (
    !value ||
    typeof value !== "object" ||
    value.type !== "site-module-request" ||
    value.channel !== props.channel
  )
    return;
  const { request_id: requestId, module_id: moduleId, page } = value;
  if (
    typeof requestId !== "string" ||
    !/^\d{1,16}$/.test(requestId) ||
    pending.has(requestId)
  )
    return;
  if (
    typeof moduleId !== "string" ||
    !props.moduleIds.includes(moduleId) ||
    !Number.isInteger(page) ||
    page < 1 ||
    page > 10000
  )
    return;
  const channel = props.channel;
  const current = generation;
  const respond = (payload: Record<string, unknown>) => {
    if (
      current === generation &&
      channel === props.channel &&
      source === frame.value?.contentWindow
    ) {
      source.postMessage(
        {
          type: "site-module-response",
          channel,
          request_id: requestId,
          ...payload,
        },
        "*",
      );
    }
  };
  if (Date.now() - windowStart >= 60000) {
    windowStart = Date.now();
    requests = 0;
  }
  if (pending.size >= 8 || requests >= 120) {
    respond({ error: "预览请求过于频繁，请稍后重试" });
    return;
  }
  requests++;
  pending.add(requestId);
  const request = props.requestModule;
  try {
    const result = await request(moduleId, page);
    respond({ result });
  } catch {
    respond({ error: "读取预览内容失败，请稍后重试" });
  } finally {
    if (current === generation) pending.delete(requestId);
  }
}

watch(
  [() => props.channel, () => props.document, () => props.requestModule],
  revoke,
  { flush: "sync" },
);
onMounted(() => window.addEventListener("message", onMessage));
onBeforeUnmount(() => {
  revoke();
  window.removeEventListener("message", onMessage);
});
</script>

<style scoped>
iframe {
  display: block;
  width: 100%;
  height: 100%;
  border: 0;
  background: #fff;
}
</style>
