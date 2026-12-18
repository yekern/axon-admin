package config

import (
	"errors"
	"strings"
	"time"

	"github.com/yekern/axon"
	axonconfig "github.com/yekern/axon/config"
)

// Demo is the public demo-environment configuration section.
//
// When enabled, the login page receives the configured demo account and
// database seeders create sample data. Keep it disabled outside demo branches.
type Demo struct {
	Enabled       bool   `mapstructure:"enabled"`
	Username      string `mapstructure:"username"`
	Password      string `mapstructure:"password"`
	Protect       bool   `mapstructure:"protect"`
	ResetEnabled  bool   `mapstructure:"reset_enabled"`
	ResetInterval string `mapstructure:"reset_interval"`
}

// DemoSection is the typed handle registered for the "demo" section.
var DemoSection = axonconfig.NewSection("demo", Demo{
	Enabled:       false,
	Username:      "demo",
	Password:      "Demo@123456",
	Protect:       true,
	ResetEnabled:  true,
	ResetInterval: "4h",
}).WithDescription("public demo environment login hint, protection and auto reset").WithValidator(func(d Demo) error {
	if !d.Enabled {
		return nil
	}
	if strings.TrimSpace(d.Username) == "" {
		return errors.New("demo.username is required when demo.enabled")
	}
	if len(d.Password) < 8 || len(d.Password) > 72 {
		return errors.New("demo.password must be 8-72 bytes when demo.enabled")
	}
	if d.ResetEnabled {
		dur, err := time.ParseDuration(strings.TrimSpace(d.ResetInterval))
		if err != nil || dur <= 0 {
			return errors.New("demo.reset_interval must be a positive duration such as 4h")
		}
	}
	return nil
})

// LoadDemo returns the resolved demo section, or a disabled value when the
// application/config is unavailable.
func LoadDemo(app *axon.Application) Demo {
	if app == nil || app.Config() == nil {
		return Demo{}
	}
	d, err := DemoSection.Get(app.Config())
	if err != nil {
		return Demo{}
	}
	return d
}

// ProtectionEnabled reports whether demo-mode credential/security protection is active.
func (d Demo) ProtectionEnabled() bool {
	return d.Enabled && d.Protect
}

// ProtectEnabled reports whether the application runs with demo protection active.
func ProtectEnabled(app *axon.Application) bool {
	return LoadDemo(app).ProtectionEnabled()
}

// ResetEvery returns the parsed auto-reset interval, or 0 when disabled/invalid.
func (d Demo) ResetEvery() time.Duration {
	if !d.Enabled || !d.ResetEnabled {
		return 0
	}
	dur, err := time.ParseDuration(strings.TrimSpace(d.ResetInterval))
	if err != nil || dur <= 0 {
		return 0
	}
	return dur
}

func init() {
	Register(DemoSection)
}
