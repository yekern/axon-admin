package audit

import (
	"context"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/yekern/axon/database"
	"github.com/yekern/axon/testutil"

	"axon-admin/internal/models"
	"axon-admin/internal/repositories"
)

func newTestService(t *testing.T) (*Service, *gorm.DB) {
	t.Helper()
	db := testutil.TestDB(t, testutil.WithModels(&models.AdminAuditLog{}))
	svc := &Service{
		logs: &repositories.AdminAuditLogRepository{
			Repository: database.NewRepository[models.AdminAuditLog](db),
		},
	}
	return svc, db
}

func TestAuditQueryFilters(t *testing.T) {
	svc, db := newTestService(t)
	base := time.Date(2026, 12, 18, 10, 0, 0, 0, time.Local)
	rows := []models.AdminAuditLog{
		{Model: database.Model{ID: 1}, Module: "auth", Action: "login", Path: "/admin/api/auth/login", Username: "admin", Success: "Y"},
		{Model: database.Model{ID: 2}, Module: "auth", Action: "login", Path: "/admin/api/auth/login", Username: "admin", Success: "N"},
		{Model: database.Model{ID: 3}, Module: "menu", Action: "create", Path: "/admin/api/menu/create", Username: "admin", Success: "Y"},
		{Model: database.Model{ID: 4}, Module: "auth", Action: "login", Path: "/admin/api/auth/login", Username: "bob", Success: "Y"},
		{Model: database.Model{ID: 5}, Module: "auth", Action: "logout", Path: "/admin/api/auth/logout", Username: "bob", Success: "Y"},
		{Model: database.Model{ID: 6}, Module: "auth", Action: "login", Path: "/admin/api/auth/login", Username: "admin", Success: "Y"},
		{Model: database.Model{ID: 7}, Module: "auth", Action: "登录", Path: "/admin/api/auth/2fa/login", Username: "admin", Success: "Y"},
	}
	times := []time.Time{base, base.Add(time.Minute), base, base, base, base.Add(2 * time.Hour), base}
	for i := range rows {
		if err := db.Create(&rows[i]).Error; err != nil {
			t.Fatalf("create audit row %d: %v", i, err)
		}
		if err := db.Model(&models.AdminAuditLog{}).Where("id = ?", rows[i].ID).UpdateColumn("created_at", times[i]).Error; err != nil {
			t.Fatalf("pin created_at %d: %v", i, err)
		}
	}

	q := Query{
		Query:    database.Query{},
		Module:   " auth ",
		Username: "adm",
		Action:   "log",
		Success:  "Y",
		StartAt:  base.Add(-time.Minute).Unix(),
		EndAt:    base.Add(90 * time.Second).Unix(),
	}
	var got []models.AdminAuditLog
	if err := svc.query(context.Background(), q, false).Order("id ASC").Find(&got).Error; err != nil {
		t.Fatalf("filtered query: %v", err)
	}
	if len(got) != 1 || got[0].ID != 1 {
		t.Fatalf("filtered query got ids=%v want [1]", auditIDs(got))
	}

	// forceLogin 固定 module/login path,忽略 Module/Path/Action 但保留 username/success。
	forced := Query{Module: "menu", Path: "/x", Action: "create", Username: "bob", Success: "Y"}
	got = nil
	if err := svc.query(context.Background(), forced, true).Order("id ASC").Find(&got).Error; err != nil {
		t.Fatalf("forced login query: %v", err)
	}
	if len(got) != 1 || got[0].ID != 4 {
		t.Fatalf("forced login query got ids=%v want [4]", auditIDs(got))
	}

	// 非法 success 值忽略,不参与筛选。
	got = nil
	if err := svc.query(context.Background(), Query{Success: "X"}, false).Find(&got).Error; err != nil {
		t.Fatalf("invalid success query: %v", err)
	}
	if len(got) != len(rows) {
		t.Fatalf("invalid success filter got %d want %d", len(got), len(rows))
	}
	got = nil
	if err := svc.query(context.Background(), Query{}, true).Order("id ASC").Find(&got).Error; err != nil {
		t.Fatalf("login path query: %v", err)
	}
	has2FA := false
	for i := range got {
		if got[i].ID == 7 {
			has2FA = true
		}
		if got[i].ID == 5 || got[i].ID == 3 {
			t.Fatalf("login-only query leaked row %d", got[i].ID)
		}
	}
	if !has2FA {
		t.Fatalf("login-only query missing 2fa login row: ids=%v", auditIDs(got))
	}
}

func auditIDs(rows []models.AdminAuditLog) []uint64 {
	ids := make([]uint64, 0, len(rows))
	for i := range rows {
		ids = append(ids, rows[i].ID)
	}
	return ids
}

func TestAuditItemMappingAndTrim(t *testing.T) {
	created := time.Unix(1797581700, 0)
	row := &models.AdminAuditLog{
		Model:     database.Model{ID: 42, CreatedAt: created},
		Module:    "auth",
		Action:    "登录",
		Method:    "POST",
		Path:      "/admin/api/auth/login",
		UserId:    "7",
		Username:  "admin",
		Guard:     "admin",
		IP:        "127.0.0.1",
		IPRegion:  "局域网",
		UserAgent: "curl",
		Browser:   "curl",
		OS:        "macOS",
		ReqBody:   `{"username":"admin"}`,
		RespBody:  `{"code":0}`,
		RespCode:  0,
		Success:   "Y",
		CostMs:    18,
	}
	got := itemFromModel(row)
	if got.ID != "42" || got.Module != "auth" || got.Action != "登录" || got.Username != "admin" || got.CreatedAt != created.Unix() || got.CostMs != 18 || got.Success != "Y" {
		t.Fatalf("itemFromModel mapping mismatch: %+v", got)
	}
	if trim(" \t\n\r ") != "" || trim("  foo bar \n") != "foo bar" || trim("中文") != "中文" {
		t.Fatalf("trim mismatch: %q %q %q", trim(" \t\n\r "), trim("  foo bar \n"), trim("中文"))
	}
}
