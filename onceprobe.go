package onceprobe

import (
	"context"
	"fmt"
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
	Attempt func(ctx context.Context, retry bool) error
	Effects []Effect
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

	if err := c.Attempt(ctx, false); err != nil {
		return fmt.Errorf("attempt failed: %w", err)
	}

	for i, e := range c.Effects {
		if err := CheckEffect(e, before[i]); err != nil {
			return fmt.Errorf("effect failed: %w", err)
		}
	}
	return nil
}
