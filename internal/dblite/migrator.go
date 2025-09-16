package dblite

import (
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
)

var (
	ErrPostponeMigration          = errors.New("migration should be postponed")
	ErrUnableToBeginTransaction   = errors.New("unable to begin database transaction")
	ErrUnableToMarkMigrationAsRan = errors.New("unable to mark migration as ran")
)

type Migrations []*Migration

func (m *Migrations) Register(migration *Migration) {
	*m = append(*m, migration)
}

func (m *Migrations) AsSlice() []*Migration {
	return []*Migration(*m)
}

type MigrationFunc func(*sql.Tx) error
type Migration struct {
	Identifier string
	Order      int
	Run        MigrationFunc
}

// NewMigration creates a new migration. NewMigration must only be called from a designated migration file.
// The filename of this migration file is crucial and will be used to extrapolate the identifier and the run order from.
// Filename format: [run_order: int]_[description: string].go
// Eg: 001_create_users_table.go
func NewMigration(run MigrationFunc) *Migration {
	_, file, _, _ := runtime.Caller(1)
	filename := filepath.Base(file)
	identifier := strings.TrimSuffix(filename, filepath.Ext(filename))

	// Split the filename at the first underscore to extract the order
	parts := strings.SplitN(identifier, "_", 2)
	if len(parts) < 2 {
		panic("Invalid migration filename format. Expected format: '001_description.go'")
	}

	// Convert the numeric prefix to an integer
	order, err := strconv.Atoi(parts[0])
	if err != nil {
		panic("Invalid migration order number in filename: " + filename)
	}

	return &Migration{
		Identifier: identifier,
		Order:      order,
		Run:        run,
	}
}

type Migrator struct {
	db         *Database
	migrations []*Migration
}

func NewMigrator(db *Database, migrations Migrations) *Migrator {
	return &Migrator{
		db:         db,
		migrations: migrations,
	}
}

func (m *Migrator) Migrate() error {
	transaction, err := m.MigrateWithoutCommit()
	if err != nil {
		return errors.Join(transaction.Rollback(), err)
	}

	fmt.Print("[Migrator][Migrate][" + m.db.name + "] Finished migration service and committing changes...\n")

	return transaction.Commit()
}

func (m *Migrator) MigrateWithoutCommit() (*sql.Tx, error) {
	fmt.Print("[Migrator][Migrate][" + m.db.name + "] Staring migration service...\n")

	transaction, err := m.db.BeginExclusive()
	if err != nil {
		return transaction, errors.Join(ErrUnableToBeginTransaction, err)
	}

	exists, err := m.MigrationsTablesExists(transaction)
	if err != nil {
		return transaction, fmt.Errorf("failed check for migrations table: %w", err)
	}

	if !exists {
		if err := m.ProvisionMigrationsTable(transaction); err != nil {
			return transaction, fmt.Errorf("failed to create migrations table: %w", err)
		}
	}

	ids, err := m.CollectEarlierMigrations(transaction)
	if err != nil {
		return transaction, err
	}

	slices.SortFunc(m.migrations, func(a *Migration, b *Migration) int {
		if a.Order < b.Order {
			return -1
		}

		if a.Order > b.Order {
			return 1
		}

		return 0
	})

	fmt.Printf("[Migrator][Migrate]["+m.db.name+"] Found %d migrations. Starting run...\n", len(m.migrations))

	for _, migration := range m.migrations {
		if slices.Contains(ids, migration.Identifier) {
			fmt.Printf("[Migrator][Migrate]["+m.db.name+"] Skipping %s: Already Ran\n", migration.Identifier)
			continue
		}

		fmt.Printf("[Migrator][Migrate]["+m.db.name+"] Running %s...\n", migration.Identifier)
		err := migration.Run(transaction)
		if err != nil {
			if errors.Is(err, ErrPostponeMigration) {
				fmt.Printf("[Migrator][Migrate]["+m.db.name+"] Migration %s will be postponed until next run. Moving to next migration...\n", migration.Identifier)
				continue
			}

			return transaction, errors.Join(transaction.Rollback(), err)
		}

		fmt.Printf("[Migrator][Migrate]["+m.db.name+"] Finished %s. Now storing result...\n", migration.Identifier)
		if _, err = transaction.Exec("INSERT INTO migrations (identifier, run_order, ran_at) VALUES (?, ?)", migration.Identifier, migration.Order, time.Now().Format("2006-01-02 15:04:05")); err != nil {
			return transaction, errors.Join(ErrUnableToMarkMigrationAsRan, transaction.Rollback(), err)
		}

		fmt.Printf("[Migrator][Migrate]["+m.db.name+"] Stored %s\n", migration.Identifier)
	}

	return transaction, nil
}

func (m *Migrator) CollectEarlierMigrations(transaction *sql.Tx) ([]string, error) {
	rows, err := transaction.Query(`SELECT identifier FROM migrations`)
	if err != nil {
		return []string{}, err
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		err := rows.Scan(&id)
		if err != nil {
			fmt.Println("[Migrator][CollectEarlierMigrations]: SQL error: ", err)
			return ids, err
		}

		ids = append(ids, id)
	}

	return ids, nil
}

func (m *Migrator) MigrationsTablesExists(transaction *sql.Tx) (bool, error) {
	var name string
	err := transaction.QueryRow("SELECT name FROM sqlite_master WHERE type='table' AND name='migrations';").Scan(&name)

	if err == sql.ErrNoRows {
		return false, nil
	} else if err != nil {
		return false, err
	}

	return true, nil
}

func (m *Migrator) ProvisionMigrationsTable(transaction *sql.Tx) error {
	_, err := transaction.Exec(`
		CREATE TABLE IF NOT EXISTS migrations (
			identifier	TEXT NOT NULL,
			run_order 	INTEGER NOT NULL,
			ran_at		DATETIME NOT NULL,
		);
	`)

	return err
}
