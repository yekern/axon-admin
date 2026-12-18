// Package email 实现邮件渠道、模版、渲染预览、测试发送与发送日志。
package email

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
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
	if err := s.templates.DB().WithContext(ctx).Model(&models.EmailTemplate{}).Count(&total).Error; err != nil {
		return nil, shared.Internal(err)
	}
	var rows []models.EmailTemplate
	if err := s.templates.DB().WithContext(ctx).Order("id ASC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&rows).Error; err != nil {
		return nil, shared.Internal(err)
	}
	items := make([]TemplateItem, 0, len(rows))
	for i := range rows {
		items = append(items, templateItem(&rows[i]))
	}
	return &database.ListResult[TemplateItem]{Items: items, Total: total, Page: page, PageSize: pageSize}, nil
}

// TemplateCreate 新增模版。
func (s *Service) TemplateCreate(ctx context.Context, identity *support.Identity, in TemplateInput) (*response.IDResult, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	row, aerr := normalizeTemplate(in)
	if aerr != nil {
		return nil, aerr
	}
	if aerr := s.ensureSceneUnique(ctx, row.Scene, 0); aerr != nil {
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
	var existing models.EmailTemplate
	if err := s.templates.FirstByID(ctx, in.ID, &existing); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, axonhttp.ErrNotFound
		}
		return nil, shared.Internal(err)
	}
	row, aerr := normalizeTemplate(in)
	if aerr != nil {
		return nil, aerr
	}
	if aerr := s.ensureSceneUnique(ctx, row.Scene, existing.ID); aerr != nil {
		return nil, aerr
	}
	existing.Scene = row.Scene
	existing.SceneName = row.SceneName
	existing.Subject = row.Subject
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
	var existing models.EmailTemplate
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

func normalizeTemplate(in TemplateInput) (models.EmailTemplate, *axonhttp.Error) {
	scene := strings.TrimSpace(in.Scene)
	if !sceneRe.MatchString(scene) {
		return models.EmailTemplate{}, shared.BadRequest("场景标识仅限字母/数字/下划线/中划线,最长 64 位")
	}
	sceneName := strings.TrimSpace(in.SceneName)
	if sceneName == "" || utf8.RuneCountInString(sceneName) > 128 {
		return models.EmailTemplate{}, shared.BadRequest("场景名称必填且不超过 128 个字符")
	}
	subject := strings.TrimSpace(in.Subject)
	if subject == "" || utf8.RuneCountInString(subject) > 255 {
		return models.EmailTemplate{}, shared.BadRequest("邮件主题必填且不超过 255 个字符")
	}
	content := in.Content
	if !hasVisibleContent(content) {
		return models.EmailTemplate{}, shared.BadRequest("邮件正文不能为空")
	}
	params := extractParams(subject, content)
	paramsJSON, _ := json.Marshal(params)
	status := strings.ToUpper(strings.TrimSpace(in.Status))
	if status == "" {
		status = models.AdminStatusEnabled
	}
	if status != models.AdminStatusEnabled && status != models.AdminStatusDisabled {
		return models.EmailTemplate{}, shared.BadRequest("状态取值无效")
	}
	remark := strings.TrimSpace(in.Remark)
	if utf8.RuneCountInString(remark) > 255 {
		return models.EmailTemplate{}, shared.BadRequest("备注不能超过 255 个字符")
	}
	return models.EmailTemplate{
		Scene:      scene,
		SceneName:  sceneName,
		Subject:    subject,
		Content:    content,
		ParamsJson: string(paramsJSON),
		Status:     status,
		Remark:     remark,
	}, nil
}

func (s *Service) ensureSceneUnique(ctx context.Context, scene string, excludeID uint64) *axonhttp.Error {
	q := s.templates.DB().WithContext(ctx).Model(&models.EmailTemplate{}).Where("scene = ?", scene)
	if excludeID > 0 {
		q = q.Where("id <> ?", excludeID)
	}
	var count int64
	if err := q.Count(&count).Error; err != nil {
		return shared.Internal(err)
	}
	if count > 0 {
		return shared.BadRequest("场景标识已存在")
	}
	return nil
}

func templateItem(m *models.EmailTemplate) TemplateItem {
	return TemplateItem{
		ID:         strconv.FormatUint(m.ID, 10),
		Scene:      m.Scene,
		SceneName:  m.SceneName,
		Subject:    m.Subject,
		Content:    m.Content,
		ParamsJson: m.ParamsJson,
		Status:     m.Status,
		Remark:     m.Remark,
		CreatedAt:  m.CreatedAt.Unix(),
		UpdatedAt:  m.UpdatedAt.Unix(),
	}
}

func render(subject, content string, params map[string]string) (string, string) {
	repl := func(s string) string {
		return templateVarRe.ReplaceAllStringFunc(s, func(match string) string {
			sub := templateVarRe.FindStringSubmatch(match)
			if len(sub) != 2 {
				return match
			}
			return params[sub[1]]
		})
	}
	return repl(subject), repl(content)
}

func extractParams(subject, content string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, text := range []string{subject, content} {
		for _, m := range templateVarRe.FindAllStringSubmatch(text, -1) {
			if len(m) == 2 && !seen[m[1]] {
				seen[m[1]] = true
				out = append(out, m[1])
			}
		}
	}
	return out
}

func hasVisibleContent(html string) bool {
	if regexp.MustCompile(`(?i)<img\b`).MatchString(html) {
		return true
	}
	text := regexp.MustCompile(`<[^>]*>`).ReplaceAllString(html, "")
	text = strings.NewReplacer("&nbsp;", " ", "&#160;", " ").Replace(text)
	return strings.TrimSpace(text) != ""
}
