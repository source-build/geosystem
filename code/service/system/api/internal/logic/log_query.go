package logic

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/system/api/internal/types"
	"sourcebuild.cn/code/microservices/system/models"
)

type LogQueryLogic struct {
	DB *gorm.DB // 系统 PostgreSQL 客户端。
}

// systemLogHit 保留前端使用的日志记录结构。
type systemLogHit struct {
	Index  string          `json:"_index"`  // 兼容接口的日志来源标识。
	ID     string          `json:"_id"`     // 日志事件 ID。
	Source json.RawMessage `json:"_source"` // 日志事件文档。
	Sort   [1]int64        `json:"sort"`    // 原接口时间排序值（Unix 毫秒）。
}

// QueryLogList 查询部署侧采集器写入的日志。
func (l *LogQueryLogic) QueryLogList(req types.LogQueryRequest) (any, error) {
	startTime, err := parseLogQueryTime("start_time", req.StartTime)
	if err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, err.Error())
	}
	endTime, err := parseLogQueryTime("end_time", req.EndTime)
	if err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, err.Error())
	}
	if !startTime.IsZero() && !endTime.IsZero() && startTime.After(endTime) {
		return fres.ClientErrResp(fres.StatusClientErr, "start_time不能晚于end_time")
	}
	if req.Page < 1 || req.PageSize < 1 || req.Page-1 > math.MaxInt/req.PageSize {
		return fres.ClientErrResp(fres.StatusClientErr, "分页参数无效")
	}

	var total int64
	var records []models.SystemLog
	load := func(db *gorm.DB) error {
		query := db.Model(&models.SystemLog{})
		if req.Keyword != "" {
			query = query.Where(`(source #>> '{log,content}') ILIKE ? ESCAPE '!'`, "%"+literalLike(req.Keyword)+"%")
		}
		if req.ServiceName != "" {
			query = query.Where("source #>> '{service,name}' = ?", req.ServiceName)
		}
		if req.ServiceRole != "" {
			query = query.Where("source #>> '{service,role}' = ?", req.ServiceRole)
		}
		if req.LogSource != "" {
			query = query.Where("source #>> '{log,source}' = ?", req.LogSource)
		}
		if level := strings.ToLower(strings.TrimSpace(req.LogLevel)); level != "" {
			query = query.Where("to_tsvector('simple', source #>> '{log,content}') @@ phraseto_tsquery('simple', ?)", "level "+level)
		}
		if !startTime.IsZero() {
			query = query.Where("logged_at >= ?", startTime)
		}
		if !endTime.IsZero() {
			query = query.Where("logged_at <= ?", endTime)
		}
		if !req.NoTotal {
			if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
				return err
			}
		}
		return query.Select("id, logged_at, source::text AS source").Order("logged_at DESC, id DESC").
			Offset(req.Offset()).Limit(req.PageSize).Find(&records).Error
	}
	if req.NoTotal {
		err = load(l.DB)
	} else {
		// 有总数时让总数和当前页读取同一快照，避免采集写入导致不一致。
		err = l.DB.Transaction(load, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	}
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询失败", err)
	}

	rows := make([]systemLogHit, 0, len(records))
	for _, record := range records {
		rows = append(rows, systemLogHit{
			Index: "geo-logs", ID: record.Id, Source: json.RawMessage(record.Source),
			Sort: [1]int64{record.LoggedAt.UnixMilli()},
		})
	}
	return fres.ResponseOK{
		Code: fres.StatusOK, Msg: "查询成功",
		Result: fit.H{"total": total, "rows": rows},
	}, nil
}

func parseLogQueryTime(name, value string) (time.Time, error) {
	if value == "" {
		return time.Time{}, nil
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("%s必须为RFC3339格式", name)
	}
	return parsed, nil
}
