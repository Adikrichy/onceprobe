package onceprobe

import (
	"errors"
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
