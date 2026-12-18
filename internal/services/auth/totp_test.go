package auth

import (
	"strings"
	"testing"
	"time"
)

func TestCanonicalLoginUsername(t *testing.T) {
	if got := canonicalLoginUsername("  AdMiN "); got != "admin" {
		t.Fatalf("canonicalLoginUsername=%q", got)
	}
	if loginFailKey("Admin") != loginFailKey("admin") || loginLockKey("ADMIN") != loginLockKey("admin") {
		t.Fatal("login cache keys must normalize username case")
	}
}

func TestTOTPAndRecoveryHelpers(t *testing.T) {
	secret, err := generateTOTPSecret()
	if err != nil {
		t.Fatalf("generate secret: %v", err)
	}
	if len(secret) < 32 {
		t.Fatalf("secret too short: %q", secret)
	}
	key, err := decodeTOTPSecret(secret)
	if err != nil || len(key) == 0 {
		t.Fatalf("decode secret: %v", err)
	}
	now := time.Unix(1790000000, 0)
	step := uint64(now.Unix() / totpPeriod)
	code := totpCodeForCounter(key, step)
	if !verifyTOTP(secret, code, now) {
		t.Fatalf("current code %s rejected", code)
	}
	if prev := totpCodeForCounter(key, step-1); !verifyTOTP(secret, prev, now) {
		t.Fatalf("previous-step code %s should be accepted within skew", prev)
	}
	if far := totpCodeForCounter(key, step-4); verifyTOTP(secret, far, now) {
		t.Fatalf("far-away code %s should be rejected", far)
	}
	if code != "000000" && verifyTOTP(secret, "000000", now) {
		t.Fatal("wrong code accepted")
	}
	otpauth := buildOTPAuthURL("Axon", "alice", secret)
	if !strings.HasPrefix(otpauth, "otpauth://totp/Axon:alice?") || !strings.Contains(otpauth, "secret="+secret) || !strings.Contains(otpauth, "issuer=Axon") {
		t.Fatalf("otpauth=%s", otpauth)
	}

	plain, hashes, err := generateRecoveryCodes()
	if err != nil {
		t.Fatalf("recovery codes: %v", err)
	}
	if len(plain) != recoveryCodeCount || len(hashes) != recoveryCodeCount {
		t.Fatalf("recovery count plain=%d hashes=%d", len(plain), len(hashes))
	}
	seen := map[string]bool{}
	for i, c := range plain {
		if len(c) != 11 || c[5] != '-' || seen[c] {
			t.Fatalf("bad recovery code %q", c)
		}
		seen[c] = true
		if hashes[i] != sha256Hex(c) {
			t.Fatalf("hash mismatch for %q", c)
		}
		if got := normalizeRecoveryCode(strings.ReplaceAll(c, "-", "")); got != c {
			t.Fatalf("normalizeRecoveryCode=%q want %q", got, c)
		}
	}
	if normalizeRecoveryCode(" abcde fghjk ") != "ABCDE-FGHJK" {
		t.Fatalf("normalizeRecoveryCode lowercase/space failed")
	}
}
