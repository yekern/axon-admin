package clientconfig

import (
	"strings"
	"testing"
)

func TestConfigKeyDomainPermission(t *testing.T) {
	cases := map[string]string{
		"security.totp_enabled":    "site:security:save",
		"storage.max_upload_size":  "site:storage:save",
		"brand.name":               "brand:save",
		"notify.alert.webhook_url": "notify:alert:save",
		"client.service_phone":     "",
	}
	for key, want := range cases {
		if got := configKeyDomainPermission(key); got != want {
			t.Fatalf("configKeyDomainPermission(%q)=%q want %q", key, got, want)
		}
	}
}

func TestNormalizeValue(t *testing.T) {
	got, err := normalizeValue("json", ` { "a": 1 } `)
	if err != nil || got != `{"a":1}` {
		t.Fatalf("json normalize=%q err=%+v", got, err)
	}
	if got, err := normalizeValue("bool", ""); err != nil || got != "Y" {
		t.Fatalf("bool default=%q err=%+v", got, err)
	}
	if got, err := normalizeValue("int", " -3 "); err != nil || got != "-3" {
		t.Fatalf("int=%q err=%+v", got, err)
	}
	if got, err := normalizeValue("image", "123e4567-e89b-12d3-a456-426614174000"); err != nil || got == "" {
		t.Fatalf("image=%q err=%+v", got, err)
	}
	cases := []struct{ typ, val string }{
		{"bool", "X"},
		{"int", "1.5"},
		{"json", "{bad"},
		{"image", "not-a-uuid"},
		{"string", strings.Repeat("a", 513)},
		{"unknown", "x"},
	}
	for _, tc := range cases {
		if _, err := normalizeValue(tc.typ, tc.val); err == nil {
			t.Fatalf("normalizeValue(%q,%q) should fail", tc.typ, tc.val)
		}
	}
}
