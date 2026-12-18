package models

import "github.com/yekern/axon/database"

const (
	AttachmentVisibilityPublic  = "public"
	AttachmentVisibilityPrivate = "private"
	AttachmentSourceAdmin       = "admin"
	AttachmentSourceMember      = "member"
)

// SysAttachment 是跨端共享附件模型(UUID 主键 + 软删回收站)。
// MimeType 字段按前端附件契约存放小写扩展名(如 ".png");真实 MIME 在响应时按扩展名推导。
type SysAttachment struct {
	database.UUIDModel
	Name       string `gorm:"column:name;size:255;not null" json:"name"`
	Module     string `gorm:"column:module;size:100;not null;default:''" json:"module"`
	Storage    string `gorm:"column:storage;size:32;not null;default:local" json:"storage"`
	ObjectKey  string `gorm:"column:object_key;size:512;not null" json:"object_key"`
	ChannelId  uint64 `gorm:"column:channel_id;not null;default:0" json:"channel_id"`
	Hash       string `gorm:"column:hash;size:64;not null;default:''" json:"hash"`
	Size       int64  `gorm:"column:size;not null;default:0" json:"size"`
	MimeType   string `gorm:"column:mime_type;size:32;not null;default:''" json:"mime_type"`
	Visibility string `gorm:"column:visibility;size:16;not null;default:public" json:"visibility"`
	Source     string `gorm:"column:source;size:32;not null;default:admin" json:"source"`
	UploaderId uint64 `gorm:"column:uploader_id;not null;default:0" json:"uploader_id"`
	Width      int    `gorm:"column:width;not null;default:0" json:"width"`
	Height     int    `gorm:"column:height;not null;default:0" json:"height"`
	ThumbKey   string `gorm:"column:thumb_key;size:512;not null;default:''" json:"thumb_key"`
	PreviewKey string `gorm:"column:preview_key;size:512;not null;default:''" json:"preview_key"`
}

// TableName pins the singular table name used by migrations.
func (SysAttachment) TableName() string { return "sys_attachment" }
