// Package attachment 实现跨端附件/文件管理:上传、分片、秒传、回收站、导出与文件访问。
package attachment

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/yekern/axon/filesystem"
	axonhttp "github.com/yekern/axon/http"

	"axon-admin/internal/models"
	"axon-admin/internal/shared"
)

func (s *Service) baseURL() string {
	if s.app == nil || s.app.Config() == nil {
		return ""
	}
	return strings.TrimRight(strings.TrimSpace(s.app.Config().App.URL), "/")
}

func (s *Service) storageName() string {
	if s.app != nil && s.app.Config() != nil && s.app.Config().Storage.Default != "" {
		return s.app.Config().Storage.Default
	}
	return "local"
}

func (s *Service) itemFromModel(ctx context.Context, row *models.SysAttachment, now time.Time) Item {
	it := Item{
		ID:         row.ID,
		Name:       row.Name,
		Module:     row.Module,
		URL:        s.fileURL(ctx, row, "", now),
		Size:       row.Size,
		MimeType:   row.MimeType,
		Storage:    row.Storage,
		Visibility: row.Visibility,
		Source:     row.Source,
		CreatedAt:  row.CreatedAt.Unix(),
		Width:      row.Width,
		Height:     row.Height,
	}
	if row.ThumbKey != "" {
		it.ThumbURL = s.fileURL(ctx, row, "thumb", now)
	}
	if row.PreviewKey != "" {
		it.PreviewURL = s.fileURL(ctx, row, "preview", now)
	}
	return it
}

func (s *Service) fileURL(ctx context.Context, row *models.SysAttachment, variant string, now time.Time) string {
	key := row.ObjectKey
	v := ""
	switch variant {
	case "thumb":
		key = row.ThumbKey
		v = "thumb"
	case "preview":
		key = row.PreviewKey
		v = "preview"
	}
	if key == "" {
		return ""
	}
	var ch *models.SysStorageChannel
	if row.ChannelId != 0 && s.channels != nil {
		if c, err := s.channels.ChannelByIDUnscoped(ctx, row.ChannelId); err == nil {
			ch = c
		}
	}
	if ch != nil && ch.Driver != models.StorageDriverLocal && strings.TrimSpace(ch.BaseURL) != "" {
		if row.Visibility == models.AttachmentVisibilityPrivate {
			if disk, err := s.channels.OpenStorage(ch); err == nil {
				if signed, serr := disk.SignedURL(ctx, key, privateURLTTL); serr == nil && signed != "" {
					return signed
				}
			}
		} else {
			return strings.TrimRight(ch.BaseURL, "/") + "/" + strings.TrimLeft(key, "/")
		}
	}
	base := s.baseURL()
	if row.Visibility == models.AttachmentVisibilityPrivate {
		exp := now.Add(privateURLTTL).Unix()
		sig := s.signPrivate(row.ID, v, exp)
		u := base + "/files/" + url.PathEscape(row.ID) + "?exp=" + strconv.FormatInt(exp, 10) + "&sig=" + sig
		if v != "" {
			u += "&variant=" + v
		}
		return u
	}
	return base + "/storage/" + url.PathEscape(row.ID) + "/" + url.PathEscape(path.Base(key))
}

func (s *Service) signPrivate(id, variant string, exp int64) string {
	secret := ""
	if s.app != nil && s.app.Config() != nil {
		secret = s.app.Config().App.Key
	}
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(fmt.Sprintf("%s|%s|%d", id, variant, exp)))
	return hex.EncodeToString(mac.Sum(nil))
}

func (s *Service) verifyPrivate(id, variant, expRaw, sig string) *axonhttp.Error {
	if variant != "" && variant != "thumb" && variant != "preview" {
		return axonhttp.ErrForbidden
	}
	exp, err := strconv.ParseInt(expRaw, 10, 64)
	if err != nil || exp <= time.Now().Unix() {
		return axonhttp.ErrForbidden
	}
	want := s.signPrivate(id, variant, exp)
	if !hmac.Equal([]byte(want), []byte(sig)) {
		return axonhttp.ErrForbidden
	}
	return nil
}

// ResolveURL 供站点品牌/客户端配置等域解析素材附件访问地址。
func (s *Service) ResolveURL(ctx context.Context, id, variant string) (string, bool) {
	id = strings.TrimSpace(id)
	if id == "" {
		return "", false
	}
	var row models.SysAttachment
	if err := s.repo.FirstByID(ctx, id, &row); err != nil {
		return "", false
	}
	u := s.fileURL(ctx, &row, variant, time.Now())
	return u, u != ""
}

// OpenPublic 打开公开附件或其派生图(按 URL 末段文件名匹配 original/thumb/preview)。
func (s *Service) OpenPublic(ctx context.Context, id, name string) (io.ReadCloser, string, time.Time, *axonhttp.Error) {
	var row models.SysAttachment
	if err := s.repo.FirstByID(ctx, strings.TrimSpace(id), &row); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, "", time.Time{}, axonhttp.ErrNotFound
		}
		return nil, "", time.Time{}, shared.Internal(err)
	}
	if row.Visibility == models.AttachmentVisibilityPrivate {
		return nil, "", time.Time{}, axonhttp.ErrNotFound
	}
	key := ""
	switch {
	case name == path.Base(row.ObjectKey):
		key = row.ObjectKey
	case row.ThumbKey != "" && name == path.Base(row.ThumbKey):
		key = row.ThumbKey
	case row.PreviewKey != "" && name == path.Base(row.PreviewKey):
		key = row.PreviewKey
	default:
		return nil, "", time.Time{}, axonhttp.ErrNotFound
	}
	rc, err := s.openObject(ctx, key, row.ChannelId)
	if err != nil {
		if errors.Is(err, filesystem.ErrNotFound) {
			return nil, "", time.Time{}, axonhttp.ErrNotFound
		}
		return nil, "", time.Time{}, shared.Internal(err)
	}
	return rc, contentTypeForExt(row.MimeType), row.UpdatedAt, nil
}

// OpenPrivate 校验临时签名并打开私有附件。
func (s *Service) OpenPrivate(ctx context.Context, id, exp, sig, variant string) (io.ReadCloser, string, time.Time, *axonhttp.Error) {
	id = strings.TrimSpace(id)
	if aerr := s.verifyPrivate(id, variant, exp, sig); aerr != nil {
		return nil, "", time.Time{}, aerr
	}
	var row models.SysAttachment
	if err := s.repo.FirstByID(ctx, id, &row); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, "", time.Time{}, axonhttp.ErrNotFound
		}
		return nil, "", time.Time{}, shared.Internal(err)
	}
	key := row.ObjectKey
	switch variant {
	case "thumb":
		key = row.ThumbKey
	case "preview":
		key = row.PreviewKey
	}
	if key == "" {
		return nil, "", time.Time{}, axonhttp.ErrNotFound
	}
	rc, err := s.openObject(ctx, key, row.ChannelId)
	if err != nil {
		if errors.Is(err, filesystem.ErrNotFound) {
			return nil, "", time.Time{}, axonhttp.ErrNotFound
		}
		return nil, "", time.Time{}, shared.Internal(err)
	}
	return rc, contentTypeForExt(row.MimeType), row.UpdatedAt, nil
}

func (s *Service) openObject(ctx context.Context, key string, channelID uint64) (io.ReadCloser, error) {
	var disk filesystem.Storage
	var err error
	if s.channels != nil {
		disk, err = s.channels.OpenStorageByID(ctx, channelID)
	} else if s.app != nil && s.app.Filesystem() != nil {
		disk = s.app.Filesystem().Default()
	} else {
		err = errors.New("attachment: filesystem unavailable")
	}
	if err != nil {
		return nil, err
	}
	if disk == nil {
		return nil, errors.New("attachment: filesystem unavailable")
	}
	return disk.Get(ctx, key)
}

func (s *Service) deleteObject(ctx context.Context, key string, channelID uint64) error {
	var disk filesystem.Storage
	var err error
	if s.channels != nil {
		disk, err = s.channels.OpenStorageByID(ctx, channelID)
	} else if s.app != nil && s.app.Filesystem() != nil {
		disk = s.app.Filesystem().Default()
	} else {
		err = errors.New("attachment: filesystem unavailable")
	}
	if err != nil {
		return err
	}
	if disk == nil {
		return errors.New("attachment: filesystem unavailable")
	}
	err = disk.Delete(ctx, key)
	if err != nil && !errors.Is(err, filesystem.ErrNotFound) {
		return err
	}
	return nil
}
