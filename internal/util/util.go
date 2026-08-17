package util

import (
	"time"

	"golang.org/x/exp/constraints"
)

func GetPtr[T constraints.Integer | constraints.Float | time.Duration](v *T) T {
	if v == nil {
		return T(0)
	}
	return *v
}

func CmpDelta[T constraints.Integer | constraints.Float | time.Duration](a, b, delta T) bool {
	if delta < 0 {
		delta = -delta
	}
	d := a - b
	if d < 0 {
		d = -d
	}
	return d <= delta
}
