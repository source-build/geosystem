import { createRemoteSession, revokeRemoteSession } from "@/api/device";
import { getLocalStoreToken } from "@/utils/auth";

export type RemoteState =
  "idle" | "creating" | "waiting" | "connecting" | "controlling" | "ended";
export type RemoteConnectionPath = "direct" | "relay";

export interface RemoteViewport {
  width: number;
  height: number;
  revision: number;
}
export interface RemoteInput {
  type:
    "move" | "down" | "up" | "wheel" | "keyDown" | "keyUp" | "text" | "release";
  x?: number;
  y?: number;
  button?: "left" | "middle" | "right";
  key?: string;
  modifiers?: string[];
  text?: string;
  deltaX?: number;
  deltaY?: number;
}
export interface RemoteWindow {
  id: string;
  title: string;
  kind: "main" | "task" | "authentication" | "app";
}
interface RemoteOptions {
  device_id: number;
  onWindows: (windows: RemoteWindow[], selectedId: string) => void;
  onState: (state: RemoteState, message: string) => void;
  onStream: (stream: MediaStream | null) => void;
  onViewport: (viewport: RemoteViewport | null) => void;
  onStunAddresses?: (side: "browser" | "device", addresses: string[]) => void;
  onConnectionPath?: (path: RemoteConnectionPath | null) => void;
  onLatency?: (milliseconds: number | null) => void;
}

export function getRemoteWebSocketURL(path: string): string {
  if (path !== "/online/common/ws/remote/connect")
    throw new Error("远控信令地址不符合协议");
  const base = new URL(
    import.meta.env.VITE_APP_API_GATEWAY || "/",
    window.location.origin,
  );
  if (
    !/^https?:$/.test(base.protocol) ||
    base.username ||
    base.password ||
    base.search ||
    base.hash
  ) {
    throw new Error("gateway 地址配置无效");
  }
  base.pathname = `${base.pathname.replace(/\/$/, "")}${path}`;
  base.protocol = base.protocol === "https:" ? "wss:" : "ws:";
  return base.toString();
}

export function getRemoteError(error: unknown): string {
  const detail = error as { err_msg?: string; message?: string; msg?: string };
  const message =
    detail?.err_msg || detail?.message || detail?.msg || "远控请求失败";
  return message;
}

export class WindowRemoteSession {
  private lifetime = new AbortController();
  private loginToken = "";
  private generation = 0;
  private sessionId = "";
  private socket: WebSocket | null = null;
  private peer: RTCPeerConnection | null = null;
  private channel: RTCDataChannel | null = null;
  private stream: MediaStream | null = null;
  private viewport: RemoteViewport | null = null;
  private lastRevision = -1;
  private windows: RemoteWindow[] = [];
  private selectedId = "";
  private pendingWindowId = "";
  private sequence = 0;
  private signals: Promise<void> = Promise.resolve();
  private pendingSignals = 0;
  private candidates: (RTCIceCandidateInit | null)[] = [];
  private remoteCandidateTypes = new Set<string>();
  private stunAddresses = {
    browser: new Set<string>(),
    device: new Set<string>(),
  };
  private localCandidates: (RTCIceCandidateInit | null)[] = [];
  private offerSent = false;
  private ready = false;
  private accepted = false;
  private iceServers: RTCIceServer[] = [];
  private deadline: ReturnType<typeof setTimeout> | undefined;
  private expiry: ReturnType<typeof setTimeout> | undefined;
  private heartbeat: ReturnType<typeof setInterval> | undefined;
  private lastPong = 0;
  private controlling = false;
  private latencyTimer: ReturnType<typeof setInterval> | undefined;
  private latencyId = 0;
  private latencyPending: { id: number; started: number } | null = null;

  constructor(private options: RemoteOptions) {}

  private current(generation: number): boolean {
    return (
      !this.lifetime.signal.aborted &&
      generation === this.generation &&
      this.checkLogin()
    );
  }

  private checkLogin = (): boolean => {
    if (this.lifetime.signal.aborted) return false;
    try {
      if (this.loginToken && getLocalStoreToken() === this.loginToken)
        return true;
    } catch {}
    this.stop("登录状态已清除或凭证已变化，远控已结束，请重新发起");
    return false;
  };

  private debug(...args: unknown[]): void {
    if (import.meta.env.DEV && args[0] === "ERROR")
      console.log("[remote]", ...args);
  }

  private armDeadline(
    message: string,
    milliseconds: number,
    describeIce?: () => string,
  ): void {
    clearTimeout(this.deadline);
    this.deadline = setTimeout(() => {
      const peer = this.peer;
      if (!peer) {
        this.stop(message);
        return;
      }
      const video = this.stream?.getVideoTracks()[0];
      const status = `ICE=${peer.iceConnectionState}，RTC=${peer.connectionState}，控制通道=${this.channel?.readyState || "未创建"}，应用视口=${this.viewport ? "已收到" : "未收到"}，视频=${video && !video.muted ? "已收到" : "未收到"}`;
      this.stop(
        `${message}（${status}）${describeIce ? `；${describeIce()}` : ""}`,
      );
    }, milliseconds);
  }

  async start(): Promise<void> {
    const generation = ++this.generation;
    this.options.onState("creating", "正在创建远控连接");
    try {
      this.loginToken = getLocalStoreToken() || "";
      if (!this.checkLogin()) return;
      window.addEventListener("storage", this.checkLogin, {
        signal: this.lifetime.signal,
      });
      const session = await createRemoteSession({
        device_id: this.options.device_id,
      });
      if (!this.current(generation)) {
        if (session?.session_id) await this.revoke(session.session_id);
        return;
      }
      this.sessionId = session?.session_id;
      if (
        !/^[a-f0-9]{64}$/i.test(this.sessionId) ||
        !session.ticket ||
        !Number.isFinite(session.expires_at) ||
        !Array.isArray(session.ice_servers)
      ) {
        throw new Error("远控会话响应不完整");
      }
      this.setExpiry(session.expires_at);
      this.iceServers = session.ice_servers;
      this.debug(
        "会话已创建",
        this.sessionId.slice(0, 8),
        "ICE 服务器",
        this.iceServers.length,
      );
      const socket = new WebSocket(getRemoteWebSocketURL(session.ws_path));
      this.socket = socket;
      this.armDeadline(
        "信令连接超时，请检查 gateway WebSocket 转发配置",
        15000,
      );
      socket.onopen = () => {
        if (!this.current(generation)) return;
        this.debug("信令连接已打开，发送票据认证");
        this.signal({ type: "authenticate", ticket: session.ticket });
        if (!this.current(generation)) return;
        this.lastPong = Date.now();
        this.heartbeat = setInterval(() => {
          if (!this.checkLogin()) return;
          if (Date.now() - this.lastPong > 15000)
            return this.stop("远控心跳超时");
          this.signal({ type: "ping" });
        }, 5000);
        this.armDeadline("设备准备超时，请重新连接", 45000);
        this.options.onState("waiting", "等待设备就绪，正在准备应用窗口连接");
      };
      socket.onmessage = (event) => {
        if (!this.current(generation)) return;
        if (typeof event.data !== "string" || event.data.length > 262144)
          return this.stop("远控信令数据无效");
        try {
          const message = JSON.parse(event.data);
          if (message.type !== "pong") {
            this.debug(
              "收到信令",
              message.type,
              message.type === "answer"
                ? `sdp ${String(message.sdp?.length ?? 0)} 字节`
                : message.type === "ice"
                  ? message.candidate
                    ? String(message.candidate.candidate).slice(0, 140)
                    : "候选收集结束"
                  : message.reason
                    ? `原因：${message.reason}`
                    : "",
            );
          }
          if (message.type === "pong") {
            this.lastPong = Date.now();
            return;
          }
          if (message.type === "close" || message.type === "error") {
            this.stop(
              getRemoteError({
                message: message.reason || message.message || "远控已结束",
              }),
            );
            return;
          }
          if (++this.pendingSignals > 128)
            return this.stop("远控待处理信令过多");
          this.signals = this.signals
            .then(async () => {
              if (this.current(generation))
                await this.handleSignal(message, generation);
            })
            .catch((error) => {
              if (this.current(generation)) this.stop(getRemoteError(error));
            })
            .finally(() => {
              --this.pendingSignals;
            });
        } catch {
          this.stop("无法解析远控信令");
        }
      };
      socket.onerror = () => {
        if (!this.current(generation)) return;
        this.debug("信令连接错误");
        this.stop("远控信令连接失败，请检查网络及 WebSocket 转发");
      };
      socket.onclose = () => {
        if (!this.current(generation)) return;
        this.debug("信令连接关闭");
        this.stop("远控信令已断开");
      };
    } catch (error) {
      if (this.current(generation)) this.stop(getRemoteError(error));
    }
  }

  private setExpiry(expiresAt: number): void {
    const remaining = expiresAt - Date.now();
    if (!Number.isFinite(remaining) || remaining <= 0 || remaining > 2147483647)
      throw new Error("远控会话有效期无效或已过期");
    clearTimeout(this.expiry);
    this.expiry = setTimeout(
      () => this.stop("远控会话已到期，请重新发起"),
      remaining,
    );
  }

  private signal(message: object): void {
    if (this.lifetime.signal.aborted) return;
    if (
      this.socket?.readyState !== WebSocket.OPEN ||
      this.socket.bufferedAmount > 65536
    ) {
      this.stop("远控信令拥塞或连接不可用");
      return;
    }
    const type = (message as { type?: string }).type ?? "未知";
    this.debug(
      "发送信令",
      type,
      type === "offer"
        ? `sdp ${String((message as { sdp?: string }).sdp?.length ?? 0)} 字节`
        : "",
    );
    try {
      this.socket.send(JSON.stringify(message));
    } catch {
      this.stop("发送远控信令失败");
    }
  }

  private recordStunAddress(
    side: "browser" | "device",
    candidate: string,
  ): void {
    const match =
      /^(?:a=)?candidate:\S+ \d+ \S+ \d+ ([0-9a-f:.]+) (\d{1,5}) typ srflx(?: |$)/i.exec(
        candidate,
      );
    if (!match || Number(match[2]) < 1 || Number(match[2]) > 65535) return;
    const [, ip, port] = match;
    const endpoint = ip.includes(":") ? `[${ip}]:${port}` : `${ip}:${port}`;
    const addresses = this.stunAddresses[side];
    if (addresses.has(endpoint)) return;
    addresses.add(endpoint);
    this.options.onStunAddresses?.(side, [...addresses]);
  }

  private async handleSignal(message: any, generation: number): Promise<void> {
    switch (message.type) {
      case "ready":
        if (
          this.ready ||
          message.session_id !== this.sessionId ||
          !Array.isArray(message.ice_servers)
        )
          throw new Error("远控就绪信令无效");
        this.setExpiry(message.expires_at);
        this.iceServers = message.ice_servers;
        this.ready = true;
        break;
      case "accepted":
        if (
          !this.ready ||
          this.accepted ||
          message.session_id !== this.sessionId
        )
          throw new Error("设备就绪信令无效");
        this.accepted = true;
        this.debug("设备就绪，建立媒体连接");
        await this.createPeer(generation);
        break;
      case "answer": {
        const peer = this.peer;
        if (
          !peer ||
          !this.offerSent ||
          peer.remoteDescription ||
          typeof message.sdp !== "string"
        )
          throw new Error("远控应答信令无效");
        await peer.setRemoteDescription({ type: "answer", sdp: message.sdp });
        if (!this.current(generation)) return;
        for (const line of message.sdp.split(/\r?\n/))
          this.recordStunAddress("device", line);
        for (const candidate of this.candidates.splice(0)) {
          await peer.addIceCandidate(candidate ?? undefined);
          if (!this.current(generation)) return;
        }
        break;
      }
      case "ice":
        if (
          !this.accepted ||
          !(
            message.candidate === null ||
            (message.candidate &&
              typeof message.candidate.candidate === "string")
          )
        )
          throw new Error("远控 ICE 候选无效");
        if (message.candidate !== null) {
          const type = /\btyp (host|srflx|prflx|relay)\b/.exec(
            message.candidate.candidate,
          )?.[1];
          if (type) this.remoteCandidateTypes.add(type);
          this.recordStunAddress("device", message.candidate.candidate);
        }
        if (!this.peer?.remoteDescription) {
          if (this.candidates.length >= 128)
            throw new Error("远控 ICE 候选过多");
          this.candidates.push(message.candidate);
        } else {
          await this.peer.addIceCandidate(message.candidate ?? undefined);
        }
        break;
      case "close":
        this.stop(
          getRemoteError({ message: message.reason || "设备已结束远控" }),
        );
        break;
      case "error":
        this.stop(
          getRemoteError({
            message: message.reason || message.message || "服务端拒绝远控请求",
          }),
        );
        break;
      default:
        throw new Error("收到不支持的远控信令");
    }
  }

  private async createPeer(generation: number): Promise<void> {
    this.options.onState("connecting", "设备已就绪，正在连接应用窗口");
    const iceUrls = this.iceServers.flatMap(({ urls }) =>
      typeof urls === "string" ? [urls] : urls,
    );
    const hasTurn = iceUrls.some((url) => /^turns?:/i.test(url));
    const iceFailureHint =
      iceUrls.length === 0
        ? "当前会话未收到 STUN/TURN 配置，请在配置中心检查远控 ICE 配置"
        : hasTurn
          ? "请检查 TURN 中继可达性及凭据"
          : "当前会话未收到 TURN 中继配置";
    const localCandidateTypes = new Set<string>();
    const iceErrorCodes = new Set<number>();
    const describeIce = () => {
      const codes = [...iceErrorCodes].join("/") || "无";
      return `浏览器候选=${[...localCandidateTypes].join("/") || "无"}，收到的设备候选=${[...this.remoteCandidateTypes].join("/") || "无"}，浏览器 ICE 服务错误码=${codes}；${iceFailureHint}`;
    };
    this.armDeadline("媒体或控制通道连接超时", 30000, describeIce);
    const peer = new RTCPeerConnection({ iceServers: this.iceServers });
    this.peer = peer;
    peer.addTransceiver("video", { direction: "recvonly" });
    const channel = peer.createDataChannel("control", { ordered: true });
    this.channel = channel;
    channel.onopen = () => {
      if (!this.current(generation)) return;
      this.debug("控制通道已打开");
      this.options.onState(
        "connecting",
        "控制通道已连接，等待 desktop 应用画面与窗口信息",
      );
      this.startLatency(generation);
      this.checkControlling();
    };
    channel.onclose = () => {
      if (!this.current(generation)) return;
      this.debug("控制通道关闭");
      this.stop("远控控制通道已关闭");
    };
    channel.onerror = () => {
      if (this.current(generation)) this.stop("远控控制通道异常");
    };
    channel.onmessage = (event) => {
      if (!this.current(generation)) return;
      try {
        if (typeof event.data !== "string" || event.data.length > 65536)
          throw new Error();
        const viewport = JSON.parse(event.data);
        if (viewport.type === "latencyPong") {
          const pending = this.latencyPending;
          if (
            pending &&
            Number.isSafeInteger(viewport.id) &&
            viewport.id === pending.id
          ) {
            this.latencyPending = null;
            const elapsed = performance.now() - pending.started;
            this.options.onLatency?.(
              elapsed >= 0 && elapsed <= 6000 ? Math.round(elapsed) : null,
            );
          }
          return;
        }
        if (viewport.type === "windows") {
          if (
            !Array.isArray(viewport.windows) ||
            viewport.windows.length > 128 ||
            typeof viewport.selected_id !== "string"
          )
            throw new Error();
          const windows = viewport.windows as RemoteWindow[];
          if (
            windows.some(
              (item) =>
                !item ||
                typeof item.id !== "string" ||
                !item.id ||
                item.id.length > 256 ||
                typeof item.title !== "string" ||
                item.title.length > 1000 ||
                !["main", "task", "authentication", "app"].includes(item.kind),
            ) ||
            new Set(windows.map((item) => item.id)).size !== windows.length ||
            (windows.length === 0
              ? viewport.selected_id !== ""
              : !windows.some((item) => item.id === viewport.selected_id))
          )
            throw new Error();
          if (
            !this.pendingWindowId &&
            this.selectedId === viewport.selected_id &&
            JSON.stringify(this.windows) === JSON.stringify(windows)
          )
            return;
          this.invalidateViewport();
          if (!this.current(generation)) return;
          this.windows = windows;
          this.selectedId = viewport.selected_id;
          this.pendingWindowId = "";
          this.options.onWindows(windows, this.selectedId);
          return;
        }
        if (viewport.type !== "viewport") return;
        if (!this.selectedId || this.pendingWindowId) return;
        if (
          !Number.isFinite(viewport.width) ||
          viewport.width <= 0 ||
          viewport.width > 32768 ||
          !Number.isFinite(viewport.height) ||
          viewport.height <= 0 ||
          viewport.height > 32768 ||
          !Number.isSafeInteger(viewport.revision) ||
          viewport.revision < 0
        )
          throw new Error();
        if (viewport.revision <= this.lastRevision) return;
        this.invalidateViewport();
        if (!this.current(generation)) return;
        this.lastRevision = viewport.revision;
        this.pendingWindowId = "";
        this.viewport = {
          width: viewport.width,
          height: viewport.height,
          revision: viewport.revision,
        };
        this.options.onViewport(this.viewport);
        this.checkControlling();
      } catch {
        this.stop("应用窗口视口数据无效");
      }
    };
    peer.ontrack = (event) => {
      if (!this.current(generation)) {
        event.track.stop();
        return;
      }
      if (event.track.kind !== "video") {
        event.track.stop();
        return;
      }
      this.stream = new MediaStream([event.track]);
      this.options.onStream(this.stream);
      this.debug(
        "收到视频轨",
        event.track.readyState,
        event.track.muted ? "静音" : "有画面",
      );
      event.track.onended = () => {
        if (this.current(generation)) this.stop("应用窗口画面已结束");
      };
      event.track.onmute = () => {
        if (!this.current(generation)) return;
        this.debug("视频转为静音");
        this.sendInput({ type: "release" });
        if (!this.current(generation)) return;
        this.controlling = false;
        this.options.onState(
          "connecting",
          "应用窗口画面暂停，已释放键鼠，正在等待画面恢复",
        );
        this.armDeadline("应用窗口画面恢复超时，请重新连接", 15000);
      };
      event.track.onunmute = () => {
        if (!this.current(generation)) return;
        this.debug("视频恢复画面");
        if (this.controlling) clearTimeout(this.deadline);
        this.checkControlling();
      };
      this.checkControlling();
    };
    peer.oniceconnectionstatechange = () => {
      if (this.current(generation)) this.debug("ICE", peer.iceConnectionState);
    };
    peer.onconnectionstatechange = () => {
      if (!this.current(generation)) return;
      this.debug("RTC", peer.connectionState, "ICE", peer.iceConnectionState);
      if (["failed", "closed", "disconnected"].includes(peer.connectionState)) {
        this.stop(
          `远控媒体连接中断（ICE=${peer.iceConnectionState}，RTC=${peer.connectionState}）；${describeIce()}`,
        );
      } else {
        if (!this.controlling)
          this.options.onState(
            "connecting",
            peer.connectionState === "connected"
              ? "WebRTC 已连接，等待 desktop 应用画面与窗口信息"
              : `正在建立 WebRTC 连接（ICE=${peer.iceConnectionState}，RTC=${peer.connectionState}）`,
          );
        this.checkControlling();
      }
    };
    peer.onicecandidateerror = (event) => {
      if (this.current(generation)) iceErrorCodes.add(event.errorCode);
    };
    peer.onicecandidate = (event) => {
      if (!this.current(generation)) return;
      if (event.candidate?.candidate === "") return;
      const candidate = event.candidate?.toJSON() ?? null;
      if (event.candidate?.type) localCandidateTypes.add(event.candidate.type);
      if (candidate?.candidate)
        this.recordStunAddress("browser", candidate.candidate);
      if (this.offerSent) this.signal({ type: "ice", candidate });
      else if (this.localCandidates.length < 128)
        this.localCandidates.push(candidate);
      else this.stop("本地 ICE 候选过多");
    };
    const offer = await peer.createOffer();
    if (!this.current(generation)) return;
    await peer.setLocalDescription(offer);
    if (!this.current(generation)) return;
    this.debug("offer 就绪，开始交换候选");
    this.signal({ type: "offer", sdp: peer.localDescription?.sdp });
    this.offerSent = true;
    for (const candidate of this.localCandidates.splice(0))
      this.signal({ type: "ice", candidate });
  }

  private async updateConnectionPath(generation: number): Promise<void> {
    const peer = this.peer;
    if (!peer || !this.options.onConnectionPath) return;
    let path: RemoteConnectionPath | null = null;
    try {
      const report = await peer.getStats();
      report.forEach((transport) => {
        if (
          transport.type !== "transport" ||
          !transport.selectedCandidatePairId
        )
          return;
        const pair = report.get(transport.selectedCandidatePairId);
        if (pair?.type !== "candidate-pair" || pair.state !== "succeeded")
          return;
        const local = report.get(pair.localCandidateId)?.candidateType;
        const remote = report.get(pair.remoteCandidateId)?.candidateType;
        if (local === "relay" || remote === "relay") path = "relay";
        else if (local && remote && path === null) path = "direct";
      });
    } catch {}
    if (this.current(generation) && this.peer === peer)
      this.options.onConnectionPath(path);
  }

  private startLatency(generation: number): void {
    clearInterval(this.latencyTimer);
    this.latencyPending = null;
    this.options.onLatency?.(null);
    const measure = (): void => {
      if (!this.current(generation) || this.channel?.readyState !== "open")
        return;
      void this.updateConnectionPath(generation);
      const now = performance.now();
      if (this.latencyPending) {
        if (now - this.latencyPending.started < 6000) return;
        this.latencyPending = null;
        this.options.onLatency?.(null);
      }
      if (this.channel.bufferedAmount > 4096) {
        this.options.onLatency?.(null);
        return;
      }
      const id = ++this.latencyId;
      this.latencyPending = { id, started: now };
      try {
        this.channel.send(JSON.stringify({ type: "latencyPing", id }));
      } catch {
        this.latencyPending = null;
        this.options.onLatency?.(null);
      }
    };
    this.latencyTimer = setInterval(measure, 2000);
    measure();
  }

  private checkControlling(): void {
    if (
      this.lifetime.signal.aborted ||
      this.controlling ||
      !this.viewport ||
      !this.stream ||
      this.stream.getVideoTracks()[0]?.muted !== false ||
      this.channel?.readyState !== "open" ||
      this.peer?.connectionState !== "connected"
    )
      return;
    this.controlling = true;
    clearTimeout(this.deadline);
    this.options.onState(
      "controlling",
      "控制中，点击画面后操作；离开浏览器输入区域即释放键鼠",
    );
  }

  private invalidateViewport(): void {
    this.sendInput({ type: "release" });
    if (this.lifetime.signal.aborted) return;
    this.controlling = false;
    this.viewport = null;
    this.options.onViewport(null);
    this.options.onState("connecting", "正在同步应用窗口画面");
    this.armDeadline("应用窗口画面准备超时，请重新连接", 30000);
  }

  selectWindow(windowId: string): boolean {
    const channel = this.channel;
    if (
      !this.checkLogin() ||
      channel?.readyState !== "open" ||
      !this.controlling ||
      this.pendingWindowId ||
      !this.windows.some((item) => item.id === windowId)
    )
      return false;
    if (windowId === this.selectedId) return true;
    this.invalidateViewport();
    if (this.lifetime.signal.aborted) return false;
    this.pendingWindowId = windowId;
    const payload = JSON.stringify({
      type: "selectWindow",
      window_id: windowId,
      seq: ++this.sequence,
    });
    if (
      channel.bufferedAmount + new TextEncoder().encode(payload).length >
      16384
    ) {
      this.stop("控制通道拥塞，无法安全切换应用窗口");
      return false;
    }
    try {
      channel.send(payload);
      return true;
    } catch {
      this.stop("切换应用窗口失败");
      return false;
    }
  }

  sendInput(input: RemoteInput): boolean {
    const channel = this.channel;
    if (this.lifetime.signal.aborted || channel?.readyState !== "open")
      return false;
    if (
      input.type !== "release" &&
      (!this.checkLogin() || !this.controlling || !this.viewport)
    )
      return false;
    if (input.type === "move" && channel.bufferedAmount > 4096) return false;
    const payload = JSON.stringify({
      ...input,
      seq: ++this.sequence,
      ...(input.type !== "release" && this.viewport
        ? { revision: this.viewport.revision }
        : {}),
    });
    if (
      channel.bufferedAmount + new TextEncoder().encode(payload).length >
      16384
    ) {
      this.stop("控制通道拥塞，为避免延迟键鼠操作已结束会话");
      return false;
    }
    try {
      channel.send(payload);
      return true;
    } catch {
      this.stop("发送控制指令失败");
      return false;
    }
  }

  private async revoke(id: string): Promise<void> {
    try {
      await revokeRemoteSession(id);
    } catch (error) {
      this.options.onState(
        "ended",
        `本地远控已结束，但服务端撤销失败：${getRemoteError(error)}。请检查设备端会话是否结束。`,
      );
    }
  }

  stop(reason = "远控已结束"): void {
    if (this.lifetime.signal.aborted) return;
    this.debug("会话结束：", reason);
    if (
      this.channel?.readyState === "open" &&
      this.channel.bufferedAmount < 16384
    ) {
      try {
        this.channel.send(
          JSON.stringify({ type: "release", seq: ++this.sequence }),
        );
      } catch {}
    }
    this.lifetime.abort();
    this.loginToken = "";
    ++this.generation;
    clearTimeout(this.deadline);
    clearTimeout(this.expiry);
    clearInterval(this.heartbeat);
    clearInterval(this.latencyTimer);
    this.latencyPending = null;
    this.options.onLatency?.(null);
    this.options.onConnectionPath?.(null);
    this.channel?.close();
    this.peer?.close();
    this.socket?.close();
    this.stream?.getTracks().forEach((track) => track.stop());
    this.stream = null;
    this.channel = null;
    this.peer = null;
    this.socket = null;
    this.viewport = null;
    this.candidates = [];
    this.localCandidates = [];
    this.options.onStream(null);
    this.options.onViewport(null);
    this.windows = [];
    this.selectedId = "";
    this.pendingWindowId = "";
    this.options.onWindows([], "");
    this.options.onState("ended", reason);
    if (this.sessionId) void this.revoke(this.sessionId);
  }
}
