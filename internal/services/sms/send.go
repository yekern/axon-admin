// Package sms 实现短信渠道、模版、测试发送与发送日志。
package sms

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"gorm.io/gorm"

	axconfig "github.com/yekern/axon/config"
	axonhttp "github.com/yekern/axon/http"
	axonsms "github.com/yekern/axon/sms"
	"github.com/yekern/axon/support"

	"axon-admin/internal/models"
	"axon-admin/internal/shared"
)

// TestSend 测试发送短信并写日志。
func (s *Service) TestSend(ctx context.Context, identity *support.Identity, channelIDRaw, scene, phone string, params map[string]string) (*TestSendResult, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	chID, aerr := parseID(channelIDRaw)
	if aerr != nil {
		return nil, shared.BadRequest("请选择短信渠道")
	}
	phone = strings.TrimSpace(phone)
	if !phoneRe.MatchString(phone) {
		return nil, shared.BadRequest("请输入正确的手机号")
	}
	scene = strings.TrimSpace(scene)
	if scene == "" {
		return nil, shared.BadRequest("缺少场景标识")
	}
	var ch models.SmsChannel
	if err := s.channels.FirstByID(ctx, chID, &ch); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, shared.BadRequest("短信渠道不存在")
		}
		return nil, shared.Internal(err)
	}
	if ch.Status != models.AdminStatusEnabled {
		return nil, shared.BadRequest("短信渠道已停用")
	}
	var tpl models.SmsTemplate
	if err := s.templates.DB().WithContext(ctx).Where("channel_id = ? AND scene = ?", chID, scene).First(&tpl).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, shared.BadRequest("短信模版不存在")
		}
		return nil, shared.Internal(err)
	}
	paramsJSON, _ := json.Marshal(params)
	logRow := models.SmsLog{
		ChannelId: ch.ID, ChannelName: ch.Name, Provider: ch.Provider, Scene: scene,
		Phone: phone, TemplateId: tpl.TemplateId, ParamsJson: string(paramsJSON), Success: models.AdminStatusDisabled,
	}
	bizID, sendErr := s.deliver(ctx, &ch, &tpl, phone, params)
	if sendErr != nil {
		logRow.ErrorMsg = truncate(sendErr.Error(), 1000)
	} else {
		logRow.Success = models.AdminStatusEnabled
		logRow.MessageId = bizID
	}
	if err := s.logs.Create(ctx, &logRow); err != nil {
		return nil, shared.Internal(err)
	}
	if sendErr != nil {
		return nil, shared.BadRequest("短信发送失败: " + sendErr.Error())
	}
	return &TestSendResult{BizId: bizID, MessageId: bizID}, nil
}

func (s *Service) deliver(ctx context.Context, ch *models.SmsChannel, tpl *models.SmsTemplate, phone string, params map[string]string) (string, error) {
	if ch.Provider == "mock" {
		return "mock-" + randomHex(8), nil
	}
	plain := ""
	if ch.SecretKey != "" {
		dec, err := s.app.Cipher().Decrypt(ch.SecretKey)
		if err != nil {
			return "", errors.New("渠道密钥解密失败")
		}
		plain = dec
	}
	cfg := &axconfig.SmsConfig{Driver: ch.Provider, DefaultSign: ch.SignName}
	switch ch.Provider {
	case "aliyun":
		cfg.Aliyun = axconfig.AliyunSmsConfig{AccessKeyID: ch.AccessKey, AccessSecret: plain, SignName: ch.SignName}
	case "tencent":
		cfg.Tencent = axconfig.TencentSmsConfig{SecretID: ch.AccessKey, SecretKey: plain, Region: "ap-guangzhou", SdkAppID: ch.AppId, SignName: ch.SignName}
	default:
		return "", errors.New("不支持的短信渠道")
	}
	sender, err := axonsms.New(cfg)
	if err != nil {
		return "", err
	}
	res, err := sender.Send(ctx, axonsms.SendRequest{Phones: []string{phone}, Sign: ch.SignName, TemplateID: tpl.TemplateId, ParamsMap: params})
	if err != nil {
		if res != nil && (res.BizID != "" || res.RequestID != "") {
			return "", err
		}
		return "", err
	}
	if res == nil {
		return "", errors.New("厂商未返回发送结果")
	}
	bizID := res.BizID
	if bizID == "" {
		bizID = res.RequestID
	}
	if res.Success == 0 && res.Fail > 0 {
		return "", errors.New("全部接收号码发送失败")
	}
	return bizID, nil
}
