package redisstore

import (
	"context"
	"time"

	"shortener/internal/link"
)

func (c *CachedLinks) load(ctx context.Context, code string) (*link.Link, error) {
	v, err, _ := c.group.Do(code, func() (any, error) {
		dbCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
		defer cancel()
		return c.next.GetByCode(dbCtx, code)
	})
	if err != nil {
		return nil, err
	}
	return v.(*link.Link), nil
}
