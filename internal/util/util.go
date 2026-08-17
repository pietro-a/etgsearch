package util

import "time"

func GetPtr[T int | int64 | float32 | float64 | time.Duration](v *T) T {
	if v == nil {
		return T(0)
	}
	return *v
}
