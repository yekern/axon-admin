package sms

import "testing"

func TestNormalizeParamsJSON(t *testing.T) {
	got, aerr := normalizeParamsJSON("")
	if aerr != nil || got != "[]" {
		t.Fatalf("empty params = %q err=%+v", got, aerr)
	}
	got, aerr = normalizeParamsJSON(`["code"," order_no ","code",""]`)
	if aerr != nil || got != `["code","order_no"]` {
		t.Fatalf("params normalize = %q err=%+v", got, aerr)
	}
	for _, raw := range []string{"not-json", `["bad-name"]`, `[1,2]`} {
		if _, aerr := normalizeParamsJSON(raw); aerr == nil {
			t.Fatalf("invalid params %q should fail", raw)
		}
	}
}
