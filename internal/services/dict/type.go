// Package dict 实现数据字典类型/条目管理、导入模板与 xlsx 批量导入。
package dict

import (
	"context"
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

// TypeList 返回字典类型分页列表。
func (s *Service) TypeList(ctx context.Context, identity *support.Identity, q TypeQuery) (*database.ListResult[TypeItem], *axonhttp.Error) {
	if aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	page, pageSize := pagination.Normalize(q.Query)
	db := s.types.DB().WithContext(ctx).Model(&models.SysDictType{})
	if kw := strings.TrimSpace(q.Keyword); kw != "" {
		like := "%" + kw + "%"
		db = db.Where("(type_key LIKE ? OR name LIKE ?)", like, like)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, shared.Internal(err)
	}
	var rows []models.SysDictType
	if err := db.Order("id ASC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&rows).Error; err != nil {
		return nil, shared.Internal(err)
	}
	items := make([]TypeItem, 0, len(rows))
	for i := range rows {
		items = append(items, typeItemFromModel(&rows[i]))
	}
	return &database.ListResult[TypeItem]{Items: items, Total: total, Page: page, PageSize: pageSize}, nil
}

// TypeAll 返回启用中的字典类型选项。
func (s *Service) TypeAll(ctx context.Context, identity *support.Identity) ([]TypeItem, *axonhttp.Error) {
	if aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	var rows []models.SysDictType
	if err := s.types.Find(ctx, &rows, "status = ?", models.AdminStatusEnabled); err != nil {
		return nil, shared.Internal(err)
	}
	out := make([]TypeItem, 0, len(rows))
	for i := range rows {
		out = append(out, typeItemFromModel(&rows[i]))
	}
	return out, nil
}

// TypeCreate 新增字典类型。
func (s *Service) TypeCreate(ctx context.Context, identity *support.Identity, in TypeInput) (*response.IDResult, *axonhttp.Error) {
	if aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	normalized, aerr := normalizeTypeInput(in)
	if aerr != nil {
		return nil, aerr
	}
	if aerr := s.ensureTypeKeyUnique(ctx, normalized.TypeKey, 0); aerr != nil {
		return nil, aerr
	}
	encoded, merr := marshalI18n(normalized.NameI18n)
	if merr != nil {
		return nil, shared.Internal(merr)
	}
	row := models.SysDictType{
		TypeKey:  normalized.TypeKey,
		Name:     normalized.Name,
		NameI18n: encoded,
		Remark:   normalized.Remark,
		Status:   normalized.Status,
	}
	if err := s.types.Create(ctx, &row); err != nil {
		return nil, shared.Internal(err)
	}
	return &response.IDResult{ID: strconv.FormatUint(row.ID, 10)}, nil
}

// TypeUpdate 编辑字典类型（type_key 不可修改）。
func (s *Service) TypeUpdate(ctx context.Context, identity *support.Identity, in TypeInput) (*response.IDResult, *axonhttp.Error) {
	if aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	if in.ID == 0 {
		return nil, shared.BadRequest("缺少字典类型 ID")
	}
	var existing models.SysDictType
	if err := s.types.FirstByID(ctx, in.ID, &existing); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, axonhttp.ErrNotFound
		}
		return nil, shared.Internal(err)
	}
	normalized, aerr := normalizeTypeInput(in)
	if aerr != nil {
		return nil, aerr
	}
	if normalized.TypeKey != "" && normalized.TypeKey != existing.TypeKey {
		return nil, shared.BadRequest("字典类型标识不可修改")
	}
	encoded, merr := marshalI18n(normalized.NameI18n)
	if merr != nil {
		return nil, shared.Internal(merr)
	}
	existing.Name = normalized.Name
	existing.NameI18n = encoded
	existing.Remark = normalized.Remark
	existing.Status = normalized.Status
	if err := s.types.Update(ctx, &existing); err != nil {
		return nil, shared.Internal(err)
	}
	return &response.IDResult{ID: strconv.FormatUint(existing.ID, 10)}, nil
}

// TypeDelete 删除字典类型（存在字典项时拒绝）。
func (s *Service) TypeDelete(ctx context.Context, identity *support.Identity, id uint64) *axonhttp.Error {
	if aerr := s.access(ctx, identity); aerr != nil {
		return aerr
	}
	if id == 0 {
		return shared.BadRequest("缺少字典类型 ID")
	}
	var existing models.SysDictType
	if err := s.types.FirstByID(ctx, id, &existing); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return axonhttp.ErrNotFound
		}
		return shared.Internal(err)
	}
	count, err := s.items.Count(ctx, "dict_type = ?", existing.TypeKey)
	if err != nil {
		return shared.Internal(err)
	}
	if count > 0 {
		return shared.BadRequest("该字典类型下存在字典项，无法删除")
	}
	if err := s.types.Delete(ctx, &existing); err != nil {
		return shared.Internal(err)
	}
	return nil
}

func normalizeTypeInput(in TypeInput) (TypeInput, *axonhttp.Error) {
	in.TypeKey = strings.TrimSpace(in.TypeKey)
	in.Name = strings.TrimSpace(in.Name)
	in.Remark = strings.TrimSpace(in.Remark)
	if in.Status == "" {
		in.Status = models.AdminStatusEnabled
	}
	switch {
	case in.TypeKey == "":
		return in, shared.BadRequest("请输入字典类型标识")
	case !dictTypeKeyRe.MatchString(in.TypeKey):
		return in, shared.BadRequest("字典类型标识须以小写字母开头，仅含小写字母/数字/下划线，最长 64 位")
	case in.Name == "":
		return in, shared.BadRequest("请输入字典类型名称")
	case utf8.RuneCountInString(in.Name) > 64:
		return in, shared.BadRequest("字典类型名称不能超过 64 个字符")
	case utf8.RuneCountInString(in.Remark) > 255:
		return in, shared.BadRequest("备注不能超过 255 个字符")
	case in.Status != models.AdminStatusEnabled && in.Status != models.AdminStatusDisabled:
		return in, shared.BadRequest("字典类型状态取值无效")
	}
	cleaned, aerr := cleanI18n(in.NameI18n)
	if aerr != nil {
		return in, aerr
	}
	in.NameI18n = cleaned
	return in, nil
}

func (s *Service) ensureTypeKeyUnique(ctx context.Context, typeKey string, excludeID uint64) *axonhttp.Error {
	db := s.types.DB().WithContext(ctx).Unscoped().Model(&models.SysDictType{}).Where("type_key = ?", typeKey)
	if excludeID != 0 {
		db = db.Where("id <> ?", excludeID)
	}
	var count int64
	if err := db.Count(&count).Error; err != nil {
		return shared.Internal(err)
	}
	if count > 0 {
		return shared.BadRequest("字典类型标识已存在")
	}
	return nil
}

func typeItemFromModel(m *models.SysDictType) TypeItem {
	return TypeItem{
		ID:        strconv.FormatUint(m.ID, 10),
		TypeKey:   m.TypeKey,
		Name:      m.Name,
		NameI18n:  parseI18n(m.NameI18n),
		Remark:    m.Remark,
		Status:    m.Status,
		CreatedAt: m.CreatedAt.Unix(),
		UpdatedAt: m.UpdatedAt.Unix(),
	}
}
