package providers

import (
	appjobs "axon-admin/internal/jobs"

	"github.com/yekern/axon"
)

// JobServiceProvider 注册内置队列任务处理器。
type JobServiceProvider struct{}

// Register binds queue job handlers consumed by the worker command.
func (JobServiceProvider) Register(_ *axon.Application) error {
	appjobs.Bind()
	return nil
}
