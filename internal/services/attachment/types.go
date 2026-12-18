// Package attachment 实现跨端附件/文件管理:上传、分片、秒传、回收站、导出与文件访问。
package attachment

import (
	"time"

	"github.com/yekern/axon/database"
)

const privateURLTTL = 30 * time.Minute

var (
	imageExts   = []string{".jpg", ".jpeg", ".png", ".gif", ".webp", ".svg", ".bmp", ".ico"}
	videoExts   = []string{".mp4", ".mov", ".avi", ".mkv", ".webm", ".flv", ".m4v"}
	archiveExts = []string{".zip", ".rar", ".7z", ".tar", ".gz", ".tgz", ".bz2", ".xz"}
)

// Item 是附件管理/上传接口返回的附件 DTO。
type Item struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Module     string `json:"module"`
	URL        string `json:"url"`
	Size       int64  `json:"size"`
	MimeType   string `json:"mime_type"`
	Storage    string `json:"storage"`
	Visibility string `json:"visibility"`
	Source     string `json:"source"`
	CreatedAt  int64  `json:"created_at"`
	Width      int    `json:"width"`
	Height     int    `json:"height"`
	ThumbURL   string `json:"thumb_url"`
	PreviewURL string `json:"preview_url"`
}

// PageQuery 是附件列表/导出筛选条件。
type PageQuery struct {
	database.Query
	Keyword   string
	Module    string
	Storage   string
	Source    string
	MediaType string
	Trashed   bool
	StartAt   int64
	EndAt     int64
}

// ChunkResult 是分片上传进度结果。
type ChunkResult struct {
	Received int `json:"received"`
	Total    int `json:"total"`
}

// DeleteResult 是删除到回收站的结果。
type DeleteResult struct {
	Deleted int64 `json:"deleted"`
}

// RestoreResult 是回收站恢复结果。
type RestoreResult struct {
	Restored int64 `json:"restored"`
}

// PurgeResult 是彻底删除结果。
type PurgeResult struct {
	Purged int64 `json:"purged"`
}

// AbortResult 是中止上传/直传结果。
type AbortResult struct {
	Aborted bool `json:"aborted"`
}

// UploadConfig 是服务端上传策略(GET /attachment/upload-config)。
type UploadConfig struct {
	MaxSize      int64    `json:"max_size"`
	ChunkSize    int64    `json:"chunk_size"`
	MaxChunks    int      `json:"max_chunks"`
	AllowedTypes []string `json:"allowed_types"`
	DirectUpload bool     `json:"direct_upload"`
}

// DirectInitResult 是秒传/直传初始化结果；本地存储不支持直传时返回 mode=proxy。
type DirectInitResult struct {
	Mode       string `json:"mode"`
	ID         string `json:"id,omitempty"`
	URL        string `json:"url,omitempty"`
	ThumbURL   string `json:"thumb_url,omitempty"`
	PreviewURL string `json:"preview_url,omitempty"`
	Width      int    `json:"width,omitempty"`
	Height     int    `json:"height,omitempty"`
}
