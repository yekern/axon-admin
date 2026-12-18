package notify

import "testing"

func TestNotifyHelpers(t *testing.T) {
	for _, lv := range []string{"info", "success", "warning", "error"} {
		if !validLevel(lv) {
			t.Fatalf("validLevel(%q)=false", lv)
		}
	}
	if validLevel("debug") {
		t.Fatal("debug should be invalid notification level")
	}
	if levelRank("warning") <= levelRank("success") || levelRank("error") <= levelRank("warning") {
		t.Fatal("level rank order mismatch")
	}
	if !validEmail("ops@example.com") || validEmail("bad@") || validEmail("a b@example.com") {
		t.Fatal("email validation mismatch")
	}
	if !parseYN("Y", false) || parseYN("X", false) || !parseYN("X", true) {
		t.Fatal("parseYN mismatch")
	}
}
