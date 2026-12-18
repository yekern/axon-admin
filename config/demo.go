package config

import (
	"errors"
	"strings"

	"github.com/yekern/axon"
	axonconfig "github.com/yekern/axon/config"
)

// Demo is the public demo-environment configuration section.
//
// When enabled, the login page receives the configured demo account and
// database seeders create sample data. Keep it disabled outside demo branches.
type Demo struct {
	Enabled  bool   `mapstructure:"enabled"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
}

// DemoSection is the typed handle registered for the "demo" section.
var DemoSection = axonconfig.NewSection("demo", Demo{
	Enabled:  false,
	Username: "demo",
	Password: "Demo@123456",
}).WithDescription("public demo environment login hint and sample data").WithValidator(func(d Demo) error {
	if !d.Enabled {
		return nil
	}
	if strings.TrimSpace(d.Username) == "" {
		return errors.New("demo.username is required when demo.enabled")
	}
	if len(d.Password) < 8 || len(d.Password) > 72 {
		return errors.New("demo.password must be 8-72 bytes when demo.enabled")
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

func init() {
	Register(DemoSection)
}
