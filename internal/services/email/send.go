// Package email 实现邮件渠道、模版、渲染预览、测试发送与发送日志。
package email

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"gorm.io/gorm"

	axconfig "github.com/yekern/axon/config"
	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/mail"
	"github.com/yekern/axon/support"

	"axon-admin/internal/models"
	"axon-admin/internal/shared"
)

// Preview 渲染模版预览。
func (s *Service) Preview(ctx context.Context, identity *support.Identity, rawTemplateID string, params map[string]string) (*PreviewResult, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	tplID, aerr := parseID(rawTemplateID)
	if aerr != nil {
		return nil, shared.BadRequest("缺少模版 ID")
	}
	var tpl models.EmailTemplate
	if err := s.templates.FirstByID(ctx, tplID, &tpl); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, axonhttp.ErrNotFound
		}
		return nil, shared.Internal(err)
	}
	subject, html := render(tpl.Subject, tpl.Content, params)
	return &PreviewResult{Subject: subject, HTML: html}, nil
}

// TestSend 渲染并通过指定/默认渠道发送测试邮件并写日志。
func (s *Service) TestSend(ctx context.Context, identity *support.Identity, tplIDRaw, channelIDRaw, toEmail string, params map[string]string) (*TestSendResult, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	tplID, aerr := parseID(tplIDRaw)
	if aerr != nil {
		return nil, aerr
	}
	toEmail = strings.TrimSpace(toEmail)
	if !emailRe.MatchString(toEmail) {
		return nil, shared.BadRequest("请输入正确的收件人邮箱")
	}
	var tpl models.EmailTemplate
	if err := s.templates.FirstByID(ctx, tplID, &tpl); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, axonhttp.ErrNotFound
		}
		return nil, shared.Internal(err)
	}
	var ch models.EmailChannel
	if strings.TrimSpace(channelIDRaw) != "" {
		cid, aerr := parseID(channelIDRaw)
		if aerr != nil {
			return nil, aerr
		}
		if err := s.channels.FirstByID(ctx, cid, &ch); err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, shared.BadRequest("邮件渠道不存在")
			}
			return nil, shared.Internal(err)
		}
		if ch.Status != models.AdminStatusEnabled {
			return nil, shared.BadRequest("邮件渠道已停用")
		}
	} else {
		if err := s.channels.DB().WithContext(ctx).Where("status = ? AND is_default = ?", models.AdminStatusEnabled, models.AdminStatusEnabled).Order("id ASC").First(&ch).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, shared.BadRequest("请先配置默认邮件渠道")
			}
			return nil, shared.Internal(err)
		}
	}
	subject, html := render(tpl.Subject, tpl.Content, params)
	paramsJSON, _ := json.Marshal(params)
	logRow := models.EmailLog{
		ChannelId: ch.ID, ChannelName: ch.Name, Provider: ch.Provider,
		Scene: tpl.Scene, ToEmail: toEmail, FromEmail: ch.FromEmail, Subject: subject,
		TemplateId: tpl.ID, ParamsJson: string(paramsJSON), Success: models.AdminStatusDisabled,
	}
	sendErr := s.deliver(ctx, &ch, toEmail, subject, html)
	if sendErr != nil {
		logRow.ErrorMsg = truncate(sendErr.Error(), 1000)
	} else {
		logRow.Success = models.AdminStatusEnabled
		logRow.MessageId = "msg-" + randomHex(8)
	}
	if err := s.logs.Create(ctx, &logRow); err != nil {
		return nil, shared.Internal(err)
	}
	if sendErr != nil {
		return nil, shared.BadRequest("邮件发送失败: " + sendErr.Error())
	}
	return &TestSendResult{MessageId: logRow.MessageId}, nil
}

func (s *Service) deliver(ctx context.Context, ch *models.EmailChannel, to, subject, html string) error {
	if ch.Provider == "mock" {
		return nil
	}
	plain := ""
	if ch.Password != "" {
		dec, err := s.app.Cipher().Decrypt(ch.Password)
		if err != nil {
			return errors.New("渠道密码解密失败")
		}
		plain = dec
	}
	from := ch.FromEmail
	if strings.TrimSpace(ch.FromName) != "" {
		from = fmt.Sprintf("%s <%s>", ch.FromName, ch.FromEmail)
	}
	cfg := &axconfig.MailConfig{
		Driver: "smtp",
		From:   from,
		SMTP: axconfig.SMTPMailConfig{
			Host: ch.Host, Port: ch.Port, Username: ch.Username, Password: plain,
			SSL: ch.Encryption == "ssl",
		},
	}
	m, err := mail.New(cfg)
	if err != nil {
		return err
	}
	return m.Send(ctx, mail.Message{From: from, To: []string{to}, Subject: subject, HTML: html})
}
