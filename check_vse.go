package done

import "strings"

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

// HasPrefix ensures no error and string has the given prefix.
// HasPrefix 确保无错误且字符串以给定前缀开头。
func (a *Vse) HasPrefix(prefix string) {
	if v := a.checkDone(2); !strings.HasPrefix(v, prefix) {
		panicMismatch(2, "SHOULD HAVE PREFIX BUT NOT. v=%q prefix=%q", v, prefix)
	}
}

// HasSuffix ensures no error and string has the given suffix.
// HasSuffix 确保无错误且字符串以给定后缀结尾。
func (a *Vse) HasSuffix(suffix string) {
	if v := a.checkDone(2); !strings.HasSuffix(v, suffix) {
		panicMismatch(2, "SHOULD HAVE SUFFIX BUT NOT. v=%q suffix=%q", v, suffix)
	}
}

// Contains ensures no error and string contains the given substring.
// Contains 确保无错误且字符串包含给定子串。
func (a *Vse) Contains(sub string) {
	if v := a.checkDone(2); !strings.Contains(v, sub) {
		panicMismatch(2, "SHOULD CONTAIN SUB BUT NOT. v=%q sub=%q", v, sub)
	}
}
