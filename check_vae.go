package done

// Vae wraps a slice value and an error with slice validation methods.
// Embeds Ve to provide basic error handling methods. A means slice type.
// Vae 封装一个切片值和一个错误，配合切片验证方法。
// 通过内嵌 Ve 提供基础错误处理方法。A 代表切片类型。
type Vae[V any] struct {
	*Ve[[]V]
}

// VAE creates a Vae instance with a slice value and error.
// Accepts two params: one is slice and one is error interface.
// VAE 创建一个 Vae 实例，包含切片值和错误。
// 接受两个参数：切片和错误接口。
func VAE[V any](val []V, err error) *Vae[V] {
	return &Vae[V]{
		Ve: VE[[]V](val, err),
	}
}

// Sure ensures no error and at least one slice element, then returns the slice.
// Sure 确保无错误且切片非空，然后返回切片。
func (a *Vae[V]) Sure() []V {
	v := a.checkDone(2)
	assertSome(len(v), 2)
	return v
}

// Nice ensures no error and at least one slice element, then returns the slice.
// Nice 确保无错误且切片非空，然后返回切片。
func (a *Vae[V]) Nice() []V {
	v := a.checkDone(2)
	assertSome(len(v), 2)
	return v
}

// Some ensures no error and at least one slice element, then returns the slice.
// Some 确保无错误且切片非空，然后返回切片。
func (a *Vae[V]) Some() []V {
	v := a.checkDone(2)
	assertSome(len(v), 2)
	return v
}

// Good ensures no error and at least one slice element.
// Good 确保无错误且切片非空。
func (a *Vae[V]) Good() {
	assertSome(len(a.checkDone(2)), 2)
}

// Fine ensures no error and at least one slice element.
// Fine 确保无错误且切片非空。
func (a *Vae[V]) Fine() {
	assertSome(len(a.checkDone(2)), 2)
}

// Safe ensures no error and at least one slice element.
// Safe 确保无错误且切片非空。
func (a *Vae[V]) Safe() {
	assertSome(len(a.checkDone(2)), 2)
}

// Have ensures no error and at least one slice element.
// Have 确保无错误且切片非空。
func (a *Vae[V]) Have() {
	assertSome(len(a.checkDone(2)), 2)
}

// Zero ensures no error and a slice length of zero.
// Zero 确保无错误且切片是空的。
func (a *Vae[V]) Zero() {
	assertNone(len(a.checkDone(2)), 2)
}

// None ensures no error and a slice length of zero.
// None 确保无错误且切片是空的。
func (a *Vae[V]) None() {
	assertNone(len(a.checkDone(2)), 2)
}

// Void ensures no error and a slice length of zero.
// Void 确保无错误且切片是空的。
func (a *Vae[V]) Void() {
	assertNone(len(a.checkDone(2)), 2)
}

// Size ensures no error and slice has the given size.
// Size 确保无错误且切片大小等于给定值。
func (a *Vae[V]) Size(n int) {
	assertSize(len(a.checkDone(2)), n, 2)
}

// Len ensures no error and slice has the given length.
// Len 确保无错误且切片长度等于给定值。
func (a *Vae[V]) Len(n int) {
	assertSize(len(a.checkDone(2)), n, 2)
}

// Length ensures no error and slice has the given length.
// Length 确保无错误且切片长度等于给定值。
func (a *Vae[V]) Length(n int) {
	assertSize(len(a.checkDone(2)), n, 2)
}
