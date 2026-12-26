package zaplog

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// WithPanicCause makes Panic panic with cause itself in place of the log message, so recover() gets the error back
// Without it zap panics with the message string, which drops the error that caused the panic
// The PANIC log comes out first as before, then the panic comes
//
//	zaplog.LOGS.Skip1.WithOptions(zaplog.WithPanicCause(err)).Panic("write config", zap.Error(err))
//
// WithPanicCause 让 Panic 直接用 cause 触发 panic，而不是用日志消息，recover() 拿到的就是这个错误
// zap 默认用日志消息字符串 panic，会丢掉引发 panic 的那个错误
// PANIC 日志照常先写出来，然后才 panic
func WithPanicCause(cause error) zap.Option {
	return zap.WithPanicHook(panicCauseHook{
		cause: cause,
	})
}

// panicCauseHook runs once the PANIC log is written, and panics with the cause
// panicCauseHook 在 PANIC 日志写完后执行，用 cause panic
type panicCauseHook struct {
	cause error
}

func (h panicCauseHook) OnWrite(*zapcore.CheckedEntry, []zapcore.Field) {
	panic(h.cause)
}
