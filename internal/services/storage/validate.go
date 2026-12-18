// Package storage 管理存储渠道(local/qiniu/oss/cos/minio):凭据加密、默认渠道与动态存储驱动。
package storage

import (
	"context"
	"strconv"
	"strings"
	"unicode/utf8"

	axonhttp "github.com/yekern/axon/http"

	"axon-admin/internal/models"
	"axon-admin/internal/shared"
)

func (s *Service) normalizeInput(in SaveInput, existing *models.SysStorageChannel, isCreate bool) (SaveInput, string, *axonhttp.Error) {
	in.Name = strings.TrimSpace(in.Name)
	in.Driver = strings.ToLower(strings.TrimSpace(in.Driver))
	in.BaseURL = strings.TrimRight(strings.TrimSpace(in.BaseURL), "/")
	in.Endpoint = strings.TrimSpace(in.Endpoint)
	in.Region = strings.TrimSpace(in.Region)
	in.AccessKey = strings.TrimSpace(in.AccessKey)
	in.SecretKey = strings.TrimSpace(in.SecretKey)
	in.Bucket = strings.TrimSpace(in.Bucket)
	in.IsDefault = strings.ToUpper(strings.TrimSpace(in.IsDefault))
	in.Status = strings.ToUpper(strings.TrimSpace(in.Status))
	in.Remark = strings.TrimSpace(in.Remark)
	if in.Status == "" {
		in.Status = "Y"
	}
	if in.IsDefault == "" {
		if !isCreate && existing != nil && existing.IsDefault != "" {
			in.IsDefault = existing.IsDefault
		} else {
			in.IsDefault = "N"
		}
	}
	if in.IsDefault != "Y" && in.IsDefault != "N" {
		return in, "", shared.BadRequest("默认渠道取值无效")
	}
	if in.Status != "Y" && in.Status != "N" {
		return in, "", shared.BadRequest("渠道状态取值无效")
	}
	switch {
	case in.Name == "":
		return in, "", shared.BadRequest("请输入渠道名称")
	case utf8.RuneCountInString(in.Name) > 64:
		return in, "", shared.BadRequest("渠道名称不能超过 64 个字符")
	case in.Driver == "":
		return in, "", shared.BadRequest("请选择驱动类型")
	case utf8.RuneCountInString(in.Remark) > 255:
		return in, "", shared.BadRequest("备注不能超过 255 个字符")
	}
	if _, ok := driverNames[in.Driver]; !ok {
		return in, "", shared.BadRequest("不支持的驱动类型")
	}
	if in.Driver == models.StorageDriverLocal {
		in.BaseURL, in.Endpoint, in.Region, in.AccessKey, in.SecretKey, in.Bucket = "", "", "", "", "", ""
		in.PrivateBucket = false
		return in, "", nil
	}
	switch {
	case in.BaseURL == "":
		return in, "", shared.BadRequest("请输入访问域名")
	case utf8.RuneCountInString(in.BaseURL) > 512:
		return in, "", shared.BadRequest("访问域名过长")
	case len(in.Endpoint) > 512 || len(in.Region) > 64 || len(in.AccessKey) > 128 || len(in.SecretKey) > 512 || len(in.Bucket) > 128:
		return in, "", shared.BadRequest("渠道配置字段过长")
	}
	switch in.Driver {
	case models.StorageDriverQiniu:
		if in.AccessKey == "" || in.Bucket == "" {
			return in, "", shared.BadRequest("请填写 AccessKey 与 Bucket")
		}
	case models.StorageDriverOSS:
		if in.AccessKey == "" || in.Bucket == "" {
			return in, "", shared.BadRequest("请填写 AccessKey 与 Bucket")
		}
		if in.Endpoint == "" && in.Region == "" {
			return in, "", shared.BadRequest("请填写 Endpoint 或 Region")
		}
	case models.StorageDriverCOS:
		if in.Region == "" || in.AccessKey == "" || in.Bucket == "" {
			return in, "", shared.BadRequest("请填写地域、AccessKey 与 Bucket")
		}
	case models.StorageDriverMinio:
		if in.Endpoint == "" || in.AccessKey == "" || in.Bucket == "" {
			return in, "", shared.BadRequest("请填写上传端点、AccessKey 与 Bucket")
		}
	}
	if in.SecretKey == "" && (isCreate || existing == nil || existing.Driver != in.Driver) {
		return in, "", shared.BadRequest("请输入 SecretKey")
	}
	return in, in.SecretKey, nil
}

func (s *Service) ensureNameUnique(ctx context.Context, name string, excludeID uint64) *axonhttp.Error {
	var count int64
	q := s.repo.DB().WithContext(ctx).Model(&models.SysStorageChannel{}).Where("name = ?", name)
	if excludeID != 0 {
		q = q.Where("id <> ?", excludeID)
	}
	if err := q.Count(&count).Error; err != nil {
		return shared.Internal(err)
	}
	if count > 0 {
		return shared.BadRequest("渠道名称已存在")
	}
	return nil
}

func parseID(raw string) (uint64, *axonhttp.Error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, shared.BadRequest("缺少渠道 ID")
	}
	id, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || id == 0 {
		return 0, shared.BadRequest("无效的渠道 ID")
	}
	return id, nil

}
