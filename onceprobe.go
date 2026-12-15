package onceprobe

type Effect struct {
	Name  string
	Want  int64
	Count func() int64
}

func CheckEffect(effect Effect, before int64) bool {
	after := effect.Count()
	diff := after - before
	return diff == effect.Want
}
