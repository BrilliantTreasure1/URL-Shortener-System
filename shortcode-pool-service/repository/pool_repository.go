package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type PoolRepository struct {
	db *sql.DB
}

func NewPoolRepository(db *sql.DB) *PoolRepository {
	return &PoolRepository{db: db}
}

func (r *PoolRepository) InsertAvailableBatch(ctx context.Context, codes []string) (int64, error) {
	if len(codes) == 0 {
		return 0, nil
	}

	values := make([]string, 0, len(codes))
	args := make([]any, 0, len(codes))
	for i, code := range codes {
		values = append(values, "($"+strconv.Itoa(i+1)+", 'available')")
		args = append(args, code)
	}

	query := fmt.Sprintf(
		"INSERT INTO short_code_pool (code, status) VALUES %s ON CONFLICT (code) DO NOTHING",
		strings.Join(values, ","),
	)

	res, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return 0, err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}
	return affected, nil
}

func (r *PoolRepository) CountAvailable(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM short_code_pool WHERE status = 'available'`).Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (r *PoolRepository) ExpireLinks(ctx context.Context) (int64, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	rows, err := tx.QueryContext(
		ctx,
		`UPDATE links
		 SET is_active = false,
		     disabled_at = COALESCE(disabled_at, expires_at)
		 WHERE is_active = true
		   AND expires_at IS NOT NULL
		   AND expires_at < NOW()
		 RETURNING short_code, expires_at`,
	)
	if err != nil {
		return 0, err
	}

	type expiredCode struct {
		code       string
		releasedAt time.Time
	}
	expired := make([]expiredCode, 0)

	for rows.Next() {
		var item expiredCode
		if err := rows.Scan(&item.code, &item.releasedAt); err != nil {
			rows.Close()
			return 0, err
		}
		expired = append(expired, item)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return 0, err
	}
	rows.Close()

	for _, item := range expired {
		_, err := tx.ExecContext(
			ctx,
			`UPDATE short_code_pool
			 SET status = 'cooldown',
			     released_at = COALESCE(released_at, $2)
			 WHERE code = $1`,
			item.code,
			item.releasedAt,
		)
		if err != nil {
			return 0, err
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return int64(len(expired)), nil
}

func (r *PoolRepository) ReleaseCooldownCodes(ctx context.Context, cooldown time.Duration) (int64, error) {
	if cooldown < 0 {
		return 0, fmt.Errorf("cooldown cannot be negative")
	}

	cutoff := time.Now().Add(-cooldown)

	res, err := r.db.ExecContext(
		ctx,
		`UPDATE short_code_pool AS p
		 SET status = 'available'
		 WHERE p.status = 'cooldown'
		   AND p.released_at <= $1
		   AND NOT EXISTS (
		       SELECT 1
		       FROM links AS l
		       WHERE l.short_code = p.code
		         AND l.is_active = true
		   )`,
		cutoff,
	)
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}
