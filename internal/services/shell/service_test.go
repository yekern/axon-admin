package shell

import (
	"testing"
	"time"

	"github.com/yekern/axon/database"

	"axon-admin/internal/models"
)

func TestBuildDashboardSeries(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)
	now := time.Date(2026, 12, 18, 15, 0, 0, 0, loc)
	todayStart := time.Date(2026, 12, 18, 0, 0, 0, 0, loc)
	at := func(dayOffset, hour int) time.Time {
		return todayStart.AddDate(0, 0, dayOffset).Add(time.Duration(hour) * time.Hour)
	}
	users := []models.AdminUser{
		{Model: database.Model{CreatedAt: at(0, 9)}},
		{Model: database.Model{CreatedAt: at(0, 15)}},
		{Model: database.Model{CreatedAt: at(-1, 10)}},
		{Model: database.Model{CreatedAt: at(-13, 12)}},
	}
	logs := []models.AdminAuditLog{
		{Model: database.Model{CreatedAt: at(0, 10)}, Success: "Y"},
		{Model: database.Model{CreatedAt: at(0, 11)}, Success: "N"},
		{Model: database.Model{CreatedAt: at(-1, 11)}, Success: "Y"},
		{Model: database.Model{CreatedAt: at(-13, 12)}, Success: "N"},
		{Model: database.Model{CreatedAt: at(-20, 12)}, Success: "N"}, // 窗口外
	}
	got := buildDashboardSeries(now, users, logs)
	if got.usersToday != 2 || got.usersYesterday != 1 {
		t.Fatalf("user counts today=%d yesterday=%d", got.usersToday, got.usersYesterday)
	}
	if got.auditToday != 2 || got.auditYesterday != 1 || got.todayFailed != 1 {
		t.Fatalf("audit stats today=%d yesterday=%d failed=%d", got.auditToday, got.auditYesterday, got.todayFailed)
	}
	if len(got.userTrend) != 14 || len(got.logTrend) != 14 || len(got.failTrend) != 14 {
		t.Fatalf("trend lengths user=%d log=%d fail=%d", len(got.userTrend), len(got.logTrend), len(got.failTrend))
	}
	if got.userTrend[0].Date != "12-05" || got.userTrend[13].Date != "12-18" {
		t.Fatalf("trend dates first=%q last=%q", got.userTrend[0].Date, got.userTrend[13].Date)
	}
	if got.userTrend[0].Cnt != 1 || got.userTrend[12].Cnt != 1 || got.userTrend[13].Cnt != 2 {
		t.Fatalf("user trend counts=%v", got.userTrend)
	}
	if got.logTrend[0].Cnt != 1 || got.logTrend[12].Cnt != 1 || got.logTrend[13].Cnt != 2 {
		t.Fatalf("log trend counts=%v", got.logTrend)
	}
	if got.failTrend[0].Cnt != 1 || got.failTrend[12].Cnt != 0 || got.failTrend[13].Cnt != 1 {
		t.Fatalf("fail trend counts=%v", got.failTrend)
	}
}
