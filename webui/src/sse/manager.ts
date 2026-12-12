import { getLocalStoreToken } from "@/utils/auth";

export enum MessageEventType {
  Connect = "connect",
  Heartbeat = "heartbeat",
  Message = "message",
  Close = "close",
}

export interface SSEConfig {
  url?: string;
  timeout?: number;
  maxRetries?: number;
  retryInterval?: number;
  autoReconnect?: boolean;
  headers?: Record<string, string>;
  params?: Record<string, string>;
}

export interface SSEEvent {
  type: MessageEventType | string;
  data: string;
  id?: string;
  retry?: number;
}

export type SSEEventListener = (event: SSEEvent) => void;

export type SSEStatus = "connecting" | "open" | "closed" | "error";

export class SSEManager {
  private config: SSEConfig | null = null;
  private retryTimer: NodeJS.Timeout | null = null;
  private status: SSEStatus = "closed";
  private baseUrl: string = "";
  private buffer: string = "";
  private retryCount = 0;
  private serverRetryInterval: number | null = null;
  private abortController: AbortController | null = null;
  private listeners: Map<string, Set<SSEEventListener>> = new Map();

  constructor({ baseUrl }: { baseUrl?: string; deviceType?: string }) {
    if (baseUrl) {
      this.baseUrl = baseUrl;
      return;
    }

    this.baseUrl = import.meta.env.VITE_APP_API_GATEWAY;
  }

  async connect(config?: SSEConfig): Promise<void> {
    if (this.status === "open") {
      console.log("[SSE] 连接已建立，忽略本次连接请求");
      return;
    }

    this.resetConnection();

    this.config = {
      timeout: 30000,
      maxRetries: 10,
      retryInterval: 3000,
      autoReconnect: true,
      ...config,
    };

    this.setStatus("connecting");

    let token = getLocalStoreToken();
    const headers: Record<string, string> = config?.headers || {
      Accept: "text/event-stream",
      Authorization: "Bearer " + token,
    };
    if (!headers["Accept"]) {
      headers["Accept"] = "text/event-stream";
    }

    this.abortController = new AbortController();

    const queryParams = new URLSearchParams(config?.params || {}).toString();
    const url = `${this.baseUrl}/online/sse/connect${queryParams ? `?${queryParams}` : ""}`;

    try {
      const response = await fetch(url, {
        method: "GET",
        headers: headers,
        signal: this.abortController.signal,
      });
      console.log(response);
      if (!response.ok) {
        if (response.status == 400) {
          console.log("[SSE] 身份验证失败");
          this.setStatus("closed");
          return;
        }
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      this.setOpenStatus();

      const reader = response.body?.getReader();
      if (!reader) {
        throw new Error("无法获取响应流");
      }

      const decoder = new TextDecoder();
      let buffer = "";

      while (true) {
        const { done, value } = await reader.read();

        if (done) {
          console.log("[SSE] 流已结束");
          this.setStatus("closed");
          break;
        }

        try {
          const chunk = decoder.decode(value, { stream: true });
          buffer += chunk;

          this.processSSEData(chunk);
        } catch (error: any) {
          console.error("[SSE] 数据处理错误:", error);
        }
      }
    } catch (error: any) {
      if (error.name === "AbortError") {
        console.log("[SSE] 连接已取消");
        this.setStatus("closed");
      } else {
        this.setStatus("error");
        console.error("[SSE] 创建连接失败:", error);
      }
    }
  }

  resetConnection(): void {
    if (this.abortController) {
      this.abortController.abort();
      this.abortController = null;
    }

    if (this.retryTimer) {
      clearTimeout(this.retryTimer);
      this.retryTimer = null;
    }

    this.buffer = "";
    this.serverRetryInterval = null;
  }

  addEventListener(
    eventType: MessageEventType | string,
    listener: SSEEventListener,
  ): void {
    const key =
      typeof eventType === "string" ? eventType : (eventType as string);
    if (!this.listeners.has(key)) {
      this.listeners.set(key, new Set());
    }
    this.listeners.get(key)!.add(listener);
  }

  removeEventListener(
    eventType: MessageEventType | string,
    listener: SSEEventListener,
  ): void {
    const key =
      typeof eventType === "string" ? eventType : (eventType as string);
    const listeners = this.listeners.get(key);
    if (listeners) {
      listeners.delete(listener);
      if (listeners.size === 0) {
        this.listeners.delete(key);
      }
    }
  }

  clearAllListeners(): void {
    this.listeners.clear();
  }

  close(): void {
    this.resetConnection();
    this.setStatus("closed");
  }

  setOpenStatus(): void {
    this.retryCount = 0;
    this.setStatus("open");
  }

  getStatus(): SSEStatus {
    return this.status;
  }

  getConfig(): SSEConfig | null {
    return this.config;
  }

  isConnected(): boolean {
    return this.status === "open";
  }

  sendData(data: any): Promise<void> {
    return new Promise((resolve, reject) => {
      reject(new Error("SSE 是单向连接，不支持发送数据到服务器"));
    });
  }

  private processSSEData(data: string): void {
    this.buffer += data;

    const lines = this.buffer.split("\n");
    this.buffer = lines.pop() || "";

    let currentEvent: Partial<SSEEvent> = {};

    for (const line of lines) {
      const trimmedLine = line.trim();

      if (trimmedLine === "") {
        if (currentEvent.data !== undefined) {
          let eventType = currentEvent.type as MessageEventType;
          if (Object.values(MessageEventType).includes(eventType)) {
            eventType = eventType;
          }

          const event: SSEEvent = {
            type: eventType,
            data: currentEvent.data.replace(/\n$/, ""),
            id: currentEvent.id,
            retry: currentEvent.retry,
          };

          if (event.retry && !isNaN(event.retry)) {
            this.serverRetryInterval = event.retry;
            console.info(`[SSE] 服务端指定重连间隔: ${event.retry}ms`);
          }

          this.handleEvent(event);
          currentEvent = {};
        }
      } else if (trimmedLine.startsWith(":")) {
        continue;
      } else {
        const colonIndex = trimmedLine.indexOf(":");
        if (colonIndex > 0) {
          const field = trimmedLine.substring(0, colonIndex).trim();
          let value = trimmedLine.substring(colonIndex + 1).trim();

          if (value.startsWith(" ")) {
            value = value.substring(1);
          }

          switch (field) {
            case "data":
              currentEvent.data = (currentEvent.data || "") + value + "\n";
              break;
            case "event":
              currentEvent.type = value;
              break;
            case "id":
              currentEvent.id = value;
              break;
            case "retry":
              const retryValue = parseInt(value, 10);
              if (!isNaN(retryValue) && retryValue > 0) {
                currentEvent.retry = retryValue;
              }
              break;
          }
        }
      }
    }
  }

  private scheduleReconnect(): void {
    if (this.retryTimer) {
      clearTimeout(this.retryTimer);
    }

    if (!this.config || this.retryCount >= (this.config.maxRetries || 5)) {
      console.warn("[SSE] 达到最大重连次数，停止重连");
      return;
    }

    this.retryCount++;

    const interval =
      this.serverRetryInterval || this.config.retryInterval || 3000;

    console.warn(`[SSE] 将在 ${interval}ms 后进行第 ${this.retryCount} 次重连`);

    this.retryTimer = setTimeout(() => {
      if (this.config?.autoReconnect) {
        try {
          this.connect(this.config);
        } catch (error: any) {
          console.error("[SSE] 重连失败:", error);
        }
      }
    }, interval);
  }

  private setStatus(status: SSEStatus, stopReconnect: boolean = false): void {
    const oldStatus = this.status;
    this.status = status;

    if (oldStatus !== status) {
      console.info(`[SSE] 状态变更: ${oldStatus} -> ${status}`);
      if (!this.config?.autoReconnect || stopReconnect) return;

      if (status === "error" || status === "closed") {
        this.scheduleReconnect();
      }
    }
  }

  private handleEvent(event: SSEEvent): void {
    const key =
      typeof event.type === "string" ? event.type : (event.type as string);
    const typeListeners = this.listeners.get(key);
    if (typeListeners) {
      typeListeners.forEach((listener) => {
        try {
          listener(event);
        } catch (error: any) {
          console.error("[SSE] 事件监听器执行错误:", error);
        }
      });
    }

    const allListeners = this.listeners.get("*");
    if (allListeners) {
      allListeners.forEach((listener) => {
        try {
          listener(event);
        } catch (error: any) {
          console.error("[SSE] 通用事件监听器执行错误:", error);
        }
      });
    }
  }
}
