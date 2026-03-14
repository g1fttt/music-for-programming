package utils

import "cmp"

func Clamp[T cmp.Ordered](value, min_, max_ T) T {
	return min(max(value, min_), max_)
}
