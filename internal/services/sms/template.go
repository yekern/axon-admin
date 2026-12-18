// Package sms 实现短信渠道、模版、测试发送与发送日志。
package sms

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"unicode/utf8"

	"gorm.io/gorm"

	"github.com/yekern/axon/database"
	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/support"

	"axon-admin/internal/models"
	"axon-admin/internal/shared"
	"axon-admin/internal/shared/pagination"
	"axon-admin/internal/shared/response"
)

// TemplatePage 返回模版分页列表。
func (s *Service) TemplatePage(ctx context.Context, identity *support.Identity, q database.Query) (*database.ListResult[TemplateItem], *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	page, pageSize := pagination.Normalize(q)
	var total int64
	if err := s.templates.DB().WithContext(ctx).Model(&models.SmsTemplate{}).Count(&total).Error; err != nil {
		return nil, shared.Internal(err)
	}
	var rows []models.SmsTemplate
	if err := s.templates.DB().WithContext(ctx).Order("id ASC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&rows).Error; err != nil {
		return nil, shared.Internal(err)
	}
	names := s.channelNames(ctx, rows)
	items := make([]TemplateItem, 0, len(rows))
	for i := range rows {
		items = append(items, templateItem(&rows[i], names[rows[i].ChannelId]))
	}
	return &database.ListResult[TemplateItem]{Items: items, Total: total, Page: page, PageSize: pageSize}, nil
}

func (s *Service) channelNames(ctx context.Context, rows []models.SmsTemplate) map[uint64]string {
	out := map[uint64]string{}
	ids := make([]uint64, 0, len(rows))
	seen := map[uint64]bool{}
	for i := range rows {
		if !seen[rows[i].ChannelId] {
			seen[rows[i].ChannelId] = true
			ids = append(ids, rows[i].ChannelId)
		}
	}
	if len(ids) == 0 {
		return out
	}
	var chans []models.SmsChannel
	_ = s.channels.DB().WithContext(ctx).Unscoped().Where("id IN ?", ids).Find(&chans).Error
	for i := range chans {
		out[chans[i].ID] = chans[i].Name
	}
	return out
}

// TemplateCreate 新增模版。
func (s *Service) TemplateCreate(ctx context.Context, identity *support.Identity, in TemplateInput) (*response.IDResult, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	row, aerr := s.normalizeTemplate(ctx, in)
	if aerr != nil {
		return nil, aerr
	}
	if aerr := s.ensureSceneUnique(ctx, row.ChannelId, row.Scene, 0); aerr != nil {
		return nil, aerr
	}
	if err := s.templates.Create(ctx, &row); err != nil {
		return nil, shared.Internal(err)
	}
	return &response.IDResult{ID: strconv.FormatUint(row.ID, 10)}, nil
}

// TemplateUpdate 更新模版。
func (s *Service) TemplateUpdate(ctx context.Context, identity *support.Identity, in TemplateInput) (*response.IDResult, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	if in.ID == 0 {
		return nil, shared.BadRequest("缺少模版 ID")
	}
	var existing models.SmsTemplate
	if err := s.templates.FirstByID(ctx, in.ID, &existing); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, axonhttp.ErrNotFound
		}
		return nil, shared.Internal(err)
	}
	row, aerr := s.normalizeTemplate(ctx, in)
	if aerr != nil {
		return nil, aerr
	}
	if aerr := s.ensureSceneUnique(ctx, row.ChannelId, row.Scene, existing.ID); aerr != nil {
		return nil, aerr
	}
	existing.ChannelId = row.ChannelId
	existing.Scene = row.Scene
	existing.SceneName = row.SceneName
	existing.TemplateId = row.TemplateId
	existing.Content = row.Content
	existing.ParamsJson = row.ParamsJson
	existing.Status = row.Status
	existing.Remark = row.Remark
	if err := s.templates.Update(ctx, &existing); err != nil {
		return nil, shared.Internal(err)
	}
	return &response.IDResult{ID: strconv.FormatUint(existing.ID, 10)}, nil
}

// TemplateDelete 删除模版。
func (s *Service) TemplateDelete(ctx context.Context, identity *support.Identity, rawID string) *axonhttp.Error {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return aerr
	}
	id, aerr := parseID(rawID)
	if aerr != nil {
		return aerr
	}
	var existing models.SmsTemplate
	if err := s.templates.FirstByID(ctx, id, &existing); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return axonhttp.ErrNotFound
		}
		return shared.Internal(err)
	}
	if err := s.templates.Delete(ctx, &existing); err != nil {
		return shared.Internal(err)
	}
	return nil
}

func (s *Service) normalizeTemplate(ctx context.Context, in TemplateInput) (models.SmsTemplate, *axonhttp.Error) {
	if in.ChannelId == 0 {
		return models.SmsTemplate{}, shared.BadRequest("请选择短信渠道")
	}
	var ch models.SmsChannel
	if err := s.channels.FirstByID(ctx, in.ChannelId, &ch); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return models.SmsTemplate{}, shared.BadRequest("短信渠道不存在")
		}
		return models.SmsTemplate{}, shared.Internal(err)
	}
	scene := strings.TrimSpace(in.Scene)
	if !sceneRe.MatchString(scene) {
		return models.SmsTemplate{}, shared.BadRequest("场景标识仅限字母/数字/下划线/中划线,最长 64 位")
	}
	sceneName := strings.TrimSpace(in.SceneName)
	if sceneName == "" || utf8.RuneCountInString(sceneName) > 128 {
		return models.SmsTemplate{}, shared.BadRequest("场景名称必填且不超过 128 个字符")
	}
	tplID := strings.TrimSpace(in.TemplateId)
	if tplID == "" || utf8.RuneCountInString(tplID) > 128 {
		return models.SmsTemplate{}, shared.BadRequest("请输入厂商模版 ID")
	}
	content := strings.TrimSpace(in.Content)
	if utf8.RuneCountInString(content) > 2000 {
		return models.SmsTemplate{}, shared.BadRequest("模版内容不能超过 2000 个字符")
	}
	paramsJSON, aerr := normalizeParamsJSON(in.ParamsJson)
	if aerr != nil {
		return models.SmsTemplate{}, aerr
	}
	status := strings.ToUpper(strings.TrimSpace(in.Status))
	if status == "" {
		status = models.AdminStatusEnabled
	}
	if status != models.AdminStatusEnabled && status != models.AdminStatusDisabled {
		return models.SmsTemplate{}, shared.BadRequest("状态取值无效")
	}
	remark := strings.TrimSpace(in.Remark)
	if utf8.RuneCountInString(remark) > 255 {
		return models.SmsTemplate{}, shared.BadRequest("备注不能超过 255 个字符")
	}
	return models.SmsTemplate{
		ChannelId: in.ChannelId, Scene: scene, SceneName: sceneName, TemplateId: tplID,
		Content: content, ParamsJson: paramsJSON, Status: status, Remark: remark,
	}, nil
}

func normalizeParamsJSON(raw string) (string, *axonhttp.Error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "[]", nil
	}
	var arr []string
	if err := json.Unmarshal([]byte(raw), &arr); err != nil {
		return "", shared.BadRequest("参数列表格式非法")
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(arr))
	for _, p := range arr {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if !paramRe.MatchString(p) {
			return "", shared.BadRequest("参数名仅限字母/数字/下划线,最长 64 位")
		}
		if seen[p] {
			continue
		}
		seen[p] = true
		out = append(out, p)
	}
	if len(out) > 30 {
		return "", shared.BadRequest("参数数量不能超过 30 个")
	}
	b, _ := json.Marshal(out)
	return string(b), nil
}

func (s *Service) ensureSceneUnique(ctx context.Context, channelID uint64, scene string, excludeID uint64) *axonhttp.Error {
	q := s.templates.DB().WithContext(ctx).Model(&models.SmsTemplate{}).Where("channel_id = ? AND scene = ?", channelID, scene)
	if excludeID > 0 {
		q = q.Where("id <> ?", excludeID)
	}
	var count int64
	if err := q.Count(&count).Error; err != nil {
		return shared.Internal(err)
	}
	if count > 0 {
		return shared.BadRequest("该渠道下场景标识已存在")
	}
	return nil
}

func templateItem(m *models.SmsTemplate, channelName string) TemplateItem {
	return TemplateItem{
		ID: strconv.FormatUint(m.ID, 10), ChannelId: strconv.FormatUint(m.ChannelId, 10), ChannelName: channelName,
		Scene: m.Scene, SceneName: m.SceneName, TemplateId: m.TemplateId, Content: m.Content,
		ParamsJson: m.ParamsJson, Status: m.Status, Remark: m.Remark,
		CreatedAt: m.CreatedAt.Unix(), UpdatedAt: m.UpdatedAt.Unix(),
	}
}
