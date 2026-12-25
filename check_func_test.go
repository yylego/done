package done

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/zaplog"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

// TestDone checks Done passes without an error, and panics with the same error when there is one
// TestDone 检查没有错误时 Done 通过，有错误时用同一个错误触发 panic
func TestDone(t *testing.T) {
	path := filepath.Join(t.TempDir(), "demo.txt")
	Done(os.WriteFile(path, []byte("demo"), 0o644))

	_, cause := os.Stat(filepath.Join(t.TempDir(), "missing.txt"))
	require.ErrorIs(t, cause, os.ErrNotExist)
	require.PanicsWithValue(t, cause, func() { Done(cause) })
}

// TestMust checks Must passes without an error, and panics with the same error when there is one
// TestMust 检查没有错误时 Must 通过，有错误时用同一个错误触发 panic
func TestMust(t *testing.T) {
	path := filepath.Join(t.TempDir(), "demo.txt")
	Must(os.WriteFile(path, []byte("demo"), 0o644))

	_, cause := os.Stat(filepath.Join(t.TempDir(), "missing.txt"))
	require.ErrorIs(t, cause, os.ErrNotExist)
	require.PanicsWithValue(t, cause, func() { Must(cause) })
}

// TestSoft checks Soft logs a warning that points at the line that uses it, and the code goes on
// TestSoft 检查 Soft 打告警日志，日志指向调用它的那一行，代码继续往下执行
func TestSoft(t *testing.T) {
	core, logs := observer.New(zapcore.DebugLevel)
	saved := zaplog.LOGS
	zaplog.LOGS = zaplog.NewSkipLogs(zap.New(core, zap.AddCaller()))
	t.Cleanup(func() { zaplog.LOGS = saved })

	_, cause := os.Stat(filepath.Join(t.TempDir(), "missing.txt"))
	_, path, line, ok := runtime.Caller(0)
	Soft(cause)
	require.True(t, ok)

	entries := logs.TakeAll()
	require.Len(t, entries, 1)
	require.Equal(t, zapcore.WarnLevel, entries[0].Level)
	require.Equal(t, "done", entries[0].Message)
	require.Equal(t, path, entries[0].Caller.File)
	require.Equal(t, line+1, entries[0].Caller.Line)
}

// TestFata checks Fata writes a log that ends the process, and the log points at the line that uses it
// The hook turns the process exit into a panic, so the test can go on
//
// TestFata 检查 Fata 打 FATAL 日志，日志指向调用它的那一行
// 钩子把退出进程换成 panic，测试才能继续执行
func TestFata(t *testing.T) {
	core, logs := observer.New(zapcore.DebugLevel)
	saved := zaplog.LOGS
	zaplog.LOGS = zaplog.NewSkipLogs(zap.New(core, zap.AddCaller(), zap.WithFatalHook(zapcore.WriteThenPanic)))
	t.Cleanup(func() { zaplog.LOGS = saved })

	Fata(nil)
	require.Empty(t, logs.TakeAll())

	_, cause := os.Stat(filepath.Join(t.TempDir(), "missing.txt"))
	_, path, line, ok := runtime.Caller(0)
	require.Panics(t, func() { Fata(cause) })
	require.True(t, ok)

	entries := logs.TakeAll()
	require.Len(t, entries, 1)
	require.Equal(t, zapcore.FatalLevel, entries[0].Level)
	require.Equal(t, "done", entries[0].Message)
	require.Equal(t, path, entries[0].Caller.File)
	require.Equal(t, line+1, entries[0].Caller.Line)
}

// TestLogSite checks the log of each wrapping type points at the line that uses done
// TestLogSite 检查每个封装类型的日志都指向调用 done 的那一行
func TestLogSite(t *testing.T) {
	core, logs := observer.New(zapcore.DebugLevel)
	saved := zaplog.LOGS
	zaplog.LOGS = zaplog.NewSkipLogs(zap.New(core, zap.AddCaller()))
	t.Cleanup(func() { zaplog.LOGS = saved })

	_, cause := os.Stat(filepath.Join(t.TempDir(), "missing.txt"))
	_, path, line, ok := runtime.Caller(0)
	require.PanicsWithValue(t, cause, func() { Done(cause) })
	require.PanicsWithValue(t, cause, func() { Must(cause) })
	require.PanicsWithValue(t, cause, func() { VE(1, cause).Done() })
	require.PanicsWithValue(t, cause, func() { VE(1, cause).Must() })
	require.PanicsWithValue(t, cause, func() { VCE(1, cause).Done() })
	require.PanicsWithValue(t, cause, func() { VCE(1, cause).Sure() })
	require.PanicsWithValue(t, cause, func() { VCE(1, cause).Same(1) })
	require.PanicsWithValue(t, cause, func() { VBE(true, cause).TRUE() })
	require.PanicsWithValue(t, cause, func() { VAE([]int{1}, cause).Have() })
	require.PanicsWithValue(t, cause, func() { VME(map[int]int{1: 1}, cause).Len(1) })
	require.PanicsWithValue(t, cause, func() { VNE(2, cause).Gt(1) })
	require.PanicsWithValue(t, cause, func() { VPE(new(int), cause).Full() })
	require.PanicsWithValue(t, cause, func() { VSE("a", cause).Done() })
	require.PanicsWithValue(t, cause, func() { VSE("a", cause).Same("a") })
	require.PanicsWithValue(t, cause, func() { VSE("a", cause).Contains("a") })
	require.True(t, ok)

	entries := logs.TakeAll()
	require.Len(t, entries, 15)
	for idx, entry := range entries {
		require.Equal(t, zapcore.PanicLevel, entry.Level)
		require.Equal(t, "done", entry.Message)
		require.Equal(t, path, entry.Caller.File)
		require.Equal(t, line+1+idx, entry.Caller.Line)
	}
}
