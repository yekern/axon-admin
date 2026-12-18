// Package clientconfig 实现客户端配置下发管理(基于 sys_config 的 client_visible 标记)。
package clientconfig

import (
	"bytes"
	"context"
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/yekern/axon"
	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/support"

	appconfig "axon-admin/config"
	"axon-admin/internal/models"
	"axon-admin/internal/repositories"
	attachmentsvc "axon-admin/internal/services/attachment"
	"axon-admin/internal/services/rbac"
	"axon-admin/internal/services/sysconfig"
	"axon-admin/internal/shared"
)

var (
	configKeyRe = regexp.MustCompile(`^[a-z][a-z0-9_]*(\.[a-z0-9_]+)*$`)
	assetIDRe   = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
)

// Item 是客户端配置列表/候选行（config_value 为字符串形态）。
type Item struct {
	ID            string `json:"id"`
	ConfigKey     string `json:"config_key"`
	ConfigValue   string `json:"config_value"`
	ValueType     string `json:"value_type"`
	ClientVisible string `json:"client_visible"`
	Name          string `json:"name"`
	Remark        string `json:"remark"`
	CreatedAt     int64  `json:"created_at"`
	UpdatedAt     int64  `json:"updated_at"`
	URL           string `json:"url,omitempty"`
	ValueHidden   bool   `json:"value_hidden,omitempty"`
}

// SaveInput 是保存客户端配置的业务入参。
type SaveInput struct {
	ConfigKey     string
	ConfigValue   string
	ValueType     string
	ClientVisible string
	Name          string
	Remark        string
}

// Service 负责客户端配置的列表、候选、发布、保存与移除下发。
type Service struct {
	app         *axon.Application
	cfg         *sysconfig.Service
	users       *repositories.AdminUserRepository
	attachments *attachmentsvc.Service
}

// NewService 构造 Service。
func NewService(app *axon.Application) *Service {
	return &Service{
		app:         app,
		cfg:         sysconfig.NewService(app),
		users:       repositories.NewAdminUserRepository(app),
		attachments: attachmentsvc.NewService(app),
	}
}

func (s *Service) loadAccess(ctx context.Context, identity *support.Identity) (*rbac.Access, *axonhttp.Error) {
	return rbac.AccessFor(ctx, s.users.DB(), s.app.Cache(), identity)
}

func (s *Service) access(ctx context.Context, identity *support.Identity) *axonhttp.Error {
	_, aerr := s.loadAccess(ctx, identity)
	return aerr
}

func accessHasPermission(access *rbac.Access, code string) bool {
	if access == nil {
		return false
	}
	if access.IsSuper {
		return true
	}
	for _, p := range access.PermissionCodes {
		if p == code {
			return true
		}
	}
	return false
}

func configKeyDomainPermission(key string) string {
	switch {
	case strings.HasPrefix(key, "security."):
		return "site:security:save"
	case strings.HasPrefix(key, "storage."):
		return "site:storage:save"
	case strings.HasPrefix(key, "brand."):
		return "brand:save"
	case strings.HasPrefix(key, "notify."):
		return "notify:alert:save"
	default:
		return ""
	}
}

// List 返回已下发(client_visible=Y)的客户端配置。
func (s *Service) List(ctx context.Context, identity *support.Identity) ([]Item, *axonhttp.Error) {
	if aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	rows, err := s.cfg.ListAll(ctx)
	if err != nil {
		return nil, shared.Internal(err)
	}
	out := make([]Item, 0)
	for i := range rows {
		if rows[i].ClientVisible != "Y" {
			continue
		}
		item := itemFromModel(&rows[i], false)
		if (item.ValueType == "image" || item.ValueType == "file") && item.ConfigValue != "" {
			if u, ok := s.attachments.ResolveURL(ctx, item.ConfigValue, ""); ok {
				item.URL = u
			}
		}
		out = append(out, item)
	}
	return out, nil
}

// Candidates 返回未下发且非敏感的系统配置候选（值不回传）。
func (s *Service) Candidates(ctx context.Context, identity *support.Identity) ([]Item, *axonhttp.Error) {
	if aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	rows, err := s.cfg.ListAll(ctx)
	if err != nil {
		return nil, shared.Internal(err)
	}
	out := make([]Item, 0)
	for i := range rows {
		row := &rows[i]
		if row.ClientVisible == "Y" || sysconfig.IsSensitiveKey(row.ConfigKey) {
			continue
		}
		item := itemFromModel(row, true)
		item.ConfigValue = ""
		item.ValueHidden = true
		item.ClientVisible = "N"
		out = append(out, item)
	}
	return out, nil
}

// Publish 将未下发系统键切换为下发（敏感键拒绝；值保持不变）。
func (s *Service) Publish(ctx context.Context, identity *support.Identity, configKey string) *axonhttp.Error {
	if aerr := s.access(ctx, identity); aerr != nil {
		return aerr
	}
	key := strings.TrimSpace(configKey)
	if key == "" {
		return shared.BadRequest("缺少配置键")
	}
	row, err := s.cfg.FindByKey(ctx, key)
	if err != nil {
		return shared.Internal(err)
	}
	if row == nil {
		return axonhttp.ErrNotFound
	}
	if sysconfig.IsSensitiveKey(key) {
		return shared.BadRequest("敏感配置键不允许下发到客户端")
	}
	row.ClientVisible = "Y"
	if err := s.cfg.UpdateRow(ctx, row); err != nil {
		return shared.Internal(err)
	}
	return nil
}

// Remove 取消下发标记（键与值保留在系统配置中）。
func (s *Service) Remove(ctx context.Context, identity *support.Identity, configKey string) *axonhttp.Error {
	if aerr := s.access(ctx, identity); aerr != nil {
		return aerr
	}
	key := strings.TrimSpace(configKey)
	if key == "" {
		return shared.BadRequest("缺少配置键")
	}
	row, err := s.cfg.FindByKey(ctx, key)
	if err != nil {
		return shared.Internal(err)
	}
	if row == nil {
		return axonhttp.ErrNotFound
	}
	row.ClientVisible = "N"
	if err := s.cfg.UpdateRow(ctx, row); err != nil {
		return shared.Internal(err)
	}
	return nil
}

// Save 新增或更新客户端配置（按 config_key 幂等）。
func (s *Service) Save(ctx context.Context, identity *support.Identity, in SaveInput) *axonhttp.Error {
	access, aerr := s.loadAccess(ctx, identity)
	if aerr != nil {
		return aerr
	}
	in.ConfigKey = strings.TrimSpace(in.ConfigKey)
	in.Name = strings.TrimSpace(in.Name)
	in.Remark = strings.TrimSpace(in.Remark)
	in.ValueType = strings.TrimSpace(in.ValueType)
	in.ClientVisible = strings.ToUpper(strings.TrimSpace(in.ClientVisible))
	if in.ClientVisible == "" {
		in.ClientVisible = "Y"
	}
	switch {
	case in.ConfigKey == "":
		return shared.BadRequest("请输入配置键")
	case len(in.ConfigKey) > 128 || !configKeyRe.MatchString(in.ConfigKey):
		return shared.BadRequest("配置键须为小写字母/数字/下划线点分层级，如 client.service_phone")
	case in.Name == "":
		return shared.BadRequest("请输入配置名称")
	case utf8.RuneCountInString(in.Name) > 128:
		return shared.BadRequest("配置名称不能超过 128 个字符")
	case utf8.RuneCountInString(in.Remark) > 256:
		return shared.BadRequest("说明不能超过 256 个字符")
	case in.ClientVisible != "Y" && in.ClientVisible != "N":
		return shared.BadRequest("下发标记取值无效")
	}
	value, aerr := normalizeValue(in.ValueType, in.ConfigValue)
	if aerr != nil {
		return aerr
	}
	in.ConfigValue = value
	if in.ClientVisible == "Y" && sysconfig.IsSensitiveKey(in.ConfigKey) {
		return shared.BadRequest("敏感配置键不允许下发到客户端")
	}
	if perm := configKeyDomainPermission(in.ConfigKey); perm != "" && !accessHasPermission(access, perm) {
		return shared.BadRequest("无权修改该配置项所属模块")
	}
	if appconfig.ProtectEnabled(s.app) && configKeyDomainPermission(in.ConfigKey) == "site:security:save" {
		return shared.BadRequest("演示环境禁止修改安全设置")
	}
	existing, err := s.cfg.FindByKey(ctx, in.ConfigKey)
	if err != nil {
		return shared.Internal(err)
	}
	if existing != nil {
		existing.ConfigValue = in.ConfigValue
		existing.ValueType = in.ValueType
		existing.ClientVisible = in.ClientVisible
		existing.Name = in.Name
		existing.Remark = in.Remark
		if err := s.cfg.UpdateRow(ctx, existing); err != nil {
			return shared.Internal(err)
		}
		return nil
	}
	row := &models.SysConfig{
		ConfigKey:     in.ConfigKey,
		ConfigValue:   in.ConfigValue,
		ValueType:     in.ValueType,
		ClientVisible: in.ClientVisible,
		Name:          in.Name,
		Remark:        in.Remark,
	}
	if err := s.cfg.CreateRow(ctx, row); err != nil {
		return shared.Internal(err)
	}
	return nil
}

func normalizeValue(valueType, raw string) (string, *axonhttp.Error) {
	switch valueType {
	case "string":
		if utf8.RuneCountInString(raw) > 512 {
			return "", shared.BadRequest("文本配置值不能超过 512 个字符")
		}
		return raw, nil
	case "bool":
		v := strings.ToUpper(strings.TrimSpace(raw))
		if v == "" {
			v = "Y"
		}
		if v != "Y" && v != "N" {
			return "", shared.BadRequest("开关类型值只能为 Y 或 N")
		}
		return v, nil
	case "int":
		v := strings.TrimSpace(raw)
		if _, err := strconv.ParseInt(v, 10, 64); err != nil {
			return "", shared.BadRequest("整数类型值格式无效")
		}
		return v, nil
	case "json":
		v := strings.TrimSpace(raw)
		if v == "" {
			return "", nil
		}
		if !json.Valid([]byte(v)) {
			return "", shared.BadRequest("JSON 值格式非法")
		}
		var compact bytes.Buffer
		if err := json.Compact(&compact, []byte(v)); err != nil {
			return "", shared.BadRequest("JSON 值格式非法")
		}
		if compact.Len() > 60000 {
			return "", shared.BadRequest("JSON 配置值过长")
		}
		return compact.String(), nil
	case "image", "file":
		v := strings.TrimSpace(raw)
		if v == "" {
			return "", nil
		}
		if !assetIDRe.MatchString(v) {
			return "", shared.BadRequest("图片/文件类型值必须为素材库附件 ID")
		}
		return v, nil
	default:
		return "", shared.BadRequest("配置值类型无效")
	}
}

func itemFromModel(row *models.SysConfig, hidden bool) Item {
	return Item{
		ID:            strconv.FormatUint(row.ID, 10),
		ConfigKey:     row.ConfigKey,
		ConfigValue:   row.ConfigValue,
		ValueType:     row.ValueType,
		ClientVisible: row.ClientVisible,
		Name:          row.Name,
		Remark:        row.Remark,
		CreatedAt:     row.CreatedAt.Unix(),
		UpdatedAt:     row.UpdatedAt.Unix(),
		ValueHidden:   hidden,
	}
}
