import Request from "@/utils/request";

export function queryDeviceList(params: any) {
  return Request.GET("/online/device/list", params);
}

export function createDevice(params: any) {
  return Request.POST("/online/device", params);
}

export function updateDevice(id: any, params: any) {
  return Request.PUT(`/online/device/${id}`, params);
}

export function deleteDevice(id: any) {
  return Request.DELETE(`/online/device/${id}`);
}

export async function createRemoteSession(params: { device_id: number }) {
  const { data } = await Request.POST("/online/remote/session", params);
  if (data.code !== 0)
    throw new Error(data.err_msg || data.msg || "创建远控会话失败");
  return data.result as RemoteSession;
}

export interface RemoteSession {
  session_id: string;
  ticket: string;
  ws_path: string;
  expires_at: number;
  ice_servers: RTCIceServer[];
}

export async function revokeRemoteSession(id: string) {
  const { data } = await Request.DELETE(
    `/online/remote/session/${encodeURIComponent(id)}`,
  );
  if (data.code !== 0)
    throw new Error(data.err_msg || data.msg || "撤销远控会话失败");
}

export function queryAiWindowCount(params: any) {
  return Request.GET("/online/device/ai-window-count", params);
}

export function queryWindowList(params: any) {
  return Request.GET("/online/device/window-list", params);
}

export function createWindow(deviceCode: string, params: any) {
  return Request.POST(`/online/device/${deviceCode}/window`, params);
}

export function queryWindowDetail(
  deviceCode: string,
  windowId: string | number,
) {
  return Request.GET(`/online/device/window-detail`, {
    device_code: deviceCode,
    window_id: windowId,
  });
}

export async function setWindowSpecialDiagnosis(
  deviceCode: string,
  windowId: string,
  enabled: boolean,
) {
  const { data } = await Request.PUT(
    `/online/device/window-special-diagnosis?device_code=${encodeURIComponent(deviceCode)}`,
    { window_id: windowId, enabled },
  );
  if (data.code !== 0) throw data;
}

export function setWindowProxy(
  deviceCode: string,
  windowId: string,
  proxy: string,
  username?: string,
  password?: string,
) {
  return Request.PUT(
    `/online/device/window-proxy?device_code=${encodeURIComponent(deviceCode)}`,
    {
      window_id: windowId,
      proxy,
      username: username || "",
      password: password || "",
    },
  );
}

export function restartWindow(
  deviceCode: string,
  windowId: string,
  force = false,
) {
  return Request.PUT(
    `/online/device/window-restart?device_code=${encodeURIComponent(deviceCode)}`,
    { window_id: windowId, force },
  );
}

export async function deleteWindow(deviceId: number, windowId: string) {
  const { data } = await Request.DELETE(
    `/online/device/${deviceId}/window/${encodeURIComponent(windowId)}`,
  );
  if (data.code !== 0)
    throw new Error(data.err_msg || data.msg || "删除窗口失败");
}

export function queryWindowData(deviceCode: string, windowId: string) {
  return Request.GET(`/online/device/window-data`, {
    device_code: deviceCode,
    window_id: windowId,
  });
}

export function restartApp(deviceCode: string, force = false) {
  return Request.PUT(
    `/online/device/app-restart?device_code=${encodeURIComponent(deviceCode)}`,
    { force },
  );
}
