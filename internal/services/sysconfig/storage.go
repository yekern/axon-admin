package sysconfig

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"unicode/utf8"

	axonhttp "github.com/yekern/axon/http"

	"axon-admin/internal/shared"
)

// StorageSettings 是全局上传/图片处理策略(字节单位)。
type StorageSettings struct {
	AllowedTypes      []string `json:"allowed_types"`
	MaxUploadSize     int64    `json:"max_upload_size"`
	ChunkSize         int64    `json:"chunk_size"`
	RatePerMinute     int64    `json:"rate_per_minute"`
	DailyQuota        int64    `json:"daily_quota"`
	ImageEnabled      bool     `json:"image_enabled"`
	ImageThumbMaxSide int      `json:"image_thumb_max_side"`
	ImageQualityLevel string   `json:"image_quality_level"`
	ImageProcessor    string   `json:"image_processor"`
	ImageServiceURL   string   `json:"image_service_url"`
	ImageServiceKey   string   `json:"image_service_key"`
	ImageServiceSalt  string   `json:"image_service_salt"`
}

var storageKeys = []struct {
	key  string
	name string
	typ  string
}{
	{"storage.allowed_types", "允许上传类型", "json"},
	{"storage.max_upload_size", "单文件上限(字节)", "int"},
	{"storage.chunk_size", "分片阈值(字节)", "int"},
	{"storage.rate_per_minute", "每分钟上传请求数", "int"},
	{"storage.daily_quota", "每日上传配额(字节)", "int"},
	{"storage.image_enabled", "启用缩略图", "bool"},
	{"storage.image_thumb_max_side", "缩略图长边(像素)", "int"},
	{"storage.image_quality_level", "图片质量", "string"},
	{"storage.image_processor", "缩略图处理方式", "string"},
	{"storage.image_service_url", "图片服务地址", "string"},
	{"storage.image_service_key", "图片服务 Key", "string"},
	{"storage.image_service_salt", "图片服务 Salt", "string"},
}

// DefaultStorageSettings 返回存储策略默认值。
func DefaultStorageSettings() StorageSettings {
	return StorageSettings{
		AllowedTypes:      []string{},
		MaxUploadSize:     0,
		ChunkSize:         0,
		RatePerMinute:     120,
		DailyQuota:        0,
		ImageEnabled:      true,
		ImageThumbMaxSide: 320,
		ImageQualityLevel: "medium",
		ImageProcessor:    "auto",
		ImageServiceURL:   "",
		ImageServiceKey:   "",
		ImageServiceSalt:  "",
	}
}

// Storage 读取全局存储策略(上传服务与管理端共用)。
func (s *Service) Storage(ctx context.Context) (StorageSettings, error) {
	keys := make([]string, 0, len(storageKeys))
	for _, k := range storageKeys {
		keys = append(keys, k.key)
	}
	values, err := s.GetValues(ctx, keys)
	if err != nil {
		return StorageSettings{}, err
	}
	out := DefaultStorageSettings()
	if raw := strings.TrimSpace(values["storage.allowed_types"]); raw != "" {
		var types []string
		if jerr := json.Unmarshal([]byte(raw), &types); jerr == nil {
			out.AllowedTypes = types
		}
	}
	if out.AllowedTypes == nil {
		out.AllowedTypes = []string{}
	}
	if n, ok := parseInt64OK(values["storage.max_upload_size"]); ok {
		out.MaxUploadSize = n
	}
	if n, ok := parseInt64OK(values["storage.chunk_size"]); ok {
		out.ChunkSize = n
	}
	if n, ok := parseInt64OK(values["storage.rate_per_minute"]); ok {
		out.RatePerMinute = n
	}
	if n, ok := parseInt64OK(values["storage.daily_quota"]); ok {
		out.DailyQuota = n
	}
	if v, ok := values["storage.image_enabled"]; ok {
		out.ImageEnabled = parseYN(v, out.ImageEnabled)
	}
	if n, ok := parseInt64OK(values["storage.image_thumb_max_side"]); ok {
		out.ImageThumbMaxSide = int(n)
	}
	if v := strings.TrimSpace(values["storage.image_quality_level"]); v != "" {
		out.ImageQualityLevel = v
	}
	if v := strings.TrimSpace(values["storage.image_processor"]); v != "" {
		out.ImageProcessor = v
	}
	out.ImageServiceURL = values["storage.image_service_url"]
	out.ImageServiceKey = s.decryptStorageSecret(values["storage.image_service_key"])
	out.ImageServiceSalt = s.decryptStorageSecret(values["storage.image_service_salt"])
	return out, nil
}

func (s *Service) decryptStorageSecret(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if s == nil || s.app == nil || s.app.Cipher() == nil {
		return raw
	}
	if !strings.HasPrefix(raw, "v3:") {
		return raw
	}
	plain, err := s.app.Cipher().Decrypt(raw)
	if err != nil {
		return ""
	}
	return plain
}

func (s *Service) encryptStorageSecret(plain string) (string, error) {
	plain = strings.TrimSpace(plain)
	if plain == "" {
		return "", nil
	}
	if s == nil || s.app == nil || s.app.Cipher() == nil {
		return plain, nil
	}
	return s.app.Cipher().Encrypt(plain)
}

// SaveStorage 校验并保存全局存储策略。
func (s *Service) SaveStorage(ctx context.Context, in StorageSettings) *axonhttp.Error {
	types := make([]string, 0, len(in.AllowedTypes))
	seen := make(map[string]bool, len(in.AllowedTypes))
	for _, raw := range in.AllowedTypes {
		v := strings.ToLower(strings.TrimSpace(raw))
		if v == "" {
			continue
		}
		if utf8.RuneCountInString(v) > 16 {
			return shared.BadRequest("允许上传类型格式无效")
		}
		if !seen[v] {
			seen[v] = true
			types = append(types, v)
		}
	}
	in.AllowedTypes = types
	in.ImageServiceURL = strings.TrimSpace(in.ImageServiceURL)
	in.ImageServiceKey = strings.TrimSpace(in.ImageServiceKey)
	in.ImageServiceSalt = strings.TrimSpace(in.ImageServiceSalt)
	existing, existingErr := s.Storage(ctx)
	if existingErr != nil {
		return shared.Internal(existingErr)
	}
	const maskedSecret = "********"
	if in.ImageServiceKey == "" || in.ImageServiceKey == maskedSecret {
		in.ImageServiceKey = existing.ImageServiceKey
	}
	if in.ImageServiceSalt == "" || in.ImageServiceSalt == maskedSecret {
		in.ImageServiceSalt = existing.ImageServiceSalt
	}
	const (
		maxUploadCap = int64(2048) * 1024 * 1024
		minChunk     = int64(64 * 1024)
	)
	switch {
	case in.MaxUploadSize < 0 || in.MaxUploadSize > maxUploadCap:
		return shared.BadRequest("单文件上限范围为 0-2048MB")
	case in.ChunkSize < 0 || (in.ChunkSize > 0 && in.ChunkSize < minChunk):
		return shared.BadRequest("分片阈值不能小于 0.0625MB")
	case in.ChunkSize > maxUploadCap:
		return shared.BadRequest("分片阈值不能超过 2048MB")
	case in.MaxUploadSize > 0 && in.ChunkSize > 0 && in.MaxUploadSize > in.ChunkSize*10000:
		return shared.BadRequest("单文件上限不能超过分片阈值 × 10000")
	case in.RatePerMinute < 0:
		return shared.BadRequest("每分钟上传请求数不能为负数")
	case in.DailyQuota < 0:
		return shared.BadRequest("每日上传配额不能为负数")
	case in.ImageThumbMaxSide < 0 || in.ImageThumbMaxSide > 4096:
		return shared.BadRequest("缩略图长边范围为 0-4096")
	case utf8.RuneCountInString(in.ImageServiceURL) > 512:
		return shared.BadRequest("图片服务地址过长")
	case utf8.RuneCountInString(in.ImageServiceKey) > 256 || utf8.RuneCountInString(in.ImageServiceSalt) > 256:
		return shared.BadRequest("图片服务 Key/Salt 过长")
	}
	quality := strings.TrimSpace(in.ImageQualityLevel)
	if quality == "" {
		quality = "medium"
	}
	if quality != "high" && quality != "medium" && quality != "low" {
		return shared.BadRequest("图片质量取值无效")
	}
	processor := strings.TrimSpace(in.ImageProcessor)
	if processor == "" {
		processor = "auto"
	}
	if processor != "auto" && processor != "native" && processor != "imgproxy" && processor != "local" {
		return shared.BadRequest("缩略图处理方式取值无效")
	}
	allowedJSON, err := json.Marshal(types)
	if err != nil {
		return shared.Internal(err)
	}
	keyEnc, err := s.encryptStorageSecret(in.ImageServiceKey)
	if err != nil {
		return shared.Internal(err)
	}
	saltEnc, err := s.encryptStorageSecret(in.ImageServiceSalt)
	if err != nil {
		return shared.Internal(err)
	}
	meta := make(map[string]Meta, len(storageKeys))
	for _, k := range storageKeys {
		meta[k.key] = Meta{ValueType: k.typ, Name: k.name}
	}
	entries := []Entry{
		{Key: "storage.allowed_types", Value: string(allowedJSON), Meta: meta["storage.allowed_types"]},
		{Key: "storage.max_upload_size", Value: strconv.FormatInt(in.MaxUploadSize, 10), Meta: meta["storage.max_upload_size"]},
		{Key: "storage.chunk_size", Value: strconv.FormatInt(in.ChunkSize, 10), Meta: meta["storage.chunk_size"]},
		{Key: "storage.rate_per_minute", Value: strconv.FormatInt(in.RatePerMinute, 10), Meta: meta["storage.rate_per_minute"]},
		{Key: "storage.daily_quota", Value: strconv.FormatInt(in.DailyQuota, 10), Meta: meta["storage.daily_quota"]},
		{Key: "storage.image_enabled", Value: boolYN(in.ImageEnabled), Meta: meta["storage.image_enabled"]},
		{Key: "storage.image_thumb_max_side", Value: strconv.Itoa(in.ImageThumbMaxSide), Meta: meta["storage.image_thumb_max_side"]},
		{Key: "storage.image_quality_level", Value: quality, Meta: meta["storage.image_quality_level"]},
		{Key: "storage.image_processor", Value: processor, Meta: meta["storage.image_processor"]},
		{Key: "storage.image_service_url", Value: in.ImageServiceURL, Meta: meta["storage.image_service_url"]},
		{Key: "storage.image_service_key", Value: keyEnc, Meta: meta["storage.image_service_key"]},
		{Key: "storage.image_service_salt", Value: saltEnc, Meta: meta["storage.image_service_salt"]},
	}
	if err := s.UpsertValues(ctx, entries); err != nil {
		return shared.Internal(err)
	}
	return nil
}

func parseInt64OK(raw string) (int64, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, false
	}
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, false
	}
	return n, true
}
