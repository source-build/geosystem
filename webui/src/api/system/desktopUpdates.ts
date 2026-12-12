import Request from "@/utils/request";
import axios, { type AxiosProgressEvent, type AxiosResponse } from "axios";
import type { PageResult } from "./updatePublisher";

type Platform = "windows" | "macos";
export type DesktopDeviceState =
  | "pending"
  | "waiting_idle"
  | "downloading"
  | "installing"
  | "updated"
  | "failed";

export interface DesktopRelease {
  id: string;
  platform: Platform;
  arch: string;
  version: string;
  effective_at: string;
  created_at: string;
  installer: string;
  customer_count: number;
  pending_count?: number;
  waiting_idle_count?: number;
  downloading_count?: number;
  installing_count?: number;
  updated_count?: number;
  failed_count?: number;
}

export interface DesktopDevice {
  id: string;
  customer_id: string;
  customer_name: string;
  name: string;
  platform: Platform;
  arch: string;
  current_version: string;
  last_seen_at: string | null;
  state?: DesktopDeviceState;
  reason?: string;
}

type Page = { page: number; page_size: number; customer_id?: string };
type Response<T> = Promise<
  AxiosResponse<{ code: number; result: T; err_msg?: string }>
>;
const base = "/system/desktop-updates";

export function queryDesktopReleases(
  page: Page,
): Response<PageResult<DesktopRelease>> {
  return Request.GET(`${base}/releases`, page);
}

type ReleaseTargets = {
  platform: Platform;
  arch: string;
  customer_ids: string[];
};
type UploadLink = { url: string; headers: Record<string, string> };
type ReleaseUpload = {
  id: string;
  installer: UploadLink;
  blockmap: UploadLink;
  manifest: UploadLink;
};

export function prepareDesktopReleaseUpload(
  data: ReleaseTargets & {
    installer_size: number;
    blockmap_size: number;
    manifest_size: number;
  },
): Response<ReleaseUpload> {
  return Request.POST(`${base}/uploads`, data);
}

export function uploadDesktopReleaseFile(
  link: UploadLink,
  file: File,
  onUploadProgress: (event: AxiosProgressEvent) => void,
) {
  return axios.put(link.url, file, {
    headers: link.headers,
    timeout: 15 * 60_000,
    onUploadProgress,
  });
}

export function publishDesktopRelease(
  data: ReleaseTargets & { upload_id: string; effective_at: string },
): Response<DesktopRelease> {
  return Request.request({
    url: `${base}/releases`,
    method: "POST",
    params: data,
    timeout: 15 * 60_000,
  });
}

export function queryDesktopDevices(
  page: Page,
  releaseId?: string,
): Response<PageResult<DesktopDevice>> {
  const path = releaseId ? `/releases/${releaseId}/devices` : "/devices";
  return Request.GET(base + path, page);
}

export function registerDesktopDevice(data: {
  customer_id: string;
  name: string;
  platform: Platform;
  arch: string;
}): Response<{ device: DesktopDevice; token: string }> {
  return Request.POST(`${base}/devices`, data);
}

export function rotateDesktopToken(
  deviceId: string,
): Response<{ token: string }> {
  return Request.POST(`${base}/devices/${deviceId}/rotate-token`);
}
