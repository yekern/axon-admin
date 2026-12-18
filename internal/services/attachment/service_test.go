package attachment

import (
	"strings"
	"testing"
)

func TestNormalizeAllowedTypesAndModule(t *testing.T) {
	got := normalizeAllowedTypes([]string{"*.JPG", " .png ", "jpg", ""})
	want := []string{".jpg", ".png"}
	if len(got) != len(want) {
		t.Fatalf("normalizeAllowedTypes=%v want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("normalizeAllowedTypes=%v want %v", got, want)
		}
	}
	if err := validateModule("user/avatar"); err != nil {
		t.Fatalf("valid module rejected: %+v", err)
	}
	for _, bad := range []string{"../x", "User/Avatar", "a//b", "a/b!"} {
		if err := validateModule(bad); err == nil {
			t.Fatalf("invalid module %q should fail", bad)
		}
	}
}

func TestSanitizeFilename(t *testing.T) {
	if got := sanitizeFilename(`..\..\evil\r.png`); got != "r.png" {
		t.Fatalf("sanitize filename=%q", got)
	}
	long := strings.Repeat("a", 300) + ".png"
	got := sanitizeFilename(long)
	if !strings.HasSuffix(got, ".png") || len([]rune(got)) > 255 {
		t.Fatalf("long filename not truncated safely: len=%d tail=%q", len([]rune(got)), got[len(got)-4:])
	}
}

func TestValidatePolicyMetaAndContent(t *testing.T) {
	p := uploadPolicy{maxSize: 100, allowed: []string{".txt", ".png"}}
	clean, ext, err := validatePolicyMeta(p, "hello.txt", 10)
	if err != nil || clean != "hello.txt" || ext != ".txt" {
		t.Fatalf("valid meta: clean=%q ext=%q err=%+v", clean, ext, err)
	}
	if _, _, err := validatePolicyMeta(p, "big.txt", 101); err == nil || err.Code != ErrSizeTooLarge.Code {
		t.Fatalf("size limit err=%+v", err)
	}
	if _, _, err := validatePolicyMeta(p, "x.pdf", 10); err == nil || err.Code != ErrTypeNotAllowed.Code {
		t.Fatalf("allowed type err=%+v", err)
	}
	noAllow := uploadPolicy{maxSize: 100}
	if _, _, err := validatePolicyMeta(noAllow, "x.html", 10); err == nil || err.Code != ErrTypeNotAllowed.Code {
		t.Fatalf("forbidden ext err=%+v", err)
	}
	pngHead := []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A, 0, 0}
	if err := validateContent(".png", pngHead); err != nil {
		t.Fatalf("valid png content rejected: %+v", err)
	}
	if err := validateContent(".png", []byte("not a png")); err == nil || err.Code != ErrContentMismatch.Code {
		t.Fatalf("bad png content err=%+v", err)
	}
	if err := validateContent(".png", nil); err == nil || err.Code != ErrContentMismatch.Code {
		t.Fatalf("empty png content err=%+v", err)
	}
	if err := validateContent(".pdf", []byte("%PDF-1.7")); err != nil {
		t.Fatalf("valid pdf rejected: %+v", err)
	}
	for _, name := range []string{"x.xht", "x.mhtml", "x.xml", "x.svg"} {
		if _, _, err := validatePolicyMeta(noAllow, name, 10); err == nil || err.Code != ErrTypeNotAllowed.Code {
			t.Fatalf("dangerous ext %q should be rejected: %+v", name, err)
		}
	}
}

func TestScaledSize(t *testing.T) {
	w, h := scaledSize(1600, 900, 320)
	if w != 320 || h != 180 {
		t.Fatalf("scaledSize=%dx%d want 320x180", w, h)
	}
	w, h = scaledSize(100, 50, 320)
	if w != 100 || h != 50 {
		t.Fatalf("must not upscale: %dx%d", w, h)
	}
}
