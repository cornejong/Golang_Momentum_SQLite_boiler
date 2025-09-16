package database

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"

	"corne.dev/boilerplates/go_momentum/app"
	platformMigrations "corne.dev/boilerplates/go_momentum/database/migrations/platform"
	tenantMigrations "corne.dev/boilerplates/go_momentum/database/migrations/tenant"
	"corne.dev/boilerplates/go_momentum/domains/tenant"
	"corne.dev/boilerplates/go_momentum/internal/dblite"
)

var transactions map[string]*sql.Tx = make(map[string]*sql.Tx)

func Migrate() error {
	if err := migrate(); err != nil {
		rollbackAllTransactions()
		return err
	}

	return commitAllTransactions()
}

func MigrateDry() error {
	defer rollbackAllTransactions()
	return migrate()
}

func migrate() error {
	config := app.GetConfiguration()
	if config == nil {
		return errors.New("running migrate before configuration is loaded")
	}

	platformDB := Collection.GetDatabase("platform")
	if platformDB == nil {
		return fmt.Errorf("no platform db in collection")
	}

	if err := MigratePlatform(platformDB); err != nil {
		rollbackAllTransactions()
		return err
	}

	// ###################################################
	// #              Migrate Tenant Databases
	// ###################################################
	tenantRepo := tenant.NewTenantRepository(platformDB)
	tenants, err := tenantRepo.FindAllTenantsIncludingDeleted()
	if err != nil {
		rollbackAllTransactions()
		return fmt.Errorf("Failed to obtain tenants: %w", err)
	}

	for _, t := range tenants {
		dbPath := filepath.Join(config.Database.Directory, t.DatabaseFilename)
		if err := Collection.LoadDatabase(t.ID, "tenant_"+t.ID, dbPath); err != nil {
			return fmt.Errorf("Failed to load tenant (%s) database: %w", t.ID, err)
		}

		if err := MigrateTenant(t, Collection.GetDatabase(t.ID)); err != nil {
			rollbackAllTransactions()
			return err
		}

		Collection.UnLoadDatabase(t.ID)
	}

	return nil
}

// MigrateWorks performs migrations on the central platform database.
func MigratePlatform(db *dblite.Database) error {
	migrator := dblite.NewMigrator(db, platformMigrations.Migrations)
	transaction, err := migrator.MigrateWithoutCommit()
	transactions["platform"] = transaction

	if err != nil {
		return fmt.Errorf("failed to perform migration on platform db: %w", err)
	}

	return nil
}

// MigrateTenant performs migrations on a tenant specific database.
func MigrateTenant(t *tenant.Tenant, db *dblite.Database) error {
	migrator := dblite.NewMigrator(db, tenantMigrations.Migrations)
	transaction, err := migrator.MigrateWithoutCommit()
	transactions["tenant_"+t.ID] = transaction

	if err != nil {
		return fmt.Errorf("failed to perform migration on tenant (%s) db: %w", t.ID, err)
	}

	return nil
}

func rollbackAllTransactions() {
	for name, transaction := range transactions {
		slog.Debug("[Migrator] Rolling back migration", "name", name)

		if err := transaction.Rollback(); err != nil {
			slog.Error("[Migrator] Failed to cancel transaction", "name", name, "error", err.Error())
		}
	}
}

func commitAllTransactions() error {
	for name, transaction := range transactions {
		slog.Debug("[Migrator] Committing migration", "name", name)

		if err := transaction.Commit(); err != nil {
			return fmt.Errorf("failed to commit transaction for %s: %w", name, err)
		}
	}

	return nil
}
