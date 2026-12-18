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

// ItemList 返回指定字典类型条目分页列表。
func (s *Service) ItemList(ctx context.Context, identity *support.Identity, q ItemQuery) (*database.ListResult[Item], *axonhttp.Error) {
	if aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	dictType := strings.TrimSpace(q.DictType)
	if dictType == "" {
		return nil, shared.BadRequest("缺少字典类型")
	}
	page, pageSize := pagination.Normalize(q.Query)
	db := s.items.DB().WithContext(ctx).Model(&models.SysDictItem{}).Where("dict_type = ?", dictType)
	if kw := strings.TrimSpace(q.Keyword); kw != "" {
		like := "%" + kw + "%"
		db = db.Where("(label LIKE ? OR item_value LIKE ? OR remark LIKE ?)", like, like, like)
	}
	if status := strings.TrimSpace(q.Status); status != "" {
		db = db.Where("status = ?", status)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, shared.Internal(err)
	}
	var rows []models.SysDictItem
	if err := db.Order("sort ASC, id ASC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&rows).Error; err != nil {
		return nil, shared.Internal(err)
	}
	items := make([]Item, 0, len(rows))
	for i := range rows {
		items = append(items, itemFromModel(&rows[i]))
	}
	return &database.ListResult[Item]{Items: items, Total: total, Page: page, PageSize: pageSize}, nil
}

// ItemCreate 新增字典条目。
func (s *Service) ItemCreate(ctx context.Context, identity *support.Identity, in ItemInput) (*response.IDResult, *axonhttp.Error) {
	if aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	row, aerr := s.createItem(ctx, in)
	if aerr != nil {
		return nil, aerr
	}
	return &response.IDResult{ID: strconv.FormatUint(row.ID, 10)}, nil
}

// ItemUpdate 编辑字典条目（dict_type 不可修改）。
func (s *Service) ItemUpdate(ctx context.Context, identity *support.Identity, in ItemInput) (*response.IDResult, *axonhttp.Error) {
	if aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	if in.ID == 0 {
		return nil, shared.BadRequest("缺少字典项 ID")
	}
	var existing models.SysDictItem
	if err := s.items.FirstByID(ctx, in.ID, &existing); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, axonhttp.ErrNotFound
		}
		return nil, shared.Internal(err)
	}
	normalized, aerr := normalizeItemInput(in)
	if aerr != nil {
		return nil, aerr
	}
	if normalized.DictType != "" && normalized.DictType != existing.DictType {
		return nil, shared.BadRequest("所属字典类型不可修改")
	}
	if aerr := s.ensureItemValueUnique(ctx, existing.DictType, normalized.ItemValue, existing.ID); aerr != nil {
		return nil, aerr
	}
	encoded, merr := marshalI18n(normalized.LabelI18n)
	if merr != nil {
		return nil, shared.Internal(merr)
	}
	existing.Label = normalized.Label
	existing.LabelI18n = encoded
	existing.ItemValue = normalized.ItemValue
	existing.Sort = normalized.Sort
	existing.Status = normalized.Status
	existing.Remark = normalized.Remark
	if err := s.items.Update(ctx, &existing); err != nil {
		return nil, shared.Internal(err)
	}
	return &response.IDResult{ID: strconv.FormatUint(existing.ID, 10)}, nil
}

// ItemDelete 删除字典条目。
func (s *Service) ItemDelete(ctx context.Context, identity *support.Identity, id uint64) *axonhttp.Error {
	if aerr := s.access(ctx, identity); aerr != nil {
		return aerr
	}
	if id == 0 {
		return shared.BadRequest("缺少字典项 ID")
	}
	var existing models.SysDictItem
	if err := s.items.FirstByID(ctx, id, &existing); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return axonhttp.ErrNotFound
		}
		return shared.Internal(err)
	}
	if err := s.items.Delete(ctx, &existing); err != nil {
		return shared.Internal(err)
	}
	return nil
}

func (s *Service) createItem(ctx context.Context, in ItemInput) (*models.SysDictItem, *axonhttp.Error) {
	normalized, aerr := normalizeItemInput(in)
	if aerr != nil {
		return nil, aerr
	}
	if normalized.DictType == "" {
		return nil, shared.BadRequest("缺少字典类型")
	}
	var count int64
	if err := s.types.DB().WithContext(ctx).Model(&models.SysDictType{}).Where("type_key = ?", normalized.DictType).Count(&count).Error; err != nil {
		return nil, shared.Internal(err)
	}
	if count == 0 {
		return nil, shared.BadRequest("字典类型不存在")
	}
	if aerr := s.ensureItemValueUnique(ctx, normalized.DictType, normalized.ItemValue, 0); aerr != nil {
		return nil, aerr
	}
	encoded, merr := marshalI18n(normalized.LabelI18n)
	if merr != nil {
		return nil, shared.Internal(merr)
	}
	row := models.SysDictItem{
		DictType:  normalized.DictType,
		Label:     normalized.Label,
		LabelI18n: encoded,
		ItemValue: normalized.ItemValue,
		Sort:      normalized.Sort,
		Status:    normalized.Status,
		Remark:    normalized.Remark,
	}
	if err := s.items.Create(ctx, &row); err != nil {
		return nil, shared.Internal(err)
	}
	return &row, nil
}

func normalizeItemInput(in ItemInput) (ItemInput, *axonhttp.Error) {
	in.DictType = strings.TrimSpace(in.DictType)
	in.Label = strings.TrimSpace(in.Label)
	in.ItemValue = strings.TrimSpace(in.ItemValue)
	in.Remark = strings.TrimSpace(in.Remark)
	if in.Status == "" {
		in.Status = models.AdminStatusEnabled
	}
	switch {
	case in.Label == "":
		return in, shared.BadRequest("请输入字典标签")
	case utf8.RuneCountInString(in.Label) > 64:
		return in, shared.BadRequest("字典标签不能超过 64 个字符")
	case in.ItemValue == "":
		return in, shared.BadRequest("请输入字典值")
	case utf8.RuneCountInString(in.ItemValue) > 64:
		return in, shared.BadRequest("字典值不能超过 64 个字符")
	case in.Sort < 0 || in.Sort > 99999:
		return in, shared.BadRequest("排序值范围为 0-99999")
	case in.Status != models.AdminStatusEnabled && in.Status != models.AdminStatusDisabled:
		return in, shared.BadRequest("字典项状态取值无效")
	case utf8.RuneCountInString(in.Remark) > 255:
		return in, shared.BadRequest("备注不能超过 255 个字符")
	}
	cleaned, aerr := cleanI18n(in.LabelI18n)
	if aerr != nil {
		return in, aerr
	}
	in.LabelI18n = cleaned
	return in, nil
}

func cleanI18n(in map[string]string) (map[string]string, *axonhttp.Error) {
	out := make(map[string]string, len(in))
	for k, v := range in {
		key := strings.TrimSpace(k)
		val := strings.TrimSpace(v)
		if key == "" || val == "" {
			continue
		}
		if utf8.RuneCountInString(val) > 128 {
			return nil, shared.BadRequest("多语言文案不能超过 128 个字符")
		}
		out[key] = val
	}
	return out, nil
}

func (s *Service) ensureItemValueUnique(ctx context.Context, dictType, itemValue string, excludeID uint64) *axonhttp.Error {
	db := s.items.DB().WithContext(ctx).Unscoped().Model(&models.SysDictItem{}).Where("dict_type = ? AND item_value = ?", dictType, itemValue)
	if excludeID != 0 {
		db = db.Where("id <> ?", excludeID)
	}
	var count int64
	if err := db.Count(&count).Error; err != nil {
		return shared.Internal(err)
	}
	if count > 0 {
		return shared.BadRequest("该字典类型下字典值已存在")
	}
	return nil
}

func itemFromModel(m *models.SysDictItem) Item {
	return Item{
		ID:        strconv.FormatUint(m.ID, 10),
		DictType:  m.DictType,
		Label:     m.Label,
		LabelI18n: parseI18n(m.LabelI18n),
		ItemValue: m.ItemValue,
		Sort:      m.Sort,
		Status:    m.Status,
		Remark:    m.Remark,
		CreatedAt: m.CreatedAt.Unix(),
		UpdatedAt: m.UpdatedAt.Unix(),
	}
}
