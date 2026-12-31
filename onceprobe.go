package onceprobe

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

type Effect struct {
	Name   string
	Want   int64
	Count  func(ctx context.Context) (int64, error)
	Wait   time.Duration
	Settle time.Duration
}

type EffectError struct {
	Effect string
	Got    int64
	Want   int64
}

type Case struct {
	Attempt    func(ctx context.Context, retry bool) error
	Effects    []Effect
	Parallel   int64
	Retries    int64
	AllowError func(err error) bool
}

func runAttempt(ctx context.Context, c Case, retry bool) error {
	err := c.Attempt(ctx, retry)
	if err != nil && c.AllowError != nil && c.AllowError(err) {
		return nil
	}
	return err
}

func (e *EffectError) Error() string {
	return fmt.Sprintf("effect %s: got delta %d, want %d", e.Effect, e.Got, e.Want)
}

func CheckEffect(ctx context.Context, effect Effect, before int64) error {
	count, err := effect.Count(ctx)
	if err != nil {
		return fmt.Errorf("count effect %s: %w", effect.Name, err)
	}
	diff := count - before
	if diff != effect.Want {
		return &EffectError{Effect: effect.Name, Got: diff, Want: effect.Want}
	}
	return nil
}

func Check(ctx context.Context, c Case) error {
	before := make([]int64, len(c.Effects))
	for i, e := range c.Effects {
		count, err := e.Count(ctx)
		if err != nil {
			return fmt.Errorf("count effect %s: %w", e.Name, err)
		}
		before[i] = count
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
			errs[i] = runAttempt(ctx, c, false)
		}(i)
	}

	close(start)
	wg.Wait()

	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("parallel attempts failed: %w", err)
	}

	for i := int64(0); i < c.Retries; i++ {
		if err := runAttempt(ctx, c, true); err != nil {
			return fmt.Errorf("retry %d failed: %w", i+1, err)
		}
	}

	var effectErrs []error
	for i, e := range c.Effects {
		if err := waitEffect(ctx, e, before[i]); err != nil {
			effectErrs = append(effectErrs, err)
		}
	}
	if len(effectErrs) > 0 {
		return fmt.Errorf("effect failed: %w", errors.Join(effectErrs...))
	}
	return nil
}

func waitEffect(ctx context.Context, e Effect, before int64) error {
	deadline := time.Now().Add(e.Wait)
	for {
		count, err := e.Count(ctx)
		if err != nil {
			return fmt.Errorf("count effect %s: %w", e.Name, err)
		}
		diff := count - before
		if diff > e.Want {
			return &EffectError{Effect: e.Name, Got: diff, Want: e.Want}
		}

		if diff == e.Want {
			return settleEffect(ctx, e, before)
		}

		if time.Now().After(deadline) {
			return &EffectError{Effect: e.Name, Got: diff, Want: e.Want}
		}

		select {
		case <-ctx.Done():
			return ctx.Err()

		case <-time.After(10 * time.Millisecond):
		}
	}
}

func settleEffect(ctx context.Context, e Effect, before int64) error {
	if e.Settle <= 0 {
		return nil
	}

	deadline := time.Now().Add(e.Settle)
	for time.Now().Before(deadline) {
		count, err := e.Count(ctx)
		if err != nil {
			return fmt.Errorf("count effect %s: %w", e.Name, err)
		}
		diff := count - before
		if diff != e.Want {
			return &EffectError{Effect: e.Name, Got: diff, Want: e.Want}
		}

		select {
		case <-ctx.Done():
			return ctx.Err()

		case <-time.After(10 * time.Millisecond):
		}
	}
	return nil
}
