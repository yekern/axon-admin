// Package email 实现邮件渠道、模版、渲染预览、测试发送与发送日志。
package email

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

// LogPage 返回邮件发送日志。
func (s *Service) LogPage(ctx context.Context, identity *support.Identity, q LogQuery) (*database.ListResult[LogItem], *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	page, pageSize := pagination.Normalize(q.Query)
	build := func() *gorm.DB {
		db := s.logs.DB().WithContext(ctx).Model(&models.EmailLog{})
		if q.ChannelId > 0 {
			db = db.Where("channel_id = ?", q.ChannelId)
		}
		if strings.TrimSpace(q.Scene) != "" {
			db = db.Where("scene LIKE ?", "%"+strings.TrimSpace(q.Scene)+"%")
		}
		if strings.TrimSpace(q.ToEmail) != "" {
			db = db.Where("to_email LIKE ?", "%"+strings.TrimSpace(q.ToEmail)+"%")
		}
		return db
	}
	var total int64
	if err := build().Count(&total).Error; err != nil {
		return nil, shared.Internal(err)
	}
	var rows []models.EmailLog
	if err := build().Order("created_at DESC, id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&rows).Error; err != nil {
		return nil, shared.Internal(err)
	}
	items := make([]LogItem, 0, len(rows))
	for i := range rows {
		items = append(items, logItem(&rows[i]))
	}
	return &database.ListResult[LogItem]{Items: items, Total: total, Page: page, PageSize: pageSize}, nil
}

func logItem(m *models.EmailLog) LogItem {
	return LogItem{
		ID: strconv.FormatUint(m.ID, 10), ChannelId: strconv.FormatUint(m.ChannelId, 10), ChannelName: m.ChannelName,
		Provider: m.Provider, ProviderName: providerName(m.Provider), Scene: m.Scene, ToEmail: m.ToEmail,
		FromEmail: m.FromEmail, Subject: m.Subject, TemplateId: strconv.FormatUint(m.TemplateId, 10),
		ParamsJson: m.ParamsJson, Success: m.Success, MessageId: m.MessageId, ErrorMsg: m.ErrorMsg,
		CreatedAt: m.CreatedAt.Unix(),
	}
}
