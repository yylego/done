package done

// Sure ensures the value is not zero and returns it.
// Panics if the value equals its zero value.
// Sure 确保值非零并返回该值。
// 如果值等于零值则触发 panic。
func Sure[V comparable](v V) V {
	assertNonZero(v, "SURE", 2)
	return v
}

// Nice ensures the value is not zero and returns it.
// Panics if the value equals its zero value.
// Nice 确保值非零并返回该值。
// 如果值等于零值则触发 panic。
func Nice[V comparable](v V) V {
	assertNonZero(v, "NICE", 2)
	return v
}

// Good ensures the value is not zero.
// Panics if the value equals its zero value.
// Good 确保值非零。
// 如果值等于零值则触发 panic。
func Good[V comparable](v V) {
	assertNonZero(v, "GOOD", 2)
}

// Fine ensures the value is not zero.
// Panics if the value equals its zero value.
// Fine 确保值非零。
// 如果值等于零值则触发 panic。
func Fine[V comparable](v V) {
	assertNonZero(v, "FINE", 2)
}

// Safe ensures the value is not zero.
// Panics if the value equals its zero value.
// Safe 确保值非零。
// 如果值等于零值则触发 panic。
func Safe[V comparable](v V) {
	assertNonZero(v, "SAFE", 2)
}

// Zero ensures the value is its type's zero value.
// Panics if the value is not zero (e.g., num is not 0, string is not "", pointer is not nil).
// Zero 确保值是其类型的零值。
// 如果值非零则触发 panic（例如数字非0、字符串非空、指针非nil）。
func Zero[V comparable](v V) {
	assertZero(v, "ZERO", 2)
}

// None ensures the value is its type's zero value.
// Panics if the value is not zero.
// None 确保值是其类型的零值。
// 如果值非零则触发 panic。
func None[V comparable](v V) {
	assertZero(v, "NONE", 2)
}

// Null ensures the pointer is nil.
// Panics if the pointer is not nil.
// Null 确保指针是 nil。
// 如果指针非 nil 则触发 panic。
func Null[T any](v *T) {
	assertNull(v, 2)
}

// Full ensures the pointer is not nil and returns it.
// Panics if the pointer is nil.
// Full 确保指针非 nil 并返回该指针。
// 如果指针是 nil 则触发 panic。
func Full[T any](v *T) *T {
	assertFull(v, 2)
	return v
}
