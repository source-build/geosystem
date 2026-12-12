package dashboardscope

import (
	"errors"
	"time"
)

type Period struct {
	Days  int
	Start time.Time
	End   time.Time
	Dates []string
}

func NewPeriod(days int) (Period, error) {
	if days == 0 {
		days = 30
	}
	if days != 7 && days != 30 && days != 90 && days != 180 {
		return Period{}, errors.New("统计周期仅支持7、30、90或180天")
	}
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	period := Period{
		Days:  days,
		Start: today.AddDate(0, 0, -(days - 1)),
		End:   today.AddDate(0, 0, 1),
		Dates: make([]string, 0, days),
	}
	for day := period.Start; day.Before(period.End); day = day.AddDate(0, 0, 1) {
		period.Dates = append(period.Dates, day.Format("2006-01-02"))
	}
	return period, nil
}
