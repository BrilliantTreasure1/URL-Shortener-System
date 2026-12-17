package link

import (
	"context"
	"database/sql"
	"time"

	entities "url-shortener/entities/link"
)

type LinkRepositoryPostgresql struct {
	db *sql.DB
}

func NewLinkRepositoryPostgresql(db *sql.DB) *LinkRepositoryPostgresql {
	return &LinkRepositoryPostgresql{
		db: db,
	}
}

func (r *LinkRepositoryPostgresql) Create(
	ctx context.Context,
	link *entities.Link,
) (*entities.Link, error) {

	query := `
		INSERT INTO links (
			user_id,
			original_url,
			short_code
		)
		VALUES ($1, $2, $3)
		RETURNING
			id,
			user_id,
			original_url,
			short_code,
			created_at,
			expires_at,
			is_active
	`

	var (
		id          int
		userID      int
		originalURL string
		shortCode   string
		createdAt   time.Time
		expiresAt   sql.NullTime
		isActive    bool
	)

	err := r.db.QueryRowContext(
		ctx,
		query,
		link.UserID(),
		link.OriginalURL(),
		link.ShortCode(),
	).Scan(
		&id,
		&userID,
		&originalURL,
		&shortCode,
		&createdAt,
		&expiresAt,
		&isActive,
	)

	if err != nil {
		return nil, err
	}

	var expiresAtPtr *time.Time
	if expiresAt.Valid {
		t := expiresAt.Time
		expiresAtPtr = &t
	}

	return entities.NewLinkWithState(
		&id,
		userID,
		originalURL,
		shortCode,
		createdAt,
		expiresAtPtr,
		isActive,
	)
}

func (r *LinkRepositoryPostgresql) CreateFromPool(
	ctx context.Context,
	userID int,
	originalURL string,
) (*entities.Link, error) {

	query := `
		WITH claimed AS (
			UPDATE short_code_pool
			SET status = 'assigned',
			    assigned_at = NOW()
			WHERE code = (
				SELECT code
				FROM short_code_pool
				WHERE status = 'available'
				FOR UPDATE SKIP LOCKED
				LIMIT 1
			)
			RETURNING code
		)
		INSERT INTO links (
			user_id,
			original_url,
			short_code
		)
		SELECT $1, $2, code
		FROM claimed
		RETURNING
			id,
			user_id,
			original_url,
			short_code,
			created_at,
			expires_at,
			is_active
	`

	var (
		id            int
		userIDDB      int
		originalURLDB string
		shortCode     string
		createdAt     time.Time
		expiresAt     sql.NullTime
		isActive      bool
	)

	err := r.db.QueryRowContext(ctx, query, userID, originalURL).Scan(
		&id,
		&userIDDB,
		&originalURLDB,
		&shortCode,
		&createdAt,
		&expiresAt,
		&isActive,
	)
	if err == sql.ErrNoRows {
		return nil, ErrPoolExhausted
	}
	if err != nil {
		return nil, err
	}

	var expiresAtPtr *time.Time
	if expiresAt.Valid {
		t := expiresAt.Time
		expiresAtPtr = &t
	}

	return entities.NewLinkWithState(
		&id,
		userIDDB,
		originalURLDB,
		shortCode,
		createdAt,
		expiresAtPtr,
		isActive,
	)
}

func (r *LinkRepositoryPostgresql) FindByShortCode(shortCode string) (*entities.Link, error) {

	// Prefer the active assignment for this code. With reuse enabled, a code may
	// have historical inactive rows; resolve must follow the current active one.
	query := `
		SELECT
			id,
			user_id,
			original_url,
			short_code,
			created_at,
			expires_at,
			is_active
		FROM links
		WHERE short_code = $1
		ORDER BY is_active DESC, id DESC
		LIMIT 1
	`

	var (
		id          int
		userID      int
		originalURL string
		shortCodeDB string
		createdAt   time.Time
		expiresAt   sql.NullTime
		isActive    bool
	)

	err := r.db.QueryRow(query, shortCode).Scan(
		&id,
		&userID,
		&originalURL,
		&shortCodeDB,
		&createdAt,
		&expiresAt,
		&isActive,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	var expiresAtPtr *time.Time
	if expiresAt.Valid {
		t := expiresAt.Time
		expiresAtPtr = &t
	}

	return entities.NewLinkWithState(
		&id,
		userID,
		originalURL,
		shortCodeDB,
		createdAt,
		expiresAtPtr,
		isActive,
	)
}

func (r *LinkRepositoryPostgresql) ListByUserID(userID int, offset int, limit int) ([]*entities.Link, int64, error) {

	query := `
		SELECT
			id,
			user_id,
			original_url,
			short_code,
			created_at,
			expires_at,
			is_active,
			COUNT(*) OVER() AS total
		FROM links
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.Query(query, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var (
		links []*entities.Link
		total int64
	)

	for rows.Next() {
		var (
			id          int
			userIDDB    int
			originalURL string
			shortCode   string
			createdAt   time.Time
			expiresAt   sql.NullTime
			isActive    bool
			rowTotal    int64
		)

		err := rows.Scan(
			&id,
			&userIDDB,
			&originalURL,
			&shortCode,
			&createdAt,
			&expiresAt,
			&isActive,
			&rowTotal,
		)
		if err != nil {
			return nil, 0, err
		}

		if total == 0 {
			total = rowTotal
		}

		var expiresAtPtr *time.Time
		if expiresAt.Valid {
			t := expiresAt.Time
			expiresAtPtr = &t
		}

		link, err := entities.NewLinkWithState(
			&id,
			userIDDB,
			originalURL,
			shortCode,
			createdAt,
			expiresAtPtr,
			isActive,
		)
		if err != nil {
			return nil, 0, err
		}

		links = append(links, link)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	if links == nil {
		links = []*entities.Link{}
	}

	return links, total, nil
}

func (r *LinkRepositoryPostgresql) DisableLink(userID int, shortCode string) (*entities.Link, error) {

	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	query := `
		UPDATE links
		SET is_active = false,
		    disabled_at = NOW()
		WHERE user_id = $1 AND short_code = $2 AND is_active = true
		RETURNING
			id,
			user_id,
			original_url,
			short_code,
			created_at,
			expires_at,
			is_active
	`

	var (
		id          int
		userIDDB    int
		originalURL string
		shortCodeDB string
		createdAt   time.Time
		expiresAt   sql.NullTime
		isActive    bool
	)

	err = tx.QueryRow(query, userID, shortCode).Scan(
		&id,
		&userIDDB,
		&originalURL,
		&shortCodeDB,
		&createdAt,
		&expiresAt,
		&isActive,
	)

	if err == sql.ErrNoRows {
		return r.handleDisableFallbackTx(tx, userID, shortCode)
	}

	if err != nil {
		return nil, err
	}

	// Move the code to cooldown in the same transaction. released_at marks the
	// start of the cooldown window and is intentionally not reset on release.
	_, err = tx.Exec(
		`UPDATE short_code_pool
		 SET status = 'cooldown',
		     released_at = NOW()
		 WHERE code = $1`,
		shortCode,
	)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	var expiresAtPtr *time.Time
	if expiresAt.Valid {
		t := expiresAt.Time
		expiresAtPtr = &t
	}

	return entities.NewLinkWithState(
		&id,
		userIDDB,
		originalURL,
		shortCodeDB,
		createdAt,
		expiresAtPtr,
		isActive,
	)
}

func (r *LinkRepositoryPostgresql) handleDisableFallbackTx(tx *sql.Tx, userID int, shortCode string) (*entities.Link, error) {

	query := `
		SELECT
			id,
			user_id,
			original_url,
			short_code,
			created_at,
			expires_at,
			is_active
		FROM links
		WHERE user_id = $1 AND short_code = $2
	`

	var (
		id          int
		userIDDB    int
		originalURL string
		shortCodeDB string
		createdAt   time.Time
		expiresAt   sql.NullTime
		isActive    bool
	)

	err := tx.QueryRow(query, userID, shortCode).Scan(
		&id,
		&userIDDB,
		&originalURL,
		&shortCodeDB,
		&createdAt,
		&expiresAt,
		&isActive,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return nil, ErrLinkAlreadyDisabled
}
