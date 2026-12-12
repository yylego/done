package done

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestVe_Soft checks Soft, Omit and Skip give the value back when there is an error
// TestVe_Soft 检查有错误时 Soft、Omit、Skip 照样返回值
func TestVe_Soft(t *testing.T) {
	// When the input is out of range, ParseInt returns the closest int8 value with the cause
	// 超出范围时 ParseInt 同时返回错误和 int8 的边界值
	require.Equal(t, int64(127), VE(strconv.ParseInt("300", 10, 8)).Soft())
	require.Equal(t, int64(127), VE(strconv.ParseInt("300", 10, 8)).Omit())
	require.Equal(t, int64(127), VE(strconv.ParseInt("300", 10, 8)).Skip())
}

// TestVe_Fields checks V and E of the wrapping types are the ones the methods check
// TestVe_Fields 检查各封装类型的 V 和 E 就是方法检查的那一份
func TestVe_Fields(t *testing.T) {
	num := VNE(strconv.Atoi("1"))
	require.NoError(t, num.E)
	require.Equal(t, 1, num.V)

	num.V = 2
	require.Equal(t, 2, num.Done())
	require.Equal(t, 2, num.Gt(1))
}
