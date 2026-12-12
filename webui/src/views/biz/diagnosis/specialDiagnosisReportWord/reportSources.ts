import type { SpecialAnswer, SpecialReport } from "@/api/biz/specialDiagnosis";
import {
  safeUrl,
  sourceHost,
} from "../aiDiagnosisReportDetail/components/reportData";

export interface ReportSource {
  title: string;
  url: string;
  domain: string;
  matched: boolean;
  evidence?: string;
  subject?: string;
  role?: string;
}

export function collectReportSources(
  answers: SpecialAnswer[],
  analyses: SpecialReport["platforms"],
) {
  const platforms = new Map<string, Map<string, ReportSource>>();
  function add(
    platform: string,
    title: unknown,
    value: unknown,
    matched: boolean,
    evidence?: string,
  ) {
    const url = safeUrl(value);
    if (!url) return;
    const domain = sourceHost(url);
    const group = platforms.get(platform) ?? new Map<string, ReportSource>();
    if (!group.has(url) || matched) {
      group.set(url, {
        title:
          typeof title === "string" && title.trim() ? title.trim() : domain,
        url,
        domain,
        matched,
        evidence,
      });
    }
    platforms.set(platform, group);
  }

  for (const answer of answers) {
    const results = answer.answer?.output?.searchResults;
    if (!Array.isArray(results)) continue;
    for (const result of results)
      add(answer.platform, result?.title, result?.url, false);
  }
  const namedByPlatform = new Map<string, ReportSource[]>();
  for (const analysis of analyses) {
    for (const citation of analysis.citations ?? []) {
      const url = safeUrl(citation.url);
      if (url) {
        add(analysis.platform, citation.title, url, true, citation.evidence);
        const source = platforms.get(analysis.platform)?.get(url);
        if (source)
          Object.assign(source, {
            subject: citation.subject,
            role: citation.role,
          });
      } else if (citation.title?.trim()) {
        const named = namedByPlatform.get(analysis.platform) ?? [];
        const title = citation.title.trim();
        if (
          !named.some(
            (source) =>
              source.title === title && source.evidence === citation.evidence,
          )
        ) {
          named.push({
            title,
            url: "",
            domain: "",
            matched: false,
            evidence: citation.evidence,
            subject: citation.subject,
            role: citation.role,
          });
        }
        namedByPlatform.set(analysis.platform, named);
      }
    }
  }

  const unresolved = new Map<string, string>();
  for (const answer of answers) {
    const output = answer.answer?.output;
    if (answer.status !== "done" || platforms.has(answer.platform)) continue;
    if (/\[citation:\d+\]/i.test(output?.content ?? "")) {
      unresolved.set(answer.platform, "正文有引用标记，未采集到链接");
    } else if (output?.hasSearch) {
      unresolved.set(answer.platform, "已记录联网搜索，未采集到链接");
    }
  }

  const platformIDs = new Set([
    ...platforms.keys(),
    ...namedByPlatform.keys(),
    ...unresolved.keys(),
  ]);
  return [...platformIDs].map((platform) => {
    const sources = [...(platforms.get(platform)?.values() ?? [])].sort(
      (a, b) => Number(b.matched) - Number(a.matched),
    );
    const named = namedByPlatform.get(platform) ?? [];
    const note = unresolved.get(platform);
    const counts = [
      sources.length && `${sources.length} 条可打开链接`,
      named.length && `${named.length} 条仅有名称`,
    ].filter(Boolean);
    return {
      platform,
      sources,
      named,
      note,
      summary: counts.join(" · ") || note || "",
    };
  });
}

export function sourcesForEvidence(excerpt: string, sources: ReportSource[]) {
  const normalize = (value: string) => value.trim().replace(/\s+/g, " ");
  const quote = normalize(excerpt);
  const links = [
    ...(excerpt.match(/https?:\/\/[^\s<>"'）】，。；、)\]]+/gi) ?? []),
  ]
    .map((value) => safeUrl(value.replace(/[.,;!?]+$/, "")))
    .filter(Boolean);
  const matched = sources.filter((source) => {
    if (links.includes(source.url)) return true;
    const evidence = normalize(source.evidence ?? "");
    return (
      source.matched &&
      Math.min(quote.length, evidence.length) >= 12 &&
      (quote.includes(evidence) || evidence.includes(quote))
    );
  });
  for (const url of new Set(links)) {
    if (!matched.some((source) => source.url === url)) {
      matched.push({ title: url, url, domain: sourceHost(url), matched: true });
    }
  }
  return matched;
}
