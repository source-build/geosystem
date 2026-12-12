export type SmartPublishTaskStatus = 1 | 2 | 3 | 4;

export interface SmartPublishTask {
  id: number | string;
  tenant_id?: string;
  user_id?: number | string;
  name: string;
  idempotency_key?: string;
  group_id?: number | string;
  article_class_id?: number | string;
  start_time?: string;
  end_time?: string;
  daily_count?: number | string;
  total_budget?: number | string;
  spent_power?: number | string;
  published_count?: number | string;
  status?: SmartPublishTaskStatus;
  claim_user_id?: number | string;
  claim_at?: string;
  complete_at?: string;
  cancel_at?: string;
  cancel_reason?: string;
  remark?: string;
  created_at?: string;
  updated_at?: string;
  today_published?: number | string;
  today_todo?: number | string;
  article_pool_total?: number | string;
  remaining_budget?: number | string;
}

export interface TaskArticle {
  id: number | string;
  title: string;
  created_at?: string;
}

export interface TaskMedia {
  id: number | string;
  name: string;
  logo_url?: string;
  site_url?: string;
  power?: number | string;
  publish_duration?: number | string;
  publish_rate?: number | string;
}

export interface TaskPoolData {
  task: SmartPublishTask;
  remaining_budget: number | string;
  today_published: number | string;
  today_todo: number | string;
  articles: TaskArticle[];
  media: TaskMedia[];
}

export interface TaskPublishUser {
  avatar?: string;
  nick_name?: string;
}

export interface TaskPublishItem {
  id: number | string;
  article_id: number | string;
  media_id: number | string;
  power?: number | string;
  publish_url?: string;
  publish_user?: TaskPublishUser;
  publish_time?: string;
  status?: number;
  article_title?: string;
  media_name?: string;
}

export interface AccountItem {
  id: number | string;
  site_name?: string;
  account?: string;
  password?: string;
}

export interface PublishFormData {
  publish_url: string;
  publish_account?: string;
}
