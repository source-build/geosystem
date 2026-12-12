package seodiagnose

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"github.com/source-build/go-fit/frpc"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sort"
	req "sourcebuild.cn/code/microservices/geo/api/internal/types/featurereq/seodiagnose"
	"sourcebuild.cn/code/microservices/geo/consts/bizcode"
	seo "sourcebuild.cn/code/microservices/geo/internal/seodiagnose"
	"sourcebuild.cn/code/microservices/geo/models"
	"sourcebuild.cn/code/microservices/internal/dashboardscope"
	"sourcebuild.cn/code/microservices/internal/pb/userpb"
	"strconv"
	"strings"
	"time"
	"unicode"
)

type TaskLogic struct {
	PG         *gorm.DB
	Ctx        context.Context
	TenantId   string
	UserId     uint
	PlatformId string
}

var errQuota = errors.New("当前排队任务或最近一小时检测次数已达上限，请稍后重试")

// Options 查询检测选项
func (l *TaskLogic) Options() (any, error) {
	price, err := seo.TaskPrice(l.Ctx, l.TenantId)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "读取SEO定价失败", err)
	}
	options := fit.H{"power_per_engine": price, "engines": []map[string]any{{"label": "百度", "value": "baidu", "enabled": true}, {"label": "Bing", "value": "bing", "enabled": true}}, "max_keywords": 20, "max_result_limit": 50, "max_tracked_urls": 20}
	if price > 0 {
		if l.PlatformId == "" {
			return fres.ClientErrResp(fres.StatusClientErr, "用户平台标识缺失")
		}
		balance, err := seo.TaskAvailableBalance(l.Ctx, models.SEODiagnoseTask{
			TenantID: l.TenantId, UserID: l.UserId, PlatformID: l.PlatformId, Power: price,
		})
		if err != nil {
			return fres.InternalErrResp(fres.StatusInternalErr, "读取可用算力失败", err)
		}
		options["available_power"] = balance
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: options}, nil
}

func cleanText(value string) bool {
	for _, r := range value {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}

// Create 创建检测任务
func (l *TaskLogic) Create(input *req.CreateTaskRequest) (any, error) {
	cfg := seo.Settings()
	if err := seo.ValidateServiceURL(cfg.OpenSERPURL); err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, "SEO搜索服务尚未配置")
	}
	website, _, err := seo.NormalizeURL(input.Website)
	if err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, err.Error())
	}
	input.BrandName = strings.TrimSpace(input.BrandName)
	if input.BrandName == "" {
		return fres.ClientErrResp(fres.StatusClientErr, "品牌名称不能为空")
	}
	if !cleanText(input.BrandName) {
		return fres.ClientErrResp(fres.StatusClientErr, "品牌不能包含控制字符")
	}
	keywords := []string{}
	seen := map[string]bool{}
	for _, value := range input.Keywords {
		value = strings.TrimSpace(value)
		if value == "" || !cleanText(value) {
			return fres.ClientErrResp(fres.StatusClientErr, "关键词不能为空或包含控制字符")
		}
		key := strings.ToLower(value)
		if !seen[key] {
			seen[key] = true
			keywords = append(keywords, value)
		}
	}
	if len(keywords) == 0 || len(keywords) > 20 {
		return fres.ClientErrResp(fres.StatusClientErr, "关键词数量必须为1至20")
	}
	tracked := []string{}
	seen = map[string]bool{}
	for _, value := range input.TrackedURLs {
		normalized, _, e := seo.NormalizeURL(value)
		if e != nil {
			return fres.ClientErrResp(fres.StatusClientErr, "跟踪URL："+e.Error())
		}
		if !seen[normalized] {
			seen[normalized] = true
			tracked = append(tracked, normalized)
		}
	}
	if input.ResultLimit == 0 {
		input.ResultLimit = 10
	}
	sorted := append([]string{}, keywords...)
	sort.Strings(sorted)
	fingerprint, _ := json.Marshal([]any{website, input.Engine, input.ResultLimit, sorted})
	sum := sha256.Sum256(fingerprint)
	kb, _ := json.Marshal(keywords)
	tb, _ := json.Marshal(tracked)
	report := seo.EmptyReport()
	report.Summary.KeywordTotal = len(keywords)
	report.Summary.TrackedURLTotal = len(tracked)
	for _, u := range tracked {
		report.TrackedURLs = append(report.TrackedURLs, seo.TrackedURL{URL: u, Keywords: []string{}})
	}
	rb, _ := json.Marshal(report)
	total := len(keywords)
	if input.BrandName != "" {
		total++
	}
	price, err := seo.TaskPrice(l.Ctx, l.TenantId)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "读取SEO定价失败", err)
	}
	if price > 0 && l.PlatformId == "" {
		return fres.ClientErrResp(fres.StatusClientErr, "用户平台标识缺失")
	}
	task := models.SEODiagnoseTask{PlatformID: l.PlatformId, Power: price, TenantID: l.TenantId, UserID: l.UserId, Website: website, BrandName: input.BrandName, Engine: input.Engine, Keywords: string(kb), TrackedURLs: string(tb), ResultLimit: input.ResultLimit, TotalQueries: total, Report: string(rb), CompareKey: hex.EncodeToString(sum[:]), CreatedAt: time.Now()}
	sufficient, err := seo.CheckTaskBalance(l.Ctx, task)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "核验SEO检测算力失败", err)
	}
	if !sufficient {
		return fres.ClientErrResp(fres.StatusClientErr, "算力不足，无法创建SEO检测")
	}
	err = l.PG.Transaction(func(tx *gorm.DB) error {
		if e := tx.Exec("SELECT pg_advisory_xact_lock(?)", int64(71926001)).Error; e != nil {
			return e
		}
		scopes := []struct {
			tenant, user    bool
			pending, hourly int
		}{
			{false, false, cfg.GlobalPending, cfg.GlobalHourly}, {true, false, cfg.TenantPending, cfg.TenantHourly}, {true, true, cfg.UserPending, cfg.UserHourly},
		}
		for _, scope := range scopes {
			base := tx.Model(&models.SEODiagnoseTask{})
			if scope.tenant {
				base = base.Where("tenant_id = ?", l.TenantId)
			}
			if scope.user {
				base = base.Where("user_id = ?", l.UserId)
			}
			var count int64
			if e := fit.HandleGormQueryError(base.Session(&gorm.Session{}).Where("status IN ?", []int{0, 1}).Count(&count).Error); e != nil {
				return e
			}
			if count >= int64(scope.pending) {
				return errQuota
			}
			if e := fit.HandleGormQueryError(base.Session(&gorm.Session{}).Where("created_at >= ?", time.Now().Add(-time.Hour)).Count(&count).Error); e != nil {
				return e
			}
			if count >= int64(scope.hourly) {
				return errQuota
			}
		}
		return tx.Create(&task).Error
	})
	if errors.Is(err, errQuota) {
		return fres.ClientErrResp(fres.StatusClientErr, errQuota.Error())
	}
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "创建SEO任务失败", err)
	}
	if err := seo.FreezeCreatedTask(context.Background(), l.PG, task); err != nil {
		settleCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		message := "SEO检测算力预扣失败"
		if errors.Is(err, seo.ErrTaskInsufficientPower) {
			message = seo.ErrTaskInsufficientPower.Error()
		}
		result := l.PG.WithContext(settleCtx).Model(&models.SEODiagnoseTask{}).
			Where("id = ? AND status = 0 AND NOT power_frozen", task.ID).
			Updates(map[string]any{"status": 4, "completed_at": time.Now(), "error_message": message, "failed_queries": task.TotalQueries})
		if result.Error != nil {
			flog.Error("记录SEO预扣失败状态失败", zap.Uint("task_id", task.ID), zap.Error(result.Error))
		}
		if result.RowsAffected == 0 && result.Error == nil {
			var frozen bool
			if readErr := l.PG.WithContext(settleCtx).Model(&models.SEODiagnoseTask{}).
				Select("power_frozen").Where("id = ?", task.ID).Scan(&frozen).Error; readErr == nil && frozen {
				err = nil
			}
		}
		if errors.Is(err, seo.ErrTaskInsufficientPower) {
			return fres.ClientErrResp(fres.StatusClientErr, message)
		}
		if err != nil {
			return fres.InternalErrResp(fres.StatusInternalErr, message, err)
		}
	}

	publishCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = seo.Publish(publishCtx, task.ID)
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "创建成功", Result: fit.H{"id": task.ID}}, nil
}

func (l *TaskLogic) reportScope(ownOnly bool) (*gorm.DB, string, error) {
	scope, err := dashboardscope.Resolve(l.Ctx, l.TenantId, l.UserId, l.PlatformId)
	if err != nil {
		return nil, "", err
	}

	db := l.PG.Model(&models.SEODiagnoseTask{})
	kind := scope.Kind
	if kind == dashboardscope.Welcome {
		scope.Kind = dashboardscope.User
	}
	db = scope.Apply(db, "user_id")
	if ownOnly && (kind == dashboardscope.Platform || kind == dashboardscope.Tenant) {
		db = db.Where("user_id = ?", l.UserId)
	}
	return db, kind, nil
}

func reportColumns(kind string) string {
	switch kind {
	case dashboardscope.Platform:
		return publicColumns + ", user_id, tenant_id"
	case dashboardscope.Tenant:
		return publicColumns + ", user_id"
	default:
		return publicColumns
	}
}

func (l *TaskLogic) fillInitiators(rows []map[string]any, kind string) {
	if kind != dashboardscope.Platform && kind != dashboardscope.Tenant {
		return
	}
	type initiator struct {
		ID       uint64 `json:"id"`
		NickName string `json:"nick_name"`
	}
	ids := make([]uint64, 0, len(rows))
	seen := make(map[uint64]bool, len(rows))
	userID := func(row map[string]any) uint64 {
		id, _ := strconv.ParseUint(fmt.Sprint(row["user_id"]), 10, 64)
		return id
	}
	for _, row := range rows {
		if id := userID(row); id != 0 && !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return
	}
	conn, err := frpc.NewClient("user")
	if err != nil {
		flog.Warn("连接用户服务读取SEO发起人失败", zap.Error(err))
		return
	}
	defer conn.Close()

	ctx, cancel := context.WithTimeout(l.Ctx, 3*time.Second)
	defer cancel()
	response, err := userpb.NewUserInfoClient(conn).BatchGetUserInfo(ctx, &userpb.BatchGetUserInfoRequest{
		Ids: ids, Fields: "id,nick_name",
	})
	if err != nil {
		flog.Warn("读取SEO发起人失败", zap.Error(err))
		return
	}
	var users []initiator
	if err := json.Unmarshal(response.GetResult(), &users); err != nil {
		flog.Warn("解析SEO发起人失败", zap.Error(err))
		return
	}
	names := make(map[uint64]string, len(users))
	for _, user := range users {
		names[user.ID] = user.NickName
	}
	for _, row := range rows {
		if name := names[userID(row)]; name != "" {
			row["initiator_name"] = name
		}
	}
}

const publicColumns = "id, status, website, brand_name, engine, keywords, tracked_urls, result_limit, total_queries, completed_queries, failed_queries, error_message, created_at, started_at, completed_at, report"

func decodeColumn(value any, target any) error {
	var b []byte
	switch v := value.(type) {
	case string:
		b = []byte(v)
	case []byte:
		b = v
	default:
		var err error
		b, err = json.Marshal(v)
		if err != nil {
			return err
		}
	}
	return json.Unmarshal(b, target)
}

func normalizeCaptureBusyMessage(query *seo.Query) {
	const legacy = "桌面端遇到百度安全验证，已停止补采"
	if query.CaptureError == legacy {
		query.CaptureError = seo.CaptureBusyMessage
	}
	if query.Error == legacy {
		query.Error = seo.CaptureBusyMessage
	}
}

func normalizeRow(row map[string]any) error {
	keywords, tracked := []string{}, []string{}
	report := seo.EmptyReport()
	if err := decodeColumn(row["keywords"], &keywords); err != nil {
		return err
	}
	if err := decodeColumn(row["tracked_urls"], &tracked); err != nil {
		return err
	}
	if err := decodeColumn(row["report"], &report); err != nil {
		return err
	}
	for i := range report.Queries {
		normalizeCaptureBusyMessage(&report.Queries[i])
	}
	if report.BrandQuery != nil {
		normalizeCaptureBusyMessage(report.BrandQuery)
	}
	if keywords == nil {
		keywords = []string{}
	}
	if tracked == nil {
		tracked = []string{}
	}
	row["keywords"] = keywords
	row["tracked_urls"] = tracked
	row["report"] = report
	return nil
}

// List 查询检测记录
func (l *TaskLogic) List(input *req.ListTaskRequest) (any, error) {
	db, kind, err := l.reportScope(input.OwnOnly)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "核验SEO报告查看权限失败", err)
	}
	var total int64
	if err := fit.HandleGormQueryError(db.Session(&gorm.Session{}).Count(&total).Error); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询SEO任务失败", err)
	}
	rows := []map[string]any{}
	if err := fit.HandleGormQueryError(db.Select(reportColumns(kind)).Order("id DESC").Offset(input.Offset()).Limit(input.PageSize).Find(&rows).Error); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询SEO任务失败", err)
	}
	for _, row := range rows {
		if err := normalizeRow(row); err != nil {
			return fres.InternalErrResp(fres.StatusInternalErr, "读取SEO报告失败", err)
		}
	}
	l.fillInitiators(rows, kind)
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: fit.H{"total": total, "rows": rows, "report_scope": kind}}, nil
}

// Detail 查询检测详情
func (l *TaskLogic) Detail(id uint) (any, error) {
	db, kind, err := l.reportScope(false)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "核验SEO报告查看权限失败", err)
	}
	rows := []map[string]any{}
	if err := fit.HandleGormQueryError(db.Select(reportColumns(kind)).Where("id = ?", id).Limit(1).Find(&rows).Error); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询SEO任务失败", err)
	}
	if len(rows) == 0 {
		return fres.ClientErrResp(bizcode.RecordNotFound, "检测记录不存在")
	}
	if err := normalizeRow(rows[0]); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "读取SEO报告失败", err)
	}
	l.fillInitiators(rows, kind)
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: rows[0]}, nil
}
