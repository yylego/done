package done

import (
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestVae_Some checks the methods that need items: the slice passes when it has some, and panics when it has none
// TestVae_Some 检查要求有元素的各方法：切片有元素时通过，没有元素时触发 panic
func TestVae_Some(t *testing.T) {
	t.Run("case-1", func(t *testing.T) {
		require.Equal(t, []byte("demo"), VAE(base64.StdEncoding.DecodeString("ZGVtbw==")).Sure())
		require.Equal(t, []byte("demo"), VAE(base64.StdEncoding.DecodeString("ZGVtbw==")).Nice())
		require.Equal(t, []byte("demo"), VAE(base64.StdEncoding.DecodeString("ZGVtbw==")).Some())
		VAE(base64.StdEncoding.DecodeString("ZGVtbw==")).Good()
		VAE(base64.StdEncoding.DecodeString("ZGVtbw==")).Fine()
		VAE(base64.StdEncoding.DecodeString("ZGVtbw==")).Safe()
		VAE(base64.StdEncoding.DecodeString("ZGVtbw==")).Have()
	})

	t.Run("case-2", func(t *testing.T) {
		const message = "SHOULD HAVE SOME BUT IS NONE"
		require.PanicsWithError(t, message, func() { VAE(base64.StdEncoding.DecodeString("")).Sure() })
		require.PanicsWithError(t, message, func() { VAE(base64.StdEncoding.DecodeString("")).Nice() })
		require.PanicsWithError(t, message, func() { VAE(base64.StdEncoding.DecodeString("")).Some() })
		require.PanicsWithError(t, message, func() { VAE(base64.StdEncoding.DecodeString("")).Good() })
		require.PanicsWithError(t, message, func() { VAE(base64.StdEncoding.DecodeString("")).Fine() })
		require.PanicsWithError(t, message, func() { VAE(base64.StdEncoding.DecodeString("")).Safe() })
		require.PanicsWithError(t, message, func() { VAE(base64.StdEncoding.DecodeString("")).Have() })
	})
}

// TestVae_None checks the methods that need a slice without items
// TestVae_None 检查要求切片为空的各方法
func TestVae_None(t *testing.T) {
	t.Run("case-1", func(t *testing.T) {
		VAE(base64.StdEncoding.DecodeString("")).Zero()
		VAE(base64.StdEncoding.DecodeString("")).None()
		VAE(base64.StdEncoding.DecodeString("")).Void()
	})

	t.Run("case-2", func(t *testing.T) {
		const message = "SHOULD BE NONE BUT HAVE SOME. size=4"
		require.PanicsWithError(t, message, func() { VAE(base64.StdEncoding.DecodeString("ZGVtbw==")).Zero() })
		require.PanicsWithError(t, message, func() { VAE(base64.StdEncoding.DecodeString("ZGVtbw==")).None() })
		require.PanicsWithError(t, message, func() { VAE(base64.StdEncoding.DecodeString("ZGVtbw==")).Void() })
	})
}

// TestVae_Length checks Size, Len and Length compare the count of items with the given one
// TestVae_Length 检查 Size、Len、Length 把元素个数跟给定值比较
func TestVae_Length(t *testing.T) {
	t.Run("case-1", func(t *testing.T) {
		VAE(base64.StdEncoding.DecodeString("ZGVtbw==")).Size(4)
		VAE(base64.StdEncoding.DecodeString("ZGVtbw==")).Len(4)
		VAE(base64.StdEncoding.DecodeString("ZGVtbw==")).Length(4)
	})

	t.Run("case-2", func(t *testing.T) {
		const message = "SIZE IS NOT SAME. size=4 want=3"
		require.PanicsWithError(t, message, func() { VAE(base64.StdEncoding.DecodeString("ZGVtbw==")).Size(3) })
		require.PanicsWithError(t, message, func() { VAE(base64.StdEncoding.DecodeString("ZGVtbw==")).Len(3) })
		require.PanicsWithError(t, message, func() { VAE(base64.StdEncoding.DecodeString("ZGVtbw==")).Length(3) })
	})
}
