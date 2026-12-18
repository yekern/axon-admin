package models

import "github.com/yekern/axon/database"

// StorageChannelDriver* 是存储渠道驱动代码，与前端 storage 页面筛选/表单一致。
const (
	StorageDriverLocal = "local"
	StorageDriverQiniu = "qiniu"
	StorageDriverOSS   = "oss"
	StorageDriverCOS   = "cos"
	StorageDriverMinio = "minio"
)

// SysStorageChannel 是存储渠道配置(凭据 secret_key 以应用密钥加密保存)。
type SysStorageChannel struct {
	database.Model
	Name          string `gorm:"column:name;size:64;not null" json:"name"`
	Driver        string `gorm:"column:driver;size:16;not null" json:"driver"`
	BaseURL       string `gorm:"column:base_url;size:512;not null;default:''" json:"base_url"`
	Endpoint      string `gorm:"column:endpoint;size:512;not null;default:''" json:"endpoint"`
	Region        string `gorm:"column:region;size:64;not null;default:''" json:"region"`
	AccessKey     string `gorm:"column:access_key;size:128;not null;default:''" json:"access_key"`
	SecretKey     string `gorm:"column:secret_key;size:1024;not null;default:''" json:"-"`
	Bucket        string `gorm:"column:bucket;size:128;not null;default:''" json:"bucket"`
	PrivateBucket bool   `gorm:"column:private_bucket;not null;default:false" json:"private_bucket"`
	IsDefault     string `gorm:"column:is_default;size:1;not null;default:N" json:"is_default"`
	Status        string `gorm:"column:status;size:1;not null;default:Y" json:"status"`
	Remark        string `gorm:"column:remark;size:255;not null;default:''" json:"remark"`
}

// TableName pins the singular table name used by migrations.
func (SysStorageChannel) TableName() string { return "sys_storage_channel" }
