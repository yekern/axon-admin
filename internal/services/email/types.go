package email

import (
	"regexp"

	"github.com/yekern/axon/database"
)

const maskedSecret = "********"

var (
	emailRe       = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
	sceneRe       = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
	templateVarRe = regexp.MustCompile(`\{\{\s*([A-Za-z0-9_]{1,64})\s*\}\}`)
)

// ChannelItem 是邮件渠道列表项。
type ChannelItem struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Provider     string `json:"provider"`
	ProviderName string `json:"provider_name"`
	Host         string `json:"host"`
	Port         int    `json:"port"`
	Username     string `json:"username"`
	Password     string `json:"password"`
	Encryption   string `json:"encryption"`
	FromName     string `json:"from_name"`
	FromEmail    string `json:"from_email"`
	IsDefault    string `json:"is_default"`
	Status       string `json:"status"`
	Remark       string `json:"remark"`
	CreatedAt    int64  `json:"created_at"`
	UpdatedAt    int64  `json:"updated_at"`
}

// ChannelInput 是渠道保存入参。
type ChannelInput struct {
	ID         uint64
	Name       string
	Provider   string
	Host       string
	Port       int
	Username   string
	Password   string
	Encryption string
	FromName   string
	FromEmail  string
	IsDefault  string
	Status     string
	Remark     string
}

// TemplateItem 是邮件模版列表项。
type TemplateItem struct {
	ID         string `json:"id"`
	Scene      string `json:"scene"`
	SceneName  string `json:"scene_name"`
	Subject    string `json:"subject"`
	Content    string `json:"content"`
	ParamsJson string `json:"params_json"`
	Status     string `json:"status"`
	Remark     string `json:"remark"`
	CreatedAt  int64  `json:"created_at"`
	UpdatedAt  int64  `json:"updated_at"`
}

// TemplateInput 是模版保存入参。
type TemplateInput struct {
	ID        uint64
	Scene     string
	SceneName string
	Subject   string
	Content   string
	Status    string
	Remark    string
}

// LogItem 是邮件日志列表项。
type LogItem struct {
	ID           string `json:"id"`
	ChannelId    string `json:"channel_id"`
	ChannelName  string `json:"channel_name"`
	Provider     string `json:"provider"`
	ProviderName string `json:"provider_name"`
	Scene        string `json:"scene"`
	ToEmail      string `json:"to_email"`
	FromEmail    string `json:"from_email"`
	Subject      string `json:"subject"`
	TemplateId   string `json:"template_id"`
	ParamsJson   string `json:"params_json"`
	Success      string `json:"success"`
	MessageId    string `json:"message_id"`
	ErrorMsg     string `json:"error_msg"`
	CreatedAt    int64  `json:"created_at"`
}

// PreviewResult 是模版渲染预览结果。
type PreviewResult struct {
	Subject string `json:"subject"`
	HTML    string `json:"html"`
}

// TestSendResult 是测试发送结果。
type TestSendResult struct {
	MessageId string `json:"message_id"`
}

// LogQuery 是日志筛选。
type LogQuery struct {
	database.Query
	ChannelId uint64
	Scene     string
	ToEmail   string
}

func providerName(p string) string {
	switch p {
	case "mock":
		return "Mock(开发测试)"
	default:
		return "SMTP"
	}
}
