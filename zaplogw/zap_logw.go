// Package zaplogw: Adapts zap.SugaredLogger to kvs/fields style interfaces
// Provides both Warn and Warning methods to satisfy various logging interface needs
//
// zaplogw: 将 zap.SugaredLogger 适配到 kvs/fields 风格接口
// 同时提供 Warn 和 Warning 方法以满足不同日志接口的需求
package zaplogw

import "go.uber.org/zap"

// ZapLogw wraps zap.SugaredLogger to provide kvs/fields style logging interface
// Handy when passing to custom logging interfaces that expect message + key-value data
// Implements both Warn and Warning methods to satisfy various interface definitions
// Note: The sug instance should have appropriate skip to show correct call location
//
// ZapLogw 封装 zap.SugaredLogger 以提供 kvs/fields 风格的日志接口
// 在传递给期望 message + 键值数据 的自定义日志接口时很有用
// 同时实现 Warn 和 Warning 方法以满足不同的接口定义
// 注意: sug 实例应设置适当的跳过以显示正确的调用位置
type ZapLogw struct {
	sug *zap.SugaredLogger // Underlying sugared log // 底层 sugared 日志实例
}

// NewZapLogw creates a new ZapLogw wrapper from zap.SugaredLogger
// NewZapLogw 从 zap.SugaredLogger 创建新的 ZapLogw 封装器
func NewZapLogw(sug *zap.SugaredLogger) *ZapLogw {
	return &ZapLogw{sug: sug}
}

// Debug logs a message with key-value pairs at debug level
// Debug 使用键值对在 debug 级别记录消息
func (l *ZapLogw) Debug(msg string, kvs ...interface{}) {
	l.sug.Debugw(msg, kvs...)
}

// Info logs a message with key-value pairs at info level
// Info 使用键值对在 info 级别记录消息
func (l *ZapLogw) Info(msg string, kvs ...interface{}) {
	l.sug.Infow(msg, kvs...)
}

// Error logs a message with key-value pairs at error level
// Error 使用键值对在 error 级别记录消息
func (l *ZapLogw) Error(msg string, kvs ...interface{}) {
	l.sug.Errorw(msg, kvs...)
}

// Fatal logs a message with key-value pairs at fatal level then calls os.Exit(1)
// Fatal 使用键值对在 fatal 级别记录消息然后调用 os.Exit(1)
func (l *ZapLogw) Fatal(msg string, kvs ...interface{}) {
	l.sug.Fatalw(msg, kvs...)
}

// Panic logs a message with key-value pairs at panic level then panics
// Panic 使用键值对在 panic 级别记录消息然后 panic
func (l *ZapLogw) Panic(msg string, kvs ...interface{}) {
	l.sug.Panicw(msg, kvs...)
}

// Warning logs a message with key-value pairs at warn level (alias)
// Warning 使用键值对在 warn 级别记录消息 (别名)
func (l *ZapLogw) Warning(msg string, kvs ...interface{}) {
	l.sug.Warnw(msg, kvs...)
}

// Warn logs a message with key-value pairs at warn level
// Warn 使用键值对在 warn 级别记录消息
func (l *ZapLogw) Warn(msg string, kvs ...interface{}) {
	l.sug.Warnw(msg, kvs...)
}
