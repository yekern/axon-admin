package rbac

import (
	"context"
	"testing"

	"github.com/yekern/axon/database"
	"github.com/yekern/axon/testutil"

	"axon-admin/internal/models"
)

func TestLoadAccessIgnoresDisabledRolePermissions(t *testing.T) {
	db := testutil.TestDB(t, testutil.WithModels(
		&models.AdminUser{}, &models.AdminRole{}, &models.AdminMenu{},
		&models.AdminUserRole{}, &models.AdminRoleMenu{}, &models.AdminUserExtraPermission{},
	))
	user := models.AdminUser{Model: database.Model{ID: 7}, Username: "bob", PasswordHash: "x", Status: models.AdminStatusEnabled}
	enabledRole := models.AdminRole{Model: database.Model{ID: 1}, Name: "编辑", Code: "editor", Status: models.AdminStatusEnabled}
	disabledRole := models.AdminRole{Model: database.Model{ID: 2}, Name: "停用", Code: "old", Status: models.AdminStatusDisabled}
	menuOn := models.AdminMenu{Model: database.Model{ID: 10}, Name: "用户", Title: "用户", Type: models.AdminMenuTypeMenu, Permission: "permission:user:list", Status: models.AdminStatusEnabled}
	menuOff := models.AdminMenu{Model: database.Model{ID: 11}, Name: "旧", Title: "旧", Type: models.AdminMenuTypeMenu, Permission: "permission:old:list", Status: models.AdminStatusEnabled}
	for _, row := range []any{&user, &enabledRole, &disabledRole, &menuOn, &menuOff} {
		if err := db.Create(row).Error; err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	if err := db.Create(&[]models.AdminUserRole{{UserId: 7, RoleId: 1}, {UserId: 7, RoleId: 2}}).Error; err != nil {
		t.Fatalf("user roles: %v", err)
	}
	if err := db.Create(&[]models.AdminRoleMenu{{RoleId: 1, MenuId: 10}, {RoleId: 2, MenuId: 11}}).Error; err != nil {
		t.Fatalf("role menus: %v", err)
	}
	access, err := LoadAccess(context.Background(), db, 7)
	if err != nil {
		t.Fatalf("LoadAccess: %v", err)
	}
	if len(access.RoleCodes) != 1 || access.RoleCodes[0] != "editor" {
		t.Fatalf("role codes=%v", access.RoleCodes)
	}
	if len(access.PermissionCodes) != 1 || access.PermissionCodes[0] != "permission:user:list" {
		t.Fatalf("permission codes=%v (disabled role leaked?)", access.PermissionCodes)
	}
}

func TestAccessAPIIncludesPersonal2FAPermission(t *testing.T) {
	acc := &Access{RoleCodes: []string{"viewer"}, PermissionCodes: []string{"permission:menu:list"}}
	_, perms := acc.API()
	want := map[string]bool{"profile:update": false, "profile:2fa": false, "profile:password": false}
	for _, p := range perms {
		if _, ok := want[p]; ok {
			want[p] = true
		}
	}
	for p, ok := range want {
		if !ok {
			t.Fatalf("personal permission %q missing from %v", p, perms)
		}
	}
	super := &Access{IsSuper: true}
	_, superPerms := super.API()
	if len(superPerms) != 1 || superPerms[0] != models.AdminSuperPermission {
		t.Fatalf("super perms=%v", superPerms)
	}
}
