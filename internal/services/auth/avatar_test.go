package auth

import "testing"

func TestAvatarReferenceHelpers(t *testing.T) {
	cases := []struct {
		raw     string
		id      string
		isURL   bool
		normRef string
		formRef string
	}{
		{"att-123", "att-123", false, "att-123", "att-123"},
		{"/storage/att-123/avatar.jpg", "att-123", true, "att-123", "att-123"},
		{"http://example.com/storage/att-123/avatar.jpg", "att-123", true, "att-123", "att-123"},
		{"https://cdn.example.com/avatar.jpg", "", true, "https://cdn.example.com/avatar.jpg", "https://cdn.example.com/avatar.jpg"},
	}
	for _, c := range cases {
		if got := avatarIDFromReference(c.raw); got != c.id {
			t.Fatalf("avatarIDFromReference(%q)=%q want %q", c.raw, got, c.id)
		}
		if got := isAvatarURL(c.raw); got != c.isURL {
			t.Fatalf("isAvatarURL(%q)=%v want %v", c.raw, got, c.isURL)
		}
		if got := normalizeAvatarRef(c.raw); got != c.normRef {
			t.Fatalf("normalizeAvatarRef(%q)=%q want %q", c.raw, got, c.normRef)
		}
		if got := avatarRefForForm(c.raw); got != c.formRef {
			t.Fatalf("avatarRefForForm(%q)=%q want %q", c.raw, got, c.formRef)
		}
	}
}
