package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"shortener/internal/link"
)

type Links struct{ pool *pgxpool.Pool }

func NewLinks(pool *pgxpool.Pool) *Links { return &Links{pool: pool} }

func (r *Links) Create(ctx context.Context, l *link.Link) error {
	err := r.pool.QueryRow(ctx,
		`INSERT INTO links (user_id, code, original_url, expires_at)
		 VALUES ($1, $2, $3, $4) RETURNING created_at`,
		l.UserID, l.Code, l.OriginalURL, l.ExpiresAt).Scan(&l.CreatedAt)

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return link.ErrCodeTaken
	}
	if err != nil {
		return fmt.Errorf("insert link: %w", err)
	}
	return nil
}

func (r *Links) GetByCode(ctx context.Context, code string) (*link.Link, error) {
	l := &link.Link{}
	err := r.pool.QueryRow(ctx,
		`SELECT code, original_url, expires_at, created_at
		 FROM links WHERE code = $1 AND is_active`, code).
		Scan(&l.Code, &l.OriginalURL, &l.ExpiresAt, &l.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, link.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("select link: %w", err)
	}
	return l, nil
}

func (r *Links) Deactivate(ctx context.Context, userID int64, code string) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE links SET is_active = FALSE WHERE code = $1 AND user_id = $2`,
		code, userID)
	if err != nil {
		return fmt.Errorf("deactivate link: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return link.ErrNotFound
	}
	return nil
}
