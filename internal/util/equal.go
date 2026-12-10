package util

func Equal[T comparable](x *T, y *T) bool {
	if x == nil && y == nil {
		return true
	} else if x != nil && y != nil {
		return *x == *y
	}
	return false
}
