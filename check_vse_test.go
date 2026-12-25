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

// TestVse_Contains checks the string methods pass when the string matches
// TestVse_Contains 检查字符串符合要求时各方法通过
func TestVse_Contains(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "demo.txt")
	Done(os.WriteFile(path, []byte("demo"), 0o644))

	VSE(filepath.Abs(path)).Equals(path)
	VSE(filepath.Abs(path)).HasPrefix(root)
	VSE(filepath.Abs(path)).HasSuffix(".txt")
	VSE(filepath.Abs(path)).Contains("demo")
}

// TestVse_Mismatch checks the panic message shows both strings, and the log points at the line that uses done
// TestVse_Mismatch 检查不符合时 panic 消息带上两个字符串，日志指向调用 done 的那一行
func TestVse_Mismatch(t *testing.T) {
	core, logs := observer.New(zapcore.DebugLevel)
	saved := zaplog.LOGS
	zaplog.LOGS = zaplog.NewSkipLogs(zap.New(core, zap.AddCaller()))
	t.Cleanup(func() { zaplog.LOGS = saved })

	name := VSE(filepath.Rel("/a", "/a/demo.txt"))
	_, path, line, ok := runtime.Caller(0)
	require.PanicsWithError(t, `SHOULD BE SAME BUT IS DIFFERENT. v="demo.txt" want="demo.go"`, func() { name.Equals("demo.go") })
	require.PanicsWithError(t, `SHOULD HAVE PREFIX BUT NOT. v="demo.txt" prefix="test"`, func() { name.HasPrefix("test") })
	require.PanicsWithError(t, `SHOULD HAVE SUFFIX BUT NOT. v="demo.txt" suffix=".go"`, func() { name.HasSuffix(".go") })
	require.PanicsWithError(t, `SHOULD CONTAIN SUB BUT NOT. v="demo.txt" sub="test"`, func() { name.Contains("test") })
	require.True(t, ok)

	entries := logs.TakeAll()
	require.Len(t, entries, 4)
	for idx, entry := range entries {
		require.Equal(t, path, entry.Caller.File)
		require.Equal(t, line+1+idx, entry.Caller.Line)
	}
}
