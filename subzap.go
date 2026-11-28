package zaplog

import "go.uber.org/zap"

// SubLog creates a sub-log with extra fields attached
// Fields are added to each log item from the returned instance
//
// SubLog 创建带有额外字段的子日志实例
// 字段会添加到返回实例的每条日志记录中
func (T *Zap) SubLog(field zap.Field, fields ...zap.Field) *zap.Logger {
	return T.LOG.With(field).With(fields...)
}

// NewLog creates a sub-log with a string key-value as context
// Adds string field context without constructing a zap.Field
//
// NewLog 使用字符串键值作为上下文创建子日志实例
// 添加简单字符串字段上下文时的便捷方法
func (T *Zap) NewLog(k string, v string, fields ...zap.Field) *zap.Logger {
	return T.LOG.With(zap.String(k, v)).With(fields...)
}

// SubZap creates a sub-Zap instance with extra fields
// Both LOG and SUG in the returned Zap include the fields
//
// SubZap 创建带有额外字段的子 Zap 实例
// 返回的 Zap 中的 LOG 和 SUG 都包含这些字段
func (T *Zap) SubZap(field zap.Field, fields ...zap.Field) *Zap {
	return NewZap(T.SubLog(field, fields...))
}

// NewZap creates a sub-Zap instance with a string key-value as context
// Adds string field context to the new Zap without constructing a zap.Field
//
// NewZap 使用字符串键值作为上下文创建子 Zap 实例
// 添加简单字符串字段上下文时的便捷方法
func (T *Zap) NewZap(k string, v string, fields ...zap.Field) *Zap {
	return NewZap(T.NewLog(k, v, fields...))
}

// SkipLog creates a log with adjusted skip depth
// Helps when wrapping log calls in functions
//
// SkipLog 创建调整了跳过深度的日志实例
// 在函数中封装日志调用时很有用
func (T *Zap) SkipLog(skipDepth int, fields ...zap.Field) *zap.Logger {
	return T.LOG.WithOptions(zap.AddCallerSkip(skipDepth)).With(fields...)
}

// SkipZap creates a Zap instance with adjusted skip depth
// Helps when wrapping log calls in functions
//
// SkipZap 创建调整了跳过深度的 Zap 实例
// 在函数中封装日志调用时很有用
func (T *Zap) SkipZap(skipDepth int, fields ...zap.Field) *Zap {
	return NewZap(T.SkipLog(skipDepth).With(fields...))
}
