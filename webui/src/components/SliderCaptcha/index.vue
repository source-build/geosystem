<template>
  <div class="mi-captcha">
    <Teleport to="body">
      <Transition name="mi-captcha-scale" appear>
        <div v-if="open" class="mi-captcha-layer">
          <div v-if="mask" class="mi-captcha-mask" @click="handleMaskClick" />
          <div
            ref="modalRef"
            class="mi-captcha-modal"
            :style="modalPosition"
            @click.stop
          >
            <div
              class="mi-captcha-content"
              :style="{ borderColor: color || undefined }"
            >
              <div class="mi-captcha-content-inner">
                <div class="mi-captcha-embed">
                  <div v-if="params.failed" class="mi-captcha-loading is-error">
                    <span>{{ params.tip }}</span>
                    <button type="button" @click="handleRefresh"
                      >重新获取</button
                    >
                  </div>
                  <div class="mi-captcha-info">
                    <canvas ref="imageRef" width="300" height="180" />
                    <canvas
                      ref="blockRef"
                      width="60"
                      height="180"
                      :style="blockStyle"
                    />
                  </div>
                  <div
                    class="mi-captcha-result"
                    :class="check.correct ? 'is-success' : 'is-error'"
                    :style="{ bottom: check.show ? '0' : '-32px' }"
                  >
                    {{ check.tip }}
                  </div>
                </div>
                <div ref="sliderRef" class="mi-captcha-slider">
                  <div class="mi-captcha-slider-track">
                    <span :class="{ 'is-hidden': drag.moving }"
                      >拖动左边滑块完成上方拼图</span
                    >
                  </div>
                  <button
                    ref="sliderBtnRef"
                    class="mi-captcha-slider-btn"
                    type="button"
                    :disabled="loading || params.failed || check.being"
                    :style="{
                      left: `${sliderMove}px`,
                      borderColor: color || undefined,
                    }"
                    @pointerdown="dragStart"
                    @touchstart="dragStart"
                  >
                    <span
                      class="mi-captcha-slider-icon"
                      :style="{ borderColor: color || undefined }"
                    >
                      <i />
                    </span>
                  </button>
                </div>
              </div>
              <div class="mi-captcha-panel">
                <div class="mi-captcha-panel-actions">
                  <button
                    type="button"
                    title="关闭验证"
                    :disabled="loading || params.status.being || check.being"
                    @click="handleClose"
                  >
                    <svg
                      class="mi-captcha-action-icon"
                      viewBox="0 0 24 24"
                      aria-hidden="true"
                    >
                      <path d="m6 6 12 12M18 6 6 18" />
                    </svg>
                  </button>
                  <button
                    type="button"
                    title="刷新验证"
                    :disabled="loading || params.status.being || check.being"
                    @click="handleRefresh"
                    style="transform: translateY(-2px)"
                  >
                    <svg
                      class="mi-captcha-action-icon"
                      viewBox="0 0 24 24"
                      aria-hidden="true"
                    >
                      <path d="M20 11a8 8 0 1 0 1 4" />
                      <path d="M20 4v7h-7" />
                    </svg>
                  </button>
                  <a
                    class="mi-captcha-panel-feedback"
                    href="http://www.sourcebuild.cn"
                    target="_blank"
                    rel="noopener noreferrer"
                    title="问题反馈"
                  >
                    <svg
                      class="mi-captcha-action-icon"
                      viewBox="0 0 24 24"
                      aria-hidden="true"
                    >
                      <circle cx="12" cy="12" r="9" />
                      <path
                        d="M9.6 9a2.5 2.5 0 1 1 4.3 1.8c-.9.8-1.9 1.2-1.9 2.7"
                      />
                      <path d="M12 16.8h.01" />
                    </svg>
                  </a>
                </div>
                <span class="mi-captcha-powered">
                  <svg
                    class="mi-captcha-powered-icon"
                    viewBox="0 0 1024 1024"
                    version="1.1"
                    xmlns="http://www.w3.org/2000/svg"
                    aria-hidden="true"
                  >
                    <path
                      d="M870.26344 190.408821c-10.737563-9.749048-24.877622-15.083548-39.499659-15.083548-1.333369 0-2.666739 0-3.999085 0.092098-0.806366 0.091074-10.117438 0.645707-24.668867 0.645707-24.117305 0-71.201716-1.655711-115.803585-12.230568-57.590707-13.703107-124.056558-77.159411-143.392971-89.666272-9.748025-6.343481-20.967565-9.470708-32.209618-9.470708-11.196004 0-22.415545 3.127227-32.141057 9.379634-2.344397 1.563613-71.938498 73.569649-140.011964 89.757346-44.578332 10.574857-92.560185 12.230568-116.654977 12.230568-14.553475 0-23.839988-0.554633-24.758918-0.645707-1.264808-0.092098-2.529615-0.092098-3.816936-0.092098-14.645573 0-28.830658 5.333477-39.613246 15.083548-11.701518 10.574857-18.368365 25.380066-18.368365 40.922056l0 140.058013c0 517.749452 350.285225 584.42201 365.135459 587.085679 3.40352 0.555656 6.828529 0.829902 10.254562 0.829902 3.402497 0 6.873555-0.274246 10.230002-0.829902 14.87377-2.664692 367.732613-69.337251 367.732613-587.085679L888.67683 231.330877C888.67683 215.788887 881.98747 200.984701 870.26344 190.408821zM740.77926 390.700744l-242.8482 234.965664c-1.517565 2.480497-3.379984 4.967133-5.633306 7.081286-7.127335 6.897091-16.553018 10.20749-25.888649 10.023294-9.332562 0.184195-18.737779-3.126204-25.863067-10.023294-2.252299-2.114153-4.137231-4.600789-5.654796-7.081286l-129.780938-125.621194c-13.818741-13.33574-13.818741-34.944918 0-48.372756 13.816694-13.331646 36.231215-13.331646 50.049956 0l111.249868 107.689782 224.342712-217.030159c13.818741-13.33574 36.209726-13.33574 50.027443 0C754.596978 355.662704 754.596978 377.368074 740.77926 390.700744z"
                      fill="#1bd45d"
                    />
                  </svg>
                  <span>安全验证</span>
                </span>
              </div>
              <div v-if="loading" class="mi-captcha-modal-loading">
                <span class="mi-captcha-spinner" />
                <span>{{ params.tip || "正在加载验证码 ···" }}</span>
              </div>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, reactive, ref, watch } from "vue";
import { useEventListener, useResizeObserver } from "@vueuse/core";

defineOptions({ name: "SliderCaptcha" });

type CaptchaAction = (
  ...args: any[]
) => Promise<boolean | string> | boolean | string;

type CaptchaTracePoint = [number, number, number];

type CaptchaTraceRecord = {
  x: number;
  y: number;
  t: number;
};

type BlockDirection = {
  type: "inner" | "outer";
  direction: "top" | "right";
};

const props = withDefaults(
  defineProps<{
    width?: string | number;
    height?: string | number;
    radius?: string | number;
    color?: string;
    image?: string;
    mask?: boolean;
    maskClosable?: boolean;
    maxTries?: number;
    initAction?: CaptchaAction;
    verifyAction?: (
      offsetX: number,
      trace: CaptchaTracePoint[],
    ) => Promise<boolean | string> | boolean | string;
    offset?: number;
    seed?: string;
    anchor?: HTMLElement | null;
  }>(),
  {
    width: 320,
    height: undefined,
    radius: 48,
    color: "#386E57",
    image: "",
    mask: true,
    maskClosable: true,
    maxTries: 5,
    offset: 2,
    seed: "",
  },
);

const emit = defineEmits<{
  success: [];
}>();

const size = { width: 300, height: 180 };
const block = { size: 42, radius: 8, real: 60 };
const captchaBrand = String(import.meta.env.VITE_APP_ENTERPRISE || "").trim();
const coordinate = reactive({ x: 0, y: 0, offset: 6 });
const interference = reactive({
  x: 0,
  y: 0,
  direction: { direction: "top", type: "outer" } as BlockDirection,
});
const params = reactive({
  init: false,
  failed: false,
  tip: "正在加载验证码 ···",
  status: {
    scanning: false,
    being: false,
    success: false,
  },
});
const check = reactive({
  tries: props.maxTries,
  num: 0,
  correct: false,
  tip: "拖动滑块将悬浮图像正确拼合",
  show: false,
  being: false,
});
const drag = reactive({
  moving: false,
  originX: 0,
  offset: 0,
});
const trace = ref<CaptchaTraceRecord[]>([]);
const traceLastAt = ref(0);

const open = ref(false);
const loading = ref(false);
const sliderMove = ref(0);
const imageRef = ref<HTMLCanvasElement | null>(null);
const blockRef = ref<HTMLCanvasElement | null>(null);
const sliderRef = ref<HTMLElement | null>(null);
const sliderBtnRef = ref<HTMLElement | null>(null);
const background = ref("");
const time = reactive({ start: 0, end: 0 });
let dragMoveHandler: ((event: PointerEvent) => void) | null = null;
const modalRef = ref<HTMLElement | null>(null);
const modalPosition = ref<Record<string, string>>({});

const updateModalPosition = () => {
  if (!open.value) return;
  const anchor = props.anchor;
  const modal = modalRef.value;
  if (!anchor || !modal) {
    modalPosition.value = {};
    return;
  }

  const margin = 12;
  const gap = 12;
  const rect = anchor.getBoundingClientRect();
  const width = modal.offsetWidth;
  const height = modal.offsetHeight;
  const viewportWidth = document.documentElement.clientWidth;
  const viewportHeight = window.innerHeight;
  const above = rect.top - height - gap;
  const below = rect.bottom + gap;
  const preferredTop =
    above < margin && below + height <= viewportHeight - margin ? below : above;

  modalPosition.value = {
    left: `${Math.max(margin, Math.min(rect.left + (rect.width - width) / 2, viewportWidth - width - margin))}px`,
    top: `${Math.max(margin, Math.min(preferredTop, viewportHeight - height - margin))}px`,
    transform: "none",
  };
};

watch([open, () => props.anchor], updateModalPosition, { flush: "post" });
useResizeObserver(modalRef, updateModalPosition);
useResizeObserver(() => props.anchor, updateModalPosition);
useEventListener(window, "resize", updateModalPosition);
useEventListener(window, "scroll", updateModalPosition, {
  capture: true,
  passive: true,
});

const blockStyle = computed(() => ({
  left: `${sliderMove.value}px`,
  top: "0px",
}));

const hashSeed = (seed: string) => {
  let hash = 2166136261;
  for (let index = 0; index < seed.length; index += 1) {
    hash = Math.imul(hash ^ seed.charCodeAt(index), 16777619);
  }
  return hash >>> 0;
};

const seededBlockPosition = () => {
  const hash = hashSeed(props.seed);
  return {
    x: 80 + (hash % (size.width - 160 + 1)),
    y: 55 + ((hash >>> 8) % (size.height - 110 + 1)),
    direction: {
      direction: hash & 1 ? "right" : "top",
      type: hash & 2 ? "inner" : "outer",
    } as BlockDirection,
  };
};

const drawBlock = (
  context: CanvasRenderingContext2D,
  position: { x: number; y: number },
  direction: BlockDirection,
  operation: "fill" | "clip",
  style: "correct" | "interference" = "correct",
) => {
  context.beginPath();
  context.moveTo(position.x, position.y);
  if (direction.direction === "top") {
    context.arc(
      position.x + block.size / 2,
      position.y,
      block.radius,
      -Math.PI,
      0,
      direction.type === "inner",
    );
  }
  context.lineTo(position.x + block.size, position.y);
  if (direction.direction === "right") {
    context.arc(
      position.x + block.size,
      position.y + block.size / 2,
      block.radius,
      1.5 * Math.PI,
      0.5 * Math.PI,
      direction.type === "inner",
    );
  }
  context.lineTo(position.x + block.size, position.y + block.size);
  context.arc(
    position.x + block.size / 2,
    position.y + block.size,
    block.radius,
    0,
    Math.PI,
    true,
  );
  context.lineTo(position.x, position.y + block.size);
  context.arc(
    position.x,
    position.y + block.size / 2,
    block.radius,
    0.5 * Math.PI,
    1.5 * Math.PI,
    true,
  );
  context.lineTo(position.x, position.y);
  context.shadowColor = "rgba(0, 0, 0, .001)";
  context.shadowBlur = style === "correct" ? 20 : 4;
  context.lineWidth = 1.5;
  context.fillStyle =
    style === "correct" ? "rgba(0, 0, 0, .4)" : "rgba(0, 0, 0, .2)";
  context.strokeStyle =
    style === "correct"
      ? "rgba(255, 255, 255, .8)"
      : "rgba(255, 255, 255, .55)";
  if (style === "interference") context.setLineDash([4, 3]);
  context.stroke();
  context.closePath();
  context[operation]();
  if (style === "interference") context.setLineDash([]);
};

const drawCaptchaBrand = (context: CanvasRenderingContext2D) => {
  if (!captchaBrand) return;
  context.save();
  context.font = "600 14px MicrosoftYaHei";
  context.textAlign = "right";
  context.textBaseline = "bottom";
  context.fillStyle = "rgba(255, 255, 255, .82)";
  context.shadowColor = "rgba(0, 0, 0, .35)";
  context.shadowBlur = 2;
  context.fillText(captchaBrand, size.width - 10, size.height - 8);
  context.restore();
};

const drawBlockPosition = () => {
  const position = seededBlockPosition();
  coordinate.x = position.x;
  coordinate.y = position.y;

  const hash = hashSeed(`${props.seed}:interference`);
  const minX = 18;
  const minY = 38;
  const maxX = size.width - block.size - 18;
  const maxY = size.height - block.size - 18;
  const separation = block.size + block.radius * 2;
  let interferencePosition = { x: minX, y: minY };

  for (let attempt = 0; attempt < 8; attempt += 1) {
    const attemptHash = (hash + attempt * 2654435761) >>> 0;
    const candidate = {
      x: minX + (attemptHash % (maxX - minX + 1)),
      y: minY + ((attemptHash >>> 8) % (maxY - minY + 1)),
    };
    const separated =
      Math.abs(candidate.x - coordinate.x) >= separation ||
      Math.abs(candidate.y - coordinate.y) >= separation;
    if (separated) {
      interferencePosition = candidate;
      break;
    }
  }

  interference.x = interferencePosition.x;
  interference.y = interferencePosition.y;
  interference.direction = {
    direction: hash & 1 ? "right" : "top",
    type: hash & 2 ? "inner" : "outer",
  };
  return position.direction;
};

const image2Base64 = async (source: string) => {
  if (!/^https?:\/\//i.test(source)) return source;
  const response = await fetch(source, { mode: "cors" });
  if (!response.ok) throw new Error("captcha image request failed");
  const blob = await response.blob();
  return await new Promise<string>((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => resolve(String(reader.result));
    reader.onerror = () => reject(new Error("captcha image conversion failed"));
    reader.readAsDataURL(blob);
  });
};

const initImage = (image: CanvasImageSource) => {
  const imageContext = imageRef.value?.getContext("2d");
  const blockContext = blockRef.value?.getContext("2d");
  if (!imageContext || !blockContext) return false;

  imageContext.clearRect(0, 0, size.width, size.height);
  blockContext.clearRect(0, 0, size.width, size.height);
  imageContext.drawImage(image, 0, 0, size.width, size.height);
  imageContext.fillStyle = "#FFF";
  imageContext.shadowColor = "transparent";
  imageContext.shadowBlur = 0;
  imageContext.font = "bold 24px MicrosoftYaHei";
  imageContext.fillText("拖动滑块拼合图片", 12, 30);
  const direction = drawBlockPosition();
  drawBlock(imageContext, coordinate, direction, "fill", "correct");
  drawBlock(
    imageContext,
    interference,
    interference.direction,
    "fill",
    "interference",
  );
  drawCaptchaBrand(imageContext);

  const offscreen = document.createElement("canvas");
  offscreen.width = size.width;
  offscreen.height = size.height;
  const offscreenContext = offscreen.getContext("2d");
  if (!offscreenContext) return false;
  drawBlock(offscreenContext, coordinate, direction, "clip");
  offscreenContext.clip();
  offscreenContext.drawImage(image, 0, 0, size.width, size.height);

  const coordinateY = coordinate.y - block.radius * 2 + 1;
  const imageData = offscreenContext.getImageData(
    coordinate.x,
    coordinateY,
    block.real,
    block.real,
  );
  blockRef.value.width = block.real;
  blockRef.value.height = size.height;
  blockContext.clearRect(0, 0, block.real, size.height);
  blockContext.putImageData(imageData, coordinate.offset, coordinateY);
  return true;
};

let captchaRun = 0;
let lastInitAt = 0;
const initIntervalMs = 2100;
const failureDisplayMs = 800;

const sleep = (duration: number) =>
  new Promise<void>((resolve) => window.setTimeout(resolve, duration));

const isCurrentRun = (run: number) => run === captchaRun && open.value;

const waitForInitCooldown = async (run: number) => {
  const remaining = Math.max(0, initIntervalMs - (Date.now() - lastInitAt));
  if (!remaining) return true;
  params.tip = "正在等待验证码刷新 ···";
  await sleep(remaining);
  return isCurrentRun(run);
};

const isRateLimitMessage = (message: string) =>
  /频繁|稍后再试|too\s*frequent|rate\s*limit/i.test(message);

const initImageElem = async (run = captchaRun) => {
  loading.value = true;
  params.tip = "正在加载验证码图片 ···";
  try {
    const source = props.image;
    background.value = await image2Base64(source);
    if (!isCurrentRun(run)) return;

    const image = new Image();
    image.src = background.value;
    await new Promise<void>((resolve, reject) => {
      image.onload = () => resolve();
      image.onerror = () => reject(new Error("captcha image load failed"));
    });
    if (!isCurrentRun(run) || !initImage(image)) return;
    loading.value = false;
  } catch {
    if (!isCurrentRun(run)) return;
    loading.value = false;
    params.failed = true;
    params.tip = "验证码图片加载失败，请刷新验证";
  }
};

const initCaptcha = async () => {
  params.init = false;
  params.failed = false;
  params.tip = "正在加载验证码 ···";
  try {
    const result = await props.initAction?.();
    if (result !== true) {
      params.failed = true;
      const message = typeof result === "string" ? result : "请刷新页面重试";
      params.tip = `验证码加载失败：${message}`;
      return false;
    }
    params.init = true;
    params.failed = false;
    params.tip = "验证码已加载";
    lastInitAt = Date.now();
    return true;
  } catch (error: any) {
    params.failed = true;
    params.tip = `验证码加载失败：${error?.err_msg || "请刷新页面重试"}`;
    return false;
  }
};

const handleCaptchaModal = async () => {
  if (
    loading.value ||
    params.status.scanning ||
    params.status.being ||
    params.status.success
  )
    return;

  const run = ++captchaRun;
  open.value = true;
  loading.value = true;
  params.init = false;
  params.failed = false;
  params.status.scanning = true;
  params.status.being = true;
  params.status.success = false;
  params.tip = "正在加载验证码 ···";
  check.show = false;
  check.being = false;
  drag.moving = false;
  dragReset();
  await nextTick();

  if (!(await waitForInitCooldown(run)) || !isCurrentRun(run)) return;

  let initialized = await initCaptcha();
  if (!isCurrentRun(run)) return;

  if (!initialized && isRateLimitMessage(params.tip)) {
    params.failed = false;
    loading.value = true;
    params.tip = "正在等待验证码刷新 ···";
    await sleep(initIntervalMs);
    if (!isCurrentRun(run)) return;
    initialized = await initCaptcha();
  }

  if (!initialized || !isCurrentRun(run)) {
    loading.value = false;
    params.status.scanning = false;
    params.status.being = false;
    return;
  }

  params.status.scanning = false;
  await nextTick();
  await initImageElem(run);
  if (!isCurrentRun(run)) return;
  params.status.being = false;
  if (!params.failed) params.tip = "请移动滑块，完成验证";
};

const resetCaptchaStatus = () => {
  captchaRun += 1;
  open.value = false;
  loading.value = false;
  params.init = false;
  params.failed = false;
  params.status.scanning = false;
  params.status.being = false;
  params.status.success = false;
  params.tip = "正在加载验证码 ···";
  check.show = false;
  check.being = false;
  drag.moving = false;
  dragReset();
};

const handleClose = (status: "close" | "success" = "close") => {
  if (status === "close" && (loading.value || check.being)) return;
  captchaRun += 1;
  open.value = false;
  loading.value = false;
  params.init = false;
  params.status.scanning = false;
  params.status.being = false;
  drag.moving = false;
  check.show = false;
  check.being = false;
  dragReset();
  if (status === "success") {
    params.status.success = true;
    params.failed = false;
    params.tip = "通过验证";
    emit("success");
  } else {
    params.status.success = false;
    params.failed = false;
    params.tip = "验证码已关闭";
  }
};

const handleMaskClick = () => {
  if (loading.value || params.status.being || check.being) return;
  if (props.maskClosable) handleClose();
};

const getTracePoint = (event: PointerEvent | TouchEvent) => {
  if (!sliderRef.value) return null;
  const point =
    "touches" in event ? event.touches[0] || event.changedTouches[0] : event;
  if (!point) return null;
  const rect = sliderRef.value.getBoundingClientRect();
  return {
    x: Math.round(sliderMove.value + coordinate.offset),
    y: Math.round(point.clientY - rect.top),
    t: Math.max(0, Date.now() - time.start),
  };
};

const recordTracePoint = (point: CaptchaTraceRecord, force = false) => {
  if (!force && point.t - traceLastAt.value < 25) return;
  if (trace.value.length >= 120) return;
  const lastTime = traceLastAt.value;
  const nextPoint = {
    ...point,
    t: Math.max(point.t, lastTime + 1),
  };
  trace.value.push(nextPoint);
  traceLastAt.value = nextPoint.t;
};

const dragStart = (event: PointerEvent | TouchEvent) => {
  if (loading.value || params.failed || check.being || params.status.being)
    return;
  event.preventDefault();
  const point = "touches" in event ? event.touches[0] : event;
  if (!point || !sliderRef.value || !sliderBtnRef.value) return;
  const sliderRect = sliderRef.value.getBoundingClientRect();
  const buttonRect = sliderBtnRef.value.getBoundingClientRect();
  drag.originX = sliderRect.left;
  drag.offset = point.clientX - buttonRect.left;
  drag.moving = true;
  time.start = Date.now();
  trace.value = [];
  traceLastAt.value = -1;
  const startY = Math.round(point.clientY - sliderRect.top);
  recordTracePoint({ x: coordinate.offset, y: startY, t: 0 }, true);
  dragMoveHandler = dragMoving;
  window.addEventListener("pointermove", dragMoveHandler);
  window.addEventListener("pointerup", dragEnd, { once: true });
  window.addEventListener("touchmove", dragMoving as unknown as EventListener, {
    passive: false,
  });
  window.addEventListener("touchend", dragEnd as unknown as EventListener, {
    once: true,
  });
};

const dragMoving = (event: PointerEvent | TouchEvent) => {
  if (
    loading.value ||
    params.failed ||
    !drag.moving ||
    check.being ||
    !sliderRef.value
  )
    return;
  const point = "touches" in event ? event.touches[0] : event;
  if (!point) return;
  event.preventDefault();
  const rect = sliderRef.value.getBoundingClientRect();
  const max = rect.width - 54;
  sliderMove.value = Math.max(
    0,
    Math.min(max, point.clientX - drag.originX - drag.offset),
  );
  const tracePoint = getTracePoint(event);
  if (tracePoint) recordTracePoint(tracePoint);
};

const dragReset = () => {
  sliderMove.value = 0;
  trace.value = [];
  traceLastAt.value = 0;
};

const dragEnd = async (event?: PointerEvent | TouchEvent) => {
  if (!drag.moving) return;
  if (event) {
    const tracePoint = getTracePoint(event);
    if (tracePoint) recordTracePoint(tracePoint, true);
  }
  drag.moving = false;
  if (loading.value || params.failed) {
    dragReset();
    return;
  }
  time.end = Date.now();
  if (dragMoveHandler)
    window.removeEventListener("pointermove", dragMoveHandler);
  window.removeEventListener(
    "touchmove",
    dragMoving as unknown as EventListener,
  );
  await handleVerify();
};

const handleVerify = async () => {
  if (loading.value || params.failed || check.being || !params.init) return;
  check.being = true;
  const actualX = Math.round(sliderMove.value + coordinate.offset);
  const compactTrace = trace.value.map(
    (point) => [point.x, point.y, point.t] as CaptchaTracePoint,
  );
  const result = await props.verifyAction?.(actualX, compactTrace);
  if (result !== true) {
    check.num += 1;
    check.correct = false;
    check.tip = typeof result === "string" ? result : "验证码验证失败";
    check.show = true;
    const failedRun = captchaRun;
    await sleep(failureDisplayMs);
    if (!open.value || captchaRun !== failedRun) return;
    check.being = false;
    await handleRefresh();
    return;
  }

  check.correct = true;
  check.tip = `${Math.round((time.end - time.start) / 10) / 100}s速度完成图片拼合验证`;
  check.show = true;
  setTimeout(() => handleClose("success"), 400);
};

const handleRefresh = async () => {
  if (loading.value || params.status.being || check.being) return;

  const run = ++captchaRun;
  check.num = 0;
  check.correct = false;
  check.show = false;
  check.being = false;
  dragReset();
  loading.value = true;
  params.init = false;
  params.failed = false;
  params.status.scanning = true;
  params.status.being = true;
  params.tip = "正在重新获取验证码 ···";
  await nextTick();

  if (!(await waitForInitCooldown(run)) || !isCurrentRun(run)) return;
  let initialized = await initCaptcha();
  if (!initialized && isRateLimitMessage(params.tip)) {
    params.failed = false;
    params.tip = "正在等待验证码刷新 ···";
    await sleep(initIntervalMs);
    if (!isCurrentRun(run)) return;
    initialized = await initCaptcha();
  }
  if (!initialized || !isCurrentRun(run)) {
    loading.value = false;
    params.status.scanning = false;
    params.status.being = false;
    return;
  }

  params.status.scanning = false;
  await nextTick();
  await initImageElem(run);
  if (!isCurrentRun(run)) return;
  params.status.being = false;
  if (!params.failed) params.tip = "请移动滑块，完成验证";
};

const resetCaptcha = () => {
  resetCaptchaStatus();
  check.num = 0;
  check.correct = false;
  check.being = false;
};

onBeforeUnmount(() => {
  if (dragMoveHandler)
    window.removeEventListener("pointermove", dragMoveHandler);
  window.removeEventListener(
    "touchmove",
    dragMoving as unknown as EventListener,
  );
});

defineExpose({
  resetCaptcha,
  openCaptcha: handleCaptchaModal,
});
</script>

<style lang="scss" scoped>
.mi-captcha {
  display: none;
  width: 100%;
  min-width: 160px;
  font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
}

.mi-captcha-radar {
  position: relative;
  display: flex;
  width: 100%;
  height: 100%;
  min-height: 42px;
  align-items: center;
  border: 1px solid #386e57;
  box-shadow: 0 0 4px rgba(56, 110, 87, 0.35);
  color: #475569;
  cursor: pointer;
  overflow: hidden;
  transition: all 0.2s;
}

.mi-captcha-radar.is-failed {
  cursor: not-allowed;
  opacity: 0.7;
}

.mi-captcha-radar.is-success {
  cursor: default;
  background: rgba(56, 110, 87, 0.12);
  color: #386e57;
}

.mi-captcha-ready-icon,
.mi-captcha-scan-icon,
.mi-captcha-success-icon {
  position: relative;
  display: inline-flex;
  width: 30px;
  height: 30px;
  flex: 0 0 30px;
  align-items: center;
  justify-content: center;
  margin: 0 8px;
  border-radius: 50%;
}

.mi-captcha-ready-icon {
  border: 1px solid currentColor;
  animation: mi-captcha-pulse 1s linear infinite;
}

.mi-captcha-ready-icon::after {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: currentColor;
  content: "";
}

.mi-captcha-scan-icon {
  border: 3px solid currentColor;
  border-right-color: transparent;
  animation: mi-captcha-rotate 0.8s linear infinite;
}

.mi-captcha-success-icon {
  font-size: 20px;
}

.mi-captcha-being {
  width: 30px;
  margin: 0 8px;
  text-align: center;
}

.mi-captcha-tip {
  flex: 1;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.mi-captcha-layer {
  position: fixed;
  z-index: 202507011638;
  inset: 0;
}

.mi-captcha-mask {
  position: absolute;
  z-index: 0;
  inset: 0;
  background: rgba(15, 23, 42, 0.32);
}

.mi-captcha-modal {
  position: fixed;
  z-index: 1;
  top: 50%;
  left: 50%;
  width: 326px;
  max-width: calc(100vw - 24px);
  max-height: calc(100dvh - 24px);
  overflow-y: auto;
  transform: translate(-50%, -50%);
}

.mi-captcha-content {
  position: relative;
  overflow: hidden;
  border: 1px solid #386e57;
  border-radius: 8px;
  background: linear-gradient(140deg, #fff, #f1f5f9);
  box-shadow: 0 0 18px rgba(15, 23, 42, 0.28);
}

.mi-captcha-content-inner {
  position: relative;
  padding: 12px;
}

.mi-captcha-embed {
  position: relative;
  width: 300px;
  height: 180px;
  overflow: hidden;
  border-radius: 8px;
}

.mi-captcha-loading {
  position: absolute;
  z-index: 300;
  inset: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 14px;
  background: rgba(255, 255, 255, 0.92);
  color: #475569;
  font-size: 13px;
}

.mi-captcha-loading.is-error {
  color: #dc2626;
}

.mi-captcha-loading.is-error button {
  padding: 5px 12px;
  border: 1px solid #386e57;
  border-radius: 4px;
  background: #fff;
  color: #386e57;
  cursor: pointer;
}

.mi-captcha-modal-loading {
  position: absolute;
  z-index: 400;
  inset: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 14px;
  background: rgba(255, 255, 255, 0.92);
  color: #475569;
  font-size: 13px;
  pointer-events: auto;
}

.mi-captcha-spinner {
  width: 36px;
  height: 36px;
  border: 5px solid rgba(56, 110, 87, 0.22);
  border-top-color: #386e57;
  border-radius: 50%;
  animation: mi-captcha-rotate 0.8s linear infinite;
}

.mi-captcha-info {
  position: absolute;
  inset: 0;
}

.mi-captcha-info canvas {
  position: absolute;
  width: 300px;
  height: 180px;
  border-radius: 8px;
}

.mi-captcha-info canvas:first-child {
  z-index: 100;
}

.mi-captcha-info canvas:last-child {
  z-index: 200;
  width: 60px;
  height: 180px;
}

.mi-captcha-result {
  position: absolute;
  z-index: 220;
  left: 0;
  display: flex;
  width: 100%;
  height: 32px;
  align-items: center;
  padding-left: 12px;
  transition: bottom 0.25s;
}

.mi-captcha-result.is-success {
  background: #dcfce7;
  color: #15803d;
}

.mi-captcha-result.is-error {
  background: #fee2e2;
  color: #dc2626;
}

.mi-captcha-slider {
  position: relative;
  margin-top: 16px;
}

.mi-captcha-slider-track {
  display: flex;
  height: 38px;
  align-items: center;
  padding-left: 60px;
  border-radius: 20px;
  background: #334155;
  color: #f8fafc;
  font-size: 12px;
  overflow: hidden;
}

.mi-captcha-slider-track span {
  transition: opacity 0.2s;
}

.mi-captcha-slider-track span.is-hidden {
  opacity: 0;
}

.mi-captcha-slider-btn {
  position: absolute;
  top: -8px;
  left: 0;
  display: flex;
  width: 54px;
  height: 54px;
  align-items: center;
  justify-content: center;
  border: 1px solid #386e57;
  border-radius: 50%;
  background: #fff;
  box-shadow: 0 0 10px rgba(15, 23, 42, 0.25);
  cursor: grab;
  touch-action: none;
}

.mi-captcha-slider-btn:active {
  cursor: grabbing;
}

.mi-captcha-slider-btn:disabled {
  cursor: not-allowed;
  opacity: 0.65;
}

.mi-captcha-slider-icon {
  position: relative;
  display: block;
  width: 28px;
  height: 24px;
  border: 2px solid #386e57;
  border-radius: 4px;
}

.mi-captcha-slider-icon::before {
  position: absolute;
  top: -4px;
  left: 8px;
  width: 8px;
  height: 32px;
  background: #fff;
  content: "";
}

.mi-captcha-slider-icon i {
  position: absolute;
  z-index: 1;
  top: 11px;
  left: 3px;
  width: 18px;
  height: 2px;
  border-radius: 2px;
  background: #386e57;
  animation: mi-captcha-scan 1.5s linear infinite;
}

.mi-captcha-panel {
  display: flex;
  height: 50px;
  align-items: center;
  justify-content: space-between;
  padding: 0 12px;
  border-top: 1px solid rgba(56, 110, 87, 0.15);
}

.mi-captcha-panel-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.mi-captcha-panel-actions button,
.mi-captcha-panel-actions a {
  display: inline-flex;
  width: 24px;
  height: 24px;
  flex: 0 0 24px;
  align-items: center;
  justify-content: center;
  box-sizing: border-box;
  margin: 0;
  padding: 0;
  border: 0;
  background: transparent;
  color: #475569;
  cursor: pointer;
  line-height: 0;
  text-decoration: none;
}

.mi-captcha-panel-actions button:hover,
.mi-captcha-panel-actions a:hover {
  color: #386e57;
}

.mi-captcha-panel-actions button:disabled {
  cursor: not-allowed;
  opacity: 0.35;
}

.mi-captcha-action-icon {
  display: block;
  width: 16px;
  height: 16px;
  fill: none;
  stroke: currentColor;
  stroke-linecap: round;
  stroke-linejoin: round;
  stroke-width: 1.8;
}

.mi-captcha-panel-feedback {
  flex: 0 0 24px;
}

.mi-captcha-powered {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  color: #64748b;
  font-size: 12px;
}

.mi-captcha-powered-icon {
  width: 16px;
  height: 16px;
  flex: 0 0 16px;
}

.mi-captcha-scale-enter-active,
.mi-captcha-scale-leave-active {
  transition: opacity 0.2s;
}

.mi-captcha-scale-enter-from,
.mi-captcha-scale-leave-to {
  opacity: 0;
}

@keyframes mi-captcha-pulse {
  60% {
    transform: scale(0.75);
  }
}

@keyframes mi-captcha-rotate {
  to {
    transform: rotate(360deg);
  }
}

@keyframes mi-captcha-scan {
  0%,
  100% {
    top: 6px;
  }

  50% {
    top: 14px;
  }
}
</style>
