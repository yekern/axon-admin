package sysconfig

import "testing"

func TestIsSensitiveKey(t *testing.T) {
	cases := map[string]bool{
		"storage.image_service_key":    true,
		"storage.image_service_salt":   true,
		"client.api_secret":            true,
		"client.debug_mode":            true,
		"client.access_token":          true,
		"security.password_min_length": true,
		"client.service_phone":         false,
		"storage.image_service_url":    false,
	}
	for k, want := range cases {
		if got := IsSensitiveKey(k); got != want {
			t.Fatalf("IsSensitiveKey(%q)=%v want %v", k, got, want)
		}
	}
}
