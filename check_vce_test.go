package done

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestVce_Nice checks the methods that need a non-zero value
// TestVce_Nice 检查要求值非零的各方法
func TestVce_Nice(t *testing.T) {
	t.Run("case-1", func(t *testing.T) {
		require.Equal(t, 1, VCE(strconv.Atoi("1")).Done())
		require.Equal(t, 1, VCE(strconv.Atoi("1")).Sure())
		require.Equal(t, 1, VCE(strconv.Atoi("1")).Nice())
		VCE(strconv.Atoi("1")).Good()
		VCE(strconv.Atoi("1")).Fine()
		VCE(strconv.Atoi("1")).Safe()
	})

	t.Run("case-2", func(t *testing.T) {
		require.PanicsWithError(t, "SHOULD BE SURE BUT IS ZERO", func() { VCE(strconv.Atoi("0")).Sure() })
		require.PanicsWithError(t, "SHOULD BE NICE BUT IS ZERO", func() { VCE(strconv.Atoi("0")).Nice() })
		require.PanicsWithError(t, "SHOULD BE GOOD BUT IS ZERO", func() { VCE(strconv.Atoi("0")).Good() })
		require.PanicsWithError(t, "SHOULD BE FINE BUT IS ZERO", func() { VCE(strconv.Atoi("0")).Fine() })
		require.PanicsWithError(t, "SHOULD BE SAFE BUT IS ZERO", func() { VCE(strconv.Atoi("0")).Safe() })
	})
}

// TestVce_Zero checks the methods that need a zero value
// TestVce_Zero 检查要求值为零值的各方法
func TestVce_Zero(t *testing.T) {
	t.Run("case-1", func(t *testing.T) {
		VCE(strconv.Atoi("0")).Zero()
		VCE(strconv.Atoi("0")).None()
	})

	t.Run("case-2", func(t *testing.T) {
		require.PanicsWithError(t, "SHOULD BE ZERO BUT NOT ZERO", func() { VCE(strconv.Atoi("1")).Zero() })
		require.PanicsWithError(t, "SHOULD BE NONE BUT NOT NONE", func() { VCE(strconv.Atoi("1")).None() })
	})
}

// TestVce_Same checks the methods that compare the value with the given one
// TestVce_Same 检查把值跟给定值比较的各方法
func TestVce_Same(t *testing.T) {
	t.Run("case-1", func(t *testing.T) {
		VCE(strconv.Atoi("200")).Same(200)
		VCE(strconv.Atoi("200")).Is(200)
		VCE(strconv.Atoi("200")).Equals(200)
		VCE(strconv.Atoi("200")).Diff(404)
		VCE(strconv.Atoi("200")).Different(404)
	})

	t.Run("case-2", func(t *testing.T) {
		require.PanicsWithError(t, "SHOULD BE SAME BUT IS DIFFERENT. v=200 want=404", func() { VCE(strconv.Atoi("200")).Same(404) })
		require.PanicsWithError(t, "SHOULD BE SAME BUT IS DIFFERENT. v=200 want=404", func() { VCE(strconv.Atoi("200")).Is(404) })
		require.PanicsWithError(t, "SHOULD BE SAME BUT IS DIFFERENT. v=200 want=404", func() { VCE(strconv.Atoi("200")).Equals(404) })
		require.PanicsWithError(t, "SHOULD BE DIFFERENT BUT IS SAME. v=200", func() { VCE(strconv.Atoi("200")).Diff(200) })
		require.PanicsWithError(t, "SHOULD BE DIFFERENT BUT IS SAME. v=200", func() { VCE(strconv.Atoi("200")).Different(200) })
	})
}
