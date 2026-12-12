package done

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestVpe_Full checks the methods that need a non-nil pointer
// TestVpe_Full 检查要求指针非 nil 的各方法
func TestVpe_Full(t *testing.T) {
	t.Run("case-1", func(t *testing.T) {
		require.Equal(t, "example.com", VPE(url.Parse("https://example.com/a")).Sure().Host)
		require.Equal(t, "example.com", VPE(url.Parse("https://example.com/a")).Nice().Host)
		require.Equal(t, "example.com", VPE(url.Parse("https://example.com/a")).Full().Host)
		VPE(url.Parse("https://example.com/a")).Good()
		VPE(url.Parse("https://example.com/a")).Fine()
		VPE(url.Parse("https://example.com/a")).Safe()
	})

	// A function can return a nil pointer without an error, such as when no record is found
	// 函数可能返回 nil 指针而不返回错误，比如没找到记录
	t.Run("case-2", func(t *testing.T) {
		find := func() (*url.URL, error) { return nil, nil }

		require.PanicsWithError(t, "SHOULD BE SURE BUT IS ZERO", func() { VPE(find()).Sure() })
		require.PanicsWithError(t, "SHOULD BE NICE BUT IS ZERO", func() { VPE(find()).Nice() })
		require.PanicsWithError(t, "SHOULD BE FULL BUT IS NULL", func() { VPE(find()).Full() })
		require.PanicsWithError(t, "SHOULD BE GOOD BUT IS ZERO", func() { VPE(find()).Good() })
		require.PanicsWithError(t, "SHOULD BE FINE BUT IS ZERO", func() { VPE(find()).Fine() })
		require.PanicsWithError(t, "SHOULD BE SAFE BUT IS ZERO", func() { VPE(find()).Safe() })
	})
}

// TestVpe_Null checks the methods that need a nil pointer
// TestVpe_Null 检查要求指针为 nil 的各方法
func TestVpe_Null(t *testing.T) {
	t.Run("case-1", func(t *testing.T) {
		find := func() (*url.URL, error) { return nil, nil }

		VPE(find()).Zero()
		VPE(find()).None()
		VPE(find()).Null()
	})

	t.Run("case-2", func(t *testing.T) {
		require.PanicsWithError(t, "SHOULD BE ZERO BUT NOT ZERO", func() { VPE(url.Parse("https://example.com/a")).Zero() })
		require.PanicsWithError(t, "SHOULD BE NONE BUT NOT NONE", func() { VPE(url.Parse("https://example.com/a")).None() })
		require.PanicsWithError(t, "SHOULD BE NULL BUT IS FULL", func() { VPE(url.Parse("https://example.com/a")).Null() })
	})
}
