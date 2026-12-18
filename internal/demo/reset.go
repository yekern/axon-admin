// Package demo implements public demo-environment maintenance: periodic reset
// of sample data and account protection guards.
package demo

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"

	"gorm.io/gorm"

	"github.com/yekern/axon"
	"github.com/yekern/axon/logger"

	appconfig "axon-admin/config"
)

var resetMu sync.Mutex

// Reset wipes all business tables (keeping migration metadata), reseeds the
// base admin + demo sample data, and refreshes runtime caches.
func Reset(ctx context.Context, app *axon.Application) error {
	if app == nil || app.DB() == nil {
		return errors.New("demo reset: database unavailable")
	}
	if !appconfig.LoadDemo(app).Enabled {
		return errors.New("demo reset: demo.enabled is false")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	resetMu.Lock()
	defer resetMu.Unlock()

	db := app.DB().WithContext(ctx)
	if err := clearDatabase(db); err != nil {
		return fmt.Errorf("demo reset: clear data: %w", err)
	}
	if err := app.Seeders().Run(ctx, "admin", "demo"); err != nil {
		return fmt.Errorf("demo reset: seed: %w", err)
	}
	refreshRuntimeState(ctx, app)
	return nil
}

func clearDatabase(db *gorm.DB) error {
	tables, err := db.Migrator().GetTables()
	if err != nil {
		return err
	}
	kept := make([]string, 0, len(tables))
	for _, t := range tables {
		if isPreservedTable(t) {
			continue
		}
		kept = append(kept, t)
	}
	if len(kept) == 0 {
		return nil
	}
	dialect := db.Dialector.Name()
	if dialect == "postgres" {
		quoted := make([]string, len(kept))
		for i, t := range kept {
			quoted[i] = quoteIdentifier(dialect, t)
		}
		return db.Exec("TRUNCATE TABLE " + strings.Join(quoted, ", ") + " RESTART IDENTITY CASCADE").Error
	}
	return db.Connection(func(tx *gorm.DB) error {
		switch dialect {
		case "mysql":
			if err := tx.Exec("SET FOREIGN_KEY_CHECKS = 0").Error; err != nil {
				return err
			}
			defer func() { _ = tx.Exec("SET FOREIGN_KEY_CHECKS = 1").Error }()
		case "sqlite":
			if err := tx.Exec("PRAGMA foreign_keys = OFF").Error; err != nil {
				return err
			}
			defer func() { _ = tx.Exec("PRAGMA foreign_keys = ON").Error }()
		}
		for _, t := range kept {
			if err := tx.Exec("DELETE FROM " + quoteIdentifier(dialect, t)).Error; err != nil {
				return fmt.Errorf("clear %s: %w", t, err)
			}
		}
		return nil
	})
}

func isPreservedTable(name string) bool {
	lk := strings.ToLower(strings.TrimSpace(name))
	return strings.HasPrefix(lk, "goose_") ||
		strings.HasPrefix(lk, "sqlite_") ||
		lk == "schema_migrations" ||
		lk == "migrations"
}

func quoteIdentifier(dialect, name string) string {
	if dialect == "mysql" {
		return "`" + strings.ReplaceAll(name, "`", "``") + "`"
	}
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

func refreshRuntimeState(ctx context.Context, app *axon.Application) {
	if app == nil {
		return
	}
	if c := app.Cache(); c != nil {
		if err := c.Clear(ctx); err != nil {
			logger.WithContext(ctx).Warn("demo reset: clear cache failed: " + err.Error())
		}
	}
	if a := app.Authorizer(); a != nil {
		if invalidator, ok := a.(interface{ InvalidateAll() error }); ok {
			if err := invalidator.InvalidateAll(); err != nil {
				logger.WithContext(ctx).Warn("demo reset: invalidate authorization cache failed: " + err.Error())
			}
		}
	}
}
