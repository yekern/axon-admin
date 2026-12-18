package user

import (
	"strings"
	"time"

	"axon-admin/internal/shared/xlsx"
)

// buildUsersXLSX 生成单工作表用户导出 xlsx。
func buildUsersXLSX(items []Item) ([]byte, error) {
	rows := make([][]string, 0, len(items)+1)
	rows = append(rows, []string{"ID", "用户名", "昵称", "邮箱", "手机号", "部门", "岗位", "角色", "状态", "有效期", "创建时间"})
	for i := range items {
		it := &items[i]
		status := "停用"
		if it.Status == "Y" {
			status = "启用"
		}
		validity := "永久"
		if it.ExpiresAt > 0 {
			validity = time.Unix(it.ExpiresAt, 0).Format("2006-01-02 15:04:05")
		}
		created := ""
		if it.CreatedAt > 0 {
			created = time.Unix(it.CreatedAt, 0).Format("2006-01-02 15:04:05")
		}
		rows = append(rows, []string{
			it.ID,
			it.Username,
			it.Nickname,
			it.Email,
			it.Mobile,
			strings.Join(it.DeptNames, " / "),
			strings.Join(it.PostNames, " / "),
			strings.Join(it.Roles, " / "),
			status,
			validity,
			created,
		})
	}
	return xlsx.Build("users", rows)
}
