// Package cron 实现管理后台动态定时任务:表达式校验、到期调度、HTTP/内置动作执行与执行日志。
package cron

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	robfig "github.com/robfig/cron/v3"

	"github.com/yekern/axon"
	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/queue"
	"github.com/yekern/axon/support"

	appjobs "axon-admin/internal/jobs"
	"axon-admin/internal/repositories"
	"axon-admin/internal/services/rbac"
	"axon-admin/internal/shared"
	"axon-admin/internal/shared/cleanup"
)

var cronParser = robfig.NewParser(
	robfig.SecondOptional | robfig.Minute | robfig.Hour | robfig.Dom | robfig.Month | robfig.Dow | robfig.Descriptor,
)

// Service 负责定时任务与执行日志。
type Service struct {
	app     *axon.Application
	tasks   *repositories.AdminCronTaskRepository
	logs    *repositories.AdminCronLogRepository
	actions map[string]Action
}

// NewService 构造 Service 并注册内置动作。
func NewService(app *axon.Application) *Service {
	s := &Service{
		app:   app,
		tasks: repositories.NewAdminCronTaskRepository(app),
		logs:  repositories.NewAdminCronLogRepository(app),
	}
	s.actions = map[string]Action{
		"system.cleanup_temp": {
			Name: "system.cleanup_temp",
			Desc: "清理 storage/tmp 下超过 24 小时的上传分片与临时文件",
			Run: func(_ context.Context, a *axon.Application) error {
				return cleanup.TempDir("storage/tmp", 24*time.Hour)
			},
		},
		"system.queue_cleanup_temp": {
			Name: "system.queue_cleanup_temp",
			Desc: "通过消息队列投递临时文件清理任务(需运行 worker 消费)",
			Run: func(ctx context.Context, a *axon.Application) error {
				if a == nil || a.Queue() == nil {
					return errors.New("queue is disabled")
				}
				return a.Queue().Publish(ctx, appjobs.TopicCleanupTemp, &queue.Message{Body: []byte(`{"older_hours":24}`)})
			},
		},
	}
	return s
}

func (s *Service) access(ctx context.Context, identity *support.Identity) (*rbac.Access, *axonhttp.Error) {
	return rbac.AccessFor(ctx, s.tasks.DB(), s.app.Cache(), identity)
}

func parseID(raw string) (uint64, *axonhttp.Error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, shared.BadRequest("缺少任务 ID")
	}
	id, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || id == 0 {
		return 0, shared.BadRequest("无效的任务 ID")
	}
	return id, nil
}
