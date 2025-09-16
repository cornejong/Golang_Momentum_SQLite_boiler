package dblite

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

const (
	SqlDateFormat string = "2006-01-02 15:04:05"
)

var (
	ErrAffectedMoreRowsThanExpected = errors.New("affected more rows than expected")
)

type Database struct {
	name   string
	driver *sql.DB
}

func NewDatabase(name, dbPath string) (*Database, error) {
	driver, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}

	pragmaStatements := []string{
		"PRAGMA journal_mode=WAL;",   // Write-Ahead Logging for better concurrency
		"PRAGMA temp_store=MEMORY;",  // Use memory for temporary storage
		"PRAGMA synchronous=NORMAL;", // Disable synchronous mode for faster writes
		"PRAGMA cache_size=-20000;",  // Set cache size (~20MB)
		"PRAGMA page_size=32768;",    // Increase page size for better performance
		// "PRAGMA foreign_keys=OFF;",   // Enforce foreign key constraints
		// "PRAGMA mmap_size=0;",        // Enable memory-mapped I/O (256MB) // 268435456
		"PRAGMA optimize;", // Run query planner optimization
	}

	for _, stmt := range pragmaStatements {
		if _, err := driver.Exec(stmt); err != nil {
			slog.Error("Failed to set PRAGMA setting", "pragma", stmt, "error", err)
			return nil, err
		}
	}

	return &Database{driver: driver, name: name}, nil
}

func (db *Database) Begin() (*sql.Tx, error) {
	return db.driver.Begin()
}

// BeginExclusive starts a database transaction that blocks reads and writes until it is committed or rolled back
func (db *Database) BeginExclusive() (*sql.Tx, error) {
	tx, err := db.driver.Begin()
	if err != nil {
		return nil, err
	}

	// Upgrade to an exclusive transaction
	_, err = tx.Exec("BEGIN EXCLUSIVE TRANSACTION;")
	if err != nil {
		tx.Rollback()
		return nil, err
	}

	return tx, nil
}

// BeginImmediate starts a database transaction that blocks writes until it is committed or rolled back
// reads will not be affected
func (db *Database) BeginImmediate() (*sql.Tx, error) {
	tx, err := db.driver.Begin()
	if err != nil {
		return nil, err
	}

	// Upgrade to an immediate transaction
	_, err = tx.Exec("BEGIN IMMEDIATE TRANSACTION;")
	if err != nil {
		tx.Rollback()
		return nil, err
	}

	return tx, nil
}

// Query executes a query that returns rows, typically a SELECT statement
func (db *Database) Query(query string, args ...any) (*sql.Rows, error) {
	return db.driver.Query(query, args...)
}

// QueryRow executes a query that is expected to return at most one row
func (db *Database) QueryRow(query string, args ...any) *sql.Row {
	return db.driver.QueryRow(query, args...)
}

// Exec executes a query that doesn't return rows, such as INSERT, UPDATE, DELETE
func (db *Database) Exec(query string, args ...any) (sql.Result, error) {
	return db.driver.Exec(query, args...)
}

func (db *Database) Insert(table string, data RowData, transaction *sql.Tx) (sql.Result, error) {
	fields, placeholders, values := data.FormatForInsert()
	query := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", table, strings.Join(fields, ","), strings.Join(placeholders, ","))

	var stmt *sql.Stmt
	var err error
	if transaction != nil {
		stmt, err = transaction.Prepare(query)
	} else {
		stmt, err = db.driver.Prepare(query)
	}

	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	result, err := stmt.Exec(values...)
	if err != nil {
		return nil, err
	}

	return result, nil
}

func (db *Database) Update(table string, where string, data RowData, transaction *sql.Tx) (sql.Result, error) {
	fields, values := data.FormatForUpdate()
	query := fmt.Sprintf("UPDATE %s SET %s WHERE %s", table, strings.Join(fields, ","), where)

	var stmt *sql.Stmt
	var err error
	if transaction != nil {
		stmt, err = transaction.Prepare(query)
	} else {
		stmt, err = db.driver.Prepare(query)
	}

	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	result, err := stmt.Exec(values...)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// Close closes the database connection
func (db *Database) Close() error {
	return db.driver.Close()
}
