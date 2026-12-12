package logic

import (
	"context"
	"encoding/json"
	"time"

	"github.com/source-build/go-fit"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"sourcebuild.cn/code/microservices/geo/models"
)

func createDiagnosisReport(tx *gorm.DB, doc models.DiagnosisReportDocument, createdAt time.Time) error {
	data, err := json.Marshal(doc)
	if err != nil {
		return err
	}
	row := models.DiagnosisReportRow{ReportID: doc.ReportId, TaskID: doc.TaskId, CreatedAt: createdAt, Document: data}
	// 相同报告 ID 的重试不覆盖可能已保存的分析结果。
	return tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "report_id"}}, DoNothing: true}).Create(&row).Error
}

// patchDiagnosisReport 在数据库内原子替换指定顶层字段，不覆盖其他并发更新。
func patchDiagnosisReport(ctx context.Context, reportID string, patch map[string]any) error {
	return patchDiagnosisReportOn(fit.PG.WithContext(ctx), reportID, patch)
}

func patchDiagnosisReportOn(db *gorm.DB, reportID string, patch map[string]any) error {
	data, err := json.Marshal(patch)
	if err != nil {
		return err
	}
	result := db.Model(&models.DiagnosisReportRow{}).Where("report_id = ?", reportID).
		UpdateColumn("document", gorm.Expr("document || CAST(? AS jsonb)", string(data)))
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// mutateDiagnosisReport 在同一事务中锁住报告行，再更新依赖旧内容的字段。
func mutateDiagnosisReport(ctx context.Context, reportID string, mutate func(reportObject) error) error {
	return fit.PG.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return mutateDiagnosisReportOn(tx, reportID, mutate)
	})
}

func mutateDiagnosisReportOn(tx *gorm.DB, reportID string, mutate func(reportObject) error) error {
	var row models.DiagnosisReportRow
	if err := tx.Select("document").Clauses(clause.Locking{Strength: "UPDATE"}).Where("report_id = ?", reportID).Take(&row).Error; err != nil {
		return err
	}
	var doc reportObject
	if err := json.Unmarshal(row.Document, &doc); err != nil {
		return err
	}
	if err := mutate(doc); err != nil {
		return err
	}
	data, err := json.Marshal(doc)
	if err != nil {
		return err
	}
	return tx.Model(&models.DiagnosisReportRow{}).Where("report_id = ?", reportID).
		UpdateColumn("document", gorm.Expr("CAST(? AS jsonb)", string(data))).Error
}

// reportObject 保留未修改字段的原始 JSON，避免历史文档的额外字段丢失。
type reportObject map[string]json.RawMessage

func (doc reportObject) set(key string, value any) error {
	data, err := json.Marshal(value)
	if err == nil {
		doc[key] = data
	}
	return err
}

func (doc reportObject) decode(key string, value any) error {
	if raw, ok := doc[key]; ok {
		return json.Unmarshal(raw, value)
	}
	return nil
}

func markDiagnosisReportFailed(ctx context.Context, reportID string) error {
	data, err := json.Marshal(map[string]any{"status": "failed", "finished_at": time.Now()})
	if err != nil {
		return err
	}
	return fit.PG.WithContext(ctx).Model(&models.DiagnosisReportRow{}).
		Where("report_id = ? AND COALESCE(document->>'status', '') NOT IN ('completed', 'cancelled')", reportID).
		UpdateColumn("document", gorm.Expr("document || CAST(? AS jsonb)", string(data))).Error
}

func appendDiagnosisPlatformFailure(ctx context.Context, reportID, failure string) error {
	return mutateDiagnosisReport(ctx, reportID, func(doc reportObject) error {
		var failures []json.RawMessage
		if err := doc.decode("handle_fail_ais", &failures); err != nil {
			return err
		}
		data, err := json.Marshal(failure)
		if err != nil {
			return err
		}
		return doc.set("handle_fail_ais", append(failures, data))
	})
}

func saveDiagnosisSummary(tx *gorm.DB, reportID string, patch map[string]any, insights []models.DiagnosisReportCompetitor) error {
	if len(insights) == 0 {
		return patchDiagnosisReportOn(tx, reportID, patch)
	}
	return mutateDiagnosisReportOn(tx, reportID, func(doc reportObject) error {
		for key, value := range patch {
			if err := doc.set(key, value); err != nil {
				return err
			}
		}
		var competitors []reportObject
		if err := doc.decode("competitors", &competitors); err != nil {
			return err
		}
		for _, insight := range insights {
			for _, competitor := range competitors {
				var brand string
				if err := competitor.decode("brand", &brand); err != nil {
					return err
				}
				if competitor == nil || brand != insight.Brand {
					continue
				}
				for key, value := range map[string]any{
					"recommend_reasons": insight.RecommendReasons, "ai_positioning": insight.AiPositioning,
					"strong_angles": insight.StrongAngles, "weak_angles": insight.WeakAngles,
					"advantage_over_target": insight.AdvantageOverTarget,
				} {
					if err := competitor.set(key, value); err != nil {
						return err
					}
				}
			}
		}
		if competitors != nil {
			return doc.set("competitors", competitors)
		}
		return nil
	})
}

type diagnosisAnswerSources struct {
	Platform string                               // 回答所属的 AI 平台。
	Sequence int                                  // 同一平台下的回答序号。
	Sources  []models.DiagnosisReportAnswerSource // 本次整理后的参考来源。
}

func saveDiagnosisReferenceSources(ctx context.Context, reportID string, updates []diagnosisAnswerSources) error {
	return mutateDiagnosisReport(ctx, reportID, func(doc reportObject) error {
		var answers, competitors []reportObject
		if err := doc.decode("answers", &answers); err != nil {
			return err
		}
		if err := doc.decode("competitors", &competitors); err != nil {
			return err
		}
		for _, item := range updates {
			for _, answer := range answers {
				var platform string
				var sequence int
				if err := answer.decode("platform", &platform); err != nil {
					return err
				}
				if err := answer.decode("sequence", &sequence); err != nil {
					return err
				}
				if answer == nil || platform != item.Platform || sequence != item.Sequence {
					continue
				}
				if err := answer.set("sources", item.Sources); err != nil {
					return err
				}
				for _, source := range item.Sources {
					for _, brand := range source.LinkedBrands {
						for _, competitor := range competitors {
							var competitorBrand string
							if err := competitor.decode("brand", &competitorBrand); err != nil {
								return err
							}
							if competitor != nil && competitorBrand == brand {
								if err := addDiagnosisCompetitorSource(competitor, source); err != nil {
									return err
								}
							}
						}
					}
				}
			}
		}
		if answers != nil {
			if err := doc.set("answers", answers); err != nil {
				return err
			}
		}
		if competitors != nil {
			return doc.set("competitors", competitors)
		}
		return nil
	})
}

func addDiagnosisCompetitorSource(competitor reportObject, source models.DiagnosisReportAnswerSource) error {
	var sources []reportObject
	if err := competitor.decode("top_sources", &sources); err != nil {
		return err
	}
	for _, existing := range sources {
		var title, url string
		if err := existing.decode("title", &title); err != nil {
			return err
		}
		if err := existing.decode("url", &url); err != nil {
			return err
		}
		if existing != nil && title == source.Title && url == source.URL {
			var count int
			if err := existing.decode("count", &count); err != nil {
				return err
			}
			if err := existing.set("count", count+1); err != nil {
				return err
			}
			return competitor.set("top_sources", sources)
		}
	}
	item := reportObject{}
	for key, value := range map[string]any{"title": source.Title, "url": source.URL, "count": 1} {
		if err := item.set(key, value); err != nil {
			return err
		}
	}
	return competitor.set("top_sources", append(sources, item))
}
