package postgres

import "context"

func (r *Links) Owns(ctx context.Context, userID int64, code string) (bool, error) {
	var ok bool
	err := r.pool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM links WHERE code = $1 AND user_id = $2)`,
		code, userID).Scan(&ok)
	return ok, err
}
