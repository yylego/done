package done

import (
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// TestVne_Gt checks Gt, Lt, Gte and Lte return the value when the comparison holds
// TestVne_Gt 检查比较成立时 Gt、Lt、Gte、Lte 返回值
func TestVne_Gt(t *testing.T) {
	t.Run("case-1", func(t *testing.T) {
		require.Equal(t, int64(3), VNE(strconv.ParseInt("3", 10, 64)).Gt(2))
		require.Equal(t, int64(2), VNE(strconv.ParseInt("2", 10, 64)).Lt(3))
		require.Equal(t, int64(3), VNE(strconv.ParseInt("3", 10, 64)).Gte(3))
		require.Equal(t, int64(2), VNE(strconv.ParseInt("2", 10, 64)).Lte(2))
	})

	// The type of the base comes from the value, so a negative base does not compile with uint64
	// 基准值的类型跟着值走，值是 uint64 时传负数编译不过
	t.Run("case-2", func(t *testing.T) {
		require.Equal(t, uint64(3), VNE(strconv.ParseUint("3", 10, 64)).Gt(2))
		require.Equal(t, uint64(2), VNE(strconv.ParseUint("2", 10, 64)).Lt(3))
	})

	// When the comparison fails, the message shows both numbers
	// 比较不成立时，消息里带上两个数
	t.Run("case-3", func(t *testing.T) {
		require.PanicsWithError(t, "SHOULD BE x > BASE BUT NOT. x=2 BASE=2", func() { VNE(strconv.Atoi("2")).Gt(2) })
		require.PanicsWithError(t, "SHOULD BE x < BASE BUT NOT. x=2 BASE=2", func() { VNE(strconv.Atoi("2")).Lt(2) })
		require.PanicsWithError(t, "SHOULD BE x >= BASE BUT NOT. x=2 BASE=3", func() { VNE(strconv.Atoi("2")).Gte(3) })
		require.PanicsWithError(t, "SHOULD BE x <= BASE BUT NOT. x=2 BASE=1", func() { VNE(strconv.Atoi("2")).Lte(1) })
	})

	// Types based on numbers work too, such as time.Duration
	// 以数字为底层类型的类型同样可用，比如 time.Duration
	t.Run("case-4", func(t *testing.T) {
		require.Equal(t, 3*time.Second, VNE(time.ParseDuration("3s")).Gt(time.Second))
		require.PanicsWithError(t, "SHOULD BE SAME BUT IS DIFFERENT. v=3s want=1s", func() { VNE(time.ParseDuration("3s")).Same(time.Second) })
	})

	// NaN is outside each range, ParseFloat accepts it as valid input
	// NaN 不在任何范围内，ParseFloat 解析它并不返回错误
	t.Run("case-5", func(t *testing.T) {
		require.PanicsWithError(t, "SHOULD BE x > BASE BUT NOT. x=NaN BASE=0", func() { VNE(strconv.ParseFloat("NaN", 64)).Gt(0) })
		require.PanicsWithError(t, "SHOULD BE x <= BASE BUT NOT. x=NaN BASE=0", func() { VNE(strconv.ParseFloat("NaN", 64)).Lte(0) })
	})
}

// TestVne_Nice checks Vne has the methods of Vce too
// TestVne_Nice 检查 Vce 的方法在数字上同样可用
func TestVne_Nice(t *testing.T) {
	require.Equal(t, 1, VNE(strconv.Atoi("1")).Nice())
	VNE(strconv.Atoi("0")).Zero()
	VNE(strconv.Atoi("200")).Same(200)
}
