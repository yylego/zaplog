// Package zaplogw: Adapts zap.SugaredLogger to kvs/fields style interfaces
// Provides both Warn and Warning methods to match various logging interfaces
//
// zaplogw: 将 zap.SugaredLogger 适配到 kvs/fields 风格接口
// 同时提供 Warn 和 Warning 方法以满足不同日志接口的需求
package zaplogw

import "go.uber.org/zap"

// ZapLogw wraps zap.SugaredLogger to provide kvs/fields style logging interface
// Fits custom logging interfaces that accept a message and key-value data
// Implements both Warn and Warning methods to match various interface definitions
// Note: Set the sug instance's skip depth so logs point to the invoking code
//
// ZapLogw 封装 zap.SugaredLogger 以提供 kvs/fields 风格的日志接口
// 在传递给期望 message + 键值数据 的自定义日志接口时很有用
// 同时实现 Warn 和 Warning 方法以满足不同的接口定义
// 注意: sug 实例应设置适当的跳过以显示正确的调用位置
type ZapLogw struct {
	sug *zap.SugaredLogger // Underlying sugared log // 底层 sugared 日志实例
}

// NewZapLogw wraps zap.SugaredLogger in a new ZapLogw instance
// NewZapLogw 从 zap.SugaredLogger 创建新的 ZapLogw 封装器
func NewZapLogw(sug *zap.SugaredLogger) *ZapLogw {
	return &ZapLogw{
		sug: sug,
	}
}

// Debug logs a DEBUG message with key-value pairs
// Debug 使用键值对在 debug 级别记录消息
func (w *ZapLogw) Debug(msg string, kvs ...any) {
	w.sug.Debugw(msg, kvs...)
}

// Info logs an INFO message with key-value pairs
// Info 使用键值对在 info 级别记录消息
func (w *ZapLogw) Info(msg string, kvs ...any) {
	w.sug.Infow(msg, kvs...)
}

// Error logs an ERROR message with key-value pairs
// Error 使用键值对在 error 级别记录消息
func (w *ZapLogw) Error(msg string, kvs ...any) {
	w.sug.Errorw(msg, kvs...)
}

// Fatal logs a FATAL message with key-value pairs then calls os.Exit(1)
// Fatal 使用键值对在 fatal 级别记录消息然后调用 os.Exit(1)
func (w *ZapLogw) Fatal(msg string, kvs ...any) {
	w.sug.Fatalw(msg, kvs...)
}

// Panic logs a PANIC message with key-value pairs then panics
// Panic 使用键值对在 panic 级别记录消息然后 panic
func (w *ZapLogw) Panic(msg string, kvs ...any) {
	w.sug.Panicw(msg, kvs...)
}

// Warning logs a WARN message with key-value pairs (alias)
// Warning 使用键值对在 warn 级别记录消息 (别名)
func (w *ZapLogw) Warning(msg string, kvs ...any) {
	w.sug.Warnw(msg, kvs...)
}

// Warn logs a WARN message with key-value pairs
// Warn 使用键值对在 warn 级别记录消息
func (w *ZapLogw) Warn(msg string, kvs ...any) {
	w.sug.Warnw(msg, kvs...)
}
