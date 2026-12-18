package providers

import (
	cronsvc "axon-admin/internal/services/cron"
	apptasks "axon-admin/internal/tasks"

	"github.com/yekern/axon"
)

// CronServiceProvider registers generated cron tasks on the scheduler.
type CronServiceProvider struct{}

// Register applies the internal/tasks registry to app.Cron(). The scheduler is
// started by the serve command; cross-instance leadership is enforced by the
// framework cron lock when cron.lock_ttl > 0 with a shared cache backend.
func (CronServiceProvider) Register(app *axon.Application) error {
	if sched := app.Cron(); sched != nil {
		svc := cronsvc.NewService(app)
		if err := sched.Add("@every 1s", "admin-cron-dispatcher", svc.RunDue); err != nil {
			return err
		}
	}
	return apptasks.Apply(app.Cron())
}
