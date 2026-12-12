package done

// Ve wraps a value and an error with validation methods.
// Ve 封装一个值和一个错误，配合验证方法。
type Ve[V any] struct {
	V V
	E error
}

// VE creates a Ve instance with a value and error.
// Accepts two params: one is any value and one is error interface.
// VE 创建一个 Ve 实例，包含值和错误。
// 接受两个参数：任意值和错误接口。
func VE[V any](val V, err error) *Ve[V] {
	return &Ve[V]{
		V: val,
		E: err,
	}
}

// Done checks if error exists and panics, then returns the value.
// The value is not checked and can be zero.
// Done 检查是否存在错误并触发 panic，然后返回值。
// 不检查值，可以是零值。
func (a *Ve[V]) Done() V {
	return a.checkDone(2) // Check error and panic if exists, the value is not checked // 检查错误，存在则 panic，值不检查
}

// Must checks if error exists and panics, then returns the value.
// The value is not checked and can be zero.
// Must 检查是否存在错误并触发 panic，然后返回值。
// 不检查值，可以是零值。
func (a *Ve[V]) Must() V {
	return a.checkDone(2) // Check error and panic if exists, the value is not checked // 检查错误，存在则 panic，值不检查
}

// Soft logs a warning if error exists, then returns the value.
// Returns the value without checking.
// Soft 如果存在错误则记录告警，然后返回值。
// 返回值但不检查。
func (a *Ve[V]) Soft() V {
	warnOnCause(a.E, 2) // Log warning if error exists // 有错误时记录告警
	return a.V          // Return value without checking // 返回值但不检查
}

// Omit returns the value and ignores the error.
// The value is returned unchanged, including zero and unexpected values.
// Omit 返回值并忽视错误。
// 值可能是正常值、零值或异常值。
func (a *Ve[V]) Omit() V {
	return a.V // Return value even if error exists // 即使有错误也返回值
}

// Skip returns the value and ignores the error.
// The value is returned unchanged, including zero and unexpected values.
// Skip 返回值并忽视错误。
// 值可能是正常值、零值或异常值。
func (a *Ve[V]) Skip() V {
	return a.V // Return value even if error exists // 即使有错误也返回值
}

// checkDone panics when the error exists, then returns the value
// skip counts the frames above checkDone to the line the log reports, see panicOnCause
// Methods of Vce, Vbe and the rest use checkDone(2) in place of Done(), so the log points at the code that uses them
//
// checkDone 在有错误时 panic，然后返回值
// skip 是从 checkDone 往上数、日志要报告的那一层，见 panicOnCause
// Vce、Vbe 等类型的方法调用 checkDone(2) 而不是 Done()，日志就指向调用它们的代码
func (a *Ve[V]) checkDone(skip int) V {
	panicOnCause(a.E, skip+1)
	return a.V
}
