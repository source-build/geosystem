package dashboard

import (
	"fmt"
	"math"
	"sort"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"go.uber.org/zap"
	"sourcebuild.cn/code/microservices/geo/consts/bizstatus"
	"sourcebuild.cn/code/microservices/geo/models"
	"sourcebuild.cn/code/microservices/internal/dashboardscope"
)

const (
	visibilityBrandDay = iota
	visibilityBrand
	visibilityDay
	visibilityTotal
	visibilityCompetitor
	visibilityPlatform
)

// visibilityRow 承接报告、品牌、日期及嵌套项的聚合结果。
// 竞品行只使用 Mentions，平台行使用 Answers 和 Mentions。
type visibilityRow struct {
	Bucket       int     // 聚合层级：品牌日、品牌、日、总计、竞品、平台。
	Name         string  // 品牌、竞品或平台名称，非名称维度为空。
	Day          string  // 仪表盘时区的本地日期，非日期维度为空。
	Reports      int64   // 完成报告数。
	Answers      int64   // 回答数，平台维度为平台回答数。
	Mentions     int64   // 品牌或竞品在回答中的提及次数。
	Firsts       int64   // 品牌排在第 1 位的次数。
	Top3s        int64   // 品牌排在前 3 位的次数。
	AvgPosition  float64 // 有品牌提及且记录排名的报告的平均排名，空样本为 0。
	Focus        int64   // 重点推荐品牌的回答数。
	Normal       int64   // 一般提及品牌的回答数。
	Brief        int64   // 简单提及品牌的回答数。
	Negative     int64   // 负面提及品牌的回答数。
	NotMentioned int64   // 未提及品牌的回答数。
}

// diagnosisVisibility 只允许平台管理员直接查询报告，其余角色沿用诊断任务的可见范围。
func (l *OverviewLogic) diagnosisVisibility(scope dashboardscope.Scope, period dashboardscope.Period) fit.H {
	if l.PG == nil {
		return nil
	}

	// 日期按统计开始时的固定偏移量归桶，与原有仪表盘口径一致。
	_, offset := period.Start.Zone()
	args := []any{offset, period.Start, period.End}
	taskFilter := ""
	if scope.Kind != dashboardscope.Platform {
		eligible := scope.Apply(l.PG.Model(&models.AIDiagnoseTask{}), "user_id").
			Where("status = ? AND created_at >= ? AND created_at < ?", bizstatus.AIDiagnoseTaskCompleted, period.Start, period.End).
			Select("id")
		var hasTasks bool
		if err := fit.HandleGormQueryError(l.PG.Raw("SELECT EXISTS (?)", eligible).Scan(&hasTasks).Error); err != nil {
			flog.Error("查询可见度诊断任务失败", zap.Error(err))
			return nil
		}
		if !hasTasks {
			return emptyVisibility(period)
		}
		// 任务已在同库，直接用权限范围子查询筛掉不可见报告，不传输任务 ID 列表。
		taskFilter = "AND task_id IN (?)"
		args = append(args, eligible)
	}

	var rows []visibilityRow
	if err := fit.HandleGormQueryError(l.PG.Raw(fmt.Sprintf(visibilityReportQuery, taskFilter), args...).Scan(&rows).Error); err != nil {
		flog.Error("查询品牌可见度聚合失败", zap.Error(err))
		return nil
	}
	return visibilityResponse(rows, period)
}

// GROUPING(brand, day) 的位标识区分四个报告聚合层级。两个嵌套数组分别展开，
// 每个元素算一次词项出现，先按出现次数限制候选桶，再按各自的业务指标展示。
const visibilityReportQuery = `
WITH filtered AS (
    SELECT to_char(created_at AT TIME ZONE (CAST(? AS integer) * INTERVAL '1 second'), 'YYYY-MM-DD') AS day,
           (document->>'brand_name') COLLATE "C" AS brand,
           (document->>'total_answers')::bigint AS answers,
           (document->>'brand_mention_count')::bigint AS mentions,
           (document->>'brand_first_count')::bigint AS firsts,
           (document->>'brand_top3_count')::bigint AS top3s,
           (document->>'brand_avg_position')::double precision AS position,
           (document#>>'{context_distribution,focus}')::bigint AS focus,
           (document#>>'{context_distribution,normal}')::bigint AS normal,
           (document#>>'{context_distribution,brief}')::bigint AS brief,
           (document#>>'{context_distribution,negative}')::bigint AS negative,
           (document#>>'{context_distribution,not_mentioned}')::bigint AS not_mentioned,
           document->'competitors' AS competitors,
           document->'platform_summary' AS platforms
    FROM "sourcebuild-geo-diagnosis-report"
    WHERE (document->>'status') = 'completed'
      AND created_at >= ? AND created_at < ? %s
), rollups AS (
    SELECT GROUPING(brand, day) AS bucket, brand, day, COUNT(*) AS reports,
           COALESCE(SUM(answers), 0)::bigint AS answers,
           COALESCE(SUM(mentions), 0)::bigint AS mentions,
           COALESCE(SUM(firsts), 0)::bigint AS firsts,
           COALESCE(SUM(top3s), 0)::bigint AS top3s,
           COALESCE(AVG(position) FILTER (WHERE mentions > 0), 0) AS avg_position,
           COALESCE(SUM(focus), 0)::bigint AS focus,
           COALESCE(SUM(normal), 0)::bigint AS normal,
           COALESCE(SUM(brief), 0)::bigint AS brief,
           COALESCE(SUM(negative), 0)::bigint AS negative,
           COALESCE(SUM(not_mentioned), 0)::bigint AS not_mentioned
    FROM filtered
    GROUP BY GROUPING SETS ((), (day), (brand), (brand, day))
), selected_brands AS (
    SELECT brand
    FROM rollups
    WHERE bucket = 1 AND brand IS NOT NULL
    ORDER BY reports DESC, brand
    LIMIT 1000
), competitors AS (
    SELECT (entry->>'brand') COLLATE "C" AS name,
           COALESCE(SUM((entry->>'mentioned_count')::bigint), 0)::bigint AS mentions
    FROM filtered
    CROSS JOIN LATERAL jsonb_array_elements(
        CASE WHEN jsonb_typeof(competitors) = 'array' THEN competitors ELSE '[]'::jsonb END
    ) AS item(entry)
    WHERE entry->>'brand' IS NOT NULL
    GROUP BY 1
    ORDER BY COUNT(*) DESC, name
    LIMIT 50
), platforms AS (
    SELECT (entry->>'platform') COLLATE "C" AS name,
           COALESCE(SUM((entry->>'total')::bigint), 0)::bigint AS answers,
           COALESCE(SUM((entry->>'mentioned_count')::bigint), 0)::bigint AS mentions
    FROM filtered
    CROSS JOIN LATERAL jsonb_array_elements(
        CASE WHEN jsonb_typeof(platforms) = 'array' THEN platforms ELSE '[]'::jsonb END
    ) AS item(entry)
    WHERE entry->>'platform' IS NOT NULL
    GROUP BY 1
    ORDER BY COUNT(*) DESC, name
    LIMIT 12
)
SELECT bucket, COALESCE(brand, '') AS name, COALESCE(day, '') AS day,
       reports, answers, mentions, firsts, top3s, avg_position, focus, normal, brief, negative, not_mentioned
FROM rollups
WHERE bucket IN (2, 3) OR (brand <> '' AND brand IN (SELECT brand FROM selected_brands))
UNION ALL
SELECT 4, name, '', 0, 0, mentions, 0, 0, 0, 0, 0, 0, 0, 0 FROM competitors
UNION ALL
SELECT 5, name, '', 0, answers, mentions, 0, 0, 0, 0, 0, 0, 0, 0 FROM platforms WHERE name <> ''`

// visibilityResponse 以回答总数为分母，补齐整个统计周期内的空日期。
func visibilityResponse(rows []visibilityRow, period dashboardscope.Period) fit.H {
	var total visibilityRow
	brands := map[string]visibilityRow{}
	brandDays := map[string]map[string]visibilityRow{}
	days := make(map[string]visibilityRow, len(period.Dates))
	competitors := make([]visibilityRow, 0)
	platformRows := make([]fit.H, 0)
	for _, row := range rows {
		switch row.Bucket {
		case visibilityTotal:
			total = row
		case visibilityDay:
			days[row.Day] = row
		case visibilityBrand:
			brands[row.Name] = row
		case visibilityBrandDay:
			if brandDays[row.Name] == nil {
				brandDays[row.Name] = map[string]visibilityRow{}
			}
			brandDays[row.Name][row.Day] = row
		case visibilityCompetitor:
			competitors = append(competitors, row)
		case visibilityPlatform:
			platformRows = append(platformRows, fit.H{"platform": row.Name, "total": row.Answers, "mentioned": row.Mentions, "rate": visibilityRate(row.Mentions, row.Answers)})
		}
	}

	trend := make([]fit.H, 0, len(period.Dates))
	for _, date := range period.Dates {
		row := days[date]
		trend = append(trend, fit.H{"date": date, "answers": row.Answers, "mentions": row.Mentions, "reports": row.Reports, "rate": visibilityRate(row.Mentions, row.Answers)})
	}

	sort.Slice(competitors, func(i, j int) bool {
		if competitors[i].Mentions != competitors[j].Mentions {
			return competitors[i].Mentions > competitors[j].Mentions
		}
		return competitors[i].Name < competitors[j].Name
	})
	if len(competitors) > 5 {
		competitors = competitors[:5]
	}
	competitorRows := make([]fit.H, 0, len(competitors))
	for _, row := range competitors {
		competitorRows = append(competitorRows, fit.H{"brand": row.Name, "mentions": row.Mentions, "rate": visibilityRate(row.Mentions, total.Answers)})
	}
	sort.Slice(platformRows, func(i, j int) bool {
		a, b := platformRows[i], platformRows[j]
		if a["rate"] != b["rate"] {
			return a["rate"].(float64) > b["rate"].(float64)
		}
		return a["platform"].(string) < b["platform"].(string)
	})

	brandRows := make([]fit.H, 0, len(brands))
	for brand, row := range brands {
		brandTrend := make([]fit.H, 0, len(period.Dates))
		for _, date := range period.Dates {
			day := brandDays[brand][date]
			brandTrend = append(brandTrend, fit.H{"date": date, "rate": visibilityRate(day.Mentions, day.Answers)})
		}
		brandRows = append(brandRows, fit.H{
			"brand": brand, "reports": row.Reports, "answers": row.Answers,
			"mentions": row.Mentions, "rate": visibilityRate(row.Mentions, row.Answers),
			"avg_position": round2(row.AvgPosition), "first_count": row.Firsts, "top3_count": row.Top3s,
			"trend": brandTrend,
		})
	}
	sort.Slice(brandRows, func(i, j int) bool {
		a, b := brandRows[i], brandRows[j]
		if a["rate"] != b["rate"] {
			return a["rate"].(float64) > b["rate"].(float64)
		}
		if a["reports"] != b["reports"] {
			return a["reports"].(int64) > b["reports"].(int64)
		}
		return a["brand"].(string) < b["brand"].(string)
	})

	return fit.H{
		"brand_count":   len(brands),
		"report_count":  total.Reports,
		"total_answers": total.Answers,
		"mention_count": total.Mentions,
		"mention_rate":  visibilityRate(total.Mentions, total.Answers),
		"avg_position":  round2(total.AvgPosition),
		"first_count":   total.Firsts,
		"top3_count":    total.Top3s,
		"context": fit.H{
			"focus": total.Focus, "normal": total.Normal, "brief": total.Brief,
			"negative": total.Negative, "not_mentioned": total.NotMentioned,
		},
		"trend":       trend,
		"brands":      brandRows,
		"competitors": competitorRows,
		"platforms":   platformRows,
	}
}

// emptyVisibility 保留无可见任务时的响应形状，不返回品牌列表字段。
func emptyVisibility(period dashboardscope.Period) fit.H {
	result := visibilityResponse(nil, period)
	delete(result, "brands")
	return result
}

func visibilityRate(part, total int64) float64 {
	if total <= 0 {
		return 0
	}
	return math.Round(float64(part)/float64(total)*100*10) / 10
}

func round2(value float64) float64 {
	return math.Round(value*100) / 100
}
