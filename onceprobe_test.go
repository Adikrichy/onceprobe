package onceprobe

import "testing"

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
	result := CheckEffect(effect, before)
	if !result {
		t.Error("Expected effect check to pass")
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
	result := CheckEffect(effect, before)
	if result {
		t.Error("Expected CheckEffect to reject duplicate effects")
	}

}
