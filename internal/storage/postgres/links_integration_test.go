//go:build integration

package postgres

import (
    "context"
    "errors"
    "testing"

    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/testcontainers/testcontainers-go"
    tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"

    "shortener/internal/link"
)

func TestLinks(t *testing.T) {
    ctx := context.Background()
    c, err := tcpostgres.Run(ctx, "postgres:17-alpine",
        tcpostgres.WithInitScripts(
            "../../../migrations/000001_init.up.sql",
            "../../../migrations/000002_users.up.sql"),
        tcpostgres.BasicWaitStrategies())
    testcontainers.CleanupContainer(t, c)
    if err != nil {
        t.Fatal(err)
    }
    dsn, err := c.ConnectionString(ctx, "sslmode=disable")
    if err != nil {
        t.Fatal(err)
    }
    pool, err := pgxpool.New(ctx, dsn)
    if err != nil {
        t.Fatal(err)
    }
    t.Cleanup(pool.Close)

    if err := NewUsers(pool).Create(ctx, "a@b.com", "hash"); err != nil {
        t.Fatal(err)
    }
    userID, _, err := NewUsers(pool).GetByEmail(ctx, "a@b.com")
    if err != nil {
        t.Fatal(err)
    }

    repo := NewLinks(pool)
    l := &link.Link{UserID: userID, Code: "golang", OriginalURL: "https://go.dev"}
    if err := repo.Create(ctx, l); err != nil {
        t.Fatal(err)
    }
    if err := repo.Create(ctx, l); !errors.Is(err, link.ErrCodeTaken) {
        t.Fatalf("duplicate: got %v", err)
    }
    if err := repo.Deactivate(ctx, userID+1, "golang"); !errors.Is(err, link.ErrNotFound) {
        t.Fatalf("foreign user: got %v", err)
    }
    if err := repo.Deactivate(ctx, userID, "golang"); err != nil {
        t.Fatal(err)
    }
    if _, err := repo.GetByCode(ctx, "golang"); !errors.Is(err, link.ErrNotFound) {
        t.Fatalf("after deactivate: got %v", err)
    }
}
