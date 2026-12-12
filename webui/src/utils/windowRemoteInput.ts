import type { RemoteInput } from "@/utils/windowRemoteSession";

const navigationKeys: Record<string, string> = {
  Backspace: "Backspace",
  Delete: "Delete",
  Enter: "Enter",
  Tab: "Tab",
  ArrowUp: "Up",
  ArrowDown: "Down",
  ArrowLeft: "Left",
  ArrowRight: "Right",
  Home: "Home",
  End: "End",
  PageUp: "PageUp",
  PageDown: "PageDown",
};
const controlKeys = new Set([
  "A",
  "Up",
  "Down",
  "Left",
  "Right",
  "Home",
  "End",
  "Backspace",
  "Delete",
]);
const pointerButtons = ["left", "middle", "right"] as const;

export function getRemotePosition(
  video: HTMLVideoElement,
  event: MouseEvent,
  clamp = false,
) {
  const rect = video.getBoundingClientRect();
  if (!video.videoWidth || !video.videoHeight || !rect.width || !rect.height)
    return null;
  const scale = Math.min(
    rect.width / video.videoWidth,
    rect.height / video.videoHeight,
  );
  const width = video.videoWidth * scale;
  const height = video.videoHeight * scale;
  const x = (event.clientX - rect.left - (rect.width - width) / 2) / width;
  const y = (event.clientY - rect.top - (rect.height - height) / 2) / height;
  if (!clamp && (x < 0 || x > 1 || y < 0 || y > 1)) return null;
  return { x: Math.max(0, Math.min(1, x)), y: Math.max(0, Math.min(1, y)) };
}

export class WindowRemoteInput {
  private events = new AbortController();
  private pendingMove: { x: number; y: number } | null = null;
  private moveTimer: ReturnType<typeof setTimeout> | undefined;
  private pointer: number | null = null;
  private keys = new Map<string, { key: string; modifiers: string[] }>();
  private composing = false;
  private compositionText = "";
  private compositionTimer: ReturnType<typeof setTimeout> | undefined;

  constructor(
    private region: HTMLTextAreaElement,
    private video: HTMLVideoElement,
    private enabled: () => boolean,
    private send: (input: RemoteInput) => boolean,
  ) {
    const options = { signal: this.events.signal };
    region.addEventListener("pointerdown", this.handlePointerDown, options);
    region.addEventListener("pointermove", this.handlePointerMove, options);
    region.addEventListener("pointerup", this.handlePointerUp, options);
    region.addEventListener("pointercancel", this.release, options);
    region.addEventListener(
      "lostpointercapture",
      this.handleLostPointerCapture,
      options,
    );
    region.addEventListener("wheel", this.handleWheel, {
      ...options,
      passive: false,
    });
    region.addEventListener("keydown", this.handleKeyDown, options);
    region.addEventListener("keyup", this.handleKeyUp, options);
    region.addEventListener("beforeinput", this.handleBeforeInput, options);
    region.addEventListener("input", this.handleInput, options);
    region.addEventListener(
      "compositionstart",
      this.handleCompositionStart,
      options,
    );
    region.addEventListener(
      "compositionend",
      this.handleCompositionEnd,
      options,
    );
    region.addEventListener("blur", this.release, options);
    region.addEventListener("contextmenu", this.preventDefault, options);
    region.addEventListener("paste", this.preventDefault, options);
    region.addEventListener("copy", this.preventDefault, options);
    region.addEventListener("cut", this.preventDefault, options);
    region.addEventListener("drop", this.preventDefault, options);
    region.addEventListener("dragstart", this.preventDefault, options);
    window.addEventListener("blur", this.release, options);
    document.addEventListener(
      "visibilitychange",
      this.handleVisibility,
      options,
    );
  }

  private focused = (): boolean =>
    this.enabled() && document.activeElement === this.region;

  private preventDefault = (event: Event): void => {
    event.preventDefault();
  };

  private handleVisibility = (): void => {
    if (document.hidden) this.release();
  };

  private handlePointerDown = (event: PointerEvent): void => {
    event.preventDefault();
    if (
      !this.enabled() ||
      !event.isPrimary ||
      event.button < 0 ||
      event.button > 2
    )
      return;
    const point = getRemotePosition(this.video, event);
    if (!point) return;
    this.region.focus({ preventScroll: true });
    try {
      this.region.setPointerCapture(event.pointerId);
    } catch {
      return;
    }
    this.pointer = event.pointerId;
    this.send({ type: "down", ...point, button: pointerButtons[event.button] });
  };

  private handlePointerMove = (event: PointerEvent): void => {
    if (!this.focused() || !event.isPrimary) return;
    const point = getRemotePosition(this.video, event, this.pointer !== null);
    if (!point) return;
    this.pendingMove = point;
    if (this.moveTimer) return;
    this.moveTimer = setTimeout(() => {
      this.moveTimer = undefined;
      if (this.pendingMove && this.focused())
        this.send({ type: "move", ...this.pendingMove });
      this.pendingMove = null;
    }, 34);
  };

  private handlePointerUp = (event: PointerEvent): void => {
    if (
      !this.focused() ||
      this.pointer !== event.pointerId ||
      event.button < 0 ||
      event.button > 2
    )
      return;
    const point = getRemotePosition(this.video, event, true);
    clearTimeout(this.moveTimer);
    this.moveTimer = undefined;
    this.pendingMove = null;
    if (!point) {
      this.release();
      return;
    }
    this.send({ type: "up", ...point, button: pointerButtons[event.button] });
    if (!event.buttons) {
      const pointer = this.pointer;
      this.pointer = null;
      if (pointer !== null && this.region.hasPointerCapture(pointer)) {
        try {
          this.region.releasePointerCapture(pointer);
        } catch {}
      }
    }
  };

  private handleLostPointerCapture = (event: PointerEvent): void => {
    if (this.pointer === event.pointerId) this.release();
  };

  private handleWheel = (event: WheelEvent): void => {
    if (!this.focused()) return;
    event.preventDefault();
    const point = getRemotePosition(this.video, event);
    if (!point) return;
    const scale =
      event.deltaMode === 1
        ? 16
        : event.deltaMode === 2
          ? this.video.clientHeight
          : 1;
    const deltaX = event.deltaX * scale;
    const deltaY = event.deltaY * scale;
    if (!Number.isFinite(deltaX) || !Number.isFinite(deltaY)) return;
    this.send({
      type: "wheel",
      ...point,
      deltaX: Math.max(-2000, Math.min(2000, deltaX)),
      deltaY: Math.max(-2000, Math.min(2000, deltaY)),
    });
  };

  private handleKeyDown = (event: KeyboardEvent): void => {
    if (!this.focused()) return;
    event.stopPropagation();
    if (event.key === "Escape" && !event.isComposing) {
      event.preventDefault();
      this.release();
      this.region.blur();
      return;
    }
    if (
      event.metaKey ||
      event.altKey ||
      (event.shiftKey && event.key === "Delete")
    ) {
      event.preventDefault();
      this.release();
      return;
    }
    if (event.isComposing || this.composing || event.keyCode === 229) {
      if (event.ctrlKey) event.preventDefault();
      return;
    }
    const key =
      event.ctrlKey && event.code === "KeyA" ? "A" : navigationKeys[event.key];
    if (event.ctrlKey && (!key || !controlKeys.has(key))) {
      event.preventDefault();
      this.release();
      return;
    }
    if (key) {
      event.preventDefault();
      const modifiers = [
        ...(event.shiftKey ? ["shift"] : []),
        ...(event.ctrlKey ? ["control"] : []),
      ];
      this.keys.set(event.code, { key, modifiers });
      this.send({ type: "keyDown", key, modifiers });
    } else if (
      event.key.length > 1 &&
      event.key !== "Shift" &&
      event.key !== "Process" &&
      event.key !== "Dead"
    ) {
      event.preventDefault();
    }
  };

  private handleKeyUp = (event: KeyboardEvent): void => {
    if (!this.focused()) return;
    event.stopPropagation();
    const pressed = this.keys.get(event.code);
    if (!pressed) return;
    this.keys.delete(event.code);
    event.preventDefault();
    this.send({ type: "keyUp", ...pressed });
  };

  private insertText = (text: string): void => {
    if (!this.focused() || !text) return;
    let chunk = "";
    for (const character of text) {
      if (chunk.length + character.length > 2000) {
        if (!this.send({ type: "text", text: chunk })) return;
        chunk = "";
      }
      chunk += character;
    }
    if (chunk) this.send({ type: "text", text: chunk });
  };

  private handleBeforeInput = (event: InputEvent): void => {
    if (!this.focused()) {
      event.preventDefault();
      return;
    }
    event.stopPropagation();
    if (event.isComposing || this.composing) return;
    event.preventDefault();
    if (
      event.inputType === "insertText" &&
      event.data &&
      event.data !== this.compositionText
    )
      this.insertText(event.data);
  };

  private handleInput = (): void => {
    if (!this.composing) this.region.value = "";
  };

  private handleCompositionStart = (): void => {
    this.composing = this.focused();
  };

  private handleCompositionEnd = (event: CompositionEvent): void => {
    if (!this.composing) return;
    this.composing = false;
    this.insertText(event.data);
    this.compositionText = event.data;
    clearTimeout(this.compositionTimer);
    this.compositionTimer = setTimeout(() => {
      this.compositionText = "";
    }, 0);
    this.region.value = "";
  };

  release = (): void => {
    clearTimeout(this.moveTimer);
    clearTimeout(this.compositionTimer);
    this.moveTimer = undefined;
    this.pendingMove = null;
    this.composing = false;
    this.compositionText = "";
    this.region.value = "";
    this.keys.clear();
    const pointer = this.pointer;
    this.pointer = null;
    if (pointer !== null && this.region.hasPointerCapture(pointer)) {
      try {
        this.region.releasePointerCapture(pointer);
      } catch {}
    }
    this.send({ type: "release" });
  };

  dispose(): void {
    this.events.abort();
    this.release();
  }
}
