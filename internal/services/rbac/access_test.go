package rbac

import (
	"testing"

	"axon-admin/internal/models"
)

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
