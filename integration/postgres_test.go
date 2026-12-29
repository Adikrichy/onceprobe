package integration

import (
	"context"
	"database/sql"
	"errors"
	"github.com/Adikrichy/onceprobe"
	"github.com/Adikrichy/onceprobe/sqlprobe"
	_ "github.com/jackc/pgx/v5/stdlib"
	"testing"
)

const dsn = "postgres://postgres:test@localhost:5433/postgres?sslmode=disable"

func TestPostgres_DetectsDuplicate(t *testing.T) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("err")
	}

	defer db.Close()

	_, err = db.Exec("DROP TABLE IF EXISTS orders; CREATE TABLE orders (id SERIAL PRIMARY KEY, key TEXT NOT NULL)")
	if err != nil {
		t.Fatalf("err")
	}

	c := onceprobe.Case{
		Parallel: 10,
		Retries:  2,
		Attempt: func(ctx context.Context, retry bool) error {
			_, err := db.ExecContext(ctx, "INSERT INTO orders (key) VALUES ($1)", "key-123")
			return err
		},
		Effects: []onceprobe.Effect{
			{
				Name:  "orders",
				Want:  1,
				Count: sqlprobe.CountRows(db, "SELECT COUNT(*) FROM orders WHERE key = $1", "key-123"),
			},
		},
	}

	err = onceprobe.Check(context.Background(), c)
	var ee *onceprobe.EffectError
	if !errors.As(err, &ee) {
		t.Fatalf("want EffectError, got %v", err)
	}

	if ee.Got != 12 {
		t.Errorf("got %d, want 12", ee.Got)
	}
}
