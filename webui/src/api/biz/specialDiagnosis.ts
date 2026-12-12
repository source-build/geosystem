import Request from "@/utils/request";

const modulePath = "/geo/special-diagnosis";
const tasks = `${modulePath}/tasks`;

export interface SpecialTokenUsage {
  input_tokens?: number;
  output_tokens?: number;
  total_tokens?: number;
  model_calls?: number;
  usage_reported_calls?: number;
}

export interface SpecialCompletionEstimate {
  earliest: string;
  latest: string;
}

export interface SpecialTask extends SpecialTokenUsage {
  id: number;
  created_at: string;
  completed_at?: string | null;
  estimated_completion?: SpecialCompletionEstimate;
  unit_price?: number;
  user_id?: number;
  initiator_name?: string;
  is_own?: boolean;
  keyword_preview?: string;
  keyword_samples?: string[];
  brand_preview?: string;
  brand_count?: number;
  platforms?: string;
  collecting?: number;
  analyzing?: number;
  captures_total?: number;
  captures_finished?: number;
  captures_unavailable?: number;
  captures_successful?: number;
  incomplete_platforms?: Array<{
    platform: string;
    successful: number;
    total: number;
  }>;
  recovery_words?: number;
  closed_words?: number;
  held_power?: number;
  charged?: number;
  refunded?: number;
  pending?: number;
  total: number;
  finished: number;
  failed: number;
  funding_status: "funding" | "active" | "rejected";
}

export interface SpecialReportProgress {
  stage: "platform" | "summary";
  platform?: string;
  completed: number;
  total: number;
  retrying?: boolean;
}

export interface SpecialWord extends SpecialTokenUsage {
  id: number;
  created_at?: string;
  updated_at?: string;
  keyword: string;
  brand: string;
  status: "collecting" | "pending" | "running" | "done" | "failed" | "closed";
  failure_reason?: string;
  report_progress?: SpecialReportProgress;
  metrics?: SpecialReportMetrics;
  report_version?: number;
  competitor_count?: number;
  capture_progress?: { total: number; finished: number; successful: number };
  platform_summaries?: SpecialWordPlatformSummary[];
  insight?: {
    conclusion?: string;
    platform_gaps?: string[];
    key_findings?: Array<
      Pick<SpecialCrossPlatformFinding, "subject" | "finding">
    >;
    competitors?: string[];
    research_count: number;
    research_points?: SpecialResearchPoint[];
    conflict_count: number;
    conflicts?: SpecialCrossPlatformFinding[];
    comparison?: NonNullable<SpecialReport["comparison"]>;
  };
}

export interface SpecialWordPlatformSummary {
  platform: string;
  status: SpecialAnswer["status"];
  capture_failure_reason?: string;
  result?: {
    mentioned: boolean | null;
    position: number | null;
    recommended: boolean | null;
    sentiment: string;
    competitors?: string[];
    citations: number;
  };
}

export interface SpecialAnswer {
  id: number;
  platform: string;
  status:
    | "waiting"
    | "queued"
    | "running"
    | "done"
    | "failed"
    | "timeout"
    | "unavailable";
  capture_failure_reason?: string;
  power_status: 0 | 1 | 2 | 3;
  answer?: {
    output?: {
      content?: string;
      hasSearch?: boolean;
      searchResults?: Array<{ title?: string; url?: string }> | null;
    };
  };
}

export interface SpecialCrossPlatformFinding {
  subject: string;
  finding: string;
  evidence: Array<{ platform: string; excerpt: string }>;
}

export interface SpecialReportMetrics {
  analyzed_platforms: number;
  mentioned: number;
  mention_rate: number;
  first_position: number;
  average_position: number | null;
  top_three?: number;
  ranked_platforms?: number;
  recommended?: number;
  finding_counts?: Record<string, number>;
  citations: number;
  target_official_platforms?: number;
  competitor_official_platforms?: number;
  alternative_platforms?: number;
}

export interface SpecialResearchPoint {
  issue: string;
  platform: string;
  evidence: string;
  direction: string;
}

export interface SpecialReport {
  version: number;
  metrics: SpecialReportMetrics;
  platforms: Array<{
    platform: string;
    mentioned: boolean | null;
    position: number | null;
    recommended?: boolean | null;
    findings?: Array<{
      kind: string;
      subject: string;
      detail: string;
      evidence: string;
    }> | null;
    sentiment: string;
    evidence: string[] | null;
    competitors: string[] | null;
    citations: Array<{
      title: string;
      url: string;
      role?: string;
      evidence?: string;
      source_index?: number;
      subject?: string;
    }> | null;
    source_candidate_count?: number;
    source_submitted_count?: number;
    answer_truncated?: boolean;
    core_only?: boolean;
  }>;
  competitor_summary?: Array<{ name: string; platforms: string[] }>;
  comparison?: {
    task_id: number;
    word_id: number;
    mention_rate_change: number;
    recommended_change: number;
    target_official_change: number;
    alternative_change: number;
  };
  summary: {
    conclusion: string;
    platform_gaps: string[] | null;
    brand_visibility?: SpecialCrossPlatformFinding[];
    competitor_insights?: SpecialCrossPlatformFinding[];
    source_insights?: SpecialCrossPlatformFinding[];
    decision_gaps?: SpecialCrossPlatformFinding[];
    conflicts?: SpecialCrossPlatformFinding[];
    sample_limits?: string[];
    research_points?: SpecialResearchPoint[];
  };
}

export interface SpecialWordDetail {
  word: SpecialWord;
  answers: SpecialAnswer[];
  report: SpecialReport | null;
  legacy_report: string;
  billing: {
    unit_price: number;
    funding_status: SpecialTask["funding_status"];
    charged: number;
    refunded: number;
    pending: number;
  };
}

export interface SpecialPricing {
  unit_price: number;
  available_power?: number;
}

export interface SpecialKeywordChoice {
  id: number;
  source: "keyword" | "topic" | "snapshot";
  text: string;
  main_keyword: string;
  brand_name?: string;
  owner_id?: number;
  owner_name?: string;
  created_at?: string | null;
}

export function listSpecialKeywords(params: {
  page: number;
  page_size: number;
  source?: "keyword" | "topic";
  main_keyword?: string;
  keyword_id?: number;
  owner_id?: number;
  own_only?: boolean;
  content?: string;
}) {
  return Request.GET(`${modulePath}/keywords`, params);
}

export function getSpecialPricing() {
  return Request.GET(`${modulePath}/pricing`);
}

export function createSpecialTask(
  keywordIds: number[],
  platforms: string[],
  expectedUnitPrice: number,
  topicIds: number[] = [],
  includeMemberTopics = false,
  source?: { taskId: number; wordIds: number[] },
) {
  return Request.POST(tasks, {
    keyword_ids: keywordIds,
    topic_ids: topicIds,
    include_member_topics: includeMemberTopics,
    source_task_id: source?.taskId,
    source_word_ids: source?.wordIds,
    platforms,
    expected_unit_price: expectedUnitPrice,
  });
}

export function resolveSpecialReports(
  taskId: number,
  action: "retry" | "refund",
) {
  return Request.POST(tasks, { report_task_id: taskId, report_action: action });
}

export interface SpecialTaskFilters {
  own_only?: boolean;
  search?: string;
  status?: string;
  platform?: string;
  created_from?: string;
  created_before?: string;
}

export function listSpecialTasks(
  before: number,
  filters: SpecialTaskFilters = {},
) {
  return Request.GET(tasks, { before, ...filters });
}

export function getSpecialTask(
  id: number,
  includePlatforms = false,
  includeMetrics = false,
) {
  return Request.GET(`${tasks}/${id}`, {
    include_platforms: includePlatforms || undefined,
    include_metrics: includeMetrics || undefined,
  });
}

export function getSpecialWord(taskId: number, wordId: number) {
  return Request.GET(`${tasks}/${taskId}/words/${wordId}`);
}

export interface SpecialTokenUsageEntry {
  id: string;
  stage: string;
  provider?: string;
  model?: string;
  platform?: string;
  keywords?: string[];
  retry: boolean;
  started_at: string;
  duration_ms: number;
  outcome: string;
  error_reason?: string;
  finish_reason?: string;
  input_tokens: number | null;
  output_tokens: number | null;
  total_tokens: number | null;
}

export function getSpecialTokenUsage(
  taskId: number,
  page = 1,
  wordId?: number,
) {
  return Request.GET(`${tasks}/${taskId}`, {
    include_token_usage: true,
    token_usage_page: page,
    token_usage_word_id: wordId,
  });
}
