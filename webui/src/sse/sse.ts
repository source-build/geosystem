import { SSEManager, MessageEventType, SSEEvent } from "./manager";

const sseManager = new SSEManager({ baseUrl: "" });
let isMerchantSSEInitialized = false;

export function initSSE() {
  sseManager.connect();

  if (isMerchantSSEInitialized) {
    console.log("[SSE] 已经初始化，跳过重复初始化");
    return;
  }

  isMerchantSSEInitialized = true;

  sseManager.addEventListener(MessageEventType.Connect, (event: SSEEvent) => {
    const data = JSON.parse(event.data);
    console.log("[监听连接事件] 连接成功事件:", data);
    sseManager.setOpenStatus();
  });

  sseManager.addEventListener(MessageEventType.Message, (event: SSEEvent) => {
    const data = JSON.parse(event.data);
    console.log("[监听消息事件] 收到消息:", data);
  });

  sseManager.addEventListener(MessageEventType.Heartbeat, (event: SSEEvent) => {
    console.log("[监听心跳事件] 收到心跳:", event.data);
  });

  sseManager.addEventListener(MessageEventType.Close, (event: SSEEvent) => {
    console.log("[监听关闭事件] 连接关闭:", event.data);
  });
}

export function closeSSE() {
  sseManager.clearAllListeners();
  sseManager.close();
  isMerchantSSEInitialized = false;
}

export function getSSEManager(): SSEManager | null {
  return sseManager;
}

export function isSSEConnected(): boolean {
  return sseManager?.isConnected() || false;
}
