package done

import (
	"runtime"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/zaplog"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

// TestAssertLogSite checks that when a value does not match, the log points at the line that uses done, and holds the same message as the panic
// TestAssertLogSite 检查值不符合要求时，日志指向调用 done 的那一行，写的消息跟 panic 的一致
func TestAssertLogSite(t *testing.T) {
	core, logs := observer.New(zapcore.DebugLevel)
	saved := zaplog.LOGS
	zaplog.LOGS = zaplog.NewSkipLogs(zap.New(core, zap.AddCaller()))
	t.Cleanup(func() { zaplog.LOGS = saved })

	_, path, line, ok := runtime.Caller(0)
	require.Panics(t, func() { Sure(0) })
	require.Panics(t, func() { Nice(0) })
	require.Panics(t, func() { Good(0) })
	require.Panics(t, func() { Fine(0) })
	require.Panics(t, func() { Safe(0) })
	require.Panics(t, func() { Zero(1) })
	require.Panics(t, func() { None(1) })
	require.Panics(t, func() { Null(new(int)) })
	require.Panics(t, func() { Full[int](nil) })
	require.Panics(t, func() { VCE(strconv.Atoi("0")).Nice() })
	require.Panics(t, func() { VCE(strconv.Atoi("1")).Zero() })
	require.Panics(t, func() { VCE(strconv.Atoi("1")).Same(2) })
	require.Panics(t, func() { VCE(strconv.Atoi("1")).Diff(1) })
	require.Panics(t, func() { VNE(strconv.Atoi("1")).Gt(1) })
	require.Panics(t, func() { VBE(strconv.ParseBool("false")).TRUE() })
	require.Panics(t, func() { VBE(strconv.ParseBool("true")).FALSE() })
	require.Panics(t, func() { VSE(strconv.Unquote(`"a"`)).Same("b") })
	require.Panics(t, func() { VAE([]int{}, nil).Some() })
	require.Panics(t, func() { VAE([]int{1}, nil).Void() })
	require.Panics(t, func() { VME(map[int]int{1: 1}, nil).Size(2) })
	require.Panics(t, func() { VPE[int](nil, nil).Full() })
	require.Panics(t, func() { VPE(new(int), nil).Null() })
	require.True(t, ok)

	entries := logs.TakeAll()
	require.Len(t, entries, 22)
	for idx, entry := range entries {
		require.Equal(t, zapcore.PanicLevel, entry.Level)
		require.Equal(t, path, entry.Caller.File)
		require.Equal(t, line+1+idx, entry.Caller.Line)
	}
	require.Equal(t, map[string]any{"error": "SHOULD BE SURE BUT IS ZERO"}, entries[0].ContextMap())
	require.Equal(t, map[string]any{"error": `SHOULD BE SAME BUT IS DIFFERENT. v="a" want="b"`}, entries[16].ContextMap())
	require.Equal(t, map[string]any{"error": "SIZE IS NOT SAME. size=1 want=2"}, entries[19].ContextMap())
}
