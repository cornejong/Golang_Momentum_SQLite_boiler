package tenant

import (
	"database/sql"

	"corne.dev/boilerplates/go_momentum/internal/dblite"
)

func init() {
	Migrations.Register(dblite.NewMigration(func(tx *sql.Tx) error {
		_, err := tx.Exec(`
			-- todo: migrate the tenant models

			-- Create files table
			CREATE TABLE IF NOT EXISTS files (
				id TEXT PRIMARY KEY,
				type TEXT NOT NULL, -- 'audio', 'image', 'video', 'document'
				path TEXT NOT NULL,
				name TEXT NOT NULL,
				extension TEXT,
				mime_type TEXT,
				size INTEGER NOT NULL DEFAULT 0,
				duration INTEGER, -- Duration in nanoseconds for audio/video files
				bitrate INTEGER,
				sample_rate INTEGER,
				channels INTEGER,
				checksum TEXT, -- MD5 checksum
				hash TEXT, -- SHA256 hash
				fingerprint_raw BLOB, -- Raw fingerprint data
				fingerprint_hash TEXT, -- Hash of the fingerprint
				waveform TEXT, -- SVG waveform representation for audio files
				mod_time DATETIME, -- Last modified time of the file
				created_at DATETIME NOT NULL,
				created_by TEXT NOT NULL,
				deleted_at DATETIME,
				deleted_by TEXT
			);

			-- Create indexes for files table
			CREATE INDEX IF NOT EXISTS idx_files_type ON files(type);
			CREATE INDEX IF NOT EXISTS idx_files_extension ON files(extension);
			CREATE INDEX IF NOT EXISTS idx_files_mime_type ON files(mime_type);
			CREATE INDEX IF NOT EXISTS idx_files_checksum ON files(checksum);
			CREATE INDEX IF NOT EXISTS idx_files_hash ON files(hash);
			CREATE INDEX IF NOT EXISTS idx_files_fingerprint_hash ON files(fingerprint_hash);
			CREATE INDEX IF NOT EXISTS idx_files_created_by ON files(created_by);
			CREATE INDEX IF NOT EXISTS idx_files_deleted_at ON files(deleted_at);
			CREATE INDEX IF NOT EXISTS idx_files_size ON files(size);
		`)

		return err
	}))
}
