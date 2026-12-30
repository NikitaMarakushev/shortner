//go:build integration

package redisstore

import (
    "context"
    "errors"
    "testing"

    "github.com/redis/go-redis/v9"
    "github.com/testcontainers/testcontainers-go"
    tcredis "github.com/testcontainers/testcontainers-go/modules/redis"

    "shortener/internal/link"
)

type slowRepo struct{ duringRead func() }

func (r *slowRepo) Create(context.Context, *link.Link) error       { return nil }
func (r *slowRepo) Deactivate(context.Context, int64, string) error { return nil }
func (r *slowRepo) GetByCode(context.Context, string) (*link.Link, error) {
    r.duringRead()
    return &link.Link{Code: "x", OriginalURL: "https://go.dev"}, nil
}

func TestStaleReadDoesNotReviveLink(t *testing.T) {
    ctx := context.Background()
    c, err := tcredis.Run(ctx, "redis:7-alpine")
    testcontainers.CleanupContainer(t, c)
    if err != nil {
        t.Fatal(err)
    }
    uri, err := c.ConnectionString(ctx)
    if err != nil {
        t.Fatal(err)
    }
    opts, err := redis.ParseURL(uri)
    if err != nil {
        t.Fatal(err)
    }
    rdb := redis.NewClient(opts)
    t.Cleanup(func() { _ = rdb.Close() })

    repo := &slowRepo{}
    cache := NewCachedLinks(repo, rdb)
    repo.duringRead = func() {
        if err := cache.Deactivate(ctx, 1, "x"); err != nil {
            t.Fatal(err)
        }
    }

    if _, err := cache.GetByCode(ctx, "x"); err != nil {
        t.Fatal(err)
    }

    if _, err := cache.GetByCode(ctx, "x"); !errors.Is(err, link.ErrNotFound) {
        t.Fatalf("got %v, want ErrNotFound", err)
    }
}
