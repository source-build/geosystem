package seodiagnose

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/geo/models"
	"sourcebuild.cn/code/microservices/internal/mq/rabbitmq"
	"sync"
	"time"
)

const TaskColumns = "id, tenant_id, user_id, platform_id, power, power_frozen, power_settled, status, website, brand_name, engine, keywords, tracked_urls, result_limit, total_queries, report, compare_key, attempts"

type Worker struct {
	DB     *gorm.DB
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

func NewWorker(db *gorm.DB) *Worker {
	ctx, cancel := context.WithCancel(context.Background())
	return &Worker{DB: db, ctx: ctx, cancel: cancel}
}

func (w *Worker) Run() {
	w.wg.Add(2)
	go func() { defer w.wg.Done(); w.consume() }()
	go func() { defer w.wg.Done(); w.reconcileLoop() }()
}

func (w *Worker) Close() { w.cancel(); w.wg.Wait() }

func (w *Worker) consume() {
	for w.ctx.Err() == nil {
		err := w.consumeSession()
		if err != nil && w.ctx.Err() == nil {
			flog.Error("[mq] SEO consumer reconnect", zap.Error(err))
		}
		if !wait(w.ctx, 5*time.Second) {
			return
		}
	}
}

func (w *Worker) consumeSession() error {
	m, err := rabbitmq.NewRabbitMQ()
	if err != nil {
		return err
	}
	defer m.Close()
	if err = declareQueue(m); err != nil {
		return err
	}
	if err = m.Channel().Qos(1, 0, false); err != nil {
		return err
	}
	messages, err := m.Channel().Consume(QueueName, "", false, false, false, false, nil)
	if err != nil {
		return err
	}
	for {
		select {
		case <-w.ctx.Done():
			return nil
		case msg, ok := <-messages:
			if !ok {
				return errors.New("SEO consumer channel closed")
			}
			var payload struct {
				ID uint `json:"id"`
			}
			if json.Unmarshal(msg.Body, &payload) != nil || payload.ID == 0 {
				_ = msg.Reject(false)
				continue
			}
			err = w.execute(payload.ID)
			if err != nil && w.ctx.Err() == nil {
				flog.Error("[mq] SEO task execution failed", zap.Error(err))
			}
			if ackErr := msg.Ack(false); ackErr != nil {
				return ackErr
			}
		}
	}
}

func wait(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

func (w *Worker) reconcileLoop() {
	for w.ctx.Err() == nil {
		if err := w.reconcile(); err != nil && w.ctx.Err() == nil {
			flog.Error("[mq] SEO outbox recovery failed", zap.Error(err))
		}
		if !wait(w.ctx, 15*time.Second) {
			return
		}
	}
}

func (w *Worker) reconcile() error {
	ctx, cancel := context.WithTimeout(w.ctx, 30*time.Second)
	defer cancel()
	db := w.DB.WithContext(ctx)
	now := time.Now()
	if err := w.settleFinishedTasks(ctx); err != nil && w.ctx.Err() == nil {
		flog.Error("[mq] SEO billing recovery failed", zap.Error(err))
	}
	if err := db.Model(&models.SEODiagnoseTask{}).
		Where("status = 0 AND power > 0 AND NOT power_frozen AND created_at < ?", now.Add(-time.Minute)).
		Updates(map[string]any{"status": 4, "completed_at": now, "error_message": "SEO检测算力预扣未确认", "failed_queries": gorm.Expr("total_queries")}).Error; err != nil {
		return err
	}
	terminalCondition := "((status = 1 AND lease_until < ? AND attempts >= 3) OR (status = 0 AND created_at < ?))"
	var expired []map[string]any
	if err := fit.HandleGormQueryError(db.Model(&models.SEODiagnoseTask{}).Select("id").Where(terminalCondition, now, now.Add(-2*time.Hour)).Order("id ASC").Limit(100).Find(&expired).Error); err != nil {
		return err
	}
	for _, row := range expired {
		var id uint
		raw, _ := json.Marshal(row["id"])
		if json.Unmarshal(raw, &id) != nil || id == 0 {
			continue
		}
		if err := w.finishInterrupted(ctx, id, "执行恢复次数耗尽或排队超过2小时，未完成查询不代表未发现", terminalCondition, now, now.Add(-2*time.Hour)); err != nil {
			return err
		}
	}
	if err := db.Model(&models.SEODiagnoseTask{}).Where("status = 1 AND lease_until < ? AND attempts < 3", now).Updates(map[string]any{"status": 0, "lease_until": nil, "dispatched_at": nil}).Error; err != nil {
		return err
	}
	var rows []map[string]any
	if err := fit.HandleGormQueryError(db.Model(&models.SEODiagnoseTask{}).Select("id").Where("status = 0 AND (power = 0 OR power_frozen) AND (dispatched_at IS NULL OR dispatched_at < ?)", now.Add(-time.Minute)).Order("id ASC").Limit(100).Find(&rows).Error); err != nil {
		return err
	}
	for _, row := range rows {
		var id uint
		b, _ := json.Marshal(row["id"])
		if json.Unmarshal(b, &id) != nil || id == 0 {
			continue
		}
		tx := db.Model(&models.SEODiagnoseTask{}).Where("id = ? AND status = 0 AND (power = 0 OR power_frozen) AND (dispatched_at IS NULL OR dispatched_at < ?)", id, now.Add(-time.Minute)).Update("dispatched_at", now)
		if tx.Error != nil {
			return tx.Error
		}
		if tx.RowsAffected == 0 {
			continue
		}
		if err := Publish(ctx, id); err != nil {
			return err
		}
	}
	return nil
}

func (w *Worker) execute(id uint) error {

	return w.DB.WithContext(w.ctx).Connection(func(conn *gorm.DB) error {
		if err := conn.Exec("SELECT pg_advisory_lock(?)", int64(71926002)).Error; err != nil {
			if raw, ok := conn.Statement.ConnPool.(*sql.Conn); ok {
				_ = raw.Raw(func(any) error { return driver.ErrBadConn })
			}
			return err
		}
		defer func() {
			unlockCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			if err := conn.WithContext(unlockCtx).Exec("SELECT pg_advisory_unlock(?)", int64(71926002)).Error; err != nil {
				flog.Error("[mq] SEO execution lock release failed", zap.Error(err))
				if raw, ok := conn.Statement.ConnPool.(*sql.Conn); ok {
					_ = raw.Raw(func(any) error { return driver.ErrBadConn })
				}
			}
		}()
		scoped := &Worker{DB: conn, ctx: w.ctx}
		return scoped.executeTask(id)
	})
}

func (w *Worker) executeTask(id uint) (runErr error) {
	cfg := Settings()
	ctx, cancel := context.WithTimeout(w.ctx, cfg.TaskTimeout)
	defer cancel()
	db := w.DB.WithContext(ctx)
	now := time.Now()
	lease := now.Add(cfg.TaskTimeout + time.Minute)
	claim := db.Model(&models.SEODiagnoseTask{}).Where("id = ? AND status = 0 AND (power = 0 OR power_frozen) AND attempts < 3", id).Updates(map[string]any{"status": 1, "started_at": now, "lease_until": lease, "attempts": gorm.Expr("attempts + 1"), "error_message": ""})
	if claim.Error != nil {
		return claim.Error
	}
	if claim.RowsAffected == 0 {
		return nil
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			runErr = errors.New("SEO执行发生内部异常")
		}
		if runErr == nil {
			return
		}
		recoveryCtx, recoveryCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer recoveryCancel()
		recoveryDB := w.DB.WithContext(recoveryCtx)
		if err := w.finishInterrupted(recoveryCtx, id, "执行中断且重试次数耗尽，未完成查询不代表未发现", "status = 1 AND lease_until = ? AND attempts >= 3", lease); err != nil {
			flog.Error("[mq] SEO task failure persistence failed", zap.Error(err))
			return
		}
		if err := recoveryDB.Model(&models.SEODiagnoseTask{}).Where("id = ? AND status = 1 AND lease_until = ? AND attempts < 3", id, lease).Updates(map[string]any{"status": 0, "lease_until": nil, "dispatched_at": time.Now(), "error_message": "执行中断，等待恢复"}).Error; err != nil {
			flog.Error("[mq] SEO task retry persistence failed", zap.Error(err))
		}
	}()
	var task models.SEODiagnoseTask
	if err := fit.HandleGormQueryError(db.Select(TaskColumns).First(&task, id).Error); err != nil {
		return err
	}
	if task.ID == 0 {
		return errors.New("SEO task missing after claim")
	}
	var keywords, tracked []string
	if err := json.Unmarshal([]byte(task.Keywords), &keywords); err != nil {
		return err
	}
	if err := json.Unmarshal([]byte(task.TrackedURLs), &tracked); err != nil {
		return err
	}
	report := EmptyReport()
	if err := json.Unmarshal([]byte(task.Report), &report); err != nil {
		return err
	}
	existing := map[string]Query{}
	for _, q := range report.Queries {
		existing[q.Keyword] = q
	}
	report.Queries = []Query{}
	for _, keyword := range keywords {
		q, ok := existing[keyword]
		if !ok || q.Status != "success" {
			q = Query{Keyword: keyword, Kind: "keyword", Status: "failed", Error: "检测取消或超时，查询未完成", Results: []Result{}}
			if ctx.Err() == nil {
				q = searchTaskQuery(ctx, cfg, task.ID, task.Engine, keyword, "keyword", task.Website, task.BrandName, tracked, task.ResultLimit)
			}
		}
		report.Queries = append(report.Queries, q)
		if ctx.Err() == nil {
			if err := w.persist(ctx, task, &report, tracked, false, ""); err != nil {
				return err
			}
			_ = wait(ctx, cfg.QueryInterval)
		}
	}
	if task.BrandName != "" && (report.BrandQuery == nil || report.BrandQuery.Status != "success") {
		q := Query{Keyword: task.BrandName, Kind: "brand", Status: "failed", Error: "尚未执行或执行中断", Results: []Result{}}
		if ctx.Err() == nil {
			q = searchTaskQuery(ctx, cfg, task.ID, task.Engine, task.BrandName, "brand", task.Website, task.BrandName, tracked, task.ResultLimit)
			_ = wait(ctx, cfg.QueryInterval)
		}
		report.BrandQuery = &q
	}
	message := ""
	if ctx.Err() != nil {
		message = "检测取消或超时，未完成查询不代表未发现"
	}
	finishCtx, finishCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer finishCancel()
	return w.persist(finishCtx, task, &report, tracked, true, message)
}

func searchTaskQuery(ctx context.Context, cfg Config, taskID uint, engine, keyword, kind, website, brand string, tracked []string, limit int) Query {
	started := time.Now()
	query := Search(ctx, cfg, engine, keyword, kind, website, brand, tracked, limit)
	if engine == "baidu" && ctx.Err() == nil && (query.Status == "failed" || query.UnverifiedCount > 0) {
		captured := searchDesktop(ctx, keyword, kind, website, brand, tracked, limit)
		if captured.Status == "success" && (query.Status == "failed" || (!captured.CaptureIncomplete && captured.UnverifiedCount < query.UnverifiedCount)) {
			captured.upstreamStatus = query.upstreamStatus
			captured.upstreamRequestID = query.upstreamRequestID
			query = captured
		} else {
			query.CaptureError = captured.CaptureError
		}
	}
	fields := []zap.Field{
		zap.Uint("task_id", taskID),
		zap.String("engine", engine),
		zap.String("query_kind", kind),
		zap.Int("result_limit", limit),
		zap.Int64("elapsed_ms", time.Since(started).Milliseconds()),
		zap.Int("upstream_http_status", query.upstreamStatus),
		zap.String("upstream_request_id", query.upstreamRequestID),
		zap.Int("unverified_count", query.UnverifiedCount),
		zap.String("source", query.Source),
		zap.String("desktop_capture_error", query.CaptureError),
		zap.Int("captured_pages", query.CapturedPages),
		zap.Bool("capture_incomplete", query.CaptureIncomplete),
		zap.Int("retained_count", query.ResultsCount),
	}
	if query.Status == "failed" {
		flog.Error("[mq] SEO search query failed", append(fields, zap.String("reason", query.Error))...)
	} else if query.CaptureIncomplete {
		flog.Warn("[mq] SEO desktop capture incomplete", fields...)
	} else if query.UnverifiedCount > 0 {
		flog.Warn("[mq] SEO search query has unverified results", fields...)
	} else if query.Source == "desktop" {
		flog.Info("[mq] SEO desktop capture completed", fields...)
	}
	return query
}

func (w *Worker) finishInterrupted(ctx context.Context, id uint, message, condition string, args ...any) error {
	var task models.SEODiagnoseTask
	db := w.DB.WithContext(ctx)
	if err := fit.HandleGormQueryError(db.Select(TaskColumns).Where("id = ?", id).Where(condition, args...).First(&task).Error); err != nil {
		return err
	}
	if task.ID == 0 {
		return nil
	}
	var keywords, tracked []string
	if err := json.Unmarshal([]byte(task.Keywords), &keywords); err != nil {
		return err
	}
	if err := json.Unmarshal([]byte(task.TrackedURLs), &tracked); err != nil {
		return err
	}
	report := EmptyReport()
	if err := json.Unmarshal([]byte(task.Report), &report); err != nil {
		return err
	}
	existing := map[string]Query{}
	for _, q := range report.Queries {
		existing[q.Keyword] = q
	}
	report.Queries = []Query{}
	for _, keyword := range keywords {
		q, ok := existing[keyword]
		if !ok {
			q = Query{Keyword: keyword, Kind: "keyword", Status: "failed", Error: message, Results: []Result{}}
		}
		report.Queries = append(report.Queries, q)
	}
	if task.BrandName != "" && report.BrandQuery == nil {
		report.BrandQuery = &Query{Keyword: task.BrandName, Kind: "brand", Status: "failed", Error: message, Results: []Result{}}
	}
	return w.persist(ctx, task, &report, tracked, true, message)
}

func (w *Worker) persist(ctx context.Context, task models.SEODiagnoseTask, report *Report, tracked []string, final bool, message string) error {
	Aggregate(report, tracked)
	report.Summary.KeywordTotal = task.TotalQueries
	if task.BrandName != "" {
		report.Summary.KeywordTotal--
	}
	var previous models.SEODiagnoseTask
	db := w.DB.WithContext(ctx)
	if err := fit.HandleGormQueryError(db.Select("id, report").Where("tenant_id = ? AND user_id = ? AND compare_key = ? AND status IN (2, 3) AND id < ?", task.TenantID, task.UserID, task.CompareKey, task.ID).Order("id DESC").First(&previous).Error); err != nil {
		return err
	}
	var old *Report
	var previousID *uint
	if previous.ID != 0 {
		var parsed Report
		if err := json.Unmarshal([]byte(previous.Report), &parsed); err != nil {
			return err
		}
		old = &parsed
		previousID = &previous.ID
	}
	Compare(report, previousID, old)
	partial := report.Summary.KeywordPartial
	success, failed := report.Summary.KeywordSuccess+partial, report.Summary.KeywordFailed
	if report.BrandQuery != nil {
		if report.BrandQuery.Status == "success" {
			success++
			if report.BrandQuery.UnverifiedCount > 0 || report.BrandQuery.CaptureIncomplete {
				partial++
			}
		} else {
			failed++
		}
	}
	raw, err := json.Marshal(report)
	if err != nil {
		return err
	}
	updates := map[string]any{"report": string(raw), "completed_queries": success, "failed_queries": failed}
	if final {
		status := 2
		if failed > 0 || partial > 0 {
			status = 3
			if success == 0 {
				status = 4
			}
		}
		if failed > 0 && message == "" {
			if success == 0 {
				message = "全部查询失败，未生成有效检测结果，请查看各查询的失败原因"
			} else {
				message = "部分查询失败，请查看各查询的失败原因；失败不代表前N未发现"
			}
		}
		if partial > 0 && message == "" {
			message = "部分搜索结果无法核验，已保留可用结果"
		}
		updates["status"] = status
		updates["completed_at"] = time.Now()
		updates["lease_until"] = nil
		updates["error_message"] = message
	}
	return db.Model(&models.SEODiagnoseTask{}).Where("id = ? AND status = ? AND attempts = ?", task.ID, task.Status, task.Attempts).Updates(updates).Error
}
