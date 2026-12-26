package zaplogs

import (
	"os"

	"github.com/pkg/errors"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// GetStdoutZapLogger creates a log that outputs console lines to stdout with debug mode on
// Uses default settings to keep setup concise
//
// GetStdoutZapLogger 创建以控制台格式输出到 stdout 且启用调试模式的日志实例
// 带有默认设置的便捷函数
func GetStdoutZapLogger(level zapcore.Level) *zap.Logger {
	return NewStdoutZapLogger(EncodingConsole, true, level, 0)
}

// NewStdoutZapLogger creates a log that outputs to stdout with custom settings
// encoding is EncodingConsole and EncodingJSON, and decides how each line looks, see NewEncoderConfig
// debug shows stack trace from warn in place of error, and makes DPanic panic
// The skipDepth sets the count of stack frames to skip when logging through nested functions
// Add 1 to skipDepth with each added frame so the log points to the invoking code
// Panics when encoding and level are not ones zaplog takes, see Encoding.Validate and ValidateLevel, and when skipDepth is negative
//
// NewStdoutZapLogger 创建输出到 stdout 且可自定义设置的日志实例
// encoding 取 EncodingConsole 或 EncodingJSON，决定每行日志长什么样，见 NewEncoderConfig
// debug 让调用栈从 warn 级别起显示，而不是从 error 起，并让 DPanic 会 panic
// skipDepth 调整跳过深度，在多层封装日志时很有用
// 每层封装应将 skipDepth 增加 1 以显示正确的调用位置
// encoding 或 level 不是 zaplog 接受的取值（见 Encoding.Validate 和 ValidateLevel），或 skipDepth 为负数时 panic
func NewStdoutZapLogger(encoding Encoding, debug bool, level zapcore.Level, skipDepth int) *zap.Logger {
	if err := ValidateLevel(level); err != nil {
		panic(errors.WithMessage(err, "new stdout zap log is wrong"))
	}
	core := zapcore.NewCore(NewEncoder(encoding), zapcore.Lock(os.Stdout), level)
	return zap.New(core, NewLoggerOptionsWithSkip(debug, skipDepth)...)
}
