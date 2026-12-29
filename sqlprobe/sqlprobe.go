package sqlprobe

import (
	"context"
	"database/sql"
	"fmt"
)

func CountRows(db *sql.DB, query string, args ...any) func(ctx context.Context) (int64, error) {
	return func(ctx context.Context) (int64, error) {
		var n int64
		err := db.QueryRowContext(ctx, query, args...).Scan(&n)
		if err != nil {
			return 0, fmt.Errorf("count: %w", err)
		}
		return n, nil
	}
}
