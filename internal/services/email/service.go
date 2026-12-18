// Package email 实现邮件渠道、模版、渲染预览、测试发送与发送日志。
package email

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/yekern/axon"
	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/support"

	"axon-admin/internal/repositories"
	"axon-admin/internal/services/rbac"
	"axon-admin/internal/shared"
)

// Service 负责邮件域业务逻辑。
type Service struct {
	app       *axon.Application
	channels  *repositories.EmailChannelRepository
	templates *repositories.EmailTemplateRepository
	logs      *repositories.EmailLogRepository
}

// NewService 构造 Service。
func NewService(app *axon.Application) *Service {
	return &Service{
		app:       app,
		channels:  repositories.NewEmailChannelRepository(app),
		templates: repositories.NewEmailTemplateRepository(app),
		logs:      repositories.NewEmailLogRepository(app),
	}
}

func (s *Service) access(ctx context.Context, identity *support.Identity) (*rbac.Access, *axonhttp.Error) {
	return rbac.AccessFor(ctx, s.channels.DB(), s.app.Cache(), identity)
}

func parseID(raw string) (uint64, *axonhttp.Error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, shared.BadRequest("缺少 ID")
	}
	id, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || id == 0 {
		return 0, shared.BadRequest("无效的 ID")
	}
	return id, nil
}

func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 16)
	}
	return hex.EncodeToString(b)
}

func truncate(s string, max int) string {
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	return string([]rune(s)[:max])
}
