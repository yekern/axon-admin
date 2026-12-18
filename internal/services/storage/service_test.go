package storage

import (
	"strings"
	"testing"

	"axon-admin/internal/models"
)

func TestNormalizeInputLocalAndCloud(t *testing.T) {
	s := &Service{}
	got, secret, aerr := s.normalizeInput(SaveInput{
		Name: " 本地渠道 ", Driver: " LOCAL ", BaseURL: "http://x", Endpoint: "e", AccessKey: "ak",
		SecretKey: "sk", Bucket: "b", PrivateBucket: true,
	}, nil, true)
	if aerr != nil {
		t.Fatalf("valid local rejected: %+v", aerr)
	}
	if got.Name != "本地渠道" || got.Driver != "local" || got.Status != "Y" || got.IsDefault != "N" {
		t.Fatalf("local defaults mismatch: %+v", got)
	}
	if got.BaseURL != "" || got.Endpoint != "" || got.AccessKey != "" || got.SecretKey != "" || got.Bucket != "" || got.PrivateBucket {
		t.Fatalf("local must clear cloud fields: %+v", got)
	}
	if secret != "" {
		t.Fatalf("local secret should be empty, got %q", secret)
	}

	_, _, aerr = s.normalizeInput(SaveInput{Name: "minio", Driver: "minio", BaseURL: "http://x", AccessKey: "ak", Bucket: "b"}, nil, true)
	if aerr == nil || aerr.Message != "请填写上传端点、AccessKey 与 Bucket" {
		t.Fatalf("minio missing endpoint err=%+v", aerr)
	}
	_, _, aerr = s.normalizeInput(SaveInput{Name: "qiniu", Driver: "qiniu", BaseURL: "https://cdn", AccessKey: "ak", Bucket: "b"}, nil, true)
	if aerr == nil || aerr.Message != "请输入 SecretKey" {
		t.Fatalf("qiniu missing secret err=%+v", aerr)
	}

	existing := &models.SysStorageChannel{Driver: models.StorageDriverMinio, SecretKey: "enc"}
	got, secret, aerr = s.normalizeInput(SaveInput{
		Name: "m", Driver: "minio", BaseURL: "http://x", Endpoint: "http://127.0.0.1:9000",
		AccessKey: "ak", SecretKey: "", Bucket: "b",
	}, existing, false)
	if aerr != nil {
		t.Fatalf("update blank secret rejected: %+v", aerr)
	}
	if got.SecretKey != "" || secret != "" {
		t.Fatalf("blank secret should keep existing ciphertext externally: got=%+v secret=%q", got, secret)
	}
	_, _, aerr = s.normalizeInput(SaveInput{
		Name: "m", Driver: "oss", BaseURL: "https://cdn", Endpoint: "oss-cn-hangzhou.aliyuncs.com",
		AccessKey: "ak", SecretKey: "", Bucket: "b",
	}, existing, false)
	if aerr == nil || aerr.Message != "请输入 SecretKey" {
		t.Fatalf("driver change without secret err=%+v", aerr)
	}
}

func TestNormalizeInputErrorsAndParseID(t *testing.T) {
	s := &Service{}
	cases := []struct {
		name string
		in   SaveInput
		want string
	}{
		{"missing name", SaveInput{Driver: "local"}, "请输入渠道名称"},
		{"bad driver", SaveInput{Name: "x", Driver: "ftp"}, "不支持的驱动类型"},
		{"missing base url", SaveInput{Name: "x", Driver: "oss"}, "请输入访问域名"},
		{"cos missing region", SaveInput{Name: "x", Driver: "cos", BaseURL: "https://cdn", AccessKey: "ak", SecretKey: "sk", Bucket: "b"}, "请填写地域、AccessKey 与 Bucket"},
	}
	for _, tc := range cases {
		_, _, err := s.normalizeInput(tc.in, nil, true)
		if err == nil || err.Message != tc.want {
			t.Fatalf("%s: err=%+v want %q", tc.name, err, tc.want)
		}
	}
	if _, err := parseID(" "); err == nil {
		t.Fatal("empty id should fail")
	}
	if _, err := parseID("abc"); err == nil {
		t.Fatal("non-numeric id should fail")
	}
	if id, err := parseID(" 123 "); err != nil || id != 123 {
		t.Fatalf("parseID(123) = %d, %+v", id, err)
	}
	if got := truncateErr(strings.Repeat("x", 250)); len([]rune(got)) != 203 {
		t.Fatalf("truncateErr len=%d", len([]rune(got)))
	}
}
