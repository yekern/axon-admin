package providers

import (
	"context"
	"fmt"

	"github.com/yekern/axon"

	appconfig "axon-admin/config"
	appdemo "axon-admin/internal/demo"
)

// DemoServiceProvider schedules periodic demo-environment data resets when
// demo mode is enabled. The framework cron scheduler is started by `serve`.
type DemoServiceProvider struct{}

// Register adds the demo-reset cron job when config.demo.reset_enabled is true.
func (DemoServiceProvider) Register(app *axon.Application) error {
	cfg := appconfig.LoadDemo(app)
	if !cfg.Enabled {
		return nil
	}
	interval := cfg.ResetEvery()
	if interval <= 0 {
		return nil
	}
	if sched := app.Cron(); sched != nil {
		spec := "@every " + interval.String()
		if err := sched.Add(spec, "demo-reset", func(ctx context.Context) error {
			return appdemo.Reset(ctx, app)
		}); err != nil {
			return fmt.Errorf("demo reset schedule: %w", err)
		}
		app.Logger().Info("demo: reset schedule registered: " + spec)
	}
	return nil
}
