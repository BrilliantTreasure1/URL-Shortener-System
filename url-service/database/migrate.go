package database

import (
	"database/sql"
)

func Migrate(db *sql.DB) error {

	queries := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id SERIAL PRIMARY KEY,
			username VARCHAR(255) NOT NULL,
			email VARCHAR(255) NOT NULL UNIQUE,
			phonenumber VARCHAR(20) NOT NULL,
			password VARCHAR(255) NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,

		`CREATE SEQUENCE IF NOT EXISTS link_code_seq`,

		`CREATE TABLE IF NOT EXISTS short_code_pool (
			code VARCHAR(32) PRIMARY KEY,
			status VARCHAR(16) NOT NULL DEFAULT 'available',
			generated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			assigned_at TIMESTAMPTZ,
			released_at TIMESTAMPTZ
		)`,

		`CREATE INDEX IF NOT EXISTS idx_short_code_pool_available
			ON short_code_pool (status)
			WHERE status = 'available'`,

		`CREATE TABLE IF NOT EXISTS links (
			id SERIAL PRIMARY KEY,
			user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			original_url TEXT NOT NULL,
			short_code VARCHAR(64) NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			expires_at TIMESTAMPTZ,
			is_active BOOLEAN NOT NULL DEFAULT TRUE,
			disabled_at TIMESTAMPTZ
		)`,

		`ALTER TABLE links ADD COLUMN IF NOT EXISTS disabled_at TIMESTAMPTZ`,

		// Backfill pool from existing links so current short codes remain reserved.
		`INSERT INTO short_code_pool (code, status, generated_at, assigned_at)
			SELECT short_code, 'assigned', created_at, created_at
			FROM links
			ON CONFLICT (code) DO NOTHING`,

		// Replace global short_code uniqueness with "one active assignment per code".
		`ALTER TABLE links DROP CONSTRAINT IF EXISTS links_short_code_key`,

		`CREATE UNIQUE INDEX IF NOT EXISTS uniq_links_active_short_code
			ON links (short_code)
			WHERE is_active = true`,

		`CREATE INDEX IF NOT EXISTS idx_links_user_id ON links(user_id)`,

		`CREATE INDEX IF NOT EXISTS idx_links_short_code ON links(short_code)`,
	}

	for _, query := range queries {
		if _, err := db.Exec(query); err != nil {
			return err
		}
	}

	return nil
}