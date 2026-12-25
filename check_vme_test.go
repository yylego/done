package done

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestVme_Some checks the methods that need entries: the map passes when it has some, and panics when it has none
// TestVme_Some 检查要求有条目的各方法：map 有条目时通过，没有条目时触发 panic
func TestVme_Some(t *testing.T) {
	t.Run("case-1", func(t *testing.T) {
		require.Equal(t, map[string][]string{"page": {"1"}}, VME(url.ParseQuery("page=1")).Sure())
		require.Equal(t, map[string][]string{"page": {"1"}}, VME(url.ParseQuery("page=1")).Nice())
		require.Equal(t, map[string][]string{"page": {"1"}}, VME(url.ParseQuery("page=1")).Some())
		VME(url.ParseQuery("page=1")).Good()
		VME(url.ParseQuery("page=1")).Fine()
		VME(url.ParseQuery("page=1")).Safe()
		VME(url.ParseQuery("page=1")).Have()
	})

	t.Run("case-2", func(t *testing.T) {
		const message = "SHOULD HAVE SOME BUT IS NONE"
		require.PanicsWithError(t, message, func() { VME(url.ParseQuery("")).Sure() })
		require.PanicsWithError(t, message, func() { VME(url.ParseQuery("")).Nice() })
		require.PanicsWithError(t, message, func() { VME(url.ParseQuery("")).Some() })
		require.PanicsWithError(t, message, func() { VME(url.ParseQuery("")).Good() })
		require.PanicsWithError(t, message, func() { VME(url.ParseQuery("")).Fine() })
		require.PanicsWithError(t, message, func() { VME(url.ParseQuery("")).Safe() })
		require.PanicsWithError(t, message, func() { VME(url.ParseQuery("")).Have() })
	})
}

// TestVme_None checks the methods that need a map without entries
// TestVme_None 检查要求 map 为空的各方法
func TestVme_None(t *testing.T) {
	t.Run("case-1", func(t *testing.T) {
		VME(url.ParseQuery("")).Zero()
		VME(url.ParseQuery("")).None()
		VME(url.ParseQuery("")).Void()
	})

	t.Run("case-2", func(t *testing.T) {
		const message = "SHOULD BE NONE BUT HAVE SOME. size=1"
		require.PanicsWithError(t, message, func() { VME(url.ParseQuery("page=1")).Zero() })
		require.PanicsWithError(t, message, func() { VME(url.ParseQuery("page=1")).None() })
		require.PanicsWithError(t, message, func() { VME(url.ParseQuery("page=1")).Void() })
	})
}

// TestVme_Size checks Size, Len and Length compare the count of entries with the given one
// TestVme_Size 检查 Size、Len、Length 把条目个数跟给定值比较
func TestVme_Size(t *testing.T) {
	t.Run("case-1", func(t *testing.T) {
		VME(url.ParseQuery("page=1&size=20")).Size(2)
		VME(url.ParseQuery("page=1&size=20")).Len(2)
		VME(url.ParseQuery("page=1&size=20")).Length(2)
	})

	t.Run("case-2", func(t *testing.T) {
		const message = "SIZE IS NOT SAME. size=1 want=2"
		require.PanicsWithError(t, message, func() { VME(url.ParseQuery("page=1")).Size(2) })
		require.PanicsWithError(t, message, func() { VME(url.ParseQuery("page=1")).Len(2) })
		require.PanicsWithError(t, message, func() { VME(url.ParseQuery("page=1")).Length(2) })
	})
}
