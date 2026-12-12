import Request from "@/utils/request";

export interface PageResult<T> {
  rows: T[];
  total: number;
}

export interface Customer {
  id: number;
  customer_id: string;
  name: string;
  city_name: string;
  city_code: number;
  base_url: string;
  api_endpoint: string;
  enabled: boolean;
  key_id: string;
  public_key: string;
  created_at?: string;
}

export interface CustomerForm {
  name: string;
  city_name: string;
  city_code: number;
  base_url: string;
  api_endpoint: string;
  enabled: boolean;
}

export type NotificationType = "version" | "announcement" | "todo";

export interface CustomerNotification {
  id: number;
  notification_type: NotificationType;
  version_code?: number | null;
  version?: string | null;
  title: string;
  content: string;
  banner_enabled: boolean;
  banner_color: string;
  banner_expire_at?: string | null;
  status: "draft" | "published";
  created_by: number;
  created_at: string;
  published_at: string | null;
}

export interface Delivery {
  id: number;
  notification_id: number;
  notification_type: NotificationType;
  version_code?: number | null;
  customer_id: string;
  customer_name: string | null;
  customer_city_name: string | null;
  delivery_id: string;
  target_url: string;
  key_id: string;
  version?: string | null;
  title: string;
  published_at: string;
  status: "pending" | "sending" | "success" | "failed";
  attempts: number;
  http_status: number;
  last_error: string;
  last_attempt_at: string | null;
  acknowledged_at: string | null;
  read_at: string | null;
}

export interface DeliverySummary {
  total: number;
  success: number;
  failed: number;
  waiting: number;
  read: number;
  delivered_unread: number;
}

export function queryCustomers(params: {
  page: number;
  page_size: number;
  keyword?: string;
}) {
  return Request.GET("/system/customer/list", params);
}

export function getCustomer(customerId: string) {
  return Request.GET(
    `/system/customer/detail/${encodeURIComponent(customerId)}`,
  );
}

export function createCustomer(data: CustomerForm & { customer_id: string }) {
  return Request.POST("/system/customer/create", data);
}

export function editCustomer(customerId: string, data: CustomerForm) {
  return Request.PUT(
    `/system/customer/edit/${encodeURIComponent(customerId)}`,
    data,
  );
}

export function rotateCustomerKey(customerId: string) {
  return Request.POST(
    `/system/customer/rotate-key/${encodeURIComponent(customerId)}`,
  );
}

export function queryNotifications(params: {
  page: number;
  page_size: number;
  status?: string;
  notification_type?: NotificationType;
}) {
  return Request.GET(
    "/system/notification-publisher/notification/list",
    params,
  );
}

export function getNotification(id: number) {
  return Request.GET(
    `/system/notification-publisher/notification/detail/${id}`,
  );
}

export function createNotification(data: {
  notification_type: NotificationType;
  version_code?: number;
  version?: string;
  title: string;
  content: string;
  banner_enabled: boolean;
  banner_color: string;
  banner_expire_at?: string | null;
}) {
  return Request.POST(
    "/system/notification-publisher/notification/create",
    data,
  );
}

export function editNotification(
  id: number,
  data: {
    title: string;
    content: string;
    banner_enabled: boolean;
    banner_color: string;
    banner_expire_at?: string | null;
  },
) {
  return Request.PUT(
    `/system/notification-publisher/notification/edit/${id}`,
    data,
  );
}

export function publishNotification(id: number, customerIds: string[]) {
  return Request.POST(
    `/system/notification-publisher/notification/publish/${id}`,
    { customer_ids: customerIds },
  );
}

export function queryDeliveries(
  id: number,
  params: {
    page: number;
    page_size: number;
    status?: string;
    read_status?: "read" | "unread";
  },
) {
  return Request.GET(
    `/system/notification-publisher/delivery/list/${id}`,
    params,
  );
}

export function retryDelivery(id: number) {
  return Request.POST(`/system/notification-publisher/delivery/retry/${id}`);
}

export interface AssistWritingResult {
  title: string;
  content: string;
}

export interface AssistWritingTask {
  status: "pending" | "success" | "failed";
  title?: string;
  content?: string;
  error?: string;
}

export function assistNotificationWriting(data: {
  purpose: string;
  notification_type: NotificationType;
  tone?: string;
  words?: number;
}) {
  return Request.POST(
    "/system/notification-publisher/notification/assist",
    data,
  );
}

export function queryNotificationAssistTask(taskId: string) {
  return Request.GET(
    `/system/notification-publisher/notification/assist/task/${encodeURIComponent(taskId)}`,
  );
}
