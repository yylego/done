package done

// Vme wraps a map value and an error with map validation methods.
// Embeds Ve to provide basic error handling methods. M means map type.
// Vme 封装一个 map 值和一个错误，配合 map 验证方法。
// 通过内嵌 Ve 提供基础错误处理方法。M 代表 map 类型。
type Vme[K comparable, V any] struct {
	*Ve[map[K]V]
}

// VME creates a Vme instance with a map value and error.
// Accepts two params: one is map and one is error interface.
// VME 创建一个 Vme 实例，包含 map 值和错误。
// 接受两个参数：map 和错误接口。
func VME[K comparable, V any](val map[K]V, err error) *Vme[K, V] {
	return &Vme[K, V]{
		Ve: VE[map[K]V](val, err),
	}
}

// Sure ensures no error and at least one map item, then returns the map.
// Sure 确保无错误且 map 非空，然后返回 map。
func (a *Vme[K, V]) Sure() map[K]V {
	v := a.checkDone(2)
	assertSome(len(v), 2)
	return v
}

// Nice ensures no error and at least one map item, then returns the map.
// Nice 确保无错误且 map 非空，然后返回 map。
func (a *Vme[K, V]) Nice() map[K]V {
	v := a.checkDone(2)
	assertSome(len(v), 2)
	return v
}

// Some ensures no error and at least one map item, then returns the map.
// Some 确保无错误且 map 非空，然后返回 map。
func (a *Vme[K, V]) Some() map[K]V {
	v := a.checkDone(2)
	assertSome(len(v), 2)
	return v
}

// Good ensures no error and at least one map item.
// Good 确保无错误且 map 非空。
func (a *Vme[K, V]) Good() {
	assertSome(len(a.checkDone(2)), 2)
}

// Fine ensures no error and at least one map item.
// Fine 确保无错误且 map 非空。
func (a *Vme[K, V]) Fine() {
	assertSome(len(a.checkDone(2)), 2)
}

// Safe ensures no error and at least one map item.
// Safe 确保无错误且 map 非空。
func (a *Vme[K, V]) Safe() {
	assertSome(len(a.checkDone(2)), 2)
}

// Have ensures no error and at least one map item.
// Have 确保无错误且 map 非空。
func (a *Vme[K, V]) Have() {
	assertSome(len(a.checkDone(2)), 2)
}

// Zero ensures no error and a map with no entries.
// Zero 确保无错误且 map 是空的。
func (a *Vme[K, V]) Zero() {
	assertNone(len(a.checkDone(2)), 2)
}

// None ensures no error and a map with no entries.
// None 确保无错误且 map 是空的。
func (a *Vme[K, V]) None() {
	assertNone(len(a.checkDone(2)), 2)
}

// Void ensures no error and a map with no entries.
// Void 确保无错误且 map 是空的。
func (a *Vme[K, V]) Void() {
	assertNone(len(a.checkDone(2)), 2)
}

// Size ensures no error and map has the given size.
// Size 确保无错误且 map 大小等于给定值。
func (a *Vme[K, V]) Size(n int) {
	assertSize(len(a.checkDone(2)), n, 2)
}

// Len ensures no error and map has the given length.
// Len 确保无错误且 map 长度等于给定值。
func (a *Vme[K, V]) Len(n int) {
	assertSize(len(a.checkDone(2)), n, 2)
}

// Length ensures no error and map has the given length.
// Length 确保无错误且 map 长度等于给定值。
func (a *Vme[K, V]) Length(n int) {
	assertSize(len(a.checkDone(2)), n, 2)
}
