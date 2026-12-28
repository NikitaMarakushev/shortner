package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"shortener/internal/auth"
)

type Users struct{ pool *pgxpool.Pool }

func NewUsers(pool *pgxpool.Pool) *Users { return &Users{pool: pool} }

func (r *Users) Create(ctx context.Context, email, hash string) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO users (email, password_hash) VALUES ($1, $2)`, email, hash)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return auth.ErrEmailTaken
	}
	return err
}

func (r *Users) GetByEmail(ctx context.Context, email string) (id int64, hash string, err error) {
	err = r.pool.QueryRow(ctx,
		`SELECT id, password_hash FROM users WHERE email = $1`, email).Scan(&id, &hash)
	if errors.Is(err, pgx.ErrNoRows) {
		err = auth.ErrBadCredentials
	}
	return id, hash, err
}
