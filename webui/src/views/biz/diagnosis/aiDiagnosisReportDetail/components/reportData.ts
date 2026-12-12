import type {
  AnswerEvidence,
  DiagnosisReport,
  QuestionEvidence,
  RawAnswer,
  ReferenceMaterial,
  ReportSource,
} from "./reportTypes";
import iconDoubao from "@/assets/imgs/ai/doubao.png";
import iconKimi from "@/assets/imgs/ai/kimi.png";
import iconDeepseek from "@/assets/imgs/ai/deepseek.png";
import iconYiyan from "@/assets/imgs/ai/yiyan.png";
import iconYuanbao from "@/assets/imgs/ai/yuanbao.png";
import iconQianwen from "@/assets/imgs/ai/qianwen.png";
import iconGlm from "@/assets/imgs/ai/glm.png";
import iconNano from "@/assets/imgs/ai/nano.png";

export const platformNames: Record<string, string> = {
  doubao: "豆包",
  kimi: "Kimi",
  deepseek: "DeepSeek",
  yiyan: "文心一言",
  yuanbao: "腾讯元宝",
  qianwen: "通义千问",
  glm: "智谱清言",
  nano: "纳米AI",
};
export const platformIcons: Record<string, string> = {
  doubao: iconDoubao,
  kimi: iconKimi,
  deepseek: iconDeepseek,
  yiyan: iconYiyan,
  yuanbao: iconYuanbao,
  qianwen: iconQianwen,
  glm: iconGlm,
  nano: iconNano,
};
export function cleanAiAnswerMarkup(text: string) {
  return text
    .replace(/:[a-z-]+\[([^\]]*)\]\{[^}]*\}/g, "$1")
    .replace(
      /\[\[inline_action_reply_\d+\]\]|\[\(video_note_list_\d+\)\]/g,
      "",
    );
}
export const contextNames: Record<string, string> = {
  focus: "重点推荐",
  normal: "一般推荐",
  brief: "顺带提及",
  negative: "负面评价",
};
export const recommendationAngles = [
  "通用推荐",
  "场景推荐",
  "价位推荐",
  "功能推荐",
  "对比推荐",
];

function record(value: unknown): value is Record<string, unknown> {
  return value !== null && typeof value === "object" && !Array.isArray(value);
}

function text(value: unknown): string {
  return typeof value === "string" ? value.trim() : "";
}

export function safeUrl(value: unknown): string {
  const url = text(value);
  try {
    return ["http:", "https:"].includes(new URL(url).protocol) ? url : "";
  } catch {
    return "";
  }
}

export function sourceHost(url: string): string {
  try {
    return new URL(url).hostname.replace(/^www\./, "");
  } catch {
    return "";
  }
}

export function sourceKey(url: string): string {
  try {
    const value = new URL(url);
    value.hash = "";
    return value.href;
  } catch {
    return url;
  }
}

export function normalizeSources(value: unknown): ReportSource[] {
  if (Array.isArray(value)) return value.flatMap(normalizeSources);
  if (!record(value)) return [];
  const url = safeUrl(value.url || value.link || value.href);
  if (!url) return Object.values(value).flatMap(normalizeSources);
  return [
    {
      url,
      title: text(value.title || value.name) || url,
      summary: text(value.summary || value.description || value.snippet),
      sitename: text(value.sitename || value.site_name || value.site),
      linked_brands: Array.isArray(value.linked_brands)
        ? [...new Set(value.linked_brands.map(text).filter(Boolean))]
        : [],
      count: Number(value.count) || 0,
    },
  ];
}

export function uniqueSources(sources: ReportSource[]): ReportSource[] {
  const result = new Map<string, ReportSource>();
  sources.forEach((source) => {
    const key = sourceKey(source.url);
    const previous = result.get(key);
    result.set(
      key,
      previous
        ? {
            ...previous,
            linked_brands: [
              ...new Set([
                ...(previous.linked_brands || []),
                ...(source.linked_brands || []),
              ]),
            ],
          }
        : source,
    );
  });
  return [...result.values()];
}

export function rawAnswers(
  report: DiagnosisReport,
): Record<string, RawAnswer[]> {
  const result: Record<string, RawAnswer[]> = {};
  Object.entries(report.ai_raw_responses || {}).forEach(([platform, value]) => {
    try {
      const parsed = typeof value === "string" ? JSON.parse(value) : value;
      result[platform] = Array.isArray(parsed) ? parsed.filter(record) : [];
    } catch {
      result[platform] = [];
    }
  });
  return result;
}

export function usableContent(content: unknown): boolean {
  const value = text(content);
  if (!value) return false;
  if (
    value.length < 600 &&
    /免费额度已用完|额度已耗尽|调研在后台跑着/.test(value)
  )
    return false;
  if (
    value.length < 120 &&
    /^(?:我(?:再|将|先)?|正在)?(?:调用|使用)[\s\S]*搜索工具[\s\S]*(?:获取信息|搜索信息|补充搜索|获取更多信息)[。.!！\s]*$/.test(
      value,
    )
  )
    return false;
  return true;
}

export function questionEvidence(
  report: DiagnosisReport,
  materials: ReferenceMaterial[],
): QuestionEvidence[] {
  const raw = rawAnswers(report);
  const questions = new Map<string, QuestionEvidence>();
  (report.generated_questions || []).forEach((question) => {
    if (recommendationAngles.includes(question.angle))
      questions.set(question.question, { ...question, answers: [] });
  });
  (report.answers || []).forEach((answer) => {
    if (!answer.question || !recommendationAngles.includes(answer.angle))
      return;
    const rows = raw[answer.platform];
    const original = rows?.find(
      (row) => row.input?.question === answer.question,
    );
    if (rows && !usableContent(original?.output?.content)) return;
    const group = questions.get(answer.question) || {
      question: answer.question,
      angle: answer.angle,
      user_scenario: answer.user_scenario,
      answers: [],
    };
    if (group.answers.some((item) => item.answer.platform === answer.platform))
      return;
    const fallbackSources = materials
      .filter(
        (item) =>
          item.platform === answer.platform &&
          item.question === answer.question,
      )
      .flatMap((item) => normalizeSources(item.search_results));
    group.answers.push({
      answer,
      content: original?.output?.content || "",
      sources: uniqueSources(normalizeSources(answer.sources)),
      searchSources: uniqueSources(
        original
          ? normalizeSources(original.output?.searchResults)
          : fallbackSources,
      ),
    });
    questions.set(answer.question, group);
  });
  return [...questions.values()];
}

export function evidenceStats(groups: QuestionEvidence[]) {
  const answers = groups.flatMap((group) => group.answers);
  const mentioned = answers.filter((item) => item.answer.mentioned);
  const positions = mentioned
    .map((item) => item.answer.mention_position)
    .filter(
      (position): position is number =>
        typeof position === "number" && position > 0,
    );
  return {
    total: answers.length,
    mentioned: mentioned.length,
    rate: answers.length
      ? Math.round((mentioned.length / answers.length) * 1000) / 10
      : 0,
    platforms: [...new Set(answers.map((item) => item.answer.platform))],
    avgPosition: positions.length
      ? (
          positions.reduce((sum, position) => sum + position, 0) /
          positions.length
        ).toFixed(1)
      : "—",
  };
}

export function directQuestionEvidence(
  report: DiagnosisReport,
  materials: ReferenceMaterial[] = [],
) {
  const raw = rawAnswers(report);
  const answers = [...(report.direct_question_analysis?.answers || [])];
  (report.core_diagnosis?.evidence || []).forEach((evidence) => {
    if (
      evidence.kind !== "direct" ||
      answers.some(
        (item) =>
          item.platform === evidence.platform &&
          item.question === evidence.question,
      )
    )
      return;
    const original = raw[evidence.platform]?.find(
      (row) =>
        row.input?.question === evidence.question &&
        row.input?.angle === "品牌直问",
    );
    if (!usableContent(original?.output?.content)) return;
    answers.push({
      platform: evidence.platform,
      question: evidence.question,
      angle: "品牌直问",
    });
  });
  return answers.flatMap((item) => {
    const rows = raw[item.platform];
    const original = rows?.find((row) => row.input?.question === item.question);
    if (rows && !usableContent(original?.output?.content)) return [];
    const sources = original
      ? normalizeSources(original.output?.searchResults)
      : materials
          .filter(
            (material) =>
              material.platform === item.platform &&
              material.question === item.question,
          )
          .flatMap((material) => normalizeSources(material.search_results));
    return [
      {
        ...item,
        content: original?.output?.content || "",
        sources: uniqueSources(sources),
      },
    ];
  });
}

export function detectionCoverage(
  report: DiagnosisReport,
  groups: QuestionEvidence[],
) {
  const stats = evidenceStats(groups);
  const planned = [...new Set((report.ai_platforms || []).filter(Boolean))];
  const platforms = [...new Set([...planned, ...stats.platforms])].map(
    (platform) => {
      const count = groups.filter((group) =>
        group.answers.some((item) => item.answer.platform === platform),
      ).length;
      return {
        platform,
        count,
        incomplete: count > 0 && count < groups.length,
      };
    },
  );
  return {
    planned,
    platforms,
    unavailable: platforms.filter((item) => !item.count),
    incomplete: platforms.filter((item) => item.incomplete),
    questionCount: groups.length,
  };
}

export function diagnosisConclusion(
  report: DiagnosisReport,
  groups: QuestionEvidence[],
) {
  const core = report.core_diagnosis;
  if (core?.core_issue?.trim() && core.summary?.trim()) {
    return { title: core.core_issue, description: core.summary };
  }
  const stats = evidenceStats(groups);
  if (!stats.total) {
    return {
      title: "暂无可分析的自然推荐回答",
      description:
        "当前有效样本不足，暂不能判断品牌是否被自然推荐。建议先检查平台回答，再进行优化判断。",
    };
  }
  if (!stats.mentioned) {
    return {
      title: "本次自然推荐回答尚未提及品牌",
      description: `本次 ${stats.platforms.length} 个平台的 ${stats.total} 条有效推荐回答均未提及${report.brand_name}。建议先核对品牌信息，再围绕核心业务问题补充可验证的内容。`,
    };
  }
  const mentionedQuestions = groups.filter((group) =>
    group.answers.some((item) => item.answer.mentioned),
  ).length;
  return {
    title: "已有自然提及，建议继续核对推荐语境",
    description: `本次 ${stats.total} 条有效推荐回答中，${stats.mentioned} 条提及${report.brand_name}，覆盖 ${mentionedQuestions}/${groups.length} 道问题。提及不等于正面推荐，建议核对原文，并结合真实业务场景继续验证。`,
  };
}

export function competitorCounts(
  answers: AnswerEvidence[],
  targetBrand: string,
) {
  const counts = new Map<string, number>();
  answers.forEach(({ answer }) => {
    const brands = answer.competitor_brands || answer.mentioned_brands || [];
    [...new Set(brands)]
      .filter((brand) => brand && brand !== targetBrand)
      .forEach((brand) => counts.set(brand, (counts.get(brand) || 0) + 1));
  });
  return [...counts]
    .map(([brand, count]) => ({ brand, count }))
    .sort((a, b) => b.count - a.count);
}
