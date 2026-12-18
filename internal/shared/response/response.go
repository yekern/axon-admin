// Package response 存放跨业务域复用的响应载荷类型。
package response

// IDResult 是新增/更新接口返回的资源 ID。
type IDResult struct {
	ID string `json:"id"`
}
