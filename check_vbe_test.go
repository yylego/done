package done

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestVbe_TRUE checks the methods that need a true value
// TestVbe_TRUE 检查要求值为 true 的各方法
func TestVbe_TRUE(t *testing.T) {
	t.Run("case-1", func(t *testing.T) {
		VBE(strconv.ParseBool("true")).TRUE()
		VBE(strconv.ParseBool("true")).Yes()
		VBE(strconv.ParseBool("true")).YES()
		VBE(strconv.ParseBool("true")).OK()
	})

	t.Run("case-2", func(t *testing.T) {
		const message = "SHOULD BE TRUE BUT IS FALSE"
		require.PanicsWithError(t, message, func() { VBE(strconv.ParseBool("false")).TRUE() })
		require.PanicsWithError(t, message, func() { VBE(strconv.ParseBool("false")).Yes() })
		require.PanicsWithError(t, message, func() { VBE(strconv.ParseBool("false")).YES() })
		require.PanicsWithError(t, message, func() { VBE(strconv.ParseBool("false")).OK() })
	})
}

// TestVbe_FALSE checks the methods that need a false value
// TestVbe_FALSE 检查要求值为 false 的各方法
func TestVbe_FALSE(t *testing.T) {
	t.Run("case-1", func(t *testing.T) {
		VBE(strconv.ParseBool("false")).FALSE()
		VBE(strconv.ParseBool("false")).No()
		VBE(strconv.ParseBool("false")).NO()
		VBE(strconv.ParseBool("false")).Not()
	})

	t.Run("case-2", func(t *testing.T) {
		const message = "SHOULD BE FALSE BUT IS TRUE"
		require.PanicsWithError(t, message, func() { VBE(strconv.ParseBool("true")).FALSE() })
		require.PanicsWithError(t, message, func() { VBE(strconv.ParseBool("true")).No() })
		require.PanicsWithError(t, message, func() { VBE(strconv.ParseBool("true")).NO() })
		require.PanicsWithError(t, message, func() { VBE(strconv.ParseBool("true")).Not() })
	})
}
