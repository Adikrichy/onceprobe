package onceprobe

import (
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
