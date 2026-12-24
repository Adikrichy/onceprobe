package onceprobe

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
)

func TestCheckEffect(t *testing.T) {
	orders := 100
	effect := Effect{
		Name: "orders",
		Want: 1,
		Count: func() int64 {
			return int64(orders)
		},
	}

	before := effect.Count()
	orders++
	if err := CheckEffect(effect, before); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestCheckEffectDuplicate(t *testing.T) {
	orders := 100
	effect := Effect{
		Name: "orders",
		Want: 1,
		Count: func() int64 {
			return int64(orders)
		},
	}

	before := effect.Count()
	orders += 2

	err := CheckEffect(effect, before)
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
				Count: func() int64 {
					return int64(orders)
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
				Count: func() int64 {
					return int64(orders)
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
				Count: func() int64 {
					return orders.Load()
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
				Count: func() int64 {
					return orders.Load()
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
