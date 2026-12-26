package zaplog_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/zaplog"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

// newObservedZap gives a Zap whose logs are captured, so the tests can check what was written
// newObservedZap 返回一个日志会被捕获的 Zap，测试可以检查写出的内容
func newObservedZap() (*zaplog.Zap, *observer.ObservedLogs) {
	core, logs := observer.New(zapcore.DebugLevel)
	return zaplog.NewZap(zap.New(core, zap.AddCaller())), logs
}

// TestNewZap checks LOG is the given log, and SUG writes to the same place
// TestNewZap 检查 LOG 就是传入的日志，SUG 写到同一个地方
func TestNewZap(t *testing.T) {
	core, logs := observer.New(zapcore.DebugLevel)
	zapLog := zap.New(core)
	zp := zaplog.NewZap(zapLog)
	require.Same(t, zapLog, zp.LOG)

	zp.SUG.Info("abc")
	entries := logs.TakeAll()
	require.Len(t, entries, 1)
	require.Equal(t, "abc", entries[0].Message)
}

// TestZap_LOG checks the structured log writes the message and the fields
// TestZap_LOG 检查结构化日志写出消息和字段
func TestZap_LOG(t *testing.T) {
	zp, logs := newObservedZap()
	zp.LOG.Debug("hello", zap.String("a", "0"))

	entries := logs.TakeAll()
	require.Len(t, entries, 1)
	require.Equal(t, zapcore.DebugLevel, entries[0].Level)
	require.Equal(t, "hello", entries[0].Message)
	require.Equal(t, map[string]any{"a": "0"}, entries[0].ContextMap())
}

// TestZap_SUG checks the sugared log joins the args into the message, and takes name-value pairs with Debugw
// TestZap_SUG 检查 sugared 日志把参数拼进消息，用 Debugw 时接收键值对
func TestZap_SUG(t *testing.T) {
	zp, logs := newObservedZap()
	zp.SUG.Debug("abc", 1, 2)
	zp.SUG.Debugw("xyz", "num", 1024)

	entries := logs.TakeAll()
	require.Len(t, entries, 2)
	require.Equal(t, "abc1 2", entries[0].Message) // fmt.Sprint adds a space between two non-strings // fmt.Sprint 只在两个非字符串之间加空格
	require.Equal(t, "xyz", entries[1].Message)
	require.Equal(t, map[string]any{"num": int64(1024)}, entries[1].ContextMap())
}

// TestNewZapSkip checks a Zap made with NewZapSkip(1) inside a wrapping function reports the code that calls that function, LOG and SUG alike
// TestNewZapSkip 检查在辅助函数里用 NewZapSkip(1) 创建的 Zap，LOG 和 SUG 报告的都是调用这个辅助函数的代码
func TestNewZapSkip(t *testing.T) {
	core, logs := observer.New(zapcore.DebugLevel)
	zp := zaplog.NewZapSkip(zap.New(core, zap.AddCaller()), 1)
	logStep := func() {
		zp.LOG.Info("abc")
		zp.SUG.Info("xyz")
	}
	logStep()

	entries := logs.TakeAll()
	require.Len(t, entries, 2)
	for _, item := range entries {
		require.Equal(t, "github.com/yylego/zaplog_test.TestNewZapSkip", item.Caller.Function)
	}
}

// TestMustNewZap checks MustNewZap gives a Zap built from the Config, and panics when the Config fails Validate
// TestMustNewZap 检查 MustNewZap 返回按 Config 创建的 Zap，配置通不过 Validate 时 panic
func TestMustNewZap(t *testing.T) {
	zp := zaplog.MustNewZap(zaplog.NewConfig().WithLevel(zapcore.WarnLevel))
	require.False(t, zp.LOG.Core().Enabled(zapcore.InfoLevel))
	require.True(t, zp.SUG.Desugar().Core().Enabled(zapcore.WarnLevel))

	require.Panics(t, func() { zaplog.MustNewZap(zaplog.NewConfig().WithEncoding("text")) })
}

// TestZap_Close checks Close works on a log that writes to both stdout and a file, though stdout does not support sync in most cases
// TestZap_Close 检查同时写 stdout 和文件的日志能正常 Close，尽管 stdout 可能不支持 sync
func TestZap_Close(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.log")
	zp := zaplog.MustNewZap(zaplog.NewConfig().AddOutputPaths(path))
	zp.LOG.Info("abc")
	require.NoError(t, zp.Close())
}
