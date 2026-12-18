// Package attachment 实现跨端附件/文件管理:上传、分片、秒传、回收站、导出与文件访问。
package attachment

import (
	"context"
	"errors"
	"mime"
	"path"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/yekern/axon"
	"github.com/yekern/axon/database"
	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/support"

	"axon-admin/internal/models"
	"axon-admin/internal/repositories"
	"axon-admin/internal/services/rbac"
	storagesvc "axon-admin/internal/services/storage"
	"axon-admin/internal/services/sysconfig"
	"axon-admin/internal/shared"
	"axon-admin/internal/shared/pagination"
	"axon-admin/internal/shared/xlsx"
)

// Service 负责附件管理、上传策略与对象存储访问。
type Service struct {
	app      *axon.Application
	repo     *repositories.SysAttachmentRepository
	cfg      *sysconfig.Service
	channels *storagesvc.Service
}

// NewService 构造 Service。
func NewService(app *axon.Application) *Service {
	return &Service{
		app:      app,
		repo:     repositories.NewSysAttachmentRepository(app),
		cfg:      sysconfig.NewService(app),
		channels: storagesvc.NewService(app),
	}
}

func (s *Service) access(ctx context.Context, identity *support.Identity) (*rbac.Access, *axonhttp.Error) {
	return rbac.AccessFor(ctx, s.repo.DB(), s.app.Cache(), identity)
}

func currentUID(identity *support.Identity) uint64 {
	if identity == nil {
		return 0
	}
	id, _ := strconv.ParseUint(identity.UserID, 10, 64)
	return id
}

// Page 返回附件分页列表(支持筛选、媒体类型与回收站)。
func (s *Service) Page(ctx context.Context, identity *support.Identity, q PageQuery) (*database.ListResult[Item], *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	page, pageSize := pagination.Normalize(q.Query)
	countDB := s.filteredQuery(ctx, q)
	var total int64
	if err := countDB.Count(&total).Error; err != nil {
		return nil, shared.Internal(err)
	}
	dataDB := s.filteredQuery(ctx, q)
	var rows []models.SysAttachment
	if err := dataDB.Order("created_at DESC, id DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).Find(&rows).Error; err != nil {
		return nil, shared.Internal(err)
	}
	items := make([]Item, 0, len(rows))
	now := time.Now()
	for i := range rows {
		items = append(items, s.itemFromModel(ctx, &rows[i], now))
	}
	return &database.ListResult[Item]{Items: items, Total: total, Page: page, PageSize: pageSize}, nil
}

func (s *Service) filteredQuery(ctx context.Context, q PageQuery) *gorm.DB {
	db := s.repo.DB().WithContext(ctx).Unscoped().Model(&models.SysAttachment{})
	if q.Trashed {
		db = db.Where("deleted_at IS NOT NULL")
	} else {
		db = db.Where("deleted_at IS NULL")
	}
	if kw := strings.TrimSpace(q.Keyword); kw != "" {
		db = db.Where("name LIKE ?", "%"+kw+"%")
	}
	if v := strings.TrimSpace(q.Module); v != "" {
		db = db.Where("module = ?", v)
	}
	if v := strings.TrimSpace(q.Storage); v != "" {
		db = db.Where("storage = ?", v)
	}
	if v := strings.TrimSpace(q.Source); v != "" {
		db = db.Where("source = ?", v)
	}
	if q.StartAt > 0 {
		db = db.Where("created_at >= ?", time.Unix(q.StartAt, 0))
	}
	if q.EndAt > 0 {
		db = db.Where("created_at <= ?", time.Unix(q.EndAt, 0))
	}
	switch strings.ToLower(strings.TrimSpace(q.MediaType)) {
	case "image":
		db = db.Where("mime_type IN ?", imageExts)
	case "video":
		db = db.Where("mime_type IN ?", videoExts)
	case "archive":
		db = db.Where("mime_type IN ?", archiveExts)
	case "file":
		excluded := make([]string, 0, len(imageExts)+len(videoExts)+len(archiveExts))
		excluded = append(excluded, imageExts...)
		excluded = append(excluded, videoExts...)
		excluded = append(excluded, archiveExts...)
		db = db.Where("mime_type NOT IN ?", excluded)
	}
	return db
}

// Modules 返回出现过附件的业务模块列表。
func (s *Service) Modules(ctx context.Context, identity *support.Identity) ([]string, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	var modules []string
	if err := s.repo.DB().WithContext(ctx).Model(&models.SysAttachment{}).
		Where("module <> ''").Distinct("module").Order("module ASC").Pluck("module", &modules).Error; err != nil {
		return nil, shared.Internal(err)
	}
	if modules == nil {
		modules = []string{}
	}
	return modules, nil
}

// Get 返回单个有效附件详情(attachment/url)。
func (s *Service) Get(ctx context.Context, identity *support.Identity, id string) (*Item, *axonhttp.Error) {
	access, aerr := s.access(ctx, identity)
	if aerr != nil {
		return nil, aerr
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, shared.BadRequest("缺少附件 ID")
	}
	var row models.SysAttachment
	if err := s.repo.FirstByID(ctx, id, &row); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, axonhttp.ErrNotFound
		}
		return nil, shared.Internal(err)
	}
	if row.Visibility == models.AttachmentVisibilityPrivate &&
		!hasAttachmentPermission(access, "attachment:list") &&
		row.UploaderId != currentUID(identity) {
		return nil, axonhttp.ErrNotFound
	}
	item := s.itemFromModel(ctx, &row, time.Now())
	return &item, nil
}

func hasAttachmentPermission(access *rbac.Access, code string) bool {
	if access == nil {
		return false
	}
	if access.IsSuper {
		return true
	}
	for _, p := range access.PermissionCodes {
		if p == code {
			return true
		}
	}
	return false
}

// Delete 将附件移入回收站(软删)。
func (s *Service) Delete(ctx context.Context, identity *support.Identity, ids []string) (int64, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return 0, aerr
	}
	ids = cleanIDs(ids)
	if len(ids) == 0 {
		return 0, shared.BadRequest("请选择附件")
	}
	res := s.repo.DB().WithContext(ctx).Where("id IN ?", ids).Delete(&models.SysAttachment{})
	if res.Error != nil {
		return 0, shared.Internal(res.Error)
	}
	return res.RowsAffected, nil
}

// Restore 从回收站恢复附件。
func (s *Service) Restore(ctx context.Context, identity *support.Identity, ids []string) (int64, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return 0, aerr
	}
	ids = cleanIDs(ids)
	if len(ids) == 0 {
		return 0, shared.BadRequest("请选择附件")
	}
	res := s.repo.DB().WithContext(ctx).Unscoped().Model(&models.SysAttachment{}).
		Where("id IN ? AND deleted_at IS NOT NULL", ids).Update("deleted_at", nil)
	if res.Error != nil {
		return 0, shared.Internal(res.Error)
	}
	return res.RowsAffected, nil
}

// Purge 彻底删除回收站附件:先删对象文件,再物理删除记录。
func (s *Service) Purge(ctx context.Context, identity *support.Identity, ids []string) (int64, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return 0, aerr
	}
	ids = cleanIDs(ids)
	if len(ids) == 0 {
		return 0, shared.BadRequest("请选择附件")
	}
	var rows []models.SysAttachment
	if err := s.repo.DB().WithContext(ctx).Unscoped().Model(&models.SysAttachment{}).
		Where("id IN ? AND deleted_at IS NOT NULL", ids).Find(&rows).Error; err != nil {
		return 0, shared.Internal(err)
	}
	for i := range rows {
		for _, key := range []string{rows[i].ObjectKey, rows[i].ThumbKey, rows[i].PreviewKey} {
			if key == "" {
				continue
			}
			if err := s.deleteObject(ctx, key, rows[i].ChannelId); err != nil {
				return 0, shared.Internal(err)
			}
		}
	}
	res := s.repo.DB().WithContext(ctx).Unscoped().
		Where("id IN ? AND deleted_at IS NOT NULL", ids).Delete(&models.SysAttachment{})
	if res.Error != nil {
		return 0, shared.Internal(res.Error)
	}
	return res.RowsAffected, nil
}

// Export 按当前筛选条件导出附件 xlsx(忽略分页)。
func (s *Service) Export(ctx context.Context, identity *support.Identity, q PageQuery) ([]byte, string, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, "", aerr
	}
	var rows []models.SysAttachment
	if err := s.filteredQuery(ctx, q).Order("created_at DESC, id DESC").Find(&rows).Error; err != nil {
		return nil, "", shared.Internal(err)
	}
	sheet := make([][]string, 0, len(rows)+1)
	sheet = append(sheet, []string{"ID", "文件名", "存储文件名", "业务模块", "来源", "存储渠道", "大小(字节)", "类型", "可见性", "上传时间"})
	for i := range rows {
		r := &rows[i]
		sheet = append(sheet, []string{
			r.ID,
			r.Name,
			path.Base(r.ObjectKey),
			r.Module,
			r.Source,
			r.Storage,
			strconv.FormatInt(r.Size, 10),
			r.MimeType,
			r.Visibility,
			r.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	data, err := xlsx.Build("attachments", sheet)
	if err != nil {
		return nil, "", shared.Internal(err)
	}
	return data, "附件列表.xlsx", nil
}

// UploadConfig 返回上传策略(大小/分片/白名单/直传能力)。
func (s *Service) UploadConfig(ctx context.Context, identity *support.Identity) (*UploadConfig, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	p, aerr := s.currentPolicy(ctx)
	if aerr != nil {
		return nil, aerr
	}
	allowed := p.allowed
	if allowed == nil {
		allowed = []string{}
	}
	return &UploadConfig{
		MaxSize:      p.maxSize,
		ChunkSize:    p.chunkSize,
		MaxChunks:    p.maxChunks,
		AllowedTypes: allowed,
		DirectUpload: false,
	}, nil
}

func contentTypeForExt(ext string) string {
	ext = strings.ToLower(strings.TrimSpace(ext))
	switch ext {
	case ".webp":
		return "image/webp"
	case ".ico":
		return "image/x-icon"
	case ".svg":
		return "image/svg+xml"
	case ".md":
		return "text/markdown; charset=utf-8"
	case ".txt":
		return "text/plain; charset=utf-8"
	}
	if ct := mime.TypeByExtension(ext); ct != "" {
		return ct
	}
	return "application/octet-stream"
}

func cleanIDs(ids []string) []string {
	seen := make(map[string]bool, len(ids))
	out := make([]string, 0, len(ids))
	for _, raw := range ids {
		id := strings.TrimSpace(raw)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}
