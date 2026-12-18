// Package dict 实现数据字典类型/条目管理、导入模板与 xlsx 批量导入。
package dict

import (
	"regexp"

	"github.com/yekern/axon/database"
)

var dictTypeKeyRe = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)

// TypeItem 是字典类型列表项。
type TypeItem struct {
	ID        string            `json:"id"`
	TypeKey   string            `json:"type_key"`
	Name      string            `json:"name"`
	NameI18n  map[string]string `json:"name_i18n"`
	Remark    string            `json:"remark"`
	Status    string            `json:"status"`
	CreatedAt int64             `json:"created_at"`
	UpdatedAt int64             `json:"updated_at"`
}

// TypeQuery 是字典类型查询条件。
type TypeQuery struct {
	database.Query
	Keyword string
}

// TypeInput 是字典类型新增/编辑入参。
type TypeInput struct {
	ID       uint64
	TypeKey  string
	Name     string
	NameI18n map[string]string
	Remark   string
	Status   string
}

// Item 是字典条目列表项。
type Item struct {
	ID        string            `json:"id"`
	DictType  string            `json:"dict_type"`
	Label     string            `json:"label"`
	LabelI18n map[string]string `json:"label_i18n"`
	ItemValue string            `json:"item_value"`
	Sort      int               `json:"sort"`
	Status    string            `json:"status"`
	Remark    string            `json:"remark"`
	CreatedAt int64             `json:"created_at"`
	UpdatedAt int64             `json:"updated_at"`
}

// ItemQuery 是字典条目查询条件。
type ItemQuery struct {
	database.Query
	DictType string
	Keyword  string
	Status   string
}

// ItemInput 是字典条目新增/编辑入参。
type ItemInput struct {
	ID        uint64
	DictType  string
	Label     string
	LabelI18n map[string]string
	ItemValue string
	Sort      int
	Status    string
	Remark    string
}

// ImportError 是导入失败行。
type ImportError struct {
	Row    int    `json:"row"`
	Reason string `json:"reason"`
}

// ImportResult 是批量导入回执。
type ImportResult struct {
	Total   int           `json:"total"`
	Success int           `json:"success"`
	Errors  []ImportError `json:"errors"`
}
