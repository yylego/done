package done

import "github.com/pkg/errors"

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
	return Sure(a.checkDone(2))
}

// Nice ensures no error and value is not zero, then returns the value.
// Nice 确保无错误且值非零，然后返回值。
func (a *Vce[V]) Nice() V {
	return Nice(a.checkDone(2))
}

// Good ensures no error and value is not zero.
// Good 确保无错误且值非零。
func (a *Vce[V]) Good() {
	Good(a.checkDone(2))
}

// Fine ensures no error and value is not zero.
// Fine 确保无错误且值非零。
func (a *Vce[V]) Fine() {
	Fine(a.checkDone(2))
}

// Safe ensures no error and value is not zero.
// Safe 确保无错误且值非零。
func (a *Vce[V]) Safe() {
	Safe(a.checkDone(2))
}

// Zero ensures no error and value is zero.
// Zero 确保无错误且值是零值。
func (a *Vce[V]) Zero() {
	Zero(a.checkDone(2))
}

// None ensures no error and value is zero.
// None 确保无错误且值是零值。
func (a *Vce[V]) None() {
	None(a.checkDone(2))
}

// Same ensures no error and value equals the given value.
// Same 确保无错误且值等于给定值。
func (a *Vce[V]) Same(v V) {
	if x := a.checkDone(2); x != v {
		panic(errors.New("SHOULD BE SAME BUT IS DIFFERENT"))
	}
}

// Diff ensures no error and a value that differs from the given value.
// Diff 确保无错误且值不等于给定值。
func (a *Vce[V]) Diff(v V) {
	if x := a.checkDone(2); x == v {
		panic(errors.New("SHOULD BE DIFFERENT BUT IS SAME"))
	}
}

// Is ensures no error and value equals the given value.
// Is 确保无错误且值等于给定值。
func (a *Vce[V]) Is(v V) {
	if x := a.checkDone(2); x != v {
		panic(errors.New("SHOULD BE SAME BUT IS DIFFERENT"))
	}
}

// Equals ensures no error and value equals the given value.
// Equals 确保无错误且值等于给定值。
func (a *Vce[V]) Equals(v V) {
	if x := a.checkDone(2); x != v {
		panic(errors.New("SHOULD BE SAME BUT IS DIFFERENT"))
	}
}

// Different ensures no error and a value that differs from the given value.
// Different 确保无错误且值不等于给定值。
func (a *Vce[V]) Different(v V) {
	if x := a.checkDone(2); x == v {
		panic(errors.New("SHOULD BE DIFFERENT BUT IS SAME"))
	}
}
