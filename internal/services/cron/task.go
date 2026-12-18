// Package cron 实现管理后台动态定时任务:表达式校验、到期调度、HTTP/内置动作执行与执行日志。
package cron

import (
	"context"
	"errors"
	"sort"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/yekern/axon/database"
	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/support"

	"axon-admin/internal/models"
	"axon-admin/internal/shared"
	"axon-admin/internal/shared/pagination"
	"axon-admin/internal/shared/response"
)

// Actions 返回内置动作列表。
func (s *Service) Actions(ctx context.Context, identity *support.Identity) ([]ActionItem, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	out := make([]ActionItem, 0, len(s.actions))
	for _, a := range s.actions {
		out = append(out, ActionItem{Name: a.Name, Desc: a.Desc})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// Page 返回任务分页列表。
func (s *Service) Page(ctx context.Context, identity *support.Identity, q TaskQuery) (*database.ListResult[TaskItem], *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	page, pageSize := pagination.Normalize(q.Query)
	countDB := s.filteredTasks(ctx, q)
	var total int64
	if err := countDB.Count(&total).Error; err != nil {
		return nil, shared.Internal(err)
	}
	var rows []models.AdminCronTask
	if err := s.filteredTasks(ctx, q).Order("id ASC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&rows).Error; err != nil {
		return nil, shared.Internal(err)
	}
	items := make([]TaskItem, 0, len(rows))
	for i := range rows {
		items = append(items, taskItem(&rows[i]))
	}
	return &database.ListResult[TaskItem]{Items: items, Total: total, Page: page, PageSize: pageSize}, nil
}

func (s *Service) filteredTasks(ctx context.Context, q TaskQuery) *gorm.DB {
	db := s.tasks.DB().WithContext(ctx).Model(&models.AdminCronTask{})
	if strings.TrimSpace(q.Name) != "" {
		db = db.Where("name LIKE ?", "%"+strings.TrimSpace(q.Name)+"%")
	}
	if strings.TrimSpace(q.Executor) != "" {
		db = db.Where("executor = ?", strings.TrimSpace(q.Executor))
	}
	if strings.TrimSpace(q.Status) != "" {
		db = db.Where("status = ?", strings.TrimSpace(q.Status))
	}
	return db
}

// Create 新增任务。
func (s *Service) Create(ctx context.Context, identity *support.Identity, in TaskInput) (*response.IDResult, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	row, aerr := s.normalizeTask(ctx, in, nil)
	if aerr != nil {
		return nil, aerr
	}
	if aerr := s.ensureNameUnique(ctx, row.Name, 0); aerr != nil {
		return nil, aerr
	}
	if err := s.tasks.Create(ctx, &row); err != nil {
		return nil, shared.Internal(err)
	}
	return &response.IDResult{ID: strconv.FormatUint(row.ID, 10)}, nil
}

// Update 更新任务。
func (s *Service) Update(ctx context.Context, identity *support.Identity, in TaskInput) (*response.IDResult, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	if in.ID == 0 {
		return nil, shared.BadRequest("缺少任务 ID")
	}
	var existing models.AdminCronTask
	if err := s.tasks.FirstByID(ctx, in.ID, &existing); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, axonhttp.ErrNotFound
		}
		return nil, shared.Internal(err)
	}
	row, aerr := s.normalizeTask(ctx, in, &existing)
	if aerr != nil {
		return nil, aerr
	}
	if aerr := s.ensureNameUnique(ctx, row.Name, existing.ID); aerr != nil {
		return nil, aerr
	}
	existing.Name = row.Name
	existing.Expression = row.Expression
	existing.Executor = row.Executor
	existing.Action = row.Action
	existing.TargetUrl = row.TargetUrl
	existing.Method = row.Method
	existing.Headers = row.Headers
	existing.Body = row.Body
	existing.Timeout = row.Timeout
	existing.Status = row.Status
	existing.Remark = row.Remark
	existing.NextRunAt = row.NextRunAt
	if err := s.tasks.Update(ctx, &existing); err != nil {
		return nil, shared.Internal(err)
	}
	return &response.IDResult{ID: strconv.FormatUint(existing.ID, 10)}, nil
}

// Delete 删除任务(日志保留)。
func (s *Service) Delete(ctx context.Context, identity *support.Identity, rawID string) *axonhttp.Error {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return aerr
	}
	id, aerr := parseID(rawID)
	if aerr != nil {
		return aerr
	}
	var existing models.AdminCronTask
	if err := s.tasks.FirstByID(ctx, id, &existing); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return axonhttp.ErrNotFound
		}
		return shared.Internal(err)
	}
	if err := s.tasks.Delete(ctx, &existing); err != nil {
		return shared.Internal(err)
	}
	return nil
}

// Toggle 启停任务。
func (s *Service) Toggle(ctx context.Context, identity *support.Identity, rawID, status string) *axonhttp.Error {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return aerr
	}
	id, aerr := parseID(rawID)
	if aerr != nil {
		return aerr
	}
	status = strings.ToUpper(strings.TrimSpace(status))
	if status != models.AdminStatusEnabled && status != models.AdminStatusDisabled {
		return shared.BadRequest("状态取值无效")
	}
	var existing models.AdminCronTask
	if err := s.tasks.FirstByID(ctx, id, &existing); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return axonhttp.ErrNotFound
		}
		return shared.Internal(err)
	}
	nextAt := int64(0)
	if status == models.AdminStatusEnabled {
		next, err := s.nextRun(existing.Expression, time.Now())
		if err != nil {
			return shared.BadRequest("cron 表达式无效: " + err.Error())
		}
		nextAt = next.Unix()
	}
	if err := s.tasks.DB().WithContext(ctx).Model(&models.AdminCronTask{}).
		Where("id = ?", id).Updates(map[string]any{"status": status, "next_run_at": nextAt}).Error; err != nil {
		return shared.Internal(err)
	}
	return nil
}

func taskItem(m *models.AdminCronTask) TaskItem {
	executorName := "外部 HTTP 请求"
	if m.Executor == "internal" {
		executorName = "内置动作"
	}
	return TaskItem{
		ID:           strconv.FormatUint(m.ID, 10),
		Name:         m.Name,
		Expression:   m.Expression,
		Executor:     m.Executor,
		ExecutorName: executorName,
		Action:       m.Action,
		TargetUrl:    m.TargetUrl,
		Method:       m.Method,
		Headers:      m.Headers,
		Body:         m.Body,
		Timeout:      m.Timeout,
		Status:       m.Status,
		Remark:       m.Remark,
		LastRunAt:    m.LastRunAt,
		LastResult:   m.LastResult,
		LastError:    m.LastError,
		NextRunAt:    m.NextRunAt,
		CreatedAt:    m.CreatedAt.Unix(),
		UpdatedAt:    m.UpdatedAt.Unix(),
	}
}
