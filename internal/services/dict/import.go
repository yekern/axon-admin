// Package dict 实现数据字典类型/条目管理、导入模板与 xlsx 批量导入。
package dict

import (
	"context"
	"strconv"
	"strings"

	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/support"

	"axon-admin/internal/models"
	"axon-admin/internal/shared"
	"axon-admin/internal/shared/xlsx"
)

// Template 生成字典条目导入模板 xlsx。
func (s *Service) Template(ctx context.Context, identity *support.Identity) ([]byte, string, *axonhttp.Error) {
	if aerr := s.access(ctx, identity); aerr != nil {
		return nil, "", aerr
	}
	rows := [][]string{{"字典标签", "English", "한국어", "字典值", "排序", "状态", "备注"}}
	data, err := xlsx.Build("字典项", rows)
	if err != nil {
		return nil, "", shared.Internal(err)
	}
	return data, "字典导入模板.xlsx", nil
}

// Import 从 xlsx 批量导入字典条目（逐行校验，部分失败返回错误清单）。
func (s *Service) Import(ctx context.Context, identity *support.Identity, dictType string, data []byte) (*ImportResult, *axonhttp.Error) {
	if aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	dictType = strings.TrimSpace(dictType)
	if dictType == "" {
		return nil, shared.BadRequest("缺少字典类型")
	}
	var count int64
	if err := s.types.DB().WithContext(ctx).Model(&models.SysDictType{}).Where("type_key = ?", dictType).Count(&count).Error; err != nil {
		return nil, shared.Internal(err)
	}
	if count == 0 {
		return nil, shared.BadRequest("字典类型不存在")
	}
	rows, err := xlsx.ReadFirstSheet(data)
	if err != nil {
		return nil, shared.BadRequest("Excel 文件解析失败，请使用导入模板")
	}
	if len(rows) == 0 {
		return nil, shared.BadRequest("模板内容为空")
	}
	col := map[string]int{}
	for i, h := range rows[0] {
		name := strings.ToLower(strings.TrimSpace(h))
		switch name {
		case "字典标签", "标签", "label":
			col["label"] = i
		case "english", "en", "英文":
			col["en"] = i
		case "한국어", "ko", "韩文":
			col["ko"] = i
		case "字典值", "值", "item_value", "value":
			col["item_value"] = i
		case "排序", "sort":
			col["sort"] = i
		case "状态", "status":
			col["status"] = i
		case "备注", "remark":
			col["remark"] = i
		}
	}
	if _, ok := col["label"]; !ok {
		return nil, shared.BadRequest("模板格式不正确：缺少「字典标签」列")
	}
	if _, ok := col["item_value"]; !ok {
		return nil, shared.BadRequest("模板格式不正确：缺少「字典值」列")
	}
	cell := func(row []string, key string) string {
		idx, ok := col[key]
		if !ok || idx < 0 || idx >= len(row) {
			return ""
		}
		return strings.TrimSpace(row[idx])
	}
	result := &ImportResult{Errors: make([]ImportError, 0)}
	for i := 1; i < len(rows); i++ {
		row := rows[i]
		label := cell(row, "label")
		value := cell(row, "item_value")
		en := cell(row, "en")
		ko := cell(row, "ko")
		sortRaw := cell(row, "sort")
		statusRaw := cell(row, "status")
		remark := cell(row, "remark")
		if label == "" && value == "" && en == "" && ko == "" && sortRaw == "" && statusRaw == "" && remark == "" {
			continue
		}
		rowNum := i + 1
		result.Total++
		sortVal := 0
		if sortRaw != "" {
			n, serr := strconv.Atoi(sortRaw)
			if serr != nil {
				result.Errors = append(result.Errors, ImportError{Row: rowNum, Reason: "排序必须为整数"})
				continue
			}
			sortVal = n
		}
		status := models.AdminStatusEnabled
		switch strings.ToUpper(statusRaw) {
		case "", "Y", "启用", "1", "TRUE":
			status = models.AdminStatusEnabled
		case "N", "停用", "禁用", "0", "FALSE":
			status = models.AdminStatusDisabled
		default:
			result.Errors = append(result.Errors, ImportError{Row: rowNum, Reason: "状态取值无效（应为 Y/N）"})
			continue
		}
		labelI18n := map[string]string{}
		if en != "" {
			labelI18n["en"] = en
		}
		if ko != "" {
			labelI18n["ko"] = ko
		}
		_, aerr := s.createItem(ctx, ItemInput{
			DictType:  dictType,
			Label:     label,
			LabelI18n: labelI18n,
			ItemValue: value,
			Sort:      sortVal,
			Status:    status,
			Remark:    remark,
		})
		if aerr != nil {
			reason := aerr.Message
			if reason == "" {
				reason = "导入失败"
			}
			result.Errors = append(result.Errors, ImportError{Row: rowNum, Reason: reason})
			continue
		}
		result.Success++
	}
	return result, nil
}
