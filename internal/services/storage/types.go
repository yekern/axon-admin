// Package storage 管理存储渠道(local/qiniu/oss/cos/minio):凭据加密、默认渠道与动态存储驱动。
package storage

import (
	"axon-admin/internal/models"
)

const maskedSecret = "********"

var driverNames = map[string]string{
	models.StorageDriverLocal: "本地磁盘",
	models.StorageDriverQiniu: "七牛云",
	models.StorageDriverOSS:   "阿里云OSS",
	models.StorageDriverCOS:   "腾讯云COS",
	models.StorageDriverMinio: "MinIO(S3 私有化)",
}

// Item 是存储渠道列表项(secret_key 脱敏)。
type Item struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Driver        string `json:"driver"`
	DriverName    string `json:"driver_name"`
	IsDefault     string `json:"is_default"`
	Status        string `json:"status"`
	BaseURL       string `json:"base_url"`
	Endpoint      string `json:"endpoint"`
	Region        string `json:"region"`
	AccessKey     string `json:"access_key"`
	SecretKey     string `json:"secret_key"`
	Bucket        string `json:"bucket"`
	PrivateBucket bool   `json:"private_bucket"`
	Remark        string `json:"remark"`
	CreatedAt     int64  `json:"created_at"`
	UpdatedAt     int64  `json:"updated_at"`
}

// SaveInput 是渠道新增/更新入参。
type SaveInput struct {
	ID            uint64
	Name          string
	Driver        string
	BaseURL       string
	Endpoint      string
	Region        string
	AccessKey     string
	SecretKey     string
	Bucket        string
	PrivateBucket bool
	IsDefault     string
	Status        string
	Remark        string
}
