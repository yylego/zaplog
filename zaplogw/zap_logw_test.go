package zaplogw

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

// TestNewZapLogw checks each method writes at its level with the name-value pairs, and Warning is the same as Warn
// Fatal is left out since it exits the process
// TestNewZapLogw 检查每个方法都按对应级别写出日志和键值对，Warning 跟 Warn 一样
// Fatal 会让进程退出，不在这里测
func TestNewZapLogw(t *testing.T) {
	core, logs := observer.New(zapcore.DebugLevel)
	zpw := NewZapLogw(zap.New(core).Sugar())
	zpw.Debug("debug", "num", 1)
	zpw.Info("info", "num", 2)
	zpw.Warn("warn", "num", 3)
	zpw.Warning("warning", "num", 4)
	zpw.Error("error", "num", 5)

	entries := logs.TakeAll()
	require.Len(t, entries, 5)
	levels := []zapcore.Level{zapcore.DebugLevel, zapcore.InfoLevel, zapcore.WarnLevel, zapcore.WarnLevel, zapcore.ErrorLevel}
	messages := []string{"debug", "info", "warn", "warning", "error"}
	for idx, item := range entries {
		require.Equal(t, levels[idx], item.Level)
		require.Equal(t, messages[idx], item.Message)
		require.Equal(t, map[string]any{"num": int64(idx + 1)}, item.ContextMap())
	}

	require.Panics(t, func() { zpw.Panic("panic") })
}
