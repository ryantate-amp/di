// Package di is a complete dependency injection framework for Go.
package di

// Check panics if err is non-nil.
func Check(err error) {
	if err != nil {
		panic(err)
	}
}

// Must extracts the value from a (T, error) return pair or panics.
func Must[T any](val T, err error) T {
	Check(err)
	return val
}
