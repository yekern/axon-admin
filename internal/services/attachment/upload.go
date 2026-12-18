package attachment

import (
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/yekern/axon/filesystem"
	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/support"

	"axon-admin/internal/models"
	"axon-admin/internal/shared"
)

// DirectInit 是直传/秒传初始化:命中同模块同内容哈希时直接复用已有附件,否则返回 proxy。
func (s *Service) DirectInit(ctx context.Context, identity *support.Identity, filename string, size int64, hash, module string) (*DirectInitResult, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	uploaderID := currentUID(identity)
	module = strings.TrimSpace(module)
	if aerr := validateModule(module); aerr != nil {
		return nil, aerr
	}
	p, aerr := s.currentPolicy(ctx)
	if aerr != nil {
		return nil, aerr
	}
	if _, _, aerr := validatePolicyMeta(p, filename, size); aerr != nil {
		return nil, aerr
	}
	hash = strings.ToLower(strings.TrimSpace(hash))
	if hash != "" {
		var row models.SysAttachment
		err := s.repo.DB().WithContext(ctx).
			Where("hash = ? AND module = ? AND deleted_at IS NULL AND (visibility = ? OR uploader_id = ?)",
				hash, module, models.AttachmentVisibilityPublic, uploaderID).
			Order("created_at ASC").First(&row).Error
		if err == nil {
			it := s.itemFromModel(ctx, &row, time.Now())
			return &DirectInitResult{
				Mode: "reuse", ID: it.ID, URL: it.URL,
				ThumbURL: it.ThumbURL, PreviewURL: it.PreviewURL,
				Width: it.Width, Height: it.Height,
			}, nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, shared.Internal(err)
		}
	}
	return &DirectInitResult{Mode: "proxy"}, nil
}

// DirectComplete 在当前实现仅支持服务端代理上传,直传完成后不会走到这里。
func (s *Service) DirectComplete(ctx context.Context, identity *support.Identity, ticket string) *axonhttp.Error {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return aerr
	}
	return shared.BadRequest("当前存储不支持直传")
}

// DirectAbort 清理直传票据(当前无直传对象,幂等成功)。
func (s *Service) DirectAbort(ctx context.Context, identity *support.Identity, ticket string) *axonhttp.Error {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return aerr
	}
	return nil
}

func tempUploadDir() string { return filepath.Join("storage", "tmp", "uploads") }

func createUploadTemp() (*os.File, error) {
	if err := os.MkdirAll(tempUploadDir(), 0o755); err != nil {
		return nil, err
	}
	return os.CreateTemp(tempUploadDir(), "upload-*")
}

// Upload 处理服务端单文件上传(≤ chunk_size 的直传代理路径)。
func (s *Service) Upload(ctx context.Context, identity *support.Identity, filename string, size int64, module string, r io.Reader) (*Item, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	module = strings.TrimSpace(module)
	if aerr := validateModule(module); aerr != nil {
		return nil, aerr
	}
	p, aerr := s.currentPolicy(ctx)
	if aerr != nil {
		return nil, aerr
	}
	cleanName, ext, aerr := validatePolicyMeta(p, filename, size)
	if aerr != nil {
		return nil, aerr
	}
	if aerr := s.checkRateLimit(ctx, identity, p); aerr != nil {
		return nil, aerr
	}
	tmp, err := createUploadTemp()
	if err != nil {
		return nil, shared.Internal(err)
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)

	shaH := sha256.New()
	md5H := md5.New()
	written, err := io.Copy(io.MultiWriter(tmp, shaH, md5H), r)
	closeErr := tmp.Close()
	if err != nil || closeErr != nil {
		return nil, shared.Internal(errors.Join(err, closeErr))
	}
	if written != size {
		return nil, shared.BadRequest("文件上传不完整")
	}
	head, err := readHead(tmpPath)
	if err != nil {
		return nil, shared.Internal(err)
	}
	if aerr := validateContent(ext, head); aerr != nil {
		return nil, aerr
	}
	hash := hex.EncodeToString(shaH.Sum(nil))
	if existing, err := s.findExisting(ctx, hash, module, currentUID(identity)); err != nil {
		return nil, shared.Internal(err)
	} else if existing != nil {
		it := s.itemFromModel(ctx, existing, time.Now())
		return &it, nil
	}
	if aerr := s.checkDailyQuota(ctx, identity, written, p); aerr != nil {
		return nil, aerr
	}
	return s.saveAttachment(ctx, identity, tmpPath, cleanName, module, written, ext, hash, hex.EncodeToString(md5H.Sum(nil)), p)
}

func (s *Service) findExisting(ctx context.Context, hash, module string, uploaderID uint64) (*models.SysAttachment, error) {
	if hash == "" {
		return nil, nil
	}
	var row models.SysAttachment
	err := s.repo.DB().WithContext(ctx).
		Where("hash = ? AND module = ? AND deleted_at IS NULL AND (visibility = ? OR uploader_id = ?)",
			hash, module, models.AttachmentVisibilityPublic, uploaderID).
		Order("created_at ASC").First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (s *Service) saveAttachment(ctx context.Context, identity *support.Identity, tempPath, cleanName, module string, size int64, ext, hash, md5hex string, p uploadPolicy) (*Item, *axonhttp.Error) {
	now := time.Now()
	dir := now.Format("20060102")
	if module != "" {
		dir = module + "/" + dir
	}
	key := dir + "/" + md5hex + ext
	var disk filesystem.Storage
	var driverName string
	var channelID uint64
	var privateBucket bool
	if s.channels != nil {
		d, drv, cid, priv, derr := s.channels.OpenDefaultStorage(ctx)
		if derr != nil {
			return nil, shared.Internal(derr)
		}
		disk, driverName, channelID, privateBucket = d, drv, cid, priv
	}
	if disk == nil {
		if s.app == nil || s.app.Filesystem() == nil {
			return nil, shared.Internal(errors.New("attachment: filesystem unavailable"))
		}
		disk = s.app.Filesystem().Default()
		driverName = s.storageName()
	}
	if driverName == "" {
		driverName = "local"
	}
	f, err := os.Open(tempPath)
	if err != nil {
		return nil, shared.Internal(err)
	}
	err = disk.Put(ctx, key, f, size)
	_ = f.Close()
	if err != nil {
		return nil, shared.Internal(err)
	}
	width, height, thumbKey, previewKey := 0, 0, "", ""
	switch ext {
	case ".jpg", ".jpeg", ".png", ".gif", ".webp":
		width, height = imageDimensions(tempPath)
		thumbKey, previewKey = s.generateVariants(ctx, disk, tempPath, dir, md5hex, ext, p.settings)
	}
	visibility := models.AttachmentVisibilityPublic
	if privateBucket {
		visibility = models.AttachmentVisibilityPrivate
	}
	row := models.SysAttachment{
		Name:       cleanName,
		Module:     module,
		Storage:    driverName,
		ObjectKey:  key,
		ChannelId:  channelID,
		Hash:       hash,
		Size:       size,
		MimeType:   ext,
		Visibility: visibility,
		Source:     models.AttachmentSourceAdmin,
		UploaderId: currentUID(identity),
		Width:      width,
		Height:     height,
		ThumbKey:   thumbKey,
		PreviewKey: previewKey,
	}
	if err := s.repo.Create(ctx, &row); err != nil {
		for _, k := range []string{key, thumbKey, previewKey} {
			if k != "" {
				_ = s.deleteObject(ctx, k, channelID)
			}
		}
		return nil, shared.Internal(err)
	}
	it := s.itemFromModel(ctx, &row, now)
	return &it, nil
}
