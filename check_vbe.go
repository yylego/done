package done

// Vbe wraps a boolean value and an error with boolean validation methods.
// Embeds Vce to provide comparable validation methods.
// Vbe 封装一个布尔值和一个错误，配合布尔验证方法。
// 通过内嵌 Vce 提供可比较验证方法。
type Vbe struct {
	*Vce[bool]
}

// VBE creates a Vbe instance with a boolean value and error.
// VBE 创建一个 Vbe 实例，包含布尔值和错误。
func VBE(val bool, err error) *Vbe {
	return &Vbe{
		Vce: VCE[bool](val, err),
	}
}

// TRUE ensures no error and value is true.
// TRUE 确保无错误且值是 true。
func (a *Vbe) TRUE() {
	assertTrue(a.checkDone(2), 2)
}

// FALSE ensures no error and value is false.
// FALSE 确保无错误且值是 false。
func (a *Vbe) FALSE() {
	assertFalse(a.checkDone(2), 2)
}

// Yes ensures no error and value is true.
// Yes 确保无错误且值是 true。
func (a *Vbe) Yes() {
	assertTrue(a.checkDone(2), 2)
}

// YES ensures no error and value is true.
// YES 确保无错误且值是 true。
func (a *Vbe) YES() {
	assertTrue(a.checkDone(2), 2)
}

// NO ensures no error and value is false.
// NO 确保无错误且值是 false。
func (a *Vbe) NO() {
	assertFalse(a.checkDone(2), 2)
}

// No ensures no error and value is false.
// No 确保无错误且值是 false。
func (a *Vbe) No() {
	assertFalse(a.checkDone(2), 2)
}

// OK ensures no error and value is true.
// OK 确保无错误且值是 true。
func (a *Vbe) OK() {
	assertTrue(a.checkDone(2), 2)
}

// Not ensures no error and value is false.
// Not 确保无错误且值是 false。
func (a *Vbe) Not() {
	assertFalse(a.checkDone(2), 2)
}
