import type { AxiosResponse } from "axios";
import Request from "@/utils/request";

type ApiResponse<T> = { code: number; result: T; err_msg?: string };

export type NotificationType = "version" | "announcement" | "todo";

export interface CustomerNotification {
  id: number | string;
  delivery_id: string;
  notification_type: NotificationType;
  version_code: number | string | null;
  version: string | null;
  title: string;
  published_at: string | null;
  read_at: string | null;
}

export interface CustomerNotificationDetail extends CustomerNotification {
  content: string;
  banner_enabled?: boolean;
  banner_color?: string;
}

export interface CustomerNotificationBanner {
  id: number | string;
  delivery_id: string;
  notification_type: NotificationType;
  title: string;
  banner_color: string;
  published_at: string | null;
}

export interface CustomerNotificationPage {
  rows: CustomerNotification[];
  total: number;
}

export interface CustomerNotificationUnread {
  count: number;
}

export function verifyMainStationConfig(data: any) {
  return Request.POST("/system/main-station/verify-config", data);
}

export function getCustomerNotificationUnread() {
  return Request.GET("/system/customer/notification/unread") as Promise<
    AxiosResponse<ApiResponse<CustomerNotificationUnread>>
  >;
}

export function getCustomerNotificationBanner() {
  return Request.GET("/system/customer/notification/banner") as Promise<
    AxiosResponse<ApiResponse<CustomerNotificationBanner | null>>
  >;
}

export function queryCustomerNotifications(params: {
  page: number;
  page_size: number;
}) {
  return Request.GET("/system/customer/notification/list", params) as Promise<
    AxiosResponse<ApiResponse<CustomerNotificationPage>>
  >;
}

export function getCustomerNotificationDetail(id: number | string) {
  return Request.GET(
    `/system/customer/notification/detail/${encodeURIComponent(id)}`,
  ) as Promise<AxiosResponse<ApiResponse<CustomerNotificationDetail>>>;
}
