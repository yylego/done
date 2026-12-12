package done

import (
	"strings"

	"github.com/pkg/errors"
)

// Vse wraps a string value and an error with string validation methods.
// Embeds Vce to provide comparable validation methods.
// Vse 封装一个字符串值和一个错误，配合字符串验证方法。
// 通过内嵌 Vce 提供可比较验证方法。
type Vse struct {
	*Vce[string]
}

// VSE creates a Vse instance with a string value and error.
// VSE 创建一个 Vse 实例，包含字符串值和错误。
func VSE(val string, err error) *Vse {
	return &Vse{
		Vce: VCE[string](val, err),
	}
}

// Equals ensures no error and string equals the given string.
// Equals 确保无错误且字符串等于给定字符串。
func (a *Vse) Equals(s string) {
	if v := a.checkDone(2); v != s {
		panicOnCause(errors.Errorf("SHOULD BE SAME BUT IS DIFFERENT. v=%q s=%q", v, s), 2)
	}
}

// HasPrefix ensures no error and string has the given prefix.
// HasPrefix 确保无错误且字符串包含给定前缀。
func (a *Vse) HasPrefix(prefix string) {
	if v := a.checkDone(2); !strings.HasPrefix(v, prefix) {
		panicOnCause(errors.Errorf("SHOULD HAVE PREFIX BUT NOT. v=%q prefix=%q", v, prefix), 2)
	}
}

// HasSuffix ensures no error and string has the given suffix.
// HasSuffix 确保无错误且字符串包含给定后缀。
func (a *Vse) HasSuffix(suffix string) {
	if v := a.checkDone(2); !strings.HasSuffix(v, suffix) {
		panicOnCause(errors.Errorf("SHOULD HAVE SUFFIX BUT NOT. v=%q suffix=%q", v, suffix), 2)
	}
}

// Contains ensures no error and string contains the given substring.
// Contains 确保无错误且字符串包含给定子串。
func (a *Vse) Contains(sub string) {
	if v := a.checkDone(2); !strings.Contains(v, sub) {
		panicOnCause(errors.Errorf("SHOULD CONTAIN SUB BUT NOT. v=%q sub=%q", v, sub), 2)
	}
}
