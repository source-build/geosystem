package specialdiagnosis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/source-build/go-fit"
	"sourcebuild.cn/code/microservices/geo/models"
	"sourcebuild.cn/code/microservices/internal/cache/rediskeys"
)

type ReportProgress struct {
	Stage     string `json:"stage"`
	Platform  string `json:"platform,omitempty"`
	Completed int    `json:"completed"`
	Total     int    `json:"total"`
	Retrying  bool   `json:"retrying,omitempty"`
}

func reportProgressKey(word models.SpecialDiagnosisWord) string {
	if word.Status != "running" || word.LeaseToken == "" {
		return ""
	}
	return fmt.Sprintf("%s:SPECIAL_DIAGNOSIS:REPORT_PROGRESS:%d:%s", rediskeys.Namespace, word.ID, word.LeaseToken)
}

func publishReportProgress(ctx context.Context, word models.SpecialDiagnosisWord, progress ReportProgress) {
	key := reportProgressKey(word)
	if key == "" || fit.RDB == nil {
		return
	}
	payload, err := json.Marshal(progress)
	if err != nil {
		return
	}

	ctx, cancel := context.WithTimeout(ctx, 350*time.Millisecond)
	defer cancel()
	_ = fit.RDB.Set(ctx, key, payload, reportLeaseDuration+time.Minute).Err()
}

func ReadReportProgress(ctx context.Context, word models.SpecialDiagnosisWord) *ReportProgress {
	key := reportProgressKey(word)
	if key == "" || fit.RDB == nil || word.LeaseUntil == nil || !word.LeaseUntil.After(time.Now()) {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 350*time.Millisecond)
	defer cancel()
	raw, err := fit.RDB.Get(ctx, key).Bytes()
	if err != nil {
		return nil
	}
	var progress ReportProgress
	if err := json.Unmarshal(raw, &progress); err != nil {
		return nil
	}
	return &progress
}
