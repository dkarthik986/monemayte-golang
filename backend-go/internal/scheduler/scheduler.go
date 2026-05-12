package scheduler

import (
	"log"
	"time"

	"github.com/robfig/cron/v3"

	"github.com/karthik986/moneymate-go/internal/config"
	"github.com/karthik986/moneymate-go/internal/store"
)

func Start(cfg config.Config, services store.Services) {
	location, err := time.LoadLocation(cfg.AppTimezone)
	if err != nil {
		location = time.Local
	}
	c := cron.New(cron.WithLocation(location), cron.WithSeconds())

	_, _ = c.AddFunc(cfg.DailyReportCron, func() {
		if _, err := services.GenerateDailyReports(time.Now().In(location), true); err != nil {
			log.Printf("daily report scheduler error: %v", err)
		}
	})
	_, _ = c.AddFunc(cfg.MonthlyReportCron, func() {
		if _, err := services.GenerateMonthlyReports(time.Now().In(location), true); err != nil {
			log.Printf("monthly report scheduler error: %v", err)
		}
	})
	_, _ = c.AddFunc("0 0 1 * * *", func() {
		if err := services.ArchiveAccountPositions(); err != nil {
			log.Printf("account position archive scheduler error: %v", err)
		}
	})
	c.Start()
}
