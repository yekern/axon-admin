// Package notify 实现站内广播通知、已读状态与外发告警(Webhook/邮件)。
package notify

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/logger"
	"github.com/yekern/axon/mail"
	"github.com/yekern/axon/support"

	"axon-admin/internal/models"
	"axon-admin/internal/services/sysconfig"
	"axon-admin/internal/shared"
)

const (
	keyAlertEnabled     = "notify.alert.enabled"
	keyAlertMinLevel    = "notify.alert.min_level"
	keyAlertEmailOn     = "notify.alert.email_enabled"
	keyAlertRecipients  = "notify.alert.email_recipients"
	keyAlertWebhookOn   = "notify.alert.webhook_enabled"
	keyAlertWebhookURL  = "notify.alert.webhook_url"
	keyAlertWebhookSec  = "notify.alert.webhook_secret"
	alertCacheTTL       = 10 * time.Minute
	idempotencyCacheTTL = 10 * time.Minute
)

var alertMeta = map[string]sysconfig.Meta{
	keyAlertEnabled:    {ValueType: "bool", Name: "启用外发告警"},
	keyAlertMinLevel:   {ValueType: "string", Name: "最低告警级别"},
	keyAlertEmailOn:    {ValueType: "bool", Name: "邮件告警"},
	keyAlertRecipients: {ValueType: "json", Name: "告警收件人"},
	keyAlertWebhookOn:  {ValueType: "bool", Name: "Webhook 告警"},
	keyAlertWebhookURL: {ValueType: "string", Name: "Webhook 地址"},
	keyAlertWebhookSec: {ValueType: "string", Name: "Webhook 签名密钥"},
}

// AlertGet 返回外发告警设置。
func (s *Service) AlertGet(ctx context.Context, identity *support.Identity) (*AlertSettings, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	return s.loadAlert(ctx)
}

// AlertSave 校验并保存外发告警设置。
func (s *Service) AlertSave(ctx context.Context, identity *support.Identity, in AlertSaveInput) *axonhttp.Error {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return aerr
	}
	minLevel := strings.ToLower(strings.TrimSpace(in.MinLevel))
	if !validLevel(minLevel) {
		return shared.BadRequest("最低告警级别无效")
	}
	recipients := make([]string, 0, len(in.EmailRecipients))
	seen := map[string]bool{}
	for _, raw := range in.EmailRecipients {
		addr := strings.TrimSpace(raw)
		if addr == "" || seen[addr] {
			continue
		}
		if !validEmail(addr) {
			return shared.BadRequest("告警收件人邮箱格式无效")
		}
		seen[addr] = true
		recipients = append(recipients, addr)
	}
	if len(recipients) > 50 {
		return shared.BadRequest("告警收件人过多")
	}
	if in.EmailEnabled && len(recipients) == 0 {
		return shared.BadRequest("启用邮件告警时至少填写一个收件人")
	}
	webhookURL := strings.TrimSpace(in.WebhookURL)
	if in.WebhookEnabled {
		if !strings.HasPrefix(webhookURL, "http://") && !strings.HasPrefix(webhookURL, "https://") {
			return shared.BadRequest("启用 Webhook 时请填写完整地址")
		}
	}
	if utf8.RuneCountInString(webhookURL) > 512 {
		return shared.BadRequest("Webhook 地址过长")
	}
	secret := strings.TrimSpace(in.WebhookSecret)
	if utf8.RuneCountInString(secret) > 256 {
		return shared.BadRequest("签名密钥过长")
	}
	vals, err := s.cfg.GetValues(ctx, []string{keyAlertWebhookSec})
	if err != nil {
		return shared.Internal(err)
	}
	secretEnc := vals[keyAlertWebhookSec]
	if in.ClearWebhookSecret {
		secretEnc = ""
	} else if secret != "" {
		enc, cerr := s.encrypt(secret)
		if cerr != nil {
			return shared.Internal(cerr)
		}
		secretEnc = enc
	}
	recipientsJSON, err := json.Marshal(recipients)
	if err != nil {
		return shared.Internal(err)
	}
	entries := []sysconfig.Entry{
		{Key: keyAlertEnabled, Value: boolYN(in.Enabled), Meta: alertMeta[keyAlertEnabled]},
		{Key: keyAlertMinLevel, Value: minLevel, Meta: alertMeta[keyAlertMinLevel]},
		{Key: keyAlertEmailOn, Value: boolYN(in.EmailEnabled), Meta: alertMeta[keyAlertEmailOn]},
		{Key: keyAlertRecipients, Value: string(recipientsJSON), Meta: alertMeta[keyAlertRecipients]},
		{Key: keyAlertWebhookOn, Value: boolYN(in.WebhookEnabled), Meta: alertMeta[keyAlertWebhookOn]},
		{Key: keyAlertWebhookURL, Value: webhookURL, Meta: alertMeta[keyAlertWebhookURL]},
		{Key: keyAlertWebhookSec, Value: secretEnc, Meta: alertMeta[keyAlertWebhookSec]},
	}
	if err := s.cfg.UpsertValues(ctx, entries); err != nil {
		return shared.Internal(err)
	}
	return nil
}

func (s *Service) loadAlert(ctx context.Context) (*AlertSettings, *axonhttp.Error) {
	settings, _, aerr := s.loadAlertInternal(ctx)
	return settings, aerr
}

func (s *Service) loadAlertInternal(ctx context.Context) (*AlertSettings, string, *axonhttp.Error) {
	keys := []string{keyAlertEnabled, keyAlertMinLevel, keyAlertEmailOn, keyAlertRecipients, keyAlertWebhookOn, keyAlertWebhookURL, keyAlertWebhookSec}
	vals, err := s.cfg.GetValues(ctx, keys)
	if err != nil {
		return nil, "", shared.Internal(err)
	}
	out := &AlertSettings{Enabled: parseYN(vals[keyAlertEnabled], false), MinLevel: strings.ToLower(strings.TrimSpace(vals[keyAlertMinLevel])), EmailEnabled: parseYN(vals[keyAlertEmailOn], false), EmailRecipients: []string{}, WebhookEnabled: parseYN(vals[keyAlertWebhookOn], false), WebhookURL: strings.TrimSpace(vals[keyAlertWebhookURL]), WebhookSecretSet: vals[keyAlertWebhookSec] != ""}
	if !validLevel(out.MinLevel) {
		out.MinLevel = "warning"
	}
	if raw := vals[keyAlertRecipients]; raw != "" {
		_ = json.Unmarshal([]byte(raw), &out.EmailRecipients)
	}
	if out.EmailRecipients == nil {
		out.EmailRecipients = []string{}
	}
	return out, vals[keyAlertWebhookSec], nil
}

func (s *Service) encrypt(plain string) (string, error) {
	if s.app == nil || s.app.Cipher() == nil {
		return "", errors.New("notify: cipher unavailable")
	}
	return s.app.Cipher().Encrypt(plain)
}

func (s *Service) decrypt(cipherText string) (string, error) {
	if cipherText == "" {
		return "", nil
	}
	if s.app == nil || s.app.Cipher() == nil {
		return "", errors.New("notify: cipher unavailable")
	}
	return s.app.Cipher().Decrypt(cipherText)
}

func (s *Service) maybeDispatchAlert(ctx context.Context, row *models.SysNotify) {
	settings, secretEnc, aerr := s.loadAlertInternal(ctx)
	if aerr != nil || settings == nil || !settings.Enabled {
		return
	}
	if levelRank(row.Level) < levelRank(settings.MinLevel) {
		return
	}
	settingsCopy := *settings
	go func() {
		dctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		if settingsCopy.WebhookEnabled && settingsCopy.WebhookURL != "" {
			if err := s.sendWebhook(dctx, settingsCopy.WebhookURL, secretEnc, row); err != nil {
				logger.WithContext(dctx).Warn("notify: webhook alert failed: " + err.Error())
			}
		}
		if settingsCopy.EmailEnabled && len(settingsCopy.EmailRecipients) > 0 {
			if err := s.sendEmail(dctx, settingsCopy.EmailRecipients, row); err != nil {
				logger.WithContext(dctx).Warn("notify: email alert failed: " + err.Error())
			}
		}
	}()
}

func (s *Service) sendWebhook(ctx context.Context, target, secretEnc string, row *models.SysNotify) error {
	payload := map[string]any{
		"id": row.ID, "title": row.Title, "content": row.Content, "level": row.Level,
		"module": row.Module, "link": row.Link, "created_at": row.CreatedAt.Unix(),
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Axon-Notify/1.0")
	req.Header.Set("X-Axon-Event", "notify.alert")
	if secretEnc != "" {
		secret, derr := s.decrypt(secretEnc)
		if derr != nil {
			return derr
		}
		if secret != "" {
			mac := hmac.New(sha256.New, []byte(secret))
			_, _ = mac.Write(body)
			req.Header.Set("X-Axon-Signature", "sha256="+hex.EncodeToString(mac.Sum(nil)))
		}
	}
	if s == nil || s.app == nil || s.app.HTTPClient() == nil {
		return errors.New("outbound http client unavailable")
	}
	client := s.app.HTTPClient().HTTPClient()
	if client == nil {
		return errors.New("outbound http client unavailable")
	}
	reqCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	resp, err := client.Do(req.WithContext(reqCtx))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("unexpected status %d", resp.StatusCode)
	}
	return nil
}

func (s *Service) sendEmail(ctx context.Context, recipients []string, row *models.SysNotify) error {
	if s.app == nil || s.app.Mailer() == nil {
		return errors.New("mailer unavailable")
	}
	text := row.Content
	if row.Link != "" {
		text += "\n\n跳转: " + row.Link
	}
	msg := mail.Message{
		From:    s.app.Config().Mail.From,
		To:      recipients,
		Subject: fmt.Sprintf("[%s] %s", strings.ToUpper(row.Level), row.Title),
		Text:    text,
	}
	return s.app.Mailer().Send(ctx, msg)
}

func levelRank(level string) int {
	switch level {
	case "success":
		return 1
	case "warning":
		return 2
	case "error":
		return 3
	default:
		return 0
	}
}

func validEmail(addr string) bool {
	at := strings.IndexByte(addr, '@')
	dot := strings.LastIndexByte(addr, '.')
	return at > 0 && dot > at+1 && dot < len(addr)-1 && !strings.ContainsAny(addr, " \t\r\n")
}

func parseYN(v string, def bool) bool {
	switch strings.ToUpper(strings.TrimSpace(v)) {
	case "Y", "1", "TRUE":
		return true
	case "N", "0", "FALSE":
		return false
	default:
		return def
	}
}

func boolYN(v bool) string {
	if v {
		return "Y"
	}
	return "N"
}
