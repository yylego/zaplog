package zaplogs

import (
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// GetStdoutZapLogger creates a log that outputs to stdout with debug mode on
// Handy function with default settings
//
// GetStdoutZapLogger 创建输出到 stdout 且启用调试模式的日志实例
// 带有默认设置的便捷函数
func GetStdoutZapLogger(level zapcore.Level) *zap.Logger {
	return NewStdoutZapLogger(true, level, 0)
}

// NewStdoutZapLogger creates a log that outputs to stdout with custom settings
// The skipDepth adjusts skip depth, handy when wrapping log in multiple levels
// Each wrap level should increment skipDepth by 1 to show correct call location
//
// NewStdoutZapLogger 创建输出到 stdout 且可自定义设置的日志实例
// skipDepth 调整跳过深度，在多层封装日志时很有用
// 每层封装应将 skipDepth 增加 1 以显示正确的调用位置
func NewStdoutZapLogger(debug bool, level zapcore.Level, skipDepth int) *zap.Logger {
	writeSyncer := zapcore.AddSync(os.Stdout)
	cores := make([]zapcore.Core, 0)

	encoder := NewEncoder(debug)

	cores = append(cores, zapcore.NewCore(encoder, writeSyncer, level))
	tee := zapcore.NewTee(cores...)

	options := NewLoggerOptionsWithSkip(debug, skipDepth)

	zapLog := zap.New(tee, options...) // Create log with adjusted stack depth // 创建调整堆栈深度的日志实例
	return zapLog
}
