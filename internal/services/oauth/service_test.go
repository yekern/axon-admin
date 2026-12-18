package oauth

import (
	"strings"
	"testing"
)

func TestExtraJSONHelpers(t *testing.T) {
	if !sensitiveExtraKey("alipay_public_key") || sensitiveExtraKey("gateway") {
		t.Fatal("sensitiveExtraKey mismatch")
	}
	stored := `{"alipay_public_key":"ENC_PUB","gateway":"https://openapi.alipay.com/gateway.do"}`
	masked := maskExtraJSON(stored)
	if !strings.Contains(masked, `"alipay_public_key":"********"`) || !strings.Contains(masked, `"gateway":"https://openapi.alipay.com/gateway.do"`) {
		t.Fatalf("maskExtraJSON=%s", masked)
	}
	if got := decodeExtra(stored)["gateway"]; got != "https://openapi.alipay.com/gateway.do" {
		t.Fatalf("decodeExtra gateway=%q", got)
	}
	s := &Service{}
	if got, aerr := s.mergeExtraJSON(stored, ""); aerr != nil || got != stored {
		t.Fatalf("empty incoming should preserve: got=%q err=%+v", got, aerr)
	}
	got, aerr := s.mergeExtraJSON(stored, `{"gateway":""}`)
	if aerr != nil {
		t.Fatalf("clear gateway err=%+v", aerr)
	}
	extra := decodeExtra(got)
	if extra["alipay_public_key"] != "ENC_PUB" || extra["gateway"] != "" {
		t.Fatalf("merged extra=%+v", extra)
	}
	got, aerr = s.mergeExtraJSON(stored, `{"alipay_public_key":""}`)
	if aerr != nil || decodeExtra(got)["alipay_public_key"] != "ENC_PUB" {
		t.Fatalf("blank sensitive should preserve: got=%q err=%+v", got, aerr)
	}
	if _, aerr := s.mergeExtraJSON(stored, "not-json"); aerr == nil {
		t.Fatal("invalid JSON should fail")
	}
	if _, aerr := s.mergeExtraJSON(stored, `{"gateway":123}`); aerr == nil {
		t.Fatal("non-string extra_json value should fail")
	}
	if !validHTTPURL("https://example.com/gateway") || validHTTPURL("ftp://example.com") || validHTTPURL("not-url") {
		t.Fatal("validHTTPURL mismatch")
	}
}
