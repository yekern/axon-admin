// Package sms 实现短信渠道、模版、测试发送与发送日志。
package sms

import (
	"context"
	"strconv"
	"strings"

	"gorm.io/gorm"

	"github.com/yekern/axon/database"
	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/support"

	"axon-admin/internal/models"
	"axon-admin/internal/shared"
	"axon-admin/internal/shared/pagination"
)

// LogPage 返回短信发送日志。
func (s *Service) LogPage(ctx context.Context, identity *support.Identity, q LogQuery) (*database.ListResult[LogItem], *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	page, pageSize := pagination.Normalize(q.Query)
	build := func() *gorm.DB {
		db := s.logs.DB().WithContext(ctx).Model(&models.SmsLog{})
		if q.ChannelId > 0 {
			db = db.Where("channel_id = ?", q.ChannelId)
		}
		if strings.TrimSpace(q.Scene) != "" {
			db = db.Where("scene LIKE ?", "%"+strings.TrimSpace(q.Scene)+"%")
		}
		if strings.TrimSpace(q.Phone) != "" {
			db = db.Where("phone LIKE ?", "%"+strings.TrimSpace(q.Phone)+"%")
		}
		return db
	}
	var total int64
	if err := build().Count(&total).Error; err != nil {
		return nil, shared.Internal(err)
	}
	var rows []models.SmsLog
	if err := build().Order("created_at DESC, id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&rows).Error; err != nil {
		return nil, shared.Internal(err)
	}
	items := make([]LogItem, 0, len(rows))
	for i := range rows {
		items = append(items, logItem(&rows[i]))
	}
	return &database.ListResult[LogItem]{Items: items, Total: total, Page: page, PageSize: pageSize}, nil
}

func logItem(m *models.SmsLog) LogItem {
	return LogItem{
		ID: strconv.FormatUint(m.ID, 10), ChannelId: strconv.FormatUint(m.ChannelId, 10), ChannelName: m.ChannelName,
		Provider: m.Provider, ProviderName: providerName(m.Provider), Scene: m.Scene, Phone: m.Phone,
		TemplateId: m.TemplateId, ParamsJson: m.ParamsJson, Success: m.Success,
		MessageId: m.MessageId, BizId: m.MessageId, ErrorMsg: m.ErrorMsg, CreatedAt: m.CreatedAt.Unix(),
	}
}
