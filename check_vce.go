package done

// Vce wraps a comparable value and an error with validation methods.
// Embeds Ve to provide basic error handling methods.
// Vce 封装一个可比较值和一个错误，配合验证方法。
// 通过内嵌 Ve 提供基础错误处理方法。
type Vce[V comparable] struct {
	*Ve[V]
}

// VCE creates a Vce instance with a comparable value and error.
// Accepts two params: one is comparable value and one is error interface.
// VCE 创建一个 Vce 实例，包含可比较值和错误。
// 接受两个参数：可比较值和错误接口。
func VCE[V comparable](val V, err error) *Vce[V] {
	return &Vce[V]{
		Ve: VE[V](val, err),
	}
}

// Sure ensures no error and value is not zero, then returns the value.
// Sure 确保无错误且值非零，然后返回值。
func (a *Vce[V]) Sure() V {
	v := a.checkDone(2)
	assertNonZero(v, "SURE", 2)
	return v
}

// Nice ensures no error and value is not zero, then returns the value.
// Nice 确保无错误且值非零，然后返回值。
func (a *Vce[V]) Nice() V {
	v := a.checkDone(2)
	assertNonZero(v, "NICE", 2)
	return v
}

// Good ensures no error and value is not zero.
// Good 确保无错误且值非零。
func (a *Vce[V]) Good() {
	assertNonZero(a.checkDone(2), "GOOD", 2)
}

// Fine ensures no error and value is not zero.
// Fine 确保无错误且值非零。
func (a *Vce[V]) Fine() {
	assertNonZero(a.checkDone(2), "FINE", 2)
}

// Safe ensures no error and value is not zero.
// Safe 确保无错误且值非零。
func (a *Vce[V]) Safe() {
	assertNonZero(a.checkDone(2), "SAFE", 2)
}

// Zero ensures no error and value is zero.
// Zero 确保无错误且值是零值。
func (a *Vce[V]) Zero() {
	assertZero(a.checkDone(2), "ZERO", 2)
}

// None ensures no error and value is zero.
// None 确保无错误且值是零值。
func (a *Vce[V]) None() {
	assertZero(a.checkDone(2), "NONE", 2)
}

// Same ensures no error and value equals the given value.
// Same 确保无错误且值等于给定值。
func (a *Vce[V]) Same(v V) {
	assertSame(a.checkDone(2), v, 2)
}

// Diff ensures no error and a value that differs from the given value.
// Diff 确保无错误且值不等于给定值。
func (a *Vce[V]) Diff(v V) {
	assertDiff(a.checkDone(2), v, 2)
}

// Is ensures no error and value equals the given value.
// Is 确保无错误且值等于给定值。
func (a *Vce[V]) Is(v V) {
	assertSame(a.checkDone(2), v, 2)
}

// Equals ensures no error and value equals the given value.
// Equals 确保无错误且值等于给定值。
func (a *Vce[V]) Equals(v V) {
	assertSame(a.checkDone(2), v, 2)
}

// Different ensures no error and a value that differs from the given value.
// Different 确保无错误且值不等于给定值。
func (a *Vce[V]) Different(v V) {
	assertDiff(a.checkDone(2), v, 2)
}
