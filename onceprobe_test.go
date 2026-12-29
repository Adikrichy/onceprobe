package onceprobe

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestCheckEffect(t *testing.T) {
	orders := 100
	effect := Effect{
		Name: "orders",
		Want: 1,
		Count: func(ctx context.Context) (int64, error) {
			return int64(orders), nil
		},
	}

	before, err := effect.Count(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	orders++
	if err := CheckEffect(context.Background(), effect, before); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestCheckEffectDuplicate(t *testing.T) {
	orders := 100
	effect := Effect{
		Name: "orders",
		Want: 1,
		Count: func(ctx context.Context) (int64, error) {
			return int64(orders), nil
		},
	}

	before, err := effect.Count(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	orders += 2

	err = CheckEffect(context.Background(), effect, before)
	var ee *EffectError
	if !errors.As(err, &ee) {
		t.Fatalf("want EffectError, got %v", err)
	}

	if ee.Got != 2 || ee.Want != 1 {
		t.Errorf("unexpected: %+v", ee)
	}

}

func TestCheck_DetectsDuplicate(t *testing.T) {
	orders := 0
	c := Case{
		Attempt: func(ctx context.Context, retry bool) error {
			orders += 2
			return nil
		},

		Effects: []Effect{
			{
				Name: "orders",
				Want: 1,
				Count: func(ctx context.Context) (int64, error) {
					return int64(orders), nil
				},
			},
		},
	}

	err := Check(context.Background(), c)
	var ee *EffectError
	if !errors.As(err, &ee) {
		t.Fatalf("want EffectError, got %v", err)
	}

	if ee.Got != 2 || ee.Want != 1 {
		t.Errorf("unexpected: %+v", ee)
	}
}

func TestCheck_Success(t *testing.T) {
	orders := 0
	c := Case{
		Attempt: func(ctx context.Context, retry bool) error {
			orders++
			return nil
		},
		Effects: []Effect{
			{
				Name: "orders",
				Want: 1,
				Count: func(ctx context.Context) (int64, error) {
					return int64(orders), nil
				},
			},
		},
	}

	if err := Check(context.Background(), c); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestCheck_Parallel_DetectsDuplicate(t *testing.T) {
	var orders atomic.Int64
	c := Case{
		Parallel: 10,
		Attempt: func(ctx context.Context, retry bool) error {
			orders.Add(1)
			return nil
		},
		Effects: []Effect{
			{
				Name: "orders",
				Want: 1,
				Count: func(ctx context.Context) (int64, error) {
					return orders.Load(), nil
				},
			},
		},
	}

	err := Check(context.Background(), c)
	var ee *EffectError
	if !errors.As(err, &ee) {
		t.Fatalf("want EffectError, got %v", err)
	}

	if ee.Got != 10 {
		t.Errorf("unexpected: %+v", ee)
	}
}

func TestCheck_Retry_DetectsDuplicate(t *testing.T) {
	var orders atomic.Int64
	c := Case{
		Retries:  2,
		Parallel: 1,
		Attempt: func(ctx context.Context, retry bool) error {
			orders.Add(1)
			return nil
		},
		Effects: []Effect{
			{
				Name: "orders",
				Want: 1,
				Count: func(ctx context.Context) (int64, error) {
					return orders.Load(), nil
				},
			},
		},
	}
	err := Check(context.Background(), c)
	var ee *EffectError
	if !errors.As(err, &ee) {
		t.Fatalf("Want effect Eror %v", err)
	}

	if ee.Got != 3 {
		t.Errorf("got %d, want 3", ee.Got)
	}
}

func TestCheck_Retry_Success(t *testing.T) {
	var orders atomic.Int64
	var once sync.Once

	c := Case{
		Parallel: 1,
		Retries:  2,
		Attempt: func(ctx context.Context, retry bool) error {
			once.Do(func() { orders.Add(1) })
			return nil
		},

		Effects: []Effect{
			{
				Name:  "orders",
				Want:  1,
				Count: func(ctx context.Context) (int64, error) { return orders.Load(), nil },
			},
		},
	}

	if err := Check(context.Background(), c); err != nil {
		t.Errorf("unexpected error %v", err)
	}
}

func TestCheck_AsyncEffect_WithWait(t *testing.T) {
	var events atomic.Int64
	c := Case{
		Attempt: func(ctx context.Context, retry bool) error {
			time.AfterFunc(50*time.Millisecond, func() { events.Add(1) })
			return nil
		},

		Effects: []Effect{
			{
				Name:  "outbox",
				Want:  1,
				Wait:  500 * time.Millisecond,
				Count: func(ctx context.Context) (int64, error) { return events.Load(), nil },
			},
		},
	}

	if err := Check(context.Background(), c); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestCheck_AsyncEffect_NoWait(t *testing.T) {
	var events atomic.Int64
	c := Case{
		Attempt: func(ctx context.Context, retry bool) error {
			time.AfterFunc(50*time.Millisecond, func() { events.Add(1) })
			return nil
		},

		Effects: []Effect{
			{
				Name:  "outbox",
				Want:  1,
				Count: func(ctx context.Context) (int64, error) { return events.Load(), nil },
			},
		},
	}

	err := Check(context.Background(), c)
	var ee *EffectError
	if !errors.As(err, &ee) {
		t.Fatalf("unexpected %v", err)
	}

	if ee.Got != 0 || ee.Want != 1 {
		t.Errorf("unexpected %v", ee)
	}
}

func TestCheck_Settle_DetectsLateDuplicate(t *testing.T) {
	var events atomic.Int64
	c := Case{
		Attempt: func(ctx context.Context, retry bool) error {
			time.AfterFunc(20*time.Millisecond, func() { events.Add(1) })
			time.AfterFunc(100*time.Millisecond, func() { events.Add(1) })
			return nil
		},

		Effects: []Effect{
			{
				Name:   "outbox",
				Want:   1,
				Wait:   500 * time.Millisecond,
				Settle: 300 * time.Millisecond,
				Count:  func(ctx context.Context) (int64, error) { return events.Load(), nil },
			},
		},
	}
	err := Check(context.Background(), c)
	var ee *EffectError
	if !errors.As(err, &ee) {
		t.Fatalf("unexpected error %v", err)
	}

	if ee.Got != 2 || ee.Want != 1 {
		t.Errorf("Unexpected error %v", ee)
	}
}

func TestCheck_Settle_Success(t *testing.T) {
	var events atomic.Int64
	c := Case{
		Attempt: func(ctx context.Context, retry bool) error {
			time.AfterFunc(20*time.Millisecond, func() { events.Add(1) })
			return nil
		},

		Effects: []Effect{
			{
				Name:   "outbox",
				Want:   1,
				Wait:   500 * time.Millisecond,
				Settle: 100 * time.Millisecond,
				Count:  func(ctx context.Context) (int64, error) { return events.Load(), nil },
			},
		},
	}

	if err := Check(context.Background(), c); err != nil {
		t.Errorf("unexpected error: %v", err)
	}

}

func TestCheck_Two_Break_Attempts(t *testing.T) {
	var events, outbox atomic.Int64
	c := Case{
		Attempt: func(ctx context.Context, retry bool) error {
			events.Add(2)
			outbox.Add(2)
			return nil
		},

		Effects: []Effect{
			{
				Name:  "outbox",
				Want:  1,
				Count: func(ctx context.Context) (int64, error) { return outbox.Load(), nil },
			},

			{
				Name:  "events",
				Want:  1,
				Count: func(ctx context.Context) (int64, error) { return events.Load(), nil },
			},
		},
	}

	err := Check(context.Background(), c)
	if err == nil {
		t.Fatalf("expected error, got nil")
	}

	if !strings.Contains(err.Error(), "effect outbox: got delta 2, want 1") {
		t.Errorf("outbox missing from error: %v", err)
	}

	if !strings.Contains(err.Error(), "effect events: got delta 2, want 1") {
		t.Errorf("events missing from error: %v", err)
	}
}

func TestCheck_CountError(t *testing.T) {
	errDB := errors.New("db is down")
	c := Case{
		Attempt: func(ctx context.Context, retry bool) error {
			return nil
		},

		Effects: []Effect{
			{
				Name: "outbox",
				Want: 1,
				Count: func(ctx context.Context) (int64, error) {
					return 0, errDB
				},
			},
		},
	}

	err := Check(context.Background(), c)
	if !errors.Is(err, errDB) {
		t.Errorf("expected error %v, got %v", errDB, err)
	}

}
