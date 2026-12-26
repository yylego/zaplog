package zaplogs

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"
)

// TestGetStdoutZapLogger checks the log accepts messages at and above the given threshold
// TestGetStdoutZapLogger 检查日志只输出给定级别及以上的日志
func TestGetStdoutZapLogger(t *testing.T) {
	zapLog := GetStdoutZapLogger(zapcore.InfoLevel)
	require.False(t, zapLog.Core().Enabled(zapcore.DebugLevel))
	require.True(t, zapLog.Core().Enabled(zapcore.InfoLevel))
	require.True(t, zapLog.Core().Enabled(zapcore.ErrorLevel))
}

func TestNewStdoutZapLogger(t *testing.T) {
	zapLog := NewStdoutZapLogger(EncodingJSON, false, zapcore.WarnLevel, 0)
	require.False(t, zapLog.Core().Enabled(zapcore.InfoLevel))
	require.True(t, zapLog.Core().Enabled(zapcore.WarnLevel))

	require.Panics(t, func() { NewStdoutZapLogger(EncodingJSON, false, zapcore.InvalidLevel, 0) })
	require.Panics(t, func() { NewStdoutZapLogger(EncodingJSON, false, zapcore.InfoLevel, -1) })
}
