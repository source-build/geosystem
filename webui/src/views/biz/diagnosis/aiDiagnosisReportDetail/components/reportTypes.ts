export interface ReportSource {
  title: string;
  url: string;
  sitename?: string;
  summary?: string;
  linked_brands?: string[];
  count?: number;
}

export interface ReportQuestion {
  question: string;
  angle: string;
  user_scenario?: string;
}

export interface ReportAnswer extends ReportQuestion {
  platform: string;
  sequence?: number;
  ai_has_search?: boolean;
  mentioned?: boolean;
  mention_position?: number;
  mention_context_type?: string;
  mention_context_quote?: string;
  mention_description?: string;
  mentioned_brands?: string[];
  competitor_brands?: string[];
  sources?: ReportSource[];
}

export interface RawAnswer {
  input?: Partial<ReportQuestion>;
  output?: {
    content?: string;
    hasSearch?: boolean;
    searchResults?: unknown;
  };
}

export interface ReferenceMaterial extends ReportQuestion {
  platform: string;
  has_search?: boolean;
  search_results: unknown;
}

export interface Competitor {
  brand: string;
  mentioned_count?: number;
  mention_rate?: number;
  avg_position?: number;
  mentioned_platforms?: string[];
  mentioned_angles?: string[];
  recommend_reasons?: string[];
  ai_positioning?: string;
  strong_angles?: string[];
  weak_angles?: string[];
  advantage_over_target?: string;
  top_sources?: ReportSource[];
}

export interface CoreDiagnosisEvidence {
  kind: "recommendation" | "direct";
  platform: string;
  question: string;
  quote: string;
}

export interface CoreDiagnosis {
  core_issue: string;
  summary: string;
  why_priority: string;
  key_findings: string[];
  evidence: CoreDiagnosisEvidence[];
  next_steps: Array<{
    title: string;
    description: string;
    evidence_index: number;
  }>;
  limitations: string[];
}

export interface DiagnosisReport {
  core_diagnosis?: CoreDiagnosis;
  core_diagnosis_status?: "pending" | "completed" | "failed";
  report_id?: string;
  brand_name: string;
  industry_keywords?: string[];
  ai_platforms?: string[];
  total_answers?: number;
  brand_mention_count?: number;
  brand_mention_rate?: number;
  brand_avg_position?: number;
  brand_first_count?: number;
  brand_top3_count?: number;
  ai_duration_sec?: number;
  ai_raw_responses?: Record<string, string | RawAnswer[]>;
  generated_questions?: ReportQuestion[];
  answers?: ReportAnswer[];
  competitors?: Competitor[];
  context_distribution?: Record<string, number>;
  platform_summary?: Array<{
    platform: string;
    total?: number;
    mention_rate?: string | number;
    mentioned_count?: number;
    avg_position?: string | number;
    top_competitors?: string[];
  }>;
  previous_comparison?: {
    prev_report_id?: string;
    mention_rate_change?: number;
    avg_position_change?: number;
    mention_count_change?: number;
    new_competitors?: string[];
    disappeared_competitors?: string[];
  };
  executive_summary?: {
    overall_position?: string;
    key_findings?: string[];
    priority_focus?: string[];
  };
  brand_gap_analysis?: {
    content_gap?: string[];
    context_gap?: string[];
    positioning_gap?: string;
    root_cause_if_not_mentioned?: string;
  };
  platform_insights?: Array<{
    platform: string;
    possible_reason?: string;
    brand_diversity?: string;
    response_style?: string;
  }>;
  direct_question_analysis?: {
    answers?: Array<
      ReportQuestion & {
        platform: string;
        attitude?: string;
        quote?: string;
        evaluation?: string;
        competitor_brands?: string[];
        ai_has_search?: boolean;
      }
    >;
  };
}

export interface DiagnosisTask {
  id: number;
  user_id: number;
  status: number;
  city_name?: string;
  submit_time?: string;
  finish_time?: string;
  consumption_amount?: number;
  exception_stage?: number;
  exception_reason?: string;
}

export interface AnswerEvidence {
  answer: ReportAnswer;
  content: string;
  sources: ReportSource[];
  searchSources: ReportSource[];
}

export interface QuestionEvidence extends ReportQuestion {
  answers: AnswerEvidence[];
}
