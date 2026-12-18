package jobs

import (
	"context"
	"time"

	"github.com/yekern/axon/logger"
	"github.com/yekern/axon/queue"

	"axon-admin/internal/shared/cleanup"
)

// TopicCleanupTemp 是临时文件清理队列任务主题。
const TopicCleanupTemp = "system.cleanup_temp"

// Bind 注册内置队列任务处理器(由 JobServiceProvider 显式调用)。
func Bind() {
	Register(TopicCleanupTemp, func(ctx context.Context, _ *queue.Message) error {
		logger.WithContext(ctx).Info("queue job: cleanup temp started")
		if err := cleanup.TempDir("storage/tmp", 24*time.Hour); err != nil {
			logger.WithContext(ctx).Warn("queue job: cleanup temp failed: " + err.Error())
			return err
		}
		logger.WithContext(ctx).Info("queue job: cleanup temp done")
		return nil
	})
}
