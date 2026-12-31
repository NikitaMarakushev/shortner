package postgres

import (
	"context"
	"fmt"

	"shortener/internal/link"
)

func (r *Links) ListByUser(ctx context.Context, userID, before int64, limit int) ([]link.ListItem, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, code, original_url, expires_at, created_at, is_active
         FROM links WHERE user_id = $1 AND id < $2
         ORDER BY id DESC LIMIT $3`, userID, before, limit)
	if err != nil {
		return nil, fmt.Errorf("list links: %w", err)
	}
	defer rows.Close()

	items := []link.ListItem{}
	for rows.Next() {
		var i link.ListItem
		if err := rows.Scan(&i.ID, &i.Code, &i.OriginalURL, &i.ExpiresAt, &i.CreatedAt, &i.Active); err != nil {
			return nil, fmt.Errorf("scan link: %w", err)
		}
		items = append(items, i)
	}
	return items, rows.Err()
}
