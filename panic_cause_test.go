package zaplog

import (
	"testing"

	"github.com/pkg/errors"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

func TestWithPanicCause(t *testing.T) {
	core, logs := observer.New(zapcore.DebugLevel)
	zapLog := zap.New(core)
	cause := errors.New("no disk space remains")

	func() {
		defer func() {
			value, ok := recover().(error)
			require.True(t, ok)
			require.ErrorIs(t, value, cause)
		}()
		zapLog.WithOptions(WithPanicCause(cause)).Panic("write config", zap.Error(cause))
	}()

	// The PANIC log is written before the panic
	// PANIC 日志在触发 panic 前写出
	entries := logs.TakeAll()
	require.Len(t, entries, 1)
	require.Equal(t, zapcore.PanicLevel, entries[0].Level)

	// Without the option, zap panics with the message string
	// 不加这个选项时，zap 用日志消息字符串 panic
	require.PanicsWithValue(t, "write config", func() {
		zapLog.Panic("write config", zap.Error(cause))
	})
}
