package tenantuserlogic

import (
	"fmt"
	"sourcebuild.cn/code/microservices/internal/dbtable"
	"time"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/scopes"
	"sourcebuild.cn/code/microservices/user/api/internal/types/tenantuserreq"
	"sourcebuild.cn/code/microservices/user/models"
)

type AccountLogic struct {
	DB       *gorm.DB
	TenantId string
	UserId   uint
}

// AccountInfo 查询用户账户信息
func (l *AccountLogic) AccountInfo() (any, error) {
	var account models.UserAccount
	tx, err := fit.HandleGormQueryErrorFromTx(
		l.DB.Scopes(scopes.WithTenant(l.TenantId)).Select("id, user_id, balance, income, outcome, freeze_amount, withdraw_amount").Take(&account, "user_id = ?", l.UserId),
	)
	if err != nil {
		flog.Error("查询用户账户失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "用户账户不存在")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: account,
	}, nil
}

// AccountStats 查询用户账户统计信息（首页仪表盘用）
func (l *AccountLogic) AccountStats() (any, error) {
	var account models.UserAccount
	tx, err := fit.HandleGormQueryErrorFromTx(
		l.DB.Scopes(scopes.WithTenant(l.TenantId)).Select("id, user_id, balance, income, outcome, freeze_amount, withdraw_amount").Take(&account, "user_id = ?", l.UserId),
	)
	if err != nil {
		flog.Error("查询用户账户失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "用户账户不存在")
	}

	now := time.Now()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local)
	table := new(models.UserAccountRecord).TableName()

	type monthStat struct {
		MonthIncome float64
		MonthOutput float64
	}
	var ms monthStat
	if err := fit.HandleGormQueryError(
		l.DB.Scopes(scopes.WithTenant(l.TenantId)).Table(table).
			Select(fmt.Sprintf(`
				COALESCE(SUM(CASE WHEN amount > 0 THEN amount ELSE 0 END), 0) AS month_income,
				COALESCE(SUM(CASE WHEN amount < 0 THEN ABS(amount) ELSE 0 END), 0) AS month_output
			`)).
			Where("user_id = ? AND created_at >= ?", l.UserId, monthStart).
			Take(&ms).Error,
	); err != nil {
		flog.Error("统计本月收支失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	var totalCount int64
	if err := fit.HandleGormQueryError(
		l.DB.Scopes(scopes.WithTenant(l.TenantId)).Table(table).Where("user_id = ?", l.UserId).Count(&totalCount).Error,
	); err != nil {
		flog.Error("统计交易笔数失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	type bizStat struct {
		TotalAmount float64
		TotalCount  int64
	}
	var aiStat bizStat
	l.DB.Scopes(scopes.WithTenant(l.TenantId)).Table(table).
		Select("COALESCE(SUM(ABS(amount)), 0) AS total_amount, COUNT(*) AS total_count").
		Where("user_id = ? AND amount < 0 AND biz_type = ?", l.UserId, "ai_diagnose").
		Take(&aiStat)

	var distillStat bizStat
	l.DB.Scopes(scopes.WithTenant(l.TenantId)).Table(table).
		Select("COALESCE(SUM(ABS(amount)), 0) AS total_amount, COUNT(*) AS total_count").
		Where("user_id = ? AND amount < 0 AND biz_type = ?", l.UserId, "ai_distillation").
		Take(&distillStat)

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "查询成功",
		Result: fit.H{
			"balance":            account.Balance,
			"income":             account.Income,
			"outcome":            account.Outcome,
			"freeze_amount":      account.FreezeAmount,
			"month_income":       ms.MonthIncome,
			"month_outcome":      ms.MonthOutput,
			"total_transactions": totalCount,
			"ai_cost":            aiStat.TotalAmount,
			"ai_count":           aiStat.TotalCount,
			"distill_cost":       distillStat.TotalAmount,
			"distill_count":      distillStat.TotalCount,
		},
	}, nil
}

// AccountRecordList 查询用户账户流水记录（分页）
func (l *AccountLogic) AccountRecordList(request tenantuserreq.AccountRecordListRequest) (any, error) {
	table := dbtable.MySQL(new(models.UserAccountRecord).TableName())
	tx := l.DB.Scopes(scopes.WithTenant(l.TenantId)).Table(fmt.Sprintf("%s AS r", table)).
		Where("r.user_id = ?", l.UserId)

	if request.Type == "income" {
		tx = tx.Where("r.amount > 0")
	} else if request.Type == "expense" {
		tx = tx.Where("r.amount < 0")
	}

	if request.BizType != "" {
		tx = tx.Where("r.biz_type = ?", request.BizType)
	}

	var total int64
	if !request.NoTotal {
		tx.Count(&total)
	}

	var rows []map[string]any
	if err := fit.HandleGormQueryError(
		tx.Select("r.id, r.record_on, r.subject, r.biz_type, r.type, r.before_balance, r.amount, r.after_balance, r.status_text, r.remarks, r.created_at").
			Order("r.created_at DESC").
			Offset(request.Offset()).Limit(request.PageSize).
			Find(&rows).Error,
	); err != nil {
		flog.Error("查询用户流水记录失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "查询成功",
		Result: fit.H{
			"rows":  rows,
			"total": total,
		},
	}, nil
}

// AccountHeatmap 查询消费热力图数据（按天聚合最近N天）
func (l *AccountLogic) AccountHeatmap(request tenantuserreq.AccountHeatmapRequest) (any, error) {
	days := request.Days
	if days <= 0 {
		days = 182
	}

	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	startDate := today.AddDate(0, 0, -(days - 1))

	table := new(models.UserAccountRecord).TableName()

	type dailyStat struct {
		Day   string  `json:"date"`
		Value float64 `json:"val"`
	}
	var stats []dailyStat
	if err := fit.HandleGormQueryError(
		l.DB.Scopes(scopes.WithTenant(l.TenantId)).Table(table).
			Select("DATE_FORMAT(created_at, '%Y-%m-%d') AS day, COALESCE(SUM(ABS(amount)), 0) AS value").
			Where("user_id = ? AND amount < 0 AND created_at >= ?", l.UserId, startDate).
			Group("DATE_FORMAT(created_at, '%Y-%m-%d')").
			Order("day ASC").
			Find(&stats).Error,
	); err != nil {
		flog.Error("查询消费热力图失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	statMap := make(map[string]float64)
	for _, s := range stats {
		statMap[s.Day] = s.Value
	}

	var maxVal float64
	for _, v := range statMap {
		if v > maxVal {
			maxVal = v
		}
	}

	type heatmapCell struct {
		Date  string  `json:"date"`
		Val   float64 `json:"val"`
		Level int     `json:"level"`
	}
	result := make([]heatmapCell, 0, days)
	for i := 0; i < days; i++ {
		d := startDate.AddDate(0, 0, i)
		key := d.Format("2006-01-02")
		val := statMap[key]

		level := 0
		if val > 0 && maxVal > 0 {
			ratio := val / maxVal
			if ratio > 0.75 {
				level = 4
			} else if ratio > 0.5 {
				level = 3
			} else if ratio > 0.25 {
				level = 2
			} else {
				level = 1
			}
		}

		result = append(result, heatmapCell{
			Date:  fmt.Sprintf("%d月%d日", int(d.Month()), d.Day()),
			Val:   val,
			Level: level,
		})
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: result,
	}, nil
}
