package attachment

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/support"

	"axon-admin/internal/models"
	"axon-admin/internal/services/sysconfig"
	"axon-admin/internal/shared"
)

const (
	defaultMaxUploadSize = int64(512) * 1024 * 1024
	defaultChunkSize     = int64(8) * 1024 * 1024
	minChunkSize         = int64(64) * 1024
	chunkSessionTTL      = 2 * time.Hour
	uploadIDRegexp       = `^[A-Za-z0-9_-]{8,64}$`
	moduleRegexp         = `^[a-z0-9_-]+(/[a-z0-9_-]+)*$`
	maxModuleLen         = 64
)

var (
	uploadIDRe = regexp.MustCompile(uploadIDRegexp)
	moduleRe   = regexp.MustCompile(moduleRegexp)
	errNoChunk = errors.New("attachment: chunk session not found")

	forbiddenExts = map[string]bool{
		".html": true, ".htm": true, ".shtml": true, ".shtm": true, ".xhtml": true, ".xht": true,
		".mhtml": true, ".htc": true, ".xml": true, ".xsl": true, ".xslt": true,
		".svg": true, ".svgz": true,
		".js": true, ".mjs": true, ".cjs": true,
		".php": true, ".php3": true, ".php4": true, ".php5": true, ".php7": true, ".php8": true, ".phtml": true, ".phar": true,
		".jsp": true, ".jspx": true, ".asp": true, ".aspx": true, ".cgi": true, ".pl": true,
		".py": true, ".rb": true, ".sh": true, ".bash": true, ".zsh": true, ".bat": true, ".cmd": true,
		".ps1": true, ".vbs": true, ".exe": true, ".dll": true, ".msi": true, ".com": true, ".scr": true,
		".jar": true, ".war": true, ".htaccess": true,
	}
)

type uploadPolicy struct {
	maxSize   int64
	chunkSize int64
	maxChunks int
	allowed   []string
	settings  sysconfig.StorageSettings
}

func (s *Service) currentPolicy(ctx context.Context) (uploadPolicy, *axonhttp.Error) {
	settings, err := s.cfg.Storage(ctx)
	if err != nil {
		return uploadPolicy{}, shared.Internal(err)
	}
	p := uploadPolicy{settings: settings}
	p.maxSize = settings.MaxUploadSize
	if p.maxSize <= 0 {
		p.maxSize = defaultMaxUploadSize
	}
	p.chunkSize = settings.ChunkSize
	if p.chunkSize <= 0 {
		p.chunkSize = defaultChunkSize
	}
	if s.app != nil && s.app.Config() != nil {
		if maxBody := s.app.Config().Server.MaxBodyBytes; maxBody > 0 {
			limit := maxBody - 256*1024
			if limit < minChunkSize {
				limit = minChunkSize
			}
			if p.chunkSize > limit {
				p.chunkSize = limit
			}
		}
	}
	if p.chunkSize < minChunkSize {
		p.chunkSize = minChunkSize
	}
	p.maxChunks = int((p.maxSize + p.chunkSize - 1) / p.chunkSize)
	if p.maxChunks < 1 {
		p.maxChunks = 1
	}
	if p.maxChunks > 10000 {
		p.maxChunks = 10000
	}
	p.allowed = normalizeAllowedTypes(settings.AllowedTypes)
	return p, nil
}

func normalizeAllowedTypes(in []string) []string {
	out := make([]string, 0, len(in))
	seen := make(map[string]bool, len(in))
	for _, raw := range in {
		v := strings.ToLower(strings.TrimSpace(raw))
		v = strings.TrimPrefix(v, "*")
		if v == "" {
			continue
		}
		if !strings.HasPrefix(v, ".") {
			v = "." + v
		}
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

func validateModule(module string) *axonhttp.Error {
	module = strings.TrimSpace(module)
	if module == "" {
		return nil
	}
	if len(module) > maxModuleLen || !moduleRe.MatchString(module) {
		return shared.BadRequest("模块名不合法")
	}
	return nil
}

func sanitizeFilename(name string) string {
	name = strings.ReplaceAll(name, "\\", "/")
	name = path.Base(name)
	name = strings.TrimSpace(name)
	var b strings.Builder
	for _, r := range name {
		if r < 32 || r == 127 {
			continue
		}
		b.WriteRune(r)
	}
	out := strings.TrimSpace(b.String())
	if out == "" || out == "." || out == "/" {
		out = "file"
	}
	return truncateName(out)
}

func truncateName(name string) string {
	if utf8.RuneCountInString(name) <= 255 {
		return name
	}
	ext := path.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	maxStem := 255 - utf8.RuneCountInString(ext)
	if maxStem < 1 {
		maxStem = 1
	}
	runes := []rune(stem)
	if len(runes) > maxStem {
		runes = runes[:maxStem]
	}
	return string(runes) + ext
}

func fileExtension(name string) string {
	ext := strings.ToLower(path.Ext(name))
	if ext == "." {
		return ""
	}
	return ext
}

func validatePolicyMeta(p uploadPolicy, filename string, size int64) (string, string, *axonhttp.Error) {
	if size < 0 {
		return "", "", shared.BadRequest("文件大小无效")
	}
	if size > p.maxSize {
		return "", "", ErrSizeTooLarge
	}
	clean := sanitizeFilename(filename)
	ext := fileExtension(clean)
	if forbiddenExts[ext] {
		return "", "", ErrTypeNotAllowed
	}
	if len(p.allowed) > 0 {
		lower := strings.ToLower(clean)
		ok := false
		for _, pattern := range p.allowed {
			if strings.HasSuffix(lower, pattern) {
				ok = true
				break
			}
		}
		if !ok {
			return "", "", ErrTypeNotAllowed
		}
	}
	return clean, ext, nil
}

func validateContent(ext string, head []byte) *axonhttp.Error {
	has := func(prefix ...byte) bool {
		return len(head) >= len(prefix) && bytes.Equal(head[:len(prefix)], prefix)
	}
	mediaRequired := func(ok bool) *axonhttp.Error {
		if !ok {
			return ErrContentMismatch
		}
		return nil
	}
	switch ext {
	case ".jpg", ".jpeg":
		return mediaRequired(len(head) >= 3 && head[0] == 0xFF && head[1] == 0xD8 && head[2] == 0xFF)
	case ".png":
		return mediaRequired(has(0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A))
	case ".gif":
		return mediaRequired(bytes.HasPrefix(head, []byte("GIF87a")) || bytes.HasPrefix(head, []byte("GIF89a")))
	case ".webp":
		return mediaRequired(len(head) >= 12 && string(head[0:4]) == "RIFF" && string(head[8:12]) == "WEBP")
	case ".bmp":
		return mediaRequired(has('B', 'M'))
	case ".ico":
		return mediaRequired(has(0x00, 0x00, 0x01, 0x00))
	case ".pdf":
		return mediaRequired(bytes.HasPrefix(head, []byte("%PDF-")))
	case ".zip", ".docx", ".xlsx", ".pptx":
		return mediaRequired(has('P', 'K', 0x03, 0x04) || has('P', 'K', 0x05, 0x06) || has('P', 'K', 0x07, 0x08))
	case ".mp4", ".mov", ".m4v":
		return mediaRequired(len(head) >= 8 && string(head[4:8]) == "ftyp")
	case ".webm", ".mkv":
		return mediaRequired(has(0x1A, 0x45, 0xDF, 0xA3))
	case ".avi":
		return mediaRequired(len(head) >= 12 && string(head[0:4]) == "RIFF" && string(head[8:12]) == "AVI ")
	case ".flv":
		return mediaRequired(bytes.HasPrefix(head, []byte("FLV")))
	case ".gz", ".tgz":
		return mediaRequired(has(0x1F, 0x8B))
	case ".7z":
		return mediaRequired(has(0x37, 0x7A, 0xBC, 0xAF, 0x27, 0x1C))
	case ".rar":
		return mediaRequired(bytes.HasPrefix(head, []byte("Rar!")))
	}
	return nil
}

func readHead(p string) ([]byte, error) {
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	buf := make([]byte, 512)
	n, err := io.ReadFull(f, buf)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return nil, err
	}
	return buf[:n], nil
}

func cacheToInt(v any) int {
	switch n := v.(type) {
	case int:
		return n
	case int64:
		return int(n)
	case int32:
		return int(n)
	case uint64:
		return int(n)
	case float64:
		return int(n)
	case string:
		i, _ := strconv.Atoi(n)
		return i
	default:
		return 0
	}
}

func (s *Service) checkRateLimit(ctx context.Context, identity *support.Identity, p uploadPolicy) *axonhttp.Error {
	limit := p.settings.RatePerMinute
	if limit <= 0 || identity == nil || identity.UserID == "" {
		return nil
	}
	c := s.app.Cache()
	if c == nil {
		return nil
	}
	key := fmt.Sprintf("attachment:rate:%s:%d", identity.UserID, time.Now().Unix()/60)
	val, _ := c.Get(ctx, key)
	n := cacheToInt(val)
	if n >= int(limit) {
		return ErrRateLimited
	}
	_ = c.Set(ctx, key, n+1, 2*time.Minute)
	return nil
}

func (s *Service) checkDailyQuota(ctx context.Context, identity *support.Identity, size int64, p uploadPolicy) *axonhttp.Error {
	quota := p.settings.DailyQuota
	if quota <= 0 {
		return nil
	}
	uid := currentUID(identity)
	if uid == 0 {
		return nil
	}
	now := time.Now().UTC()
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	var used int64
	if err := s.repo.DB().WithContext(ctx).Unscoped().Model(&models.SysAttachment{}).
		Where("uploader_id = ? AND created_at >= ?", uid, start).
		Select("COALESCE(SUM(size), 0)").Scan(&used).Error; err != nil {
		return shared.Internal(err)
	}
	if used+size > quota {
		return ErrQuotaExceeded
	}
	return nil
}
