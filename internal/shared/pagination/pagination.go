// Package pagination 复用框架分页常量做统一页参数归一化。
package pagination

import "github.com/yekern/axon/database"

// Normalize 将页参数收敛到框架默认值与上限。
func Normalize(q database.Query) (page, pageSize int) {
	page, pageSize = q.Page, q.PageSize
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = database.DefaultPageSize
	}
	if pageSize > database.MaxPageSize {
		pageSize = database.MaxPageSize
	}
	return page, pageSize
}
