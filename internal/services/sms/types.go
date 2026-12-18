// Package sms 实现短信渠道、模版、测试发送与发送日志。
package sms

import (
	"regexp"

	"github.com/yekern/axon/database"
)

const maskedSecret = "********"

var (
	phoneRe = regexp.MustCompile(`^1[3-9]\d{9}$`)
	sceneRe = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
	paramRe = regexp.MustCompile(`^[A-Za-z0-9_]{1,64}$`)
)

// ChannelItem 是短信渠道列表项。
type ChannelItem struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Provider     string `json:"provider"`
	ProviderName string `json:"provider_name"`
	AppId        string `json:"app_id"`
	AccessKey    string `json:"access_key"`
	SecretKey    string `json:"secret_key"`
	SignName     string `json:"sign_name"`
	IsDefault    string `json:"is_default"`
	Status       string `json:"status"`
	Remark       string `json:"remark"`
	CreatedAt    int64  `json:"created_at"`
	UpdatedAt    int64  `json:"updated_at"`
}

// ChannelInput 是渠道保存入参。
type ChannelInput struct {
	ID        uint64
	Name      string
	Provider  string
	AppId     string
	AccessKey string
	SecretKey string
	SignName  string
	IsDefault string
	Status    string
	Remark    string
}

// TemplateItem 是短信模版列表项。
type TemplateItem struct {
	ID          string `json:"id"`
	ChannelId   string `json:"channel_id"`
	ChannelName string `json:"channel_name"`
	Scene       string `json:"scene"`
	SceneName   string `json:"scene_name"`
	TemplateId  string `json:"template_id"`
	Content     string `json:"content"`
	ParamsJson  string `json:"params_json"`
	Status      string `json:"status"`
	Remark      string `json:"remark"`
	CreatedAt   int64  `json:"created_at"`
	UpdatedAt   int64  `json:"updated_at"`
}

// TemplateInput 是模版保存入参。
type TemplateInput struct {
	ID         uint64
	ChannelId  uint64
	Scene      string
	SceneName  string
	TemplateId string
	Content    string
	ParamsJson string
	Status     string
	Remark     string
}

// LogItem 是短信日志项。
type LogItem struct {
	ID           string `json:"id"`
	ChannelId    string `json:"channel_id"`
	ChannelName  string `json:"channel_name"`
	Provider     string `json:"provider"`
	ProviderName string `json:"provider_name"`
	Scene        string `json:"scene"`
	Phone        string `json:"phone"`
	TemplateId   string `json:"template_id"`
	ParamsJson   string `json:"params_json"`
	Success      string `json:"success"`
	MessageId    string `json:"message_id"`
	BizId        string `json:"biz_id"`
	ErrorMsg     string `json:"error_msg"`
	CreatedAt    int64  `json:"created_at"`
}

// TestSendResult 是短信测试发送结果。
type TestSendResult struct {
	BizId     string `json:"biz_id"`
	MessageId string `json:"message_id"`
}

// LogQuery 是日志筛选。
type LogQuery struct {
	database.Query
	ChannelId uint64
	Scene     string
	Phone     string
}

func providerName(p string) string {
	switch p {
	case "aliyun":
		return "阿里云短信"
	case "tencent":
		return "腾讯云短信"
	case "mock":
		return "Mock(开发测试)"
	default:
		return p
	}
}
