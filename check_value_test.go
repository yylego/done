package done

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestGood tests the Good function with non-zero values.
// TestGood 测试 Good 函数处理非零值。
func TestGood(t *testing.T) {
	Good(&Example{})
	Good(Example{
		S: "xyz",
	})
}

// TestNice tests the Nice function returns non-zero values.
// TestNice 测试 Nice 函数返回非零值。
func TestNice(t *testing.T) {
	a := Nice(Example{
		S: "abc",
	})
	require.Equal(t, "abc", a.S)
	p := Nice(&Example{
		S: "uvw",
	})
	require.Equal(t, "uvw", p.S)
}

// TestZero tests the Zero function with zero values.
// TestZero 测试 Zero 函数处理零值。
func TestZero(t *testing.T) {
	Zero((*Example)(nil))
	Zero(Example{})
}

// TestSure checks Sure returns a non-zero value, and panics on a zero one
// TestSure 检查 Sure 返回非零值，遇到零值触发 panic
func TestSure(t *testing.T) {
	require.Equal(t, "abc", Sure("abc"))

	require.PanicsWithError(t, "SHOULD BE SURE BUT IS ZERO", func() { Sure("") })
}

// TestFine checks Fine passes a non-zero value, and panics on a zero one
// TestFine 检查 Fine 遇到非零值通过，遇到零值触发 panic
func TestFine(t *testing.T) {
	Fine("abc")

	require.PanicsWithError(t, "SHOULD BE FINE BUT IS ZERO", func() { Fine("") })
}

// TestSafe checks Safe passes a non-zero value, and panics on a zero one
// TestSafe 检查 Safe 遇到非零值通过，遇到零值触发 panic
func TestSafe(t *testing.T) {
	Safe("abc")

	require.PanicsWithError(t, "SHOULD BE SAFE BUT IS ZERO", func() { Safe("") })
}

// TestNone checks None passes a zero value, and panics on a non-zero one
// TestNone 检查 None 遇到零值通过，遇到非零值触发 panic
func TestNone(t *testing.T) {
	None("")

	require.PanicsWithError(t, "SHOULD BE NONE BUT NOT NONE", func() { None("abc") })
}

// Example is a test struct with a string field.
// Example 是包含字符串字段的测试结构体。
type Example struct {
	S string
}

// TestNull tests the Null function ensures pointer is nil.
// TestNull 测试 Null 函数确保指针是 nil。
func TestNull(t *testing.T) {
	var example *Example
	Null(example)

	require.Panics(t, func() {
		Null(&Example{
			S: "abc",
		})
	})
}

// TestFull tests the Full function ensures pointer is not nil.
// TestFull 测试 Full 函数确保指针非 nil。
func TestFull(t *testing.T) {
	res := Full(&Example{
		S: "abc",
	})
	require.Equal(t, "abc", res.S)

	require.Panics(t, func() {
		var example *Example
		Full(example)
	})
}
