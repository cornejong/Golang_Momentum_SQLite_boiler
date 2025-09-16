package platform

import (
	"database/sql"

	"corne.dev/boilerplates/go_momentum/internal/dblite"
)

func init() {
	Migrations.Register(dblite.NewMigration(func(tx *sql.Tx) error {
		_, err := tx.Exec(`
			-- Create users table
			CREATE TABLE IF NOT EXISTS users (
				id TEXT PRIMARY KEY,
				locale TEXT NOT NULL DEFAULT 'nl_NL',
				type TEXT NOT NULL DEFAULT 'user',
				contact_person_id TEXT,
				role_id TEXT,
				email TEXT NOT NULL UNIQUE,
				email_verified_at DATETIME,
				first_name TEXT NOT NULL,
				last_name TEXT NOT NULL,
				password TEXT NOT NULL,
				avatar_file_id TEXT,
				avatar_location TEXT,
				totp_method TEXT,
				totp_secret TEXT,
				totp_recovery_codes TEXT,
				totp_verified INTEGER NOT NULL DEFAULT 0,
				auth_mode TEXT NOT NULL DEFAULT 'email-password',
				login_attempts INTEGER NOT NULL DEFAULT 0,
				locked_until DATETIME,
				finished_onboarding INTEGER NOT NULL DEFAULT 0,
				onboarding_step TEXT,
				created_at DATETIME NOT NULL,
				created_by TEXT NOT NULL,
				deleted_at DATETIME,
				deleted_by TEXT
			);

			-- Create indexes for users table
			CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
			CREATE INDEX IF NOT EXISTS idx_users_type ON users(type);
			CREATE INDEX IF NOT EXISTS idx_users_role_id ON users(role_id);
			CREATE INDEX IF NOT EXISTS idx_users_contact_person_id ON users(contact_person_id);
			CREATE INDEX IF NOT EXISTS idx_users_deleted_at ON users(deleted_at);
			CREATE INDEX IF NOT EXISTS idx_users_locked_until ON users(locked_until);

			-- Create tenants table
			CREATE TABLE IF NOT EXISTS tenants (
				id TEXT PRIMARY KEY,
				name TEXT NOT NULL,
				slug TEXT NOT NULL UNIQUE,
				database_filename TEXT NOT NULL UNIQUE,
				status TEXT NOT NULL DEFAULT 'active',
				plan_id TEXT,
				owner_user_id TEXT NOT NULL,
				contact_email TEXT,
				contact_name TEXT,
				max_users INTEGER NOT NULL DEFAULT 10,
				max_storage INTEGER NOT NULL DEFAULT 1073741824, -- 1GB in bytes
				is_active INTEGER NOT NULL DEFAULT 1,
				trial_expires_at DATETIME,
				created_at DATETIME NOT NULL,
				created_by TEXT NOT NULL,
				updated_at DATETIME,
				updated_by TEXT,
				deleted_at DATETIME,
				deleted_by TEXT
			);

			-- Create indexes for tenants table
			CREATE INDEX IF NOT EXISTS idx_tenants_slug ON tenants(slug);
			CREATE INDEX IF NOT EXISTS idx_tenants_owner_user_id ON tenants(owner_user_id);
			CREATE INDEX IF NOT EXISTS idx_tenants_status ON tenants(status);
			CREATE INDEX IF NOT EXISTS idx_tenants_is_active ON tenants(is_active);
			CREATE INDEX IF NOT EXISTS idx_tenants_deleted_at ON tenants(deleted_at);
			CREATE INDEX IF NOT EXISTS idx_tenants_trial_expires_at ON tenants(trial_expires_at);

			-- Add foreign key constraint (optional, depends on your preference)
			-- SQLite foreign keys need to be enabled: PRAGMA foreign_keys = ON;
			-- Uncomment the following line if you want to enforce referential integrity:
			-- CREATE INDEX IF NOT EXISTS idx_tenants_owner_user_id_fk ON tenants(owner_user_id) WHERE owner_user_id IN (SELECT id FROM users);
		`)

		return err
	}))
}
