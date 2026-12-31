package redisstore

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"
	"golang.org/x/sync/singleflight"

	"shortener/internal/link"
)

type CachedLinks struct {
	group singleflight.Group
	next  link.Repository
	rdb   *redis.Client
}

func NewCachedLinks(next link.Repository, rdb *redis.Client) *CachedLinks {
	return &CachedLinks{next: next, rdb: rdb}
}

func (c *CachedLinks) Create(ctx context.Context, l *link.Link) error {
	if err := c.next.Create(ctx, l); err != nil {
		return err
	}
	if err := c.rdb.Del(ctx, "link:"+l.Code).Err(); err != nil {
		slog.WarnContext(ctx, "cache del", "err", err)
	}
	return nil
}

func (c *CachedLinks) GetByCode(ctx context.Context, code string) (*link.Link, error) {
	key := "link:" + code
	data, err := c.rdb.Get(ctx, key).Bytes()
	if err == nil {
		if len(data) == 0 {
			return nil, link.ErrNotFound
		}
		var l link.Link
		if json.Unmarshal(data, &l) == nil {
			return &l, nil
		}
	} else if !errors.Is(err, redis.Nil) {
		slog.WarnContext(ctx, "cache get", "err", err)
	}

	l, err := c.load(ctx, code)
	switch {
	case errors.Is(err, link.ErrNotFound):
		c.set(ctx, key, []byte{}, time.Minute)
	case err == nil:
		if b, mErr := json.Marshal(l); mErr == nil {
			c.set(ctx, key, b, time.Hour)
		}
	}
	return l, err
}

func (c *CachedLinks) set(ctx context.Context, key string, val []byte, ttl time.Duration) {
	if err := c.rdb.SetNX(ctx, key, val, ttl).Err(); err != nil {
		slog.WarnContext(ctx, "cache set", "err", err)
	}
}

type Limiter struct {
	rdb    *redis.Client
	limit  int64
	window time.Duration
}

func NewLimiter(rdb *redis.Client, limit int64, window time.Duration) *Limiter {
	return &Limiter{rdb: rdb, limit: limit, window: window}
}

func (l *Limiter) Allow(ctx context.Context, key string) (bool, error) {
	pipe := l.rdb.TxPipeline()
	n := pipe.Incr(ctx, "rate:"+key)
	pipe.ExpireNX(ctx, "rate:"+key, l.window)
	if _, err := pipe.Exec(ctx); err != nil {
		return false, err
	}
	return n.Val() <= l.limit, nil
}

func (c *CachedLinks) Deactivate(ctx context.Context, userID int64, code string) error {
	if err := c.next.Deactivate(ctx, userID, code); err != nil {
		return err
	}

	return c.rdb.Set(ctx, "link:"+code, []byte{}, time.Hour).Err()
}
