package onceprobe

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

type Effect struct {
	Name  string
	Want  int64
	Count func() int64
}

type EffectError struct {
	Effect string
	Got    int64
	Want   int64
}

type Case struct {
	Attempt  func(ctx context.Context, retry bool) error
	Effects  []Effect
	Parallel int64
	Retries  int64
}

func (e *EffectError) Error() string {
	return fmt.Sprintf("effect %s: got delta %d, want %d", e.Effect, e.Got, e.Want)
}

func CheckEffect(effect Effect, before int64) error {
	after := effect.Count()
	diff := after - before
	if diff != effect.Want {
		return &EffectError{Effect: effect.Name, Got: diff, Want: effect.Want}
	}
	return nil
}

func Check(ctx context.Context, c Case) error {
	before := make([]int64, len(c.Effects))
	for i, e := range c.Effects {
		before[i] = e.Count()
	}

	n := c.Parallel
	if n <= 0 {
		n = 1
	}

	errs := make([]error, n)
	start := make(chan struct{})
	var wg sync.WaitGroup

	for i := int64(0); i < n; i++ {
		wg.Add(1)
		go func(i int64) {
			defer wg.Done()
			<-start
			errs[i] = c.Attempt(ctx, false)
		}(i)
	}

	close(start)
	wg.Wait()

	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("parallel attempts failed: %w", err)
	}

	for i := int64(0); i < c.Retries; i++ {
		if err := c.Attempt(ctx, true); err != nil {
			return fmt.Errorf("retry %d failed: %w", i+1, err)
		}
	}

	for i, e := range c.Effects {
		if err := CheckEffect(e, before[i]); err != nil {
			return fmt.Errorf("effect failed: %w", err)
		}
	}
	return nil
}
