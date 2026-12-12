package specialdiagnosis

import (
	"context"
	"slices"
	"sourcebuild.cn/code/microservices/geo/models"
	"sourcebuild.cn/code/microservices/internal/dbtable"
	"time"

	"gorm.io/gorm"
)

type CompletionEstimate struct {
	Earliest time.Time `json:"earliest"`
	Latest   time.Time `json:"latest"`
}

type estimateCapture struct {
	TaskID      uint
	WordID      uint
	WordStatus  string
	ReportLease *time.Time
	Status      string
	Platform    string
	Analyzed    bool
	Attempts    int
	LeaseUntil  *time.Time
}

type estimateSample struct {
	TaskID     uint
	Stage      string
	DurationMS int64
	BatchSize  int
}

type estimateWork struct {
	samples  []estimateSample
	captures []estimateCapture
}

func EstimateCompletion(ctx context.Context, db *gorm.DB, ids []uint) map[uint]CompletionEstimate {
	if len(ids) == 0 {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	db = db.WithContext(ctx)

	var captures []estimateCapture
	if err := db.Raw(`SELECT w.task_id, w.id AS word_id, w.status AS word_status, w.lease_until AS report_lease,
			c.platform, c.status, c.analysis IS NOT NULL AS analyzed, c.analysis_attempts AS attempts, c.analysis_lease_until AS lease_until
		FROM `+dbtable.Postgres(models.SpecialDiagnosisWord{}.TableName())+` w JOIN `+dbtable.Postgres(models.SpecialDiagnosisCapture{}.TableName())+` c ON c.word_id = w.id AND c.deleted_at IS NULL
		WHERE w.task_id IN ? AND w.deleted_at IS NULL AND w.status IN ('collecting','pending','running')
		ORDER BY w.task_id, c.id`, ids).Scan(&captures).Error; err != nil {
		return nil
	}
	work := make(map[uint]*estimateWork)
	for _, capture := range captures {
		if work[capture.TaskID] == nil {
			work[capture.TaskID] = &estimateWork{}
		}
		work[capture.TaskID].captures = append(work[capture.TaskID].captures, capture)
	}
	ids = make([]uint, 0, len(work))
	for taskID, task := range work {
		if !slices.ContainsFunc(task.captures, func(c estimateCapture) bool {
			return c.Status == "waiting" || c.Status == "queued" || c.Status == "running"
		}) {
			ids = append(ids, taskID)
		}
	}
	if len(ids) == 0 {
		return nil
	}

	var samples []estimateSample
	if err := db.Raw(`SELECT w.task_id, e.stage, e.duration_ms, COALESCE(jsonb_array_length(e.word_ids), 1) AS batch_size
		FROM `+dbtable.Postgres(models.SpecialDiagnosisWord{}.TableName())+` w
		CROSS JOIN LATERAL jsonb_to_recordset(w.model_usage_events)
			AS e(stage text, outcome text, duration_ms bigint, started_at timestamptz, word_ids jsonb)
		WHERE w.task_id IN ? AND w.deleted_at IS NULL AND e.outcome = 'ok'
			AND e.duration_ms > 0 AND e.stage IN ('platform_single','platform_batch','keyword_summary')
		ORDER BY e.started_at DESC`, ids).Scan(&samples).Error; err != nil {
		return nil
	}
	for _, sample := range samples {
		task := work[sample.TaskID]
		if len(task.samples) < 24 {
			task.samples = append(task.samples, sample)
		}
	}

	estimates := make(map[uint]CompletionEstimate)
	now := time.Now()
	for _, id := range ids {
		if estimate, ok := work[id].estimate(now); ok {
			estimates[id] = estimate
		}
	}
	return estimates
}

func (w estimateWork) estimate(now time.Time) (CompletionEstimate, bool) {
	if len(w.samples) < 2 {
		return CompletionEstimate{}, false
	}
	var platforms, summaries []time.Duration
	batchSize := 1
	for _, sample := range w.samples {
		duration := time.Duration(sample.DurationMS) * time.Millisecond
		if sample.Stage == "keyword_summary" {
			summaries = append(summaries, duration)
		} else {
			platforms = append(platforms, duration)
			batchSize = max(batchSize, min(sample.BatchSize, platformBatchSize))
		}
	}
	platformTime, summaryTime := medianDuration(platforms), medianDuration(summaries)
	if platformTime == 0 {
		platformTime = summaryTime
	}
	if summaryTime == 0 {
		summaryTime = platformTime
	}

	type platformWork struct {
		fresh   int
		retries int
		lease   *time.Time
	}
	byPlatform := make(map[string]*platformWork)
	answers := make(map[uint]int)
	runningReports := make(map[uint]*time.Time)
	for _, capture := range w.captures {
		if capture.Status != "done" {
			continue
		}
		answers[capture.WordID]++
		if capture.WordStatus == "running" {
			runningReports[capture.WordID] = capture.ReportLease
		}
		if capture.Analyzed {
			continue
		}
		running := capture.LeaseUntil != nil && capture.LeaseUntil.After(now)
		if !running && capture.Attempts >= platformBatchAttempts {
			return CompletionEstimate{}, false
		}
		platform := byPlatform[capture.Platform]
		if platform == nil {
			platform = &platformWork{}
			byPlatform[capture.Platform] = platform
		}
		switch {
		case running:
			platform.lease = capture.LeaseUntil
		case capture.Attempts > 0:
			platform.retries++
		default:
			platform.fresh++
		}
	}
	var platformTotal, longestPlatform, summaryTotal time.Duration
	activeBatches := 0
	for _, work := range byPlatform {
		batches := (work.fresh+batchSize-1)/batchSize + work.retries
		duration := time.Duration(batches) * platformTime
		if work.lease != nil {
			activeBatches++
			duration += remainingModelTime(now, *work.lease, platformTime)
		}
		platformTotal += duration
		longestPlatform = max(longestPlatform, duration)
	}
	for id, count := range answers {
		if count <= 1 {
			continue
		}
		if lease := runningReports[id]; lease != nil && lease.After(now) {
			summaryTotal += remainingModelTime(now, *lease, summaryTime)
		} else {
			summaryTotal += summaryTime
		}
	}
	platformETA := max(longestPlatform, platformTotal/time.Duration(max(1, activeBatches)))
	if platformETA+summaryTotal <= 0 {
		return CompletionEstimate{}, false
	}

	earliest := max(time.Minute, max(platformETA, summaryTotal)*3/4)
	latest := max(earliest+time.Minute, (platformETA+summaryTotal)*3/2)
	return CompletionEstimate{Earliest: now.Add(earliest), Latest: now.Add(latest)}, true
}

func medianDuration(values []time.Duration) time.Duration {
	if len(values) == 0 {
		return 0
	}
	slices.Sort(values)
	middle := len(values) / 2
	if len(values)%2 == 0 {
		return (values[middle-1] + values[middle]) / 2
	}
	return values[middle]
}

func remainingModelTime(now, lease time.Time, typical time.Duration) time.Duration {
	elapsed := max(0, now.Sub(lease.Add(-reportLeaseDuration)))
	return max(typical/4, typical-elapsed)
}
