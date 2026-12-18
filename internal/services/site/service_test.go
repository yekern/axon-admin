package site

import (
	"strings"
	"testing"
)

func TestNormalizeBrandInput(t *testing.T) {
	logo := "b811896c-2514-4ef5-8715-d6924fac6795"
	in, aerr := normalizeBrandInput(BrandInput{
		Name:          "  Axon  ",
		LoginSubtitle: "  控制台  ",
		Footer:        "  © Axon  ",
		Logo:          " " + logo + " ",
		PrimaryColor:  " #AbC ",
		Radius:        16,
		ThemePack:     " midnight ",
	})
	if aerr != nil {
		t.Fatalf("valid brand rejected: %+v", aerr)
	}
	if in.Name != "Axon" || in.LoginSubtitle != "控制台" || in.Footer != "© Axon" || in.Logo != logo || in.PrimaryColor != "#abc" || in.ThemePack != "midnight" || in.Radius != 16 {
		t.Fatalf("normalized brand=%+v", in)
	}
	empty, aerr := normalizeBrandInput(BrandInput{})
	if aerr != nil || empty.Radius != 0 || empty.PrimaryColor != "" || empty.ThemePack != "" {
		t.Fatalf("empty brand should be allowed: %+v err=%+v", empty, aerr)
	}

	base := BrandInput{Name: "Axon", Radius: 8}
	cases := []struct {
		name   string
		mutate func(*BrandInput)
		want   string
	}{
		{"name too long", func(b *BrandInput) { b.Name = strings.Repeat("a", 65) }, "站点名称不能超过 64 个字符"},
		{"subtitle too long", func(b *BrandInput) { b.LoginSubtitle = strings.Repeat("a", 257) }, "登录页副标题不能超过 256 个字符"},
		{"footer too long", func(b *BrandInput) { b.Footer = strings.Repeat("a", 257) }, "登录页页脚不能超过 256 个字符"},
		{"logo too long", func(b *BrandInput) { b.Logo = strings.Repeat("a", 65) }, "站点 Logo ID 过长"},
		{"bad hex short", func(b *BrandInput) { b.PrimaryColor = "#12" }, "品牌主色格式无效，应为 #RGB 或 #RRGGBB"},
		{"bad hex word", func(b *BrandInput) { b.PrimaryColor = "red" }, "品牌主色格式无效，应为 #RGB 或 #RRGGBB"},
		{"radius negative", func(b *BrandInput) { b.Radius = -1 }, "品牌默认圆角范围为 0-16"},
		{"radius too large", func(b *BrandInput) { b.Radius = 17 }, "品牌默认圆角范围为 0-16"},
		{"bad theme", func(b *BrandInput) { b.ThemePack = "light" }, "品牌默认主题包无效"},
		{"bad logo ref", func(b *BrandInput) { b.Logo = "not-a-uuid" }, "站点 Logo 必须为素材库附件 ID"},
	}
	for _, tc := range cases {
		in := base
		tc.mutate(&in)
		if _, aerr := normalizeBrandInput(in); aerr == nil || aerr.Message != tc.want {
			t.Fatalf("%s: err=%+v want %q", tc.name, aerr, tc.want)
		}
	}
}

func TestParseYNHelpers(t *testing.T) {
	if !parseYN(" y ", false) || !parseYN("1", false) || !parseYN("TRUE", false) {
		t.Fatal("truthy values should parse as true")
	}
	if parseYN("N", true) || parseYN("0", true) || parseYN("false", true) {
		t.Fatal("falsy values should parse as false")
	}
	if !parseYN("unknown", true) || parseYN("", false) {
		t.Fatal("unknown values should use default")
	}
	if boolYN(true) != "Y" || boolYN(false) != "N" {
		t.Fatal("boolYN mismatch")
	}
}
